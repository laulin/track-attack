package sim

import (
	"math"
	"reflect"
	"testing"
)

func TestTrainingOperations(t *testing.T) {
	for i, m := range Missions {
		t.Run(m.Title, func(t *testing.T) {
			w := Mission(i, 1)
			if w.Battle == nil || w.Battle.Mode != Training || !w.Atlas().Generated || w.Battle.Op().Victory != m.Goal {
				t.Fatal("missing training operation")
			}
			for j, u := range w.Units {
				if !w.Passable(u.Pos, u) {
					t.Fatalf("blocked spawn %d at %v", j, u.Pos)
				}
				if j < w.Pilots() && (u.Ammo != FullAmmo || w.Detection(u) != u.CampaignDetection()) {
					t.Fatalf("crew %d has a different loadout or detection range", j)
				}
			}
			for range 600 {
				w.Step(Input{})
			}
			if w.Won || w.Lost {
				t.Fatal("exercise ended before deployment")
			}
			for j := range w.Battle.Done {
				if !w.Order(w.Active, w.goal(j)) {
					t.Fatalf("objective %d unreachable", j)
				}
			}
			w.Player().ControlGroups = 1 << 4
			w.Battle.Round = smoke
			restored := reloadOperation(t, w)
			if !restored.AreaSmoke() || restored.Player().ControlGroups != 1<<4 || !reflect.DeepEqual(w.Player().Path, restored.Player().Path) {
				t.Fatal("crew orders changed during save")
			}
			want := smoke
			if i == mortarLesson {
				want = highExplosive
			}
			if restored.SelectedRound() != want {
				t.Fatal("wrong sight ammunition after restore")
			}
			for _, other := range []*World{restored, w.Restart()} {
				if other.Mission != i || other.Battle.Mode != Training || !reflect.DeepEqual(w.Battle.Op(), other.Battle.Op()) || !reflect.DeepEqual(w.Atlas().Roads, other.Atlas().Roads) || !reflect.DeepEqual(w.Atlas().Zones, other.Atlas().Zones) {
					t.Fatal("training field changed on restore or restart")
				}
			}
		})
	}
}

func TestTrainingCrossing(t *testing.T) {
	w := Mission(0, 1)
	for _, u := range w.Units[w.Pilots():] {
		u.HP = 0
	}
	if !w.Order(0, w.Target()) {
		t.Fatal("no route across the river")
	}
	for n := 0; n < 3*minute && !w.Won; n++ {
		w.Step(Input{})
	}
	if !w.ReadyForDebrief() || w.Advance() != nil {
		t.Fatalf("Sherman failed to reach the depot at %v, stopped at %v", w.Target(), w.Player().Pos)
	}
}

func TestTrainingConvoy(t *testing.T) {
	w := Mission(1, 1)
	for tick := 0; tick < 6*minute; tick += 60 {
		w.Tick = tick
		w.convoy()
		for _, u := range w.Units[w.Pilots() : w.Pilots()+2] {
			if !w.Road(u.Pos) || !w.Passable(u.Pos, u) {
				t.Fatalf("truck left the supply road at %v", u.Pos)
			}
		}
	}
	w.Units[w.Pilots()].HP = 0
	w.evaluate()
	if w.Won {
		t.Fatal("one truck is still moving")
	}
	w = reloadOperation(t, w)
	w.Units[w.Pilots()+1].HP = 0
	w.evaluate()
	if !w.ReadyForDebrief() {
		t.Fatal("destroying the convoy should finish the exercise")
	}
}

func TestTrainingSquare(t *testing.T) {
	for _, first := range []int{0, 1} {
		w := Mission(2, 1)
		for _, j := range []int{first, 1 - first} {
			if j == 0 {
				w.Player().Pos = w.goal(0)
			} else {
				w.Units[w.Pilots()].HP = 0
			}
			w.evaluate()
			if !w.Battle.Done[j] || w.Won != (j != first) {
				t.Fatalf("incorrect objective progress %v", w.Battle.Done)
			}
			w = reloadOperation(t, w)
			w.Player().Pos = w.Battle.Op().Start.Pos()
		}
		if !w.ReadyForDebrief() {
			t.Fatal("both tasks complete")
		}
	}
}

func TestTrainingMachineGuns(t *testing.T) {
	w := Mission(machineGunLesson, 1)
	if w.CallFire(0, w.goal(0), LightArtillery) || len(w.Batteries()) != 0 {
		t.Fatal("off-map guns available on the machine gun range")
	}
	for i := range 2 {
		u := w.Player()
		d := w.goal(i).Sub(u.SightPosition(Mounted))
		aim := Sight{d.Heading(), math.Atan2(1.5-u.EyeHeight(Mounted), d.Len())}
		for tick := 0; tick < 240 && !w.Battle.Done[i]; tick++ {
			w.Step(Input{View: Mounted, Sight: &aim, Iron: true, Fire: tick >= 45})
		}
		if !w.Battle.Done[i] || w.Won != (i == 1) {
			t.Fatalf("quad .50 failed at target %d, progress %v", i+1, w.Battle.Done)
		}
		w = reloadOperation(t, w)
	}
}

func TestTrainingScout(t *testing.T) {
	w := Mission(scoutLesson, 1)
	w.MapMove([]int{0}, w.goal(0), Vec{}, false, false)
	for range minute {
		w.Step(Input{})
	}
	if w.Battle.Done[0] {
		t.Fatal("automatic spotting must not complete the binocular exercise")
	}
	d := w.Units[2].Pos.Sub(w.Player().SightPosition(Glasses))
	aim := Sight{d.Heading(), math.Atan2(1.5-w.Player().EyeHeight(Glasses), d.Len())}
	for range objectiveTicks {
		w.Step(Input{View: Glasses, Sight: &aim})
	}
	if !w.Battle.Done[0] || !w.Units[2].Seen || w.Units[2].ProximityOnly || w.Won {
		t.Fatal("missing visual contact at post", w.Player().Pos, w.Dispatch())
	}
	w = reloadOperation(t, w)
	w.MapMove([]int{0}, w.goal(1), Vec{}, false, false)
	for range 2 * minute {
		w.Step(Input{})
		if w.Won {
			break
		}
	}
	if !w.ReadyForDebrief() || w.Units[1].Engine {
		t.Fatal("Jeep did not complete repair", w.Player().Pos, w.Units[1].Pos, w.Dispatch())
	}
	w = w.Restart()
	w.Units[2].HP = 0
	w.evaluate()
	if !w.Lost {
		t.Fatal("destroyed target leaves observation impossible")
	}
}

func TestTrainingMortar(t *testing.T) {
	w := Mission(mortarLesson, 1)
	for _, shot := range []struct {
		target, round int
		credit        bool
	}{
		{1, highExplosive, false}, {0, highExplosive, true}, {1, smoke, true},
	} {
		if w.AreaSmoke() != (shot.round == smoke) {
			w.ToggleAreaRound()
		}
		w.MapArea([]int{0}, w.goal(shot.target), false)
		w.Step(Input{})
		if len(w.Shots) != 1 || w.Battle.Done[shot.target] {
			t.Fatal("expected a round in flight")
		}
		w = reloadOperation(t, w)
		for range 10 * 60 {
			w.Step(Input{})
		}
		if w.Battle.Done[shot.target] != shot.credit {
			t.Fatalf("wrong mortar credit after %+v: %v", shot, w.Battle.Done)
		}
	}
	if !w.ReadyForDebrief() || w.Battle.SmokeUntil <= w.Tick {
		t.Fatal("no smoke screen at bridge")
	}
}

func TestTrainingSupport(t *testing.T) {
	for _, test := range []struct {
		lesson int
		modes  []FireMode
	}{
		{artilleryLesson, []FireMode{Barrage, Concentrated}},
		{airLesson, []FireMode{Strafe, Bomb}},
	} {
		w := Mission(test.lesson, 1)
		for i, mode := range test.modes {
			for w.ReloadLeft(mode) > 0 {
				w.Step(Input{})
			}
			if !w.CallFire(0, w.goal(i), mode) {
				t.Fatal(w.Message)
			}
			w.Step(Input{})
			w = reloadOperation(t, w)
			for w.Tick < w.Fire.End()-1 {
				w.Step(Input{})
			}
			if w.Battle.Done[i] {
				t.Fatal("premature credit before the last impact")
			}
			for range objectiveTicks {
				w.Step(Input{})
			}
			if !w.Battle.Done[i] || w.Won != (i == 1) {
				t.Fatal(mode, w.Battle.Done, w.Dispatch())
			}
		}
	}
}

func TestTrainingBridgehead(t *testing.T) {
	w := Mission(objectivesLesson, 1)
	if !w.Battle.Required(0) || w.Battle.Required(1) || w.Perimeter(0).Radius != holdRadius {
		t.Fatal("wrong bridgehead orders")
	}
	w.Player().Pos = w.goal(0)
	for range 10 * 60 {
		w.Step(Input{})
	}
	if w.Player().HP >= w.Player().Spec().MaxHP || w.Won {
		t.Fatal("approach not shelled")
	}
	w.Player().Pos = w.Battle.Op().Start.Pos()
	for range objectiveTicks {
		w.Step(Input{})
	}
	if w.Battle.Held[0] != 0 {
		t.Fatal("hold timer not reset")
	}
	w.Player().Pos = w.goal(0)
	for range 20 * 60 {
		w.Step(Input{})
	}
	if !w.Won || w.Battle.Done[1] || w.ReadyForDebrief() {
		t.Fatal("battery must be optional", w.Battle.Done)
	}
	w = w.Restart()
	if w.CallFire(0, w.goal(1), Concentrated) || !w.CallFire(2, w.goal(1), Concentrated) {
		t.Fatal("expected the Jeep to have the longer spotting range")
	}
	for range 10 * 60 {
		w.Step(Input{})
	}
	if !w.Battle.Done[1] || w.Won || w.batteryReady(1) {
		t.Fatal("guns still active after 155 mm fire")
	}
	w.MapMove([]int{0}, w.goal(0), Vec{}, false, false)
	for range 2 * minute {
		w.Step(Input{})
		if w.Won {
			break
		}
	}
	if !w.ReadyForDebrief() || w.Player().HP != w.Player().Spec().MaxHP {
		t.Fatal("failed to cross safely after destroying the guns", w.Battle.Done, w.Player().Pos)
	}
}
