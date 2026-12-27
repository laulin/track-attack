package lan

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

func ValidPort(port int) bool {
	return port >= 1024 && port <= 65535 && port != DiscoveryPort
}

// ParseInvitation also accepts a bare IPv4 address or DNS name, with optional port.
func ParseInvitation(text string) (address, code string, err error) {
	invalid := errors.New("Enter an IPv4 address or hostname, optionally followed by :port")
	fields := strings.Fields(text)
	if len(fields) < 1 || len(fields) > 2 {
		return "", "", invalid
	}
	if len(fields) == 2 {
		code = strings.ToUpper(fields[1])
		if !ValidCode(code) {
			return "", "", errors.New("Check the six-character join code")
		}
	}
	host, raw, hasPort := strings.Cut(fields[0], ":")
	port := DefaultPort
	if hasPort {
		port, err = strconv.Atoi(raw)
		if err != nil || strings.HasPrefix(raw, "+") || !ValidPort(port) {
			return "", "", errors.New("Use a UDP port from 1024 to 65535 except 39741")
		}
	}
	if len(host) == 0 || len(host) > 253 {
		return "", "", invalid
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.To4() == nil || ip.IsUnspecified() || ip.IsMulticast() || ip.Equal(net.IPv4bcast) {
			return "", "", invalid
		}
	} else {
		if strings.Trim(host, "0123456789.") == "" {
			return "", "", invalid
		}
		for _, label := range strings.Split(strings.TrimSuffix(host, "."), ".") {
			if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
				return "", "", invalid
			}
			for _, r := range label {
				if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
					return "", "", invalid
				}
			}
		}
	}
	return net.JoinHostPort(host, strconv.Itoa(port)), code, nil
}

type Endpoint struct {
	Interface, Address string
}

// Point-to-point VPNs often have a /32 address and no broadcast destination.
func (h *Host) Endpoints() []Endpoint {
	var list []Endpoint
	interfaces, _ := net.Interfaces()
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
				list = append(list, Endpoint{iface.Name, fmt.Sprintf("%s:%d", n.IP, h.lastAd.Port)})
			}
		}
	}
	if len(list) == 0 {
		list = append(list, Endpoint{"Loopback", fmt.Sprintf("127.0.0.1:%d", h.lastAd.Port)})
	}
	return list
}
