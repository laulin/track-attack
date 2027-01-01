package sim

import "testing"

func TestWinterCampOpening(t *testing.T) {
	for n := 1; n <= 38; n++ {
		w := winterTest(n)
		for range minute {
			w.Step(Input{})
		}
		if w.Lost || w.Won {
			t.Errorf("A%02d ended before the platoon moved: %v %v", n, w.Won, w.Battle.Reason)
		}
		if w.Battle.Field.Serial > 1 {
			t.Errorf("A%02d generated %d encounters", n, w.Battle.Field.Serial)
		}
		if n == 10 || n == 23 {
			if w.tally("salm").Lost+w.tally("supply").Lost > 0 {
				t.Errorf("A%02d lost trucks before help could arrive", n)
			}
		}
		reloadOperation(t, w)
	}
}
