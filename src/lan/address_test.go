package lan

import (
	"context"
	"net"
	"testing"
	"trackattack/src/sim"
)

func TestParseInvitation(t *testing.T) {
	for _, tc := range []struct{ text, address, code string }{
		{"10.8.0.12", "10.8.0.12:39742", ""},
		{" 10.8.0.12:39743  xk7p2m\n", "10.8.0.12:39743", "XK7P2M"},
		{"tank-1.vpn.local ABCDEF", "tank-1.vpn.local:39742", "ABCDEF"},
		{"localhost:65535", "localhost:65535", ""},
	} {
		address, secret, err := ParseInvitation(tc.text)
		if err != nil || address != tc.address || secret != tc.code {
			t.Errorf("parse %q = %q %q %v", tc.text, address, secret, err)
		}
	}
	for _, text := range []string{"", ":39742", "localhost:", "host:0", "host:39741", "host:65536", "host:1023", "host:abc", "::1", "10.8.0.256", "0.0.0.0", "224.1.1.1", "255.255.255.255", "tank/vpn", "-bad", "host..name", "host abc", "host ABCDEF extra"} {
		if _, _, err := ParseInvitation(text); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}

func TestGamePort(t *testing.T) {
	w := sim.NewSkirmish(sim.DefaultSkirmish(43), 1)
	h, err := listen(w, "Host", 0)
	if err != nil {
		t.Fatal(err)
	}
	port := h.lastAd.Port
	if _, ok := h.listener.Addr().(*net.UDPAddr); !ok {
		t.Fatal("game listener must use UDP")
	}
	if other, err := Listen(w, "Host", port); err == nil {
		other.Close()
		t.Fatal("silently changed an occupied game port")
	}
	h.Close()
	h, err = Listen(w, "Host", port)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	if h.lastAd.Port != port || h.lastAd.Protocol != protocol {
		t.Fatal("unexpected listing", h.lastAd)
	}
	for _, e := range h.Endpoints() {
		addr, code, err := ParseInvitation(e.Address + " " + h.Code)
		if err != nil || addr != e.Address || code != h.Code {
			t.Fatal("invalid invitation", e, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if c, err := Connect(ctx, "127.0.0.1", "Guest", h.Code); err == nil {
		c.Close()
		t.Fatal("cancelled connection succeeded")
	}
}
