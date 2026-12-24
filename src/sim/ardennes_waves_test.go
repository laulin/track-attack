package sim

import (
	"strings"
	"testing"
)

func TestHofenApproach(t *testing.T) {
	w := ArdennesMission(1, 1)
	if !strings.Contains(w.Dispatch(), "Reach Höfen or wait 4:00") || w.Perimeter(0).Radius != DefenseRadius || !w.Order(0, w.Target()) {
		t.Fatal(w.Dispatch())
	}
	for range 90 * 60 {
		w.Step(Input{})
		if w.Battle.Secured {
			break
		}
	}
	if !w.Battle.Secured || !strings.Contains(w.Dispatch(), "Next in 0:15") || !strings.Contains(w.Message, "StuG III approaching from NE") {
		t.Fatal(w.Tick, w.Dispatch(), w.Message)
	}
	w = reloadOperation(t, w)
	w.Battle.Fast = 16
	for range 15 * 60 {
		w.Step(Input{})
	}
	if w.TimeScale() != 1 || !strings.Contains(w.Dispatch(), "Wave 2/3") || !strings.Contains(w.Dispatch(), "Next in 1:30") {
		t.Fatal(w.Dispatch())
	}
	// The first StuGs should be in the Sherman's line of sight soon
	// after the radio call, not still behind the houses across town.
	for range 20 * 60 {
		w.Step(Input{})
		for _, u := range w.Units {
			if u.Role == "STUG" && w.Visible(w.Player(), u) {
				return
			}
		}
	}
	t.Fatal("no StuG in sight from Höfen")
}

func TestHofenResumeAndHold(t *testing.T) {
	w := DeployArdennes(1, 1, nil)
	// Reproduce a legacy save at the flag after the half-tracks fell.
	w.Tick = 2 * minute
	w.Player().Pos = w.Target()
	for _, u := range w.Units {
		switch u.Role {
		case "HT":
			u.HP = 0
		case "AT3":
			u.Role = "PAK"
		}
	}
	w = reloadOperation(t, w)
	guns := 0
	for _, u := range w.Units {
		if !u.Enemy && u.Label() == "3-inch AT gun" {
			guns++
		}
	}
	w.evaluate()
	if guns != 2 || !strings.Contains(w.Dispatch(), "Next in 0:10 · 3/6") {
		t.Fatal(guns, w.Dispatch())
	}
	for wave := 2; wave <= 3; wave++ {
		w.Tick += 10 * 60
		w.evaluate()
		armor, infantry := 0, 0
		for _, u := range w.Units {
			if u.Enemy && u.Arrival == w.Tick {
				if u.Role == "STUG" {
					armor++
					if wave == 2 || armor == 1 {
						u.HP = 0
					}
				} else if u.Infantry() {
					infantry++
				}
			}
		}
		if armor != 2 || infantry != 2 {
			t.Fatal("incomplete wave", wave, armor, infantry)
		}
		w.Tick += objectiveTicks
		w.evaluate()
		if wave == 2 && !strings.Contains(w.Dispatch(), "Next in 0:10 · 5/6") {
			t.Fatal(w.Dispatch())
		}
	}
	if !strings.Contains(w.Dispatch(), "Hold Höfen · 30 s left") {
		t.Fatal(w.Dispatch())
	}
	w.Player().Pos = w.Target().Add(V(60, 0))
	w.evaluate()
	if w.Battle.Held[1] != 0 || !strings.Contains(w.Dispatch(), "58 m") {
		t.Fatal(w.Dispatch())
	}
	w.Player().Pos = w.Target()
	for range 30 * 60 / objectiveTicks {
		w.Tick += objectiveTicks
		w.evaluate()
	}
	if !w.Won || w.Lost || w.Tick >= 4*minute {
		t.Fatal(w.Dispatch(), w.Battle.Reason)
	}
}

func TestKrinkeltApproach(t *testing.T) {
	w := DeployArdennes(2, 1, nil)
	w.evaluate()
	if w.Battle.Secured || w.Perimeter(0).Radius != DefenseRadius {
		t.Fatal(w.Dispatch())
	}
	w.Player().Pos = w.Target().Add(V(90, -30))
	w.Battle.Fast = 16
	w.evaluate()
	if !w.Battle.Secured || w.TimeScale() != 1 || !strings.Contains(w.Message, "Armor from NE") {
		t.Fatal(w.Message)
	}
	w = reloadOperation(t, w)
	w.Battle.Fast = 4
	w.evaluate()
	if w.TimeScale() != 4 || !strings.Contains(w.Dispatch(), "Armor NE") {
		t.Fatal("attack restarted or lost on resume", w.Dispatch())
	}
	for range 90 * 60 {
		w.Step(Input{})
		for _, u := range w.Units {
			if u.Role == "PANTHER" && w.Visible(w.Player(), u) {
				return
			}
		}
	}
	t.Fatal("no Panther in sight from Krinkelt")
}

func TestKrinkeltResumeAfterAmbush(t *testing.T) {
	// Older saves can have three kills and all five Panthers still idle.
	w := ArdennesMission(2, 1)
	w.Tick = 12 * minute
	for _, u := range w.Units {
		if u.Role == "PZ4" {
			u.Role, u.Type = "PANTHER", Tiger
			u.HP = u.Spec().MaxHP / 2
		}
		if u.Role == "JPZ4" {
			u.HP = 0
		}
	}
	w = reloadOperation(t, w)
	if w.enemyCount("PZ4", false) != 2 || w.enemyCount("PANTHER", false) != 3 {
		t.Fatal("legacy column did not convert")
	}
	w.evaluate()
	if !strings.Contains(w.Dispatch(), "3/8") || w.Battle.Done[0] {
		t.Fatal(w.Dispatch())
	}
	for _, u := range w.Units {
		if u.Enemy && u.Group == 1 {
			if !u.Moving || u.Assault.Sub(w.Target()).Len() > 58 {
				t.Fatal("assault tank did not advance on the village")
			}
			if u.Role == "PZ4" && (u.Type != PanzerIV || u.HP != u.Spec().MaxHP/2) {
				t.Fatal("Panzer IV did not retain damage")
			}
			u.HP = 0
		}
	}
	w.Units[0].Pos = w.goal(0)
	w.Units[1].Pos = w.goal(0)
	w.evaluate()
	if !w.Battle.Done[0] || w.Won || !strings.Contains(w.Dispatch(), "Elsenborn") {
		t.Fatal(w.Dispatch())
	}
	w.Units[0].Pos = w.goal(1)
	w.evaluate()
	if !w.Won || w.Lost {
		t.Fatal("two tanks returned to Elsenborn", w.Dispatch())
	}
}

func TestKrinkeltResumeMixedColumn(t *testing.T) {
	w := ArdennesMission(2, 1)
	// The previous lineup had a third Panzer IV ahead of two Panthers.
	for i, u := range w.Units {
		if u.Role == "PANTHER" {
			u.Role, u.Type = "PZ4", PanzerIV
			u.HP = u.Spec().MaxHP / 2
			resumed := reloadOperation(t, w)
			tank := resumed.Units[i]
			if tank.Role != "PANTHER" || tank.Type != Tiger || tank.HP != tank.Spec().MaxHP/2 {
				t.Fatal("third tank did not retain damage on conversion to Panther")
			}
			return
		}
	}
	t.Fatal("missing Panther")
}

func TestKrinkeltWolverines(t *testing.T) {
	w := DeployArdennes(2, 1, nil)
	w.Tick = 5 * minute
	if w.enemyCount("PZ4", false) != 2 || w.enemyCount("PANTHER", false) != 3 || w.enemyCount("JPZ4", false) != 3 {
		t.Fatal("unexpected Krinkelt armor")
	}
	for _, u := range w.Units {
		if u.Role == "AT57" {
			u.HP = 0
		}
		if u.Enemy && u.Group == 1 && w.Sight(u) > 340 {
			t.Fatal("attackers outrange the defenders")
		}
	}
	// Resume a pre-rebalance attack with the guns destroyed and both
	// Wolverines still behind the houses, outside the player's platoon.
	w.Player().Pos = w.Target()
	w.evaluate()
	for _, u := range w.Units[w.Pilots():] {
		if u.Role == "M10" {
			u.Path, u.Goal = nil, Vec{}
		}
	}
	w = reloadOperation(t, w)
	for range 100 * 60 {
		w.Step(Input{})
	}
	fired := 0
	for _, u := range w.Units[w.Pilots():] {
		if u.Role == "M10" && u.Pos.Z < w.goal(0).Z-100 && u.Ammo < FullAmmo {
			fired++
		}
	}
	if fired != 2 || w.Lost || w.enemyCount("PANTHER", true) == 0 {
		t.Fatal("missing Wolverine fire support", fired, w.Dispatch())
	}
}

func TestKrinkeltRadioContact(t *testing.T) {
	w := ArdennesMission(2, 1)
	var scout, target *Unit
	for _, u := range w.Units {
		switch u.Role {
		case "M10":
			scout = u
		case "PANTHER":
			target = u
		}
	}
	scout.Pos = w.Target().Add(V(35, -125))
	target.Pos = w.Target().Add(V(400, -170))
	w.observe(Main)
	if !target.Seen || target.ProximityOnly || w.Visible(target, scout) {
		t.Fatal("M10 did not report armor before the Panther spotted it")
	}
	scout.Radio = true
	w.observe(Main)
	if target.Seen {
		t.Fatal("M10 reported armor with a broken radio")
	}
}

func TestWinterReinforcementTiming(t *testing.T) {
	for _, n := range []int{3, 9, 24, 34} {
		w := ArdennesMission(n, 1)
		w.Player().Pos = w.Target()
		w.evaluate()
		want := "Next in 0:15"
		if n == 24 {
			want = "Next in 4:00"
		}
		if !strings.Contains(w.Dispatch(), want) {
			t.Errorf("A%02d: %s", n, w.Dispatch())
		}
	}
}

func TestHofenLateArrival(t *testing.T) {
	w := DeployArdennes(1, 1, nil)
	w.Tick = 4 * minute
	w.evaluate()
	if w.Battle.Secured || !strings.Contains(w.Message, "Wave 2/3") {
		t.Fatal("scheduled assault did not launch", w.Message)
	}
	w.Tick += minute
	w.Player().Pos = w.Target()
	var active []*Unit
	for _, u := range w.Units {
		if u.Role == "STUG" && w.present(u) {
			active = append(active, u)
		}
	}
	if len(active) != 2 {
		t.Fatal("missing StuGs")
	}
	first, second := active[0].Pos, active[1].Pos
	w.evaluate()
	if active[0].Pos != first || active[1].Pos != second || !strings.Contains(w.Dispatch(), "Next in 1:30") {
		t.Fatal("trigger moved deployed armor or missed the last wave", w.Dispatch())
	}
}
