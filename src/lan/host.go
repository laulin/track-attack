package lan

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"net"
	"sync/atomic"
	"time"
	"trackattack/src/sim"

	"github.com/quic-go/quic-go"
)

type peer struct {
	conn     *quic.Conn
	control  *quic.Stream
	actions  chan command
	name, ip string
	nonce    []byte
	input    chan command
	rename   chan string
	markers  chan command
	waypoint *sim.Vec
	output   chan []byte
	closed   atomic.Bool
	done     chan struct{}
	ack      uint64
	squad    SquadResult
	last     command
	age      int
}

func (p *peer) close() {
	if !p.closed.Swap(true) {
		close(p.done)
		p.conn.CloseWithError(0, "")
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
	listener *quic.Listener
	socket   *net.UDPConn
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

func Listen(w *sim.World, name string, port int) (*Host, error) {
	if !ValidPort(port) {
		return nil, errors.New("Invalid game port")
	}
	return listen(w, name, port)
}

func listen(w *sim.World, name string, port int) (*Host, error) {
	if !w.CanHost() || !ValidName(name) {
		return nil, errors.New("LAN unavailable")
	}
	cfg, err := serverConfig()
	if err != nil {
		return nil, err
	}
	socket, err := net.ListenUDP("udp4", &net.UDPAddr{Port: port})
	if err != nil {
		return nil, err
	}
	config := transportConfig()
	config.MaxIncomingUniStreams = -1
	l, err := quic.Listen(socket, cfg, config)
	if err != nil {
		socket.Close()
		return nil, err
	}
	h := &Host{
		Code: randomCode(), session: randomCode() + randomCode(), name: name,
		listener: l, socket: socket, done: make(chan struct{}), ads: make(chan Listing, 1),
		incoming: make(chan *peer), frames: make(chan broadcast, 1), banned: map[string]bool{},
	}
	go h.accept()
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
			p.squad = SquadResult{}
			w.Join(i)
		}
	}
	h.advertise(w)
}

func (h *Host) Close() {
	close(h.done)
	for _, p := range h.peers {
		if p != nil {
			p.close()
		}
	}
	h.listener.Close()
	h.socket.Close()
}

func (h *Host) accept() {
	// Bound concurrent logins and attempts per address, including
	// clients that never open the control stream or send an invalid proof.
	active := make(chan struct{}, 8)
	attempts := map[string][]time.Time{}
	for {
		c, err := h.listener.Accept(context.Background())
		if err != nil {
			return
		}
		ip := c.RemoteAddr().(*net.UDPAddr).IP.String()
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
			c.CloseWithError(1, "")
			continue
		}
		attempts[ip] = append(attempts[ip], now)
		select {
		case active <- struct{}{}:
			go func() {
				defer func() { <-active }()
				h.authenticate(c, ip)
			}()
		default:
			c.CloseWithError(1, "")
		}
	}
}

func (h *Host) authenticate(c *quic.Conn, ip string) {
	ctx, cancel := context.WithTimeout(c.Context(), timeout)
	defer cancel()
	stream, err := c.AcceptStream(ctx)
	if err != nil {
		c.CloseWithError(1, "")
		return
	}
	deadline, _ := ctx.Deadline()
	stream.SetReadDeadline(deadline)
	nonce, err := challenge(c)
	var login hello
	if err != nil || readMessage(stream, &login) != nil || !ValidName(login.Name) || !hmac.Equal(login.Proof, proof(h.Code, "guest", login.Name, nonce)) {
		c.CloseWithError(1, "")
		return
	}
	p := &peer{
		conn: c, control: stream, actions: make(chan command, 16), ip: ip, name: login.Name, nonce: nonce, done: make(chan struct{}),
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
	if send(p.control, reply) != nil {
		return
	}
	if reply.Error != "" {
		// Let the client receive the rejection before closing the connection.
		p.control.Close()
		p.control.Read(make([]byte, 1))
		return
	}
	p.control.SetReadDeadline(time.Time{})
	go p.readControl()
	go p.readInputs()
	for {
		select {
		case <-p.done:
			return
		case data := <-p.output:
			// A missing packet in one snapshot must not hold up the next.
			stream, err := p.conn.OpenUniStream()
			var full *quic.StreamLimitReachedError
			if errors.As(err, &full) {
				continue
			}
			if err != nil {
				return
			}
			stream.SetWriteDeadline(time.Now().Add(timeout))
			if _, err := stream.Write(data); err != nil || stream.Close() != nil {
				return
			}
		}
	}
}

func (p *peer) readControl() {
	defer p.close()
	for {
		var m command
		if readMessage(p.control, &m) != nil {
			return
		}
		switch {
		case ValidName(m.Name):
			latest(p.rename, m.Name)
		case m.SetWaypoint:
			latest(p.markers, m)
		case m.action() && m.Control.Valid():
			select {
			case p.actions <- m:
			default:
				return
			}
		default:
			return
		}
	}
}

func (p *peer) readInputs() {
	defer p.close()
	var last uint64
	for {
		data, err := p.conn.ReceiveDatagram(p.conn.Context())
		if err != nil {
			return
		}
		var batch []command
		if len(data) > 1024 || json.Unmarshal(data, &batch) != nil || len(batch) > 2 {
			return
		}
		for _, m := range batch {
			if !m.Control.Valid() || m.action() {
				return
			}
			if m.Seq <= last {
				continue
			}
			last = m.Seq
			latest(p.input, m)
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
	ad := Listing{Protocol: protocol, Session: h.session, Host: h.name, Mission: w.Battle.Op().ID, Players: players, Port: h.listener.Addr().(*net.UDPAddr).Port}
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
			rtt := p.conn.ConnectionStats().SmoothedRTT
			list[i] = Player{Name: p.name, Vehicle: w.Vehicle(i), Millis: max(1, int(rtt.Milliseconds())), Ack: p.ack, Squad: p.squad, Waypoint: p.waypoint}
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
		for range len(p.input) {
			m := <-p.input
			if m.Epoch != h.epoch || m.Seq <= p.ack {
				continue
			}
			p.last, p.ack, p.age = m, m.Seq, 0
			if len(p.input) < 6 {
				break
			}
		}
		v := w.Vehicle(i)
		var model string
		if v >= 0 {
			model = w.Units[v].VehicleCode()
		}
		var control sim.Control
		if p.age <= 6 && p.last.matches(h.epoch, v, model) {
			control = p.last.Control
		}
		// An action may arrive after a newer movement datagram. Apply it
		// exactly once without rewinding movement or the prediction ack.
		select {
		case m := <-p.actions:
			if m.Squad != nil && m.Epoch == h.epoch {
				p.squad = SquadResult{ID: m.Seq}
				if err := w.ApplySquadChange(i, *m.Squad); err != nil {
					p.squad.Error = err.Error()
				} else if v >= 0 && model != w.Units[v].VehicleCode() {
					control = sim.Control{}
				}
			} else if m.matches(h.epoch, v, model) {
				// Delayed driving samples from before the map opened must
				// not cancel a new order. Newer manual input still takes over.
				if o := m.Control.Order; o != nil && o.ControlsRoute(v) && m.Seq >= p.ack {
					p.last, p.ack = command{}, m.Seq
					control = sim.Control{Round: m.Control.Round}
				}
				m.Control.Input, m.Control.Round = control.Input, control.Round
				control = m.Control
			}
		default:
		}
		w.RemoteControl(i, v, control)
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
			for range len(p.actions) {
				if m := <-p.actions; m.Squad != nil && m.Epoch == h.epoch {
					p.squad = SquadResult{ID: m.Seq, Error: "Battle paused · Try again"}
				}
			}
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
			z.Reset(&buf)
			z.Write(f.body)
			z.Close()
			data := bytes.Clone(buf.Bytes())
			for _, p := range f.peers {
				if p != nil && !p.closed.Load() {
					latest(p.output, data)
				}
			}
		}
	}
}
