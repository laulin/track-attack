package sim

import "testing"

func TestControlReports(t *testing.T) {
	op := Normandy.Missions[0]
	landings := Normandy.Territory(op, nil)
	for _, m := range Normandy.Missions[:LastLanding] {
		if landings.At(m.Objectives[0].XY.Pos()) != 'A' {
			t.Errorf("%s beach missing", m.ID)
		}
	}
	if landings.At(V(100, 100)) != 0 || landings.At(Normandy.Places["CAEN"]) != 'D' {
		t.Error("early inland or offshore estimates")
	}
	if d, m := FrontDate(Normandy.Missions[19]); d != 30 || m != 6 {
		t.Error("future front")
	}
	w := Prepare(11, 1, nil).DeployDraft()
	b := w.Battle
	at := func(w *World) byte { return Normandy.Territory(*w.Battle.Op(), w.Battle).At(w.goal(0)) }
	before := at(w)
	for _, u := range w.Units {
		if u.Enemy {
			u.Pos = w.goal(0)
		}
	}
	if at(w) != before {
		t.Error("unreported units changed control")
	}
	b.Done[0] = true
	if at(w) != 'A' {
		t.Error("did not secure Carentan")
	}
	b.Occupation = objectiveTicks
	if at(reloadOperation(t, w)) != 'C' {
		t.Error("lost disputed site on reload")
	}
	b.Occupation = OccupationTicks
	if at(w) != 'D' {
		t.Error("missing enemy capture")
	}
}

func TestSectorChronology(t *testing.T) {
	op := Normandy.Missions[13]
	r := Result{Day: days[12], Number: 12, Achieved: []bool{true, true, true}}
	p := Normandy.Missions[11].Objectives[2].XY.Pos()
	control := Normandy.Territory(op, &Battle{Number: 14, History: []Result{r}})
	if control.At(p) != Normandy.Territory(op, nil).At(p) {
		t.Error("revealed future gains")
	}
}
