package lan

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/hmac"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"sync"
	"time"
	"trackattack/src/sim"
)

type Client struct {
	Slot       int
	Players    Roster
	Waiting    bool
	conn       *tls.Conn
	done       chan struct{}
	once       sync.Once
	frames     chan *frame
	output     chan command
	epoch, seq uint64
	pending    []command
}

func Connect(ctx context.Context, address, name, code string) (*Client, error) {
	if !ValidName(name) || !ValidCode(code) {
		return nil, errors.New("Check name and join code")
	}
	d := net.Dialer{Timeout: 4 * time.Second}
	raw, err := d.DialContext(ctx, "tcp4", address)
	if err != nil {
		return nil, errors.New("Host unavailable")
	}
	cancel := context.AfterFunc(ctx, func() { raw.Close() })
	defer cancel()
	// The host generates a disposable certificate. Authenticate the TLS
	// channel using the invitation code before accepting any game state.
	conn := tls.Client(raw, &tls.Config{MinVersion: tls.VersionTLS13, InsecureSkipVerify: true})
	nonce, err := challenge(conn)
	var reply welcome
	if err != nil || send(conn, hello{name, proof(code, "guest", name, nonce)}) != nil || readMessage(conn, &reply) != nil || !hmac.Equal(reply.Proof, proof(code, "host", name, nonce)) {
		raw.Close()
		return nil, errors.New("Join failed · Check the code or retry later")
	}
	if reply.Error != "" || reply.Slot <= 0 || reply.Slot >= sim.MaxPlayers {
		raw.Close()
		if reply.Error == "Banned for this session" || reply.Error == "Game full" {
			return nil, errors.New(reply.Error)
		}
		return nil, errFrame
	}
	c := &Client{Slot: reply.Slot, conn: conn, done: make(chan struct{}), frames: make(chan *frame, 1), output: make(chan command, 64)}
	go c.read()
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

func (c *Client) queue(m command) {
	select {
	case c.output <- m:
	default:
		c.Close()
	}
}

func (c *Client) Close() {
	c.once.Do(func() { close(c.done); c.conn.NetConn().Close() })
}

func (c *Client) read() {
	defer c.Close()
	for {
		data, err := readPacket(c.conn, 4<<20)
		if err != nil || len(data) < 9 {
			return
		}
		select {
		case c.output <- command{Pong: int64(binary.BigEndian.Uint64(data))}:
		default:
			return
		}
		z := flate.NewReader(bytes.NewReader(data[8:]))
		b, err := io.ReadAll(io.LimitReader(z, 16<<20))
		z.Close()
		f := new(frame)
		if err != nil || len(b) >= 16<<20 || json.Unmarshal(b, f) != nil {
			return
		}
		latest(c.frames, f)
	}
}

func (c *Client) write() {
	defer c.Close()
	for {
		select {
		case <-c.done:
			return
		case m := <-c.output:
			if send(c.conn, m) != nil {
				return
			}
		}
	}
}

// A command owns its sight sample. The UI keeps mutating its mouse angles
// even while these commands are queued for transport and reconciliation.
func (c *Client) Predict(w *sim.World, in sim.Control) {
	v := c.Players[c.Slot].Vehicle
	if v < 0 || c.Waiting || w.Lost {
		return
	}
	if in.Sight != nil {
		s := *in.Sight
		in.Sight = &s
	}
	c.seq++
	m := command{Seq: c.seq, Epoch: c.epoch, Vehicle: v, Control: in}
	select {
	case c.output <- m:
	default:
		c.Close()
		return
	}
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
		return c.reconcile(prev, f)
	default:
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
	if prev != nil {
		active, round = prev.Active, prev.Battle.Round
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
	if reset || me.Vehicle != c.Players[c.Slot].Vehicle {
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
