package lan

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net"
	"time"
	"trackattack/src/sim"
)

const timeout = 8 * time.Second

func serverConfig() (*tls.Config, error) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	cert := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now(), NotAfter: time.Now().Add(24 * time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, pub, key)
	if err != nil {
		return nil, err
	}
	return &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}, nil
}

// TLS supplies a fresh challenge bound to this exact connection. Separate
// labels prevent reflecting a guest's proof as a host response.
func challenge(c *tls.Conn) ([]byte, error) {
	c.SetDeadline(time.Now().Add(timeout))
	if err := c.Handshake(); err != nil {
		return nil, err
	}
	state := c.ConnectionState()
	return state.ExportKeyingMaterial("EXPORTER-"+protocol, nil, 32)
}
func proof(code, role, name string, nonce []byte) []byte {
	mac := hmac.New(sha256.New, []byte(code))
	mac.Write(nonce)
	mac.Write([]byte(role + "/" + name))
	return mac.Sum(nil)
}

type hello struct {
	Name  string
	Proof []byte
}
type welcome struct {
	Slot  int
	Proof []byte
	Error string
}

type command struct {
	Name        string   `json:",omitempty"`
	Pong        int64    `json:",omitempty"`
	SetWaypoint bool     `json:",omitempty"`
	Waypoint    *sim.Vec `json:",omitempty"`
	Epoch, Seq  uint64
	Vehicle     int
	Control     sim.Control
}
type Player struct {
	Name            string
	Vehicle, Millis int
	Ack             uint64
	Waypoint        *sim.Vec `json:",omitempty"`
}
type Roster [sim.MaxPlayers]Player

type frame struct {
	Epoch   uint64
	Players Roster
	Waiting bool
	World   sim.Replica
}

var errFrame = errors.New("invalid LAN packet")

func readPacket(c net.Conn, limit uint32) ([]byte, error) {
	c.SetReadDeadline(time.Now().Add(timeout))
	var size [4]byte
	if _, err := io.ReadFull(c, size[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(size[:])
	if n == 0 || n > limit {
		return nil, errFrame
	}
	b := make([]byte, n)
	_, err := io.ReadFull(c, b)
	return b, err
}

func readMessage(c net.Conn, v any) error {
	b, err := readPacket(c, 1024)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func send(c net.Conn, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return writePacket(c, b)
}

func writePacket(c net.Conn, b []byte) error {
	c.SetWriteDeadline(time.Now().Add(timeout))
	var size [4]byte
	binary.BigEndian.PutUint32(size[:], uint32(len(b)))
	if _, err := c.Write(size[:]); err != nil {
		return err
	}
	_, err := c.Write(b)
	return err
}

func latest[T any](ch chan T, v T) {
	select {
	case ch <- v:
		return
	default:
	}
	select {
	case <-ch:
	default:
	}
	ch <- v // exactly one producer per queue
}
