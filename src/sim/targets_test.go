package sim

import "testing"

func TestDestroyTargetsFromRange(t *testing.T) {
	for key, targets := range destructionTargets {
		n, i := key/10, key%10
		w := Deploy(n, 1, Campaign, 0, nil)
		for _, u := range w.Units[:w.Pilots()] {
			u.Pos = V(1000, 1000)
		}
		if w.objectiveMet(i) || w.Perimeter(i).Radius != 0 {
			t.Fatalf("M%02d objective %d should require destruction, not occupation", n, i+1)
		}
		var last *Unit
		for _, target := range targets {
			for _, u := range w.Units {
				if u.Enemy && !u.Escort && u.Group == target.group && u.Role == target.role {
					if last != nil {
						last.HP = 0
					}
					last = u
				}
			}
		}
		w.evaluate()
		if last == nil || w.Battle.Done[i] {
			t.Fatalf("M%02d objective %d completed with a weapon remaining", n, i+1)
		}
		last.HP = 0
		w.evaluate()
		if !w.Battle.Done[i] {
			t.Fatalf("M%02d objective %d still requires a visit or unrelated kills", n, i+1)
		}
	}
}

func TestJunoOakStillRequiresTwoTanks(t *testing.T) {
	w := Deploy(4, 1, Campaign, 0, nil)
	for _, u := range w.Units[w.Pilots():] {
		u.HP = 0
	}
	for _, u := range w.Units[:2] {
		u.Landing, u.Craft = false, nil
	}
	w.Player().Pos = w.goal(0)
	w.evaluate()
	w.Player().Pos = w.goal(2)
	w.evaluate()
	if !w.Won || w.Battle.Done[2] || !w.Battle.Done[5] || !w.Battle.Done[1] || !w.Battle.Done[3] {
		t.Fatal("Juno gun and occupation objectives were not distinguished")
	}
	w.Units[1].Pos = w.goal(2)
	w.evaluate()
	if !w.Won || !w.Battle.Done[2] || w.Battle.Done[4] {
		t.Fatal("two tanks should secure Oak without completing reconnaissance")
	}
}

func TestCagnyGunsBeforeBypass(t *testing.T) {
	w := Deploy(26, 1, Campaign, 0, nil)
	for _, u := range w.Units {
		if u.Role == "FLAK88" && u.Group == 1 {
			u.HP = 0
		}
	}
	w.evaluate()
	if !w.Battle.Done[2] || w.Won {
		t.Fatal("destroying the guns should count before reaching Cagny")
	}
}
