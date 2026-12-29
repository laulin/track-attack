package sim

import (
	"strings"
	"testing"
)

func TestBrettevilleDefense(t *testing.T) {
	w := Deploy(9, 1, Single, 0, nil)
	center := w.goal(0)
	outside := center.Add(V(121, 0))
	for _, u := range w.Units {
		u.Pos = outside
	}
	enemy := w.Units[w.Battle.Count]
	enemy.Pos = center
	check := func(state DefenseState, seconds int) {
		t.Helper()
		d, ok := w.Defense()
		if !ok || d.Name != "Bretteville" || d.Center != center || d.State != state || d.Seconds() != seconds {
			t.Fatalf("expected state %d with %d s left, got %+v", state, seconds, d)
		}
	}
	step := func() {
		w.Tick += objectiveTicks
		w.script()
	}
	step()
	check(SecurePosition, 0)
	if w.Battle.Occupation != 0 {
		t.Fatal("occupation started before the first allied arrival")
	}
	w.Player().Pos = center.Add(V(120, 0))
	step()
	check(UnderAttack, 0)
	enemy.Pos = outside
	w.Tick = 10 * minute
	w.evaluate()
	if !w.Battle.Done[0] || w.Battle.Next() != 1 {
		t.Fatal("expected to advance to Norrey at dawn")
	}
	check(Defended, 0)
	w.Player().Pos = outside
	enemy.Pos = center.Add(V(56, 0))
	step()
	check(Unguarded, 0)
	enemy.Pos = center.Add(V(55, 0))
	w.Battle.Fast = 16
	w.Cues.Radio = false
	step()
	check(LosingPosition, 60)
	if !w.Cues.Radio || w.TimeScale() != 1 {
		t.Fatal("expected a radio warning and normal speed on capture start")
	}
	w.Battle.Fast = 2
	for range 4 {
		step()
	}
	check(LosingPosition, 59)
	if w.TimeScale() != 2 {
		t.Fatal("capture repeatedly reset the player's speed")
	}
	w.Player().Pos = center
	step()
	check(UnderAttack, 0)
	w.Player().Pos = outside
	step()
	check(LosingPosition, 60)
	enemy.Escaped = true
	step()
	check(Unguarded, 0)
	enemy.Escaped = false
	for i := 1; i <= 38*4; i++ {
		w.Cues.Radio = false
		step()
		if w.Cues.Radio != (i == 1 || i == 30*4) {
			t.Fatalf("unexpected capture warning state at tick %d", i*objectiveTicks)
		}
	}
	w = reloadOperation(t, w)
	check(LosingPosition, 22)
	if !strings.Contains(w.Dispatch(), "Bretteville lost in 22 s") {
		t.Fatal(w.Dispatch())
	}
	for range 22*4 - 1 {
		step()
	}
	check(LosingPosition, 1)
	step()
	if !w.PositionLost() || w.Battle.Reason != "Bretteville lost · H7" {
		t.Fatalf("wrong defeat after uninterrupted occupation: %s", w.Battle.Reason)
	}
	if _, ok := w.Defense(); ok {
		t.Fatal("shield still shown after defeat")
	}
}

func TestLingevresCampaignDefense(t *testing.T) {
	w := Deploy(13, 1, Campaign, 0, nil)
	if !w.Join(1) {
		t.Fatal("guest could not join M13")
	}
	center := w.goal(0)
	guest := w.Units[w.Vehicle(1)]
	guest.Pos = center
	for _, u := range w.Units {
		if u.Enemy && u.Group == 1 {
			u.HP = 0
		}
	}
	step := func() {
		w.Tick += objectiveTicks
		w.battleStep()
	}
	step()
	if !w.Battle.Done[0] || w.Won || w.enemyCount("PANTHER", false) != 5 {
		t.Fatal("taking Lingèvres should launch all five Panthers")
	}
	if area := w.Perimeter(1); area.Center != center || area.Radius != DefenseRadius || w.Flag != center {
		t.Errorf("counterattack marker and defense disagree: area %+v, flag %v, village %v", area, w.Flag, center)
	}
	var last *Unit
	for _, u := range w.Units {
		if u.Enemy && u.Group == 2 {
			if last != nil {
				last.HP = 0
			}
			last = u
		}
	}
	step()
	if w.Won || !strings.Contains(w.Dispatch(), "Panthers left: 1") {
		t.Fatal("one Panther is still attacking", w.Dispatch())
	}
	last.HP = 0
	guest.Pos = center.Add(V(DefenseRadius+1, 0))
	step()
	if w.Won {
		t.Fatal("an unguarded village should not complete M13")
	}
	guest.Pos = center.Add(V(DefenseRadius, 0))
	step()
	if !w.CanContinueCampaign() || !w.Battle.Done[1] || w.Battle.Done[2] || w.Battle.Done[3] {
		t.Fatalf("guest held Lingèvres but could not finish M13: %v", w.Battle.Done)
	}
	w.Leave(1)
	next := reloadOperation(t, w).Advance()
	if next == nil || next.Battle.Number != 14 {
		t.Fatal("expected M14 after the guest left and the host resumed")
	}
}

func TestLingevresResumeAfterCounterattack(t *testing.T) {
	w := Deploy(13, 1, Campaign, 0, nil)
	w.Battle.Done[0] = true
	w.Flag = XY{20130, 17120}.Pos() // Previous counterattack marker.
	w.Player().Pos = w.goal(0)
	for _, u := range w.Units {
		if u.Enemy && u.Group <= 2 {
			u.HP = 0
		}
	}
	w = reloadOperation(t, w)
	if w.Flag != w.goal(0) || w.Battle.Next() != 1 {
		t.Fatal("resumed defense should point to Lingèvres")
	}
	threat := w.spawn(Jeep, w.Flag.X, w.Flag.Z, true)
	w.evaluate()
	if w.Won {
		t.Fatal("an enemy in the village still contests the defense")
	}
	threat.HP = 0
	w.evaluate()
	if !w.CanContinueCampaign() {
		t.Fatal("resumed defense still requires a visit to the old marker")
	}
}

func TestCampaignDefenseSites(t *testing.T) {
	for n, site := range defended {
		w := Deploy(n, 1, Campaign, 0, nil)
		w.Battle.Done[site.objective] = true
		w.script()
		d, ok := w.Defense()
		area := w.Perimeter(site.objective)
		if !ok || d.Name == "" || d.Center != area.Center || area.Radius != DefenseRadius {
			t.Fatalf("M%02d: shield and defense perimeter disagree: %+v %+v", n, d, area)
		}
		w.Won = true
		if _, ok := w.Defense(); ok {
			t.Fatalf("M%02d: shield still shown after victory", n)
		}
	}
	for _, w := range []*World{{}, Deploy(8, 1, Single, 0, nil), NewSkirmish(DefaultSkirmish(43), 0)} {
		if _, ok := w.Defense(); ok {
			t.Fatal("unexpected defense outside a campaign defense mission")
		}
	}
}
