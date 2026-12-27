package lan

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/hmac"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net"
	"slices"
	"sync"
	"time"
	"trackattack/src/sim"

	"github.com/quic-go/quic-go"
)

type Client struct {
	Slot       int
	Players    Roster
	Waiting    bool
	conn       *quic.Conn
	control    *quic.Stream
	reliable   chan command
	frameMu    sync.Mutex
	newest     quic.StreamID
	received   time.Time
	done       chan struct{}
	once       sync.Once
	frames     chan *frame
	output     chan command
	epoch, seq uint64
	squadID    uint64
	pending    []command
}

func Connect(ctx context.Context, address, name, code string) (*Client, error) {
	if !ValidName(name) || !ValidCode(code) {
		return nil, errors.New("Check name and join code")
	}
	address, extra, err := ParseInvitation(address)
	if err != nil || extra != "" {
		return nil, errors.New("Invalid game address")
	}
	dial, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	host, port, _ := net.SplitHostPort(address)
	ips, err := net.DefaultResolver.LookupIP(dial, "ip4", host)
	if err != nil || len(ips) == 0 {
		return nil, errors.New("Cannot resolve host address")
	}
	// Authenticate the disposable certificate's QUIC connection with the
	// invitation code before accepting any game state.
	tlsConfig := &tls.Config{NextProtos: []string{protocol}, MinVersion: tls.VersionTLS13, InsecureSkipVerify: true}
	config := transportConfig()
	config.MaxIncomingStreams = -1
	conn, err := quic.DialAddr(dial, net.JoinHostPort(ips[0].String(), port), tlsConfig, config)
	if err != nil {
		var e net.Error
		if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &e) && e.Timeout() {
			return nil, errors.New("Host timed out · Check the VPN and UDP port")
		}
		return nil, errors.New("Host unavailable · Check the address and game version")
	}
	stop := context.AfterFunc(ctx, func() { conn.CloseWithError(0, "") })
	defer stop()
	stream, err := conn.OpenStream()
	if err != nil {
		conn.CloseWithError(1, "")
		return nil, errors.New("Host unavailable")
	}
	stream.SetReadDeadline(time.Now().Add(timeout))
	nonce, err := challenge(conn)
	var reply welcome
	if err != nil || send(stream, hello{name, proof(code, "guest", name, nonce)}) != nil || readMessage(stream, &reply) != nil || !hmac.Equal(reply.Proof, proof(code, "host", name, nonce)) {
		conn.CloseWithError(1, "")
		return nil, errors.New("Join failed · Check the code or retry later")
	}
	if reply.Error != "" || reply.Slot <= 0 || reply.Slot >= sim.MaxPlayers {
		conn.CloseWithError(1, "")
		if reply.Error == "Banned for this session" || reply.Error == "Game full" {
			return nil, errors.New(reply.Error)
		}
		return nil, errFrame
	}
	c := &Client{
		Slot: reply.Slot, conn: conn, control: stream, received: time.Now(),
		reliable: make(chan command, 32), output: make(chan command, 8),
		done: make(chan struct{}), frames: make(chan *frame, 1),
	}
	for range snapshotStreams {
		go c.read()
	}
	go c.writeInputs()
	go c.write()
	return c, nil
}

func (c *Client) Rename(name string) {
	c.queue(command{Name: name})
}

// Keep the local marker responsive while older snapshots are in flight.
// Each edit replaces the point, so queued positions stay immutable.
func (c *Client) SetWaypoint(pos *sim.Vec) {
	if pos != nil {
		point := *pos
		pos = &point
	}
	c.queue(command{Epoch: c.epoch, SetWaypoint: true, Waypoint: pos})
}

// Camp management belongs to the player even while observing.
func (c *Client) Rebuild(change sim.SquadChange) uint64 {
	c.squadID++
	change.Before = slices.Clone(change.Before)
	change.Roles = slices.Clone(change.Roles)
	c.queue(command{Epoch: c.epoch, Seq: c.squadID, Squad: &change})
	return c.squadID
}

func (c *Client) queue(m command) {
	select {
	case c.reliable <- m:
	default:
		c.Close()
	}
}

func (c *Client) Close() {
	c.once.Do(func() { close(c.done); c.conn.CloseWithError(0, "") })
}

func (c *Client) read() {
	defer c.Close()
	for {
		stream, err := c.conn.AcceptUniStream(c.conn.Context())
		if err != nil {
			return
		}
		stream.SetReadDeadline(time.Now().Add(timeout))
		data, err := io.ReadAll(io.LimitReader(stream, (4<<20)+1))
		if err != nil || len(data) > 4<<20 {
			return
		}
		z := flate.NewReader(bytes.NewReader(data))
		b, err := io.ReadAll(io.LimitReader(z, 16<<20))
		z.Close()
		f := new(frame)
		if err != nil || len(b) >= 16<<20 || json.Unmarshal(b, f) != nil {
			return
		}
		c.acceptFrame(stream.StreamID(), f)
	}
}

// QUIC assigns increasing stream IDs in send order, even across mission resets.
func (c *Client) acceptFrame(id quic.StreamID, f *frame) {
	c.frameMu.Lock()
	defer c.frameMu.Unlock()
	if id > c.newest {
		c.newest = id
		latest(c.frames, f)
	}
}

func (c *Client) writeInputs() {
	defer c.Close()
	var prev command
	for {
		select {
		case <-c.done:
			return
		case m := <-c.output:
			// Repeat one sample to recover short taps after a lost datagram.
			batch := []command{m}
			if prev.Seq != 0 && prev.Seq+1 == m.Seq && prev.matches(m.Epoch, m.Vehicle, m.Model) {
				batch = []command{prev, m}
			}
			data, err := json.Marshal(batch)
			if err != nil || len(data) > 1024 || c.conn.SendDatagram(data) != nil {
				return
			}
			prev = m
		}
	}
}

func (c *Client) write() {
	defer c.Close()
	for {
		select {
		case <-c.done:
			return
		case m := <-c.reliable:
			if send(c.control, m) != nil {
				return
			}
		}
	}
}

// Keep queued samples independent of later changes to the sight or order.
func (c *Client) Predict(w *sim.World, in sim.Control) {
	v := c.Players[c.Slot].Vehicle
	if v < 0 || c.Waiting || w.Lost {
		return
	}
	if in.Sight != nil {
		s := *in.Sight
		in.Sight = &s
	}
	if in.Order != nil {
		order := *in.Order
		order.Group = slices.Clone(order.Group)
		in.Order = &order
	}
	c.seq++
	m := command{Seq: c.seq, Epoch: c.epoch, Vehicle: v, Model: w.Units[v].VehicleCode(), Control: in}
	if m.action() {
		c.queue(m)
		m.Control = sim.Control{Input: in.Input, Round: in.Round}
	}
	// If the network stalls, discard old samples instead of sending a
	// backlog of movement when it recovers. Actions have their own stream.
	latest(c.output, m)
	if len(c.pending) >= 120 {
		c.pending = c.pending[1:]
	}
	c.pending = append(c.pending, m)
	w.Predict(in.Input)
}

// Update returns nil when no newer snapshot is ready. Replay just the
// unacknowledged ticks, never carrying input across a seat or world change.
func (c *Client) Update(prev *sim.World) (*sim.World, bool, error) {
	select {
	case <-c.done:
		return nil, false, errors.New("Disconnected from host")
	case f := <-c.frames:
		c.received = time.Now()
		return c.reconcile(prev, f)
	default:
		if time.Since(c.received) > timeout {
			c.Close()
			return nil, false, errors.New("Disconnected from host")
		}
		return nil, false, nil
	}
}

func (c *Client) reconcile(prev *sim.World, f *frame) (*sim.World, bool, error) {
	reset := prev == nil || f.Epoch != c.epoch
	if reset {
		prev = nil
	}
	me := f.Players[c.Slot]
	if me.Name == "" || me.Vehicle < -1 || me.Ack > c.seq {
		return nil, false, errFrame
	}
	var active, round int
	var model string
	if prev != nil {
		active, round = prev.Active, prev.Battle.Round
		model = prev.Player().VehicleCode()
	}
	w, err := f.World.Apply(prev, c.Slot)
	if err != nil {
		return nil, false, err
	}
	for _, p := range f.Players {
		if p.Waypoint != nil && (p.Name == "" || !w.OnMap(*p.Waypoint)) {
			return nil, false, errFrame
		}
		if p.Name != "" && (!ValidName(p.Name) || p.Vehicle >= w.Pilots()) {
			return nil, false, errFrame
		}
	}
	if f.Waiting {
		c.pending = nil
	}
	replaced := me.Vehicle >= 0 && w.Units[me.Vehicle].VehicleCode() != model
	if reset || me.Vehicle != c.Players[c.Slot].Vehicle || replaced {
		c.pending = nil
		round = 0
	}
	c.Players, c.Waiting, c.epoch = f.Players, f.Waiting, f.Epoch
	if me.Vehicle < 0 {
		if active < w.Pilots() {
			w.Active = active
		}
		w.Watch(0)
	} else {
		w.Active, w.Battle.Round = me.Vehicle, round
		for len(c.pending) > 0 && c.pending[0].Seq <= me.Ack {
			c.pending = c.pending[1:]
		}
		for _, m := range c.pending {
			w.Predict(m.Control.Input)
		}
	}
	return w, reset, nil
}
