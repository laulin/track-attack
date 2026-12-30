package main

import (
	"context"
	"net"
	"slices"
	"strings"
	"time"
	"trackattack/src/lan"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type joinResult struct {
	client *lan.Client
	err    error
}
type browser struct {
	socket            *net.UDPConn
	found             <-chan lan.Listing
	list              []lan.Listing
	target            lan.Listing
	code, status      string
	direct, enterCode bool
	address           string
	cancel            context.CancelFunc
	result            chan joinResult
	client            *lan.Client
	page              int
}

func (b *browser) close() {
	if b.socket != nil {
		b.socket.Close()
	}
	if b.cancel != nil {
		b.cancel()
	}
	if b.client != nil {
		b.client.Close()
	}
	*b = browser{}
}

func (a *app) browse() {
	a.show(lanMenu)
	b := &a.browser
	var err error
	b.socket, b.found, err = lan.Discover()
	if err != nil {
		b.status = fmtf("Cannot listen on UDP port %d", lan.DiscoveryPort)
	}
}

func (b *browser) refresh() {
	for range len(b.found) {
		ad, ok := <-b.found
		if !ok {
			break
		}
		idx := slices.IndexFunc(b.list, func(old lan.Listing) bool { return old.Session == ad.Session })
		if idx >= 0 {
			// Keep a stable address when a machine has several interfaces.
			if b.list[idx].Address == ad.Address || time.Since(b.list[idx].Seen) > 2*time.Second {
				b.list[idx] = ad
			}
		} else if len(b.list) < 64 {
			b.list = append(b.list, ad)
		}
	}
	b.list = slices.DeleteFunc(b.list, func(l lan.Listing) bool { return time.Since(l.Seen) > 4*time.Second })
}

func (b *browser) connect(name string) {
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan joinResult)
	b.cancel, b.result, b.status = cancel, result, "Joining..."
	address, secret := b.target.Address, b.code
	b.code = ""
	go func() {
		client, err := lan.Connect(ctx, address, name, secret)
		select {
		case result <- joinResult{client, err}:
		case <-ctx.Done():
			if client != nil {
				client.Close()
			}
		}
	}()
}

func (a *app) joinMenu() {
	b := &a.browser
	b.refresh()
	rect(-1500, -1200, 4400, 3200, ink)
	code(74, 54, 18, gold, tr("TRACK ATTACK    /    LAN CO-OP"))
	txt(72, 90, 46, ivory, tr("Join a game"))
	fit(560, 105, 392, 19, teal, tr("PLAYING AS    ")+a.p.Nickname)
	rule(73, 165, 1135, muted)
	if chip(73, 621, 160, 43, tr("Esc   Back"), false) || rl.IsKeyPressed(rl.KeyEscape) {
		if b.direct || b.target.Address != "" {
			if b.cancel != nil {
				b.cancel()
			}
			if b.client != nil {
				b.client.Close()
			}
			b.direct, b.enterCode, b.address = false, false, ""
			b.target, b.code, b.status, b.result, b.cancel, b.client = lan.Listing{}, "", "", nil, nil, nil
		} else {
			b.close()
			a.show(playMenu)
			a.cursor = 3
		}
		return
	}
	if b.status != "" {
		fit(269, 632, 705, 20, gold, tr(b.status))
	}
	if b.direct && b.result == nil && b.client == nil {
		b.directMenu(a.p.Nickname, a.p.Keys)
		return
	}
	if b.target.Address != "" {
		label := b.target.Address
		if !b.direct {
			label = b.target.Host + "   /   " + b.target.Mission + "   /   " + label
		}
		fit(74, 210, 1090, 30, ivory, label)
		if b.result != nil {
			select {
			case r := <-b.result:
				b.result = nil
				b.cancel()
				b.cancel = nil
				if r.err != nil {
					b.status = r.err.Error()
					return
				}
				b.client = r.client
				b.status = "Receiving battlefield..."
			default:
			}
			return
		}
		if b.client != nil {
			w, _, err := b.client.Update(nil)
			if err != nil {
				b.client.Close()
				b.client = nil
				b.status = err.Error()
				return
			}
			if w != nil {
				client := b.client
				b.client = nil
				b.close()
				a.loadGuest(w, client)
			}
			return
		}
		txt(74, 290, 24, ivory, tr("Ask the host to press Esc and share the six-character code."))
		a.p.Keys.textInput(&b.code, 6, true)
		rect(74, 354, 300, 62, 0x414232)
		code(95, 369, 30, gold, b.code+"_")
		if (chip(395, 354, 178, 62, tr("Join"), lan.ValidCode(b.code)) || rl.IsKeyPressed(a.p.Keys[textConfirm])) && lan.ValidCode(b.code) {
			b.connect(a.p.Nickname)
		}
		return
	}
	if chip(981, 93, 224, 46, tr("Direct Connect"), false) {
		b.direct, b.status = true, ""
		return
	}
	code(74, 201, 18, teal, tr("HOST"))
	code(390, 201, 18, teal, tr("MISSION"))
	code(591, 201, 18, teal, tr("PLAYERS"))
	code(760, 201, 18, teal, tr("ADDRESS"))
	if len(b.list) == 0 {
		txt(74, 285, 23, ivory, tr("Searching for games on this network..."))
	}
	const rows = 6
	pages := max(1, (len(b.list)+rows-1)/rows)
	b.page = min(b.page, pages-1)
	for i, ad := range b.list[b.page*rows : min(len(b.list), (b.page+1)*rows)] {
		y := 250. + float64(i)*55
		fit(74, y, 290, 23, ivory, ad.Host)
		fit(390, y, 180, 21, ivory, ad.Mission)
		code(591, y, 20, gold, fmtf("%d / 4", ad.Players))
		code(760, y, 18, ivory, ad.Address)
		if ad.Players == sim.MaxPlayers {
			code(1075, y, 18, muted, tr("FULL"))
		} else if chip(1060, y-9, 145, 40, tr("Join"), false) {
			b.target = ad
			b.status = ""
		}
	}
	if pages > 1 && chip(1000, 620, 205, 44, fmtf("Page %d / %d    Next", b.page+1, pages), false) {
		b.page = (b.page + 1) % pages
	}
}

func (b *browser) directMenu(name string, k bindings) {
	code(74, 200, 19, gold, tr("DIRECT CONNECT"))
	txt(74, 243, 21, ivory, tr("Enter the host’s IPv4 address or hostname and join code, or paste an invitation."))
	code(74, 305, 17, teal, fmtf("HOST ADDRESS    /    DEFAULT UDP PORT %d", lan.DefaultPort))
	code(74, 428, 17, teal, tr("JOIN CODE"))
	nextField := rl.IsKeyPressed(k[textNext])
	if nextField {
		b.enterCode = !b.enterCode
	}
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		if over(74, 337, 720, 57) {
			b.enterCode = false
		} else if over(74, 460, 300, 57) {
			b.enterCode = true
		}
	}
	paste := rl.IsKeyDown(k[textPasteMod]) && rl.IsKeyPressed(k[textPaste])
	if chip(816, 337, 236, 57, tr("Paste invitation"), false) || paste {
		text := strings.TrimSpace(rl.GetClipboardText())
		address, secret, err := lan.ParseInvitation(text)
		if paste && b.enterCode && lan.ValidCode(strings.ToUpper(text)) {
			b.code, b.status = strings.ToUpper(text), ""
		} else if err != nil {
			b.status = err.Error()
		} else {
			b.address, b.code, b.enterCode, b.status = address, secret, true, ""
		}
	} else if !nextField {
		if b.enterCode {
			k.textInput(&b.code, 6, true)
		} else {
			k.textInput(&b.address, 259, false)
		}
	}
	addressText, codeText := b.address, b.code
	if b.enterCode {
		codeText += "_"
	} else {
		addressText += "_"
	}
	rect(74, 337, 720, 57, 0x414232)
	fit(91, 351, 685, 25, gold, addressText)
	rect(74, 460, 300, 57, 0x414232)
	code(91, 474, 26, gold, codeText)
	address, secret, err := lan.ParseInvitation(b.address)
	ready := err == nil && (secret != "" || lan.ValidCode(b.code))
	if chip(395, 460, 178, 57, tr("Connect"), ready) || rl.IsKeyPressed(k[textConfirm]) {
		if err != nil {
			b.status, b.enterCode = err.Error(), false
			return
		}
		if secret != "" {
			b.code = secret
		}
		if !lan.ValidCode(b.code) {
			b.status, b.enterCode = "Enter the six-character join code", true
			return
		}
		b.address, b.target.Address, b.enterCode = address, address, true
		b.connect(name)
	}
}

func (k bindings) textInput(s *string, limit int, secret bool) {
	// A printable key assigned to a text command must not also insert itself.
	if rl.IsKeyPressed(k[textDelete]) {
		if len(*s) > 0 {
			*s = (*s)[:len(*s)-1]
		}
		return
	}
	if rl.IsKeyPressed(k[textConfirm]) {
		return
	}
	for ch := rl.GetCharPressed(); ch != 0; ch = rl.GetCharPressed() {
		if ch < 32 || ch > 126 || len(*s) >= limit {
			continue
		}
		v := string(rune(ch))
		if secret {
			v = strings.ToUpper(v)
			if !lan.CodeCharacter(rune(v[0])) {
				continue
			}
		}
		*s += v
	}
}

func (a *app) playersPanel() {
	players := a.players()
	panel(-1500, -1200, 4400, 3200, ink, 164)
	rect(186, 134, 908, 443, ink)
	rect(186, 134, 908, 4, gold)
	txt(223, 165, 34, ivory, tr("Platoon"))
	code(223, 228, 16, teal, tr("PLAYER"))
	code(510, 228, 16, teal, tr("VEHICLE"))
	code(755, 228, 16, teal, tr("HOST RTT"))
	y := 267.
	for i, p := range players {
		if p.Name == "" {
			continue
		}
		label := p.Name
		if i == 0 {
			label += tr("  ·  HOST")
		}
		col := playerColors[i]
		if a.guest == nil && i == 0 || a.guest != nil && i == a.guest.Slot {
			label += tr("  ·  YOU")
		}
		rl.DrawTriangle(xy(223, y+3), xy(223, y+20), xy(246, y+11), rgb(col))
		fit(256, y, 237, 22, col, label)
		vehicle := tr("Observer")
		if p.Vehicle >= 0 {
			vehicle = fmtf("%d   %s", p.Vehicle+1, report(a.w.Units[p.Vehicle].Label()))
		}
		fit(510, y, 225, 21, ivory, vehicle)
		code(755, y+2, 18, ivory, fmtf("%d ms", p.Millis))
		if a.host != nil && i != 0 {
			kick := chip(870, y-8, 84, 38, tr("Kick"), false)
			ban := chip(965, y-8, 84, 38, tr("Ban"), false)
			if kick || ban {
				a.host.Remove(a.w, i, ban)
				a.syncSeat()
			}
		}
		y += 56
	}
	code(223, 523, 16, muted, a.p.Keys.name(playerList)+tr(" / ESC   Close"))
	if a.host != nil {
		code(480, 523, 16, muted, tr("Ban blocks that address for this session."))
	}
}

func (a *app) liveMenu() {
	panel(-1500, -1200, 4400, 3200, ink, 205)
	if a.guest != nil {
		code(426, 151, 18, gold, tr("LAN CO-OP    /    GUEST"))
		txt(424, 190, 42, ivory, tr("Game in progress"))
		switch a.buttons(426, 277, 420, 60, []string{tr("Resume"), tr("Settings"), tr("Leave game")}) {
		case 0:
			a.show(playing)
		case 1:
			a.show(options)
		case 2:
			a.show(home)
		}
	} else {
		a.invitationPanel()
		code(426, 83, 20, teal, tr("LAN JOIN CODE"))
		code(661, 74, 34, gold, a.host.Code)
		txt(424, 142, 40, ivory, tr("Game in progress"))
		switch a.buttons(426, 222, 420, 60, []string{tr("Resume"), tr("Restart"), tr("Save game"), tr("End game and leave"), tr("Settings")}) {
		case 0:
			a.show(playing)
		case 1:
			a.requestRestart()
		case 2:
			a.saveBattle()
			a.show(playing)
			if a.w.Lost || a.preview {
				a.w.Notify("Save unavailable")
			} else if a.warning == "" {
				a.w.Notify("Game saved")
			}
		case 3:
			a.saveBattle()
			a.show(home)
		case 4:
			a.show(options)
		}
	}
	code(426, 562, 17, muted, a.p.Keys.name(playerList)+tr("   Players    /    Esc   Resume"))
	if rl.IsKeyPressed(rl.KeyEscape) {
		a.show(playing)
	}
}

func (a *app) invitationPanel() {
	if len(a.endpoints) == 0 {
		return
	}
	e := a.endpoints[a.endpoint]
	rect(874, 222, 345, 292, ink)
	code(894, 241, 17, teal, tr("DIRECT CONNECT"))
	fit(894, 278, 300, 19, muted, tr(e.Interface))
	code(894, 313, 20, ivory, e.Address)
	if len(a.endpoints) > 1 && chip(894, 355, 305, 42, fmtf("Next address    %d / %d", a.endpoint+1, len(a.endpoints)), false) {
		a.endpoint = (a.endpoint + 1) % len(a.endpoints)
		a.copied = false
		return
	}
	label := tr("Copy invitation")
	if a.copied {
		label = tr("Invitation copied")
	}
	if chip(894, 410, 305, 42, label, a.copied) {
		rl.SetClipboardText(e.Address + " " + a.host.Code)
		a.copied = true
	}
	fit(894, 470, 305, 17, muted, tr("Includes the private join code."))
}
