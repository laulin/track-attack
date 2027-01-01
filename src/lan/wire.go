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
	"time"
	"trackattack/src/sim"

	"github.com/quic-go/quic-go"
)

const (
	timeout         = 8 * time.Second
	snapshotStreams = 4
)

func transportConfig() *quic.Config {
	return &quic.Config{
		EnableDatagrams:       true,
		MaxIncomingStreams:    1,
		MaxIncomingUniStreams: snapshotStreams,
		HandshakeIdleTimeout:  4 * time.Second,
		MaxIdleTimeout:        timeout,
	}
}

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
	return &tls.Config{NextProtos: []string{protocol}, MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}, nil
}

// TLS supplies a fresh challenge bound to this exact connection. Separate
// labels prevent reflecting a guest's proof as a host response.
func challenge(c *quic.Conn) ([]byte, error) {
	state := c.ConnectionState()
	if !state.SupportsDatagrams.Remote {
		return nil, errFrame
	}
	return state.TLS.ExportKeyingMaterial("EXPORTER-"+protocol, nil, 32)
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
	SetWaypoint bool     `json:",omitempty"`
	Waypoint    *sim.Vec `json:",omitempty"`
	Epoch, Seq  uint64
	Vehicle     int
	Model       string `json:",omitempty"`
	Control     sim.Control
	Squad       *sim.SquadChange `json:",omitempty"`
}

// Camp replacements keep the slot but change the controls and weapons.
func (m command) matches(epoch uint64, vehicle int, model string) bool {
	return m.Epoch == epoch && m.Vehicle == vehicle && m.Model == model
}

func (m command) action() bool {
	return m.Squad != nil || m.Control.Take != 0 || m.Control.Passengers || m.Control.WinterOrder || m.Control.Reload != 0 || m.Control.Flail || m.Control.CallRecovery || m.Control.Order != nil
}

type SquadResult struct {
	ID    uint64
	Error string
}

type Player struct {
	Name            string
	Vehicle, Millis int
	Ack             uint64
	Squad           SquadResult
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

func readPacket(c io.Reader, limit uint32) ([]byte, error) {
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

func readMessage(c io.Reader, v any) error {
	b, err := readPacket(c, 1024)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func send(c *quic.Stream, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}

	c.SetWriteDeadline(time.Now().Add(timeout))
	var size [4]byte
	binary.BigEndian.PutUint32(size[:], uint32(len(b)))
	if _, err := c.Write(size[:]); err != nil {
		return err
	}
	_, err = c.Write(b)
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
