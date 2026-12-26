package lan

import (
	"bytes"
	"compress/flate"
	"crypto/hmac"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net"
	"sync/atomic"
	"time"
	"trackattack/src/sim"
)

type peer struct {
	conn     *tls.Conn
	name, ip string
	nonce    []byte
	input    chan command
	rename   chan string
	markers  chan command
	waypoint *sim.Vec
	output   chan []byte
	closed   atomic.Bool
	done     chan struct{}
	ping     atomic.Int64
	ack      uint64
	last     command
	age      int
}

func (p *peer) close() {
	if !p.closed.Swap(true) {
		close(p.done)
		p.conn.NetConn().Close()
	}
}

type broadcast struct {
	body  []byte
	peers [sim.MaxPlayers]*peer
}

// Only the game thread owns the roster, seats and simulation. The socket
// goroutines exchange immutable messages through bounded queues.
type Host struct {
	Code     string
	listener net.Listener
	done     chan struct{}
	ads      chan Listing
	incoming chan *peer
	frames   chan broadcast
	banned   map[string]bool
	peers    [sim.MaxPlayers]*peer
	epoch    uint64
	name     string
	session  string
	lastAd   Listing
	next     time.Time
	events   []sim.Event
	tracers  []sim.Projectile
}

func Listen(w *sim.World, name string) (*Host, error) {
	if !w.CanHost() || !ValidName(name) {
		return nil, errors.New("LAN unavailable")
	}
	cfg, err := serverConfig()
	if err != nil {
		return nil, err
	}
	l, err := net.Listen("tcp4", ":0")
	if err != nil {
		return nil, err
	}
	h := &Host{
		Code: randomCode(), session: randomCode() + randomCode(), name: name,
		listener: l, done: make(chan struct{}), ads: make(chan Listing, 1),
		incoming: make(chan *peer), frames: make(chan broadcast, 1), banned: map[string]bool{},
	}
	go h.accept(cfg)
	go announce(h.done, h.ads)
	go h.compress()
	h.Reset(w)
	return h, nil
}

func (h *Host) Reset(w *sim.World) {
	h.epoch++
	h.events, h.tracers = nil, nil
	h.next = time.Time{}
	for i, p := range h.peers {
		if p != nil {
			p.last = command{}
			p.waypoint = nil
			w.Join(i)
		}
	}
	h.advertise(w)
}

func (h *Host) Close() {
	close(h.done)
	h.listener.Close()
	for _, p := range h.peers {
		if p != nil {
			p.close()
		}
	}
}

func (h *Host) accept(cfg *tls.Config) {
	// Bound concurrent handshakes and attempts per address, including
	// clients that never finish TLS or send an invalid proof.
	active := make(chan struct{}, 8)
	attempts := map[string][]time.Time{}
	for {
		c, err := h.listener.Accept()
		if err != nil {
			return
		}
		ip := c.RemoteAddr().(*net.TCPAddr).IP.String()
		now := time.Now()
		for addr, times := range attempts {
			for len(times) > 0 && now.Sub(times[0]) > time.Minute {
				times = times[1:]
			}
			if len(times) == 0 {
				delete(attempts, addr)
			} else {
				attempts[addr] = times
			}
		}
		if len(attempts[ip]) >= 10 || len(attempts) >= 512 {
			c.Close()
			continue
		}
		attempts[ip] = append(attempts[ip], now)
		select {
		case active <- struct{}{}:
			go func() {
				defer func() { <-active }()
				h.authenticate(tls.Server(c, cfg), ip)
			}()
		default:
			c.Close()
		}
	}
}

func (h *Host) authenticate(c *tls.Conn, ip string) {
	nonce, err := challenge(c)
	var login hello
	if err != nil || readMessage(c, &login) != nil || !ValidName(login.Name) || !hmac.Equal(login.Proof, proof(h.Code, "guest", login.Name, nonce)) {
		c.NetConn().Close()
		return
	}
	p := &peer{
		conn: c, ip: ip, name: login.Name, nonce: nonce, done: make(chan struct{}),
		input: make(chan command, 64), output: make(chan []byte, 1), rename: make(chan string, 1), markers: make(chan command, 1),
	}
	select {
	case h.incoming <- p:
	case <-h.done:
		p.close()
	case <-time.After(timeout):
		p.close()
	}
}

func (p *peer) run(reply welcome) {
	defer p.close()
	if send(p.conn, reply) != nil || reply.Error != "" {
		return
	}
	go func() {
		defer p.close()
		for {
			var m command
			if readMessage(p.conn, &m) != nil {
				return
			}
			if m.Pong != 0 {
				ms := time.Now().UnixMilli() - m.Pong
				if ms >= 0 && ms < 8000 {
					p.ping.Store(max(1, ms))
				}
				continue
			}
			if m.Name != "" {
				if !ValidName(m.Name) {
					return
				}
				latest(p.rename, m.Name)
				continue
			}
			if m.SetWaypoint {
				latest(p.markers, m)
				continue
			}
			if !m.Control.Valid() {
				return
			}
			select {
			case p.input <- m:
			default:
				return
			}
		}
	}()
	for {
		select {
		case <-p.done:
			return
		case data := <-p.output:
			if writePacket(p.conn, data) != nil {
				return
			}
		}
	}
}

func (h *Host) Remove(w *sim.World, slot int, ban bool) {
	if slot <= 0 || slot >= len(h.peers) {
		return
	}
	p := h.peers[slot]
	if p == nil {
		return
	}
	if ban {
		h.banned[p.ip] = true
	}
	h.peers[slot] = nil
	p.close()
	w.Leave(slot)
}

func (h *Host) Poll(w *sim.World, name string) {
	h.name = name
	for i, p := range h.peers {
		if p == nil {
			continue
		}
		select {
		case p.name = <-p.rename:
		default:
		}
		// Markers belong to the authenticated connection, independent of its vehicle.
		select {
		case m := <-p.markers:
			if m.Epoch == h.epoch && (m.Waypoint == nil || w.OnMap(*m.Waypoint)) {
				p.waypoint = m.Waypoint
			}
		default:
		}
		if p.closed.Load() {
			h.Remove(w, i, false)
		}
	}
	select {
	case p := <-h.incoming:
		reply := welcome{Proof: proof(h.Code, "host", p.name, p.nonce), Error: "Game full"}
		if h.banned[p.ip] {
			reply.Error = "Banned for this session"
		} else {
			for i := 1; i < len(h.peers); i++ {
				if h.peers[i] == nil && w.Join(i) {
					h.peers[i], reply.Slot, reply.Error = p, i, ""
					h.next = time.Time{}
					break
				}
			}
		}
		go p.run(reply)
	default:
	}
	h.advertise(w)
}

func (h *Host) advertise(w *sim.World) {
	players := 1
	for _, p := range h.peers {
		if p != nil {
			players++
		}
	}
	ad := Listing{Protocol: protocol, Session: h.session, Host: h.name, Mission: w.Battle.Op().ID, Players: players, Port: h.listener.Addr().(*net.TCPAddr).Port}
	if ad != h.lastAd {
		latest(h.ads, ad)
		h.lastAd = ad
	}
}

func (h *Host) Players(w *sim.World) Roster {
	var list Roster
	list[0] = Player{Name: h.name, Vehicle: w.Vehicle(0), Waypoint: w.Waypoint}
	for i, p := range h.peers {
		if p != nil {
			list[i] = Player{Name: p.name, Vehicle: w.Vehicle(i), Millis: int(p.ping.Load()), Ack: p.ack, Waypoint: p.waypoint}
		}
	}
	return list
}

func (h *Host) Shared() bool {
	for _, p := range h.peers {
		if p != nil {
			return true
		}
	}
	return false
}

// Process one input per simulation tick. Absorb short jitter with the last
// continuous controls. Never repeat a one-shot action or drive indefinitely.
func (h *Host) Inputs(w *sim.World) {
	for i, p := range h.peers {
		if p == nil {
			continue
		}
		p.age++
		p.last.Control = sim.Control{Input: p.last.Control.Input, Round: p.last.Control.Round}
		for range len(p.input) {
			m := <-p.input
			if m.Epoch != h.epoch || m.Seq <= p.ack {
				continue
			}
			p.last, p.ack, p.age = m, m.Seq, 0
			if len(p.input) < 6 || m.Control.Take != 0 || m.Control.Passengers || m.Control.Reload != 0 || m.Control.Flail {
				break
			}
		}
		v := w.Vehicle(i)
		if p.age > 6 || p.last.Vehicle != v || p.last.Epoch != h.epoch {
			w.RemoteControl(i, v, sim.Control{})
			continue
		}
		w.RemoteControl(i, v, p.last.Control)
	}
}

// Publish at 20 Hz. A slow guest never blocks simulation or another guest.
func (h *Host) Publish(w *sim.World, waiting bool) {
	if !h.Shared() {
		return
	}
	if waiting {
		// Controls in flight when the host opened a report must not
		// restart a vehicle or fire a weapon on return to the field.
		for _, p := range h.peers {
			if p == nil {
				continue
			}
			p.last = command{}
			for range len(p.input) {
				m := <-p.input
				if m.Epoch == h.epoch {
					p.ack = max(p.ack, m.Seq)
				}
			}
		}
	}
	h.events = append(h.events, w.Events...)
	h.tracers = append(h.tracers, w.TracerEnds...)
	now := time.Now()
	if now.Before(h.next) {
		return
	}
	h.next = now.Add(time.Second / 20)
	if waiting {
		h.next = now.Add(time.Second / 2)
	}
	packet := frame{h.epoch, h.Players(w), waiting, w.Replica(h.events, h.tracers)}
	data, err := json.Marshal(packet)
	h.events, h.tracers = h.events[:0], h.tracers[:0]
	if err == nil {
		latest(h.frames, broadcast{data, h.peers})
	}
}

func (h *Host) compress() {
	var buf bytes.Buffer
	z, _ := flate.NewWriter(&buf, flate.BestSpeed)
	for {
		select {
		case <-h.done:
			return
		case f := <-h.frames:
			buf.Reset()
			buf.Write(make([]byte, 8))
			z.Reset(&buf)
			z.Write(f.body)
			z.Close()
			data := bytes.Clone(buf.Bytes())
			binary.BigEndian.PutUint64(data, uint64(time.Now().UnixMilli()))
			for _, p := range f.peers {
				if p != nil && !p.closed.Load() {
					latest(p.output, data)
				}
			}
		}
	}
}
