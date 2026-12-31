package main

import (
	"fmt"
	"trackattack/src/lan"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type session struct {
	host          *lan.Host
	endpoints     []lan.Endpoint
	endpoint      int
	copied        bool
	guest         *lan.Client
	board, failed bool
	extra         sim.Control
}

func (s *session) online() bool { return s.host != nil || s.guest != nil }

func (s *session) close() {
	if s.host != nil {
		s.host.Close()
	}
	if s.guest != nil {
		s.guest.Close()
	}
	*s = session{}
}

func (g *game) players() lan.Roster {
	if g.guest != nil {
		return g.guest.Players
	}
	if g.host != nil {
		return g.host.Players(g.w)
	}
	return lan.Roster{}
}

func (g *game) spectator() bool {
	if g.guest != nil {
		return g.guest.Players[g.guest.Slot].Vehicle < 0
	}
	return g.w.Vehicle(0) < 0
}

func (g *game) syncSeat() {
	if g.sc.observing == g.spectator() {
		return
	}
	g.sc.observing = g.spectator()
	g.resetSeat()
}

func (g *game) resetSeat() {
	g.selectCrew(g.w.Active, false)
	g.tactical = false
	g.resetVehicle()
}

// A camp replacement changes the sights but keeps the map and selection.
func (g *game) resetVehicle() {
	g.reset(g.w.Player())
	g.sc.transition = transition{}
	g.ignoreMouse = true
	g.trigger = false
	g.extra = sim.Control{}
	g.drag = mapDrag{}
	g.wheel = commandWheel{}
}

func (a *app) loadGuest(w *sim.World, c *lan.Client) {
	a.game.load(w)
	a.guest = c
	a.syncSeat()
	a.warning = ""
	a.show(playing)
}

// Pump network events on every screen, including the host's mission report
// and briefing. Only the host can advance or restart a campaign.
func (a *app) networkFrame() bool {
	if a.guest != nil {
		prev := a.w
		last, role := prev.Active, prev.Player().VehicleCode()
		oldPose := currentPose(prev.Player())
		a.sc.remember(prev)
		w, reset, err := a.guest.Update(prev)
		if err != nil {
			a.show(home)
			a.warning = err.Error()
			return false
		}
		if w == nil {
			return true
		}
		if reset {
			a.loadGuest(w, a.guest)
			return false
		}
		a.w = w
		a.syncSeat()
		if last != w.Active {
			a.resetSeat()
		} else if role != w.Player().VehicleCode() {
			a.resetVehicle()
		}
		a.squadResult()
		a.sc.reconcile(w, oldPose)
		return true
	}
	if a.screen == playing && a.host == nil && !a.failed && !a.p.Offline && a.w.CanHost() {
		var err error
		a.host, err = lan.Listen(a.w, a.p.Nickname, a.p.GamePort)
		if err != nil {
			a.failed = true
			a.warning = fmt.Sprintf("Cannot host on UDP port %d · Playing offline", a.p.GamePort)
		}
	}
	if a.host != nil {
		a.host.Poll(a.w, a.p.Nickname)
		a.syncSeat()
		if !a.liveScreen() {
			a.host.Publish(a.w, true)
		}
	}
	return true
}

func (a *app) liveScreen() bool {
	return a.screen == playing || a.screen == pause || a.screen == options && a.previous == pause
}

func (a *app) liveFrame() {
	if a.screen != options {
		if rl.IsKeyPressed(a.p.Keys[playerList]) || a.board && rl.IsKeyPressed(rl.KeyEscape) {
			a.board = !a.board
			a.drag = mapDrag{}
			a.wheel = commandWheel{}
			a.trigger = false
			return
		}
	}
	waiting := a.guest != nil && a.guest.Waiting
	block := a.board || a.screen != playing || waiting
	if !block && a.fieldShortcut() {
		return
	}
	wasWon := a.w.Won
	a.play(a.audio, a.p.Keys, a.captured, block)
	if a.guest == nil {
		a.updateBattle(wasWon)
		if !a.liveScreen() {
			a.board = false
			return
		}
	}
	switch {
	case a.board:
		a.playersPanel()
	case a.screen == pause:
		a.liveMenu()
	case a.screen == options:
		a.settings()
	case waiting:
		if d := a.w.Battle.Assembly; d != nil && d.Editing {
			a.assemblyMenu(true)
			if rl.IsKeyPressed(rl.KeyEscape) {
				a.show(pause)
			}
			return
		}
		panel(280, 294, 720, 119, ink, 230)
		mid(640, 316, 26, gold, tr("Waiting for the host"))
		mid(640, 366, 18, ivory, tr("Esc   Game menu"))
		if rl.IsKeyPressed(rl.KeyEscape) {
			a.show(pause)
		}
	}
}

func (a *app) fieldShortcut() bool {
	if rl.IsKeyPressed(rl.KeyEscape) && !a.wheel.open {
		if a.tactical && a.drag.active {
			a.drag = mapDrag{}
		} else if a.tactical {
			a.tactical = false
		} else {
			if !a.online() {
				a.saveBattle()
			}
			a.show(pause)
		}
		return true
	}
	if a.guest != nil {
		return false
	}
	if a.w.CanContinueCampaign() && rl.IsKeyPressed(a.p.Keys[travelOptions]) {
		a.show(travel)
		return true
	}
	if rl.IsKeyPressed(a.p.Keys[battleConfirm]) && a.victoryEnter(rl.IsKeyDown(a.p.Keys[groupKey])) {
		return true
	}
	if rl.IsKeyPressed(a.p.Keys[saveGame]) && !a.w.Lost && !a.preview {
		a.saveBattle()
		if a.warning == "" {
			a.w.Notify("Game saved")
		}
	}
	return false
}
