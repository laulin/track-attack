package sim

import (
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
			w.Player().ControlGroups = 5
			w.Battle.Round = smoke
			restored := reloadOperation(t, w)
			if restored.SelectedRound() != smoke || restored.Player().ControlGroups != 5 || !reflect.DeepEqual(w.Player().Path, restored.Player().Path) {
				t.Fatal("crew orders changed during save")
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
