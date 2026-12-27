// Package lan connects one authoritative game to up to three guests.
package lan

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"time"
	"trackattack/src/sim"
)

const (
	protocol      = "TrackAttack/4"
	DiscoveryPort = 39741
	DefaultPort   = 39742
	alphabet      = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

func randomCode() string {
	var b [6]byte
	rand.Read(b[:])
	for i, v := range b {
		b[i] = alphabet[v&31]
	}
	return string(b[:])
}

func RandomName() string { return "Tanker-" + randomCode()[:4] }
func ValidName(s string) bool {
	if len(s) < 1 || len(s) > 16 || strings.TrimSpace(s) != s {
		return false
	}
	for _, v := range s {
		if v < ' ' || v > '~' {
			return false
		}
	}
	return true
}
func CodeCharacter(ch rune) bool { return strings.ContainsRune(alphabet, ch) }
func ValidCode(s string) bool    { return len(s) == 6 && strings.Trim(s, alphabet) == "" }

type Listing struct {
	Protocol, Session, Host, Mission string
	Players, Port                    int
	Address                          string    `json:"-"`
	Seen                             time.Time `json:"-"`
}

// A limited broadcast can follow the default route into a VPN. Also
// advertise on each directly connected IPv4 subnet and on loopback.
func destinations() []net.IP {
	ips := []net.IP{net.IPv4(127, 0, 0, 1)}
	addrs, _ := net.InterfaceAddrs()
	for _, addr := range addrs {
		n, ok := addr.(*net.IPNet)
		if !ok || n.IP.IsLoopback() || n.IP.To4() == nil {
			continue
		}
		ones, bits := n.Mask.Size()
		if bits != 32 || ones >= 31 {
			continue
		}
		ip := n.IP.To4().Mask(n.Mask)
		for i := range ip {
			ip[i] |= ^n.Mask[i]
		}
		ips = append(ips, ip)
	}
	if len(ips) == 1 {
		ips = append(ips, net.IPv4bcast)
	}
	return ips
}

func announce(done <-chan struct{}, changes <-chan Listing) {
	socket, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return
	}
	defer socket.Close()
	t := time.NewTicker(time.Second)
	defer t.Stop()
	var ad Listing
	for {
		select {
		case <-done:
			return
		case ad = <-changes:
		case <-t.C:
		}
		if ad.Port == 0 {
			continue
		}
		packet, _ := json.Marshal(ad)
		for _, ip := range destinations() {
			socket.WriteToUDP(packet, &net.UDPAddr{IP: ip, Port: DiscoveryPort})
		}
	}
}

// Discover uses the datagram source as the only possible join address.
func Discover() (*net.UDPConn, <-chan Listing, error) {
	socket, err := net.ListenUDP("udp4", &net.UDPAddr{Port: DiscoveryPort})
	if err != nil {
		return nil, nil, err
	}
	found := make(chan Listing, 32)
	go func() {
		defer close(found)
		var data [512]byte
		for {
			n, from, err := socket.ReadFromUDP(data[:])
			if err != nil {
				return
			}
			var l Listing
			if json.Unmarshal(data[:n], &l) != nil || l.Protocol != protocol || len(l.Session) != 12 || !ValidName(l.Host) || !ValidName(l.Mission) || l.Players < 1 || l.Players > sim.MaxPlayers || !ValidPort(l.Port) {
				continue
			}
			l.Address = fmt.Sprintf("%s:%d", from.IP, l.Port)
			l.Seen = time.Now()
			select {
			case found <- l:
			default:
			}
		}
	}()
	return socket, found, nil
}
