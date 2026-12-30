package sim

import (
	"math"
	"slices"
	"testing"
)

func TestFormationCenterRotationAndObstacles(t *testing.T) {
	w := &World{}
	var group []int
	for i := range 9 {
		w.spawn(Sherman, float64(i*10), 0, false)
		group = append(group, i)
	}
	target := V(0, -80)
	for n := 1; n <= 9; n++ {
		a := w.Places(group[:n], target, V(0, -1))
		b := w.Places(group[:n], target, V(1, 0))
		var mean Vec
		for i, slot := range a {
			mean = mean.Add(slot.Point)
			delta := slot.Point.Sub(target)
			if !slot.Valid || b[i].Point.Sub(target).Sub(V(-delta.Z, delta.X)).Len() > .0001 {
				t.Fatal("rotation", n, slot, b[i])
			}
		}
		if mean.Mul(1/float64(n)).Sub(target).Len() > .0001 {
			t.Fatal("off center", n, mean)
		}
	}
	w.add(House, 0, -80, 16, 14)
	places := w.Places(group[:3], target, V(0, -1))
	w.MapMove(group[:3], target, V(0, -1), false, false)
	for i, slot := range places {
		if !slot.Valid || !w.Passable(slot.Point, w.Units[i]) || w.Units[i].Goal != slot.Point || slot.Point.Sub(target).Len() > 12 {
			t.Fatalf("invalid or mismatched preview %v, goal %v", slot, w.Units[i].Goal)
		}
		for _, prev := range places[:i] {
			if prev.Point.Sub(slot.Point).Len() < 7 {
				t.Fatal("overlapping slots")
			}
		}
	}
}

func TestQueueFacingStopAndOverride(t *testing.T) {
	w := &World{}
	u := w.spawn(Sherman, 0, 0, false)
	group := []int{0}
	first, second := V(0, -21), V(24, -21)
	w.MapMove(group, first, V(1, 0), false, false)
	w.MapMove(group, second, Vec{}, true, true)
	for range 1200 {
		w.Step(Input{})
		if u.CurrentOrder == nil {
			break
		}
	}
	if u.Pos.Sub(first).Len() > .3 || math.Abs(u.Yaw-math.Pi/2) > .001 {
		t.Fatal("queue started before facing", u.Pos, u.Yaw, u.Goal)
	}
	w.Step(Input{})
	if !u.Advancing() || u.Goal != second {
		t.Fatal("second order did not start")
	}
	w.MapMove(group, first, Vec{}, false, true)
	w.Stop(0)
	if u.busy() || len(u.Queue) != 0 || u.Speed != 0 {
		t.Fatal("stop left orders behind")
	}
	w.MapMove(group, first, Vec{}, false, false)
	w.MapMove(group, second, Vec{}, true, true)
	w.MapMove(group, V(12, -18), Vec{}, false, false)
	if len(u.Queue) != 0 || u.Advancing() || u.Goal != V(12, -18) {
		t.Fatal("replacement")
	}
	w.Step(Input{Gas: 1})
	if u.busy() {
		t.Fatal("manual drive should release the crew")
	}
}

func TestEngagementAndAdvance(t *testing.T) {
	w := &World{}
	u := w.spawn(Sherman, 0, 0, false)
	enemy := w.spawn(Truck, 0, -48, true)
	w.spotEnemy(enemy, false)
	w.MapMove([]int{0}, V(0, -84), Vec{}, true, false)
	for range 360 {
		w.Step(Input{})
		if u.Ammo < trainingAmmo {
			break
		}
	}
	if u.Ammo == trainingAmmo || u.Pos != (Vec{}) || len(u.Path) == 0 {
		t.Fatal("failed to hold and fire", u.Pos, u.Ammo)
	}
	enemy.HP = 0
	w.Step(Input{})
	if u.Speed <= 0 {
		t.Fatal("failed to resume after clearing contact")
	}
	enemy.HP = 32
	w.MapAttack([]int{0}, enemy, false)
	w.MapMove([]int{0}, V(0, -96), Vec{}, false, true)
	if !u.Attacking() || len(u.Path) > 0 || len(u.Queue) != 1 {
		t.Fatal("failed to hold a clear shot")
	}
	enemy.HP = 0
	w.Step(Input{})
	w.Step(Input{})
	if u.Attacking() || u.Goal != V(0, -96) || len(u.Path) == 0 {
		t.Fatal("queued move lost after target destruction")
	}
}

func TestAreaOrders(t *testing.T) {
	w := &World{}
	for i, role := range []string{"M21", "M8", "M105", "M4"} {
		w.spawnAlly(role, V(float64(i*15), 0))
	}
	point := V(0, -145)
	marker := V(120, 0)
	w.Waypoint = &marker
	w.operate(w.Player(), Input{View: Mounted, MG: true})
	if len(w.Shots) != 0 {
		t.Fatal("secondary trigger used marker")
	}
	w.MapArea([]int{0, 1, 2, 3}, point, false)
	w.MapArea([]int{0}, point, true)
	w.Step(Input{})
	if len(w.Shots) != 3 || w.Units[3].Ammo != FullAmmo {
		t.Fatal("wrong area fire crews", len(w.Shots))
	}
	for _, shot := range w.Shots {
		hit, _ := shot.At(shot.Limit)
		if !shot.Indirect || shot.Round != highExplosive || hit.Sub(point).Len() > 3 {
			t.Fatal("incorrect trajectory", shot)
		}
	}
	for range 260 {
		w.Step(Input{})
	}
	if w.Player().Ammo != FullAmmo-2 || w.Units[1].Ammo != FullAmmo-1 {
		t.Fatal("queued shot lost or fired continuously")
	}
	w.MapArea([]int{0}, V(0, -30), false)
	if w.Player().busy() {
		t.Fatal("accepted target inside minimum range")
	}
}

func TestAreaDispersionByRange(t *testing.T) {
	for _, role := range []string{"M21", "M8", "M105", "AVRE"} {
		t.Run(role, func(t *testing.T) {
			w := &World{Battle: &Battle{Count: 1}}
			u := w.spawnAlly(role, Vec{})
			group := []int{0}
			for _, round := range []int{highExplosive, smoke} {
				w.Battle.Round = round
				var lastSpread, lastMean float64
				for _, distance := range []float64{65, 600, 1200} {
					point := u.SightPosition(u.gunView()).Add(V(distance, 0))
					area, guns := w.AreaPreview(group, point, false)
					if guns != 1 || area.Spread <= lastSpread || (area.Blast > 0) != (round == highExplosive) {
						t.Fatalf("at %.0f m: %d guns, area %+v", distance, guns, area)
					}
					const samples = 64
					var sum, widest float64
					for range samples {
						u.Reload = 0
						u.rearm(FullAmmo)
						w.Shots = nil
						w.MapArea(group, point, false)
						w.completeMapOrder(u)
						if len(w.Shots) != 1 || w.Shots[0].Round != round {
							t.Fatalf("missing round %d at %.0f m", round, distance)
						}
						shot := w.Shots[0]
						if center, flight := shot.ImpactArea(); center != point || flight != area {
							t.Fatalf("area changed in flight: %v %+v", center, flight)
						}
						hit, _ := shot.At(shot.Limit)
						miss := hit.Sub(point).Len()
						sum += miss
						widest = max(widest, miss)
					}
					if widest > area.Spread+1e-8 || widest < .9*area.Spread || sum/samples <= lastMean {
						t.Fatalf("at %.0f m: spread %.2f, widest miss %.2f, mean miss %.2f", distance, area.Spread, widest, sum/samples)
					}
					lastSpread, lastMean = area.Spread, sum/samples
				}
			}
		})
	}
}

func TestAreaPreviewUsesWidestEligibleGun(t *testing.T) {
	w := &World{Battle: &Battle{Count: 4}}
	mortar := w.spawnAlly("M21", V(1000, 0))
	scott := w.spawnAlly("M8", V(500, 0))
	w.spawnAlly("AVRE", V(1500, 0))
	w.spawnAlly("M4", V(700, 0))
	group := []int{0, 1, 2, 3}
	area, guns := w.AreaPreview(group, Vec{}, false)
	if guns != 2 || area != mortar.AreaProfile(Vec{}, false) || area.Radius() != area.Spread+mortar.Gun().blastRadius(true) {
		t.Fatal("incorrect group danger area", guns, area)
	}
	mortar.Cannon = true
	area, guns = w.AreaPreview(group, Vec{}, false)
	if guns != 1 || area != scott.AreaProfile(Vec{}, false) {
		t.Fatal("damaged gun affected preview", guns, area)
	}
	scott.Ammo = 0
	if area, guns = w.AreaPreview(group, Vec{}, false); guns != 0 || area.Radius() != 0 {
		t.Fatal("preview with no eligible guns", guns, area)
	}
}

func TestQueuedAreaPreviewUsesPlannedPosition(t *testing.T) {
	w := &World{Battle: &Battle{Count: 1}}
	u := w.spawnAlly("M21", V(1300, 0))
	u.Path = []Vec{V(800, 0)}
	group := []int{0}
	if _, guns := w.AreaPreview(group, Vec{}, false); guns != 0 {
		t.Fatal("immediate order used future position")
	}
	first, guns := w.AreaPreview(group, Vec{}, true)
	if guns != 1 {
		t.Fatal("queued order ignored current route")
	}
	u.Queue = []MapOrder{{Kind: Move, Point: V(300, 0), Facing: V(-1, 0)}, {Kind: AreaFire, Point: V(1000, 0)}}
	next, guns := w.AreaPreview(group, Vec{}, true)
	if guns != 1 || next.Spread >= first.Spread || u.Pos != V(1300, 0) || u.Yaw != 0 {
		t.Fatal("incorrect queued position or preview moved the vehicle", next, u.Pos, u.Yaw)
	}
	u.Pos, u.Yaw = u.Queue[0].Point, u.Queue[0].Facing.Heading()
	if next != u.AreaProfile(Vec{}, false) {
		t.Fatal("queued preview ignored mortar offset")
	}
}

func TestSaveMapOrders(t *testing.T) {
	w := ArdennesMission(11, 1)
	u := w.Units[4]
	u.ControlGroups = 1 << 8
	point := u.Pos.Add(V(0, -160))
	w.MapArea([]int{4}, point, false)
	w.MapMove([]int{4}, u.Pos, V(1, 0), true, true)
	v := reloadOperation(t, w).Units[4]
	if v.ControlGroups != 1<<8 || v.CurrentOrder == nil || *v.CurrentOrder != *u.CurrentOrder || len(v.Queue) != 1 || !slices.Equal(u.Queue, v.Queue) {
		t.Fatal("orders lost across save")
	}
}

func TestRestoreOverlappingControlGroups(t *testing.T) {
	w := Mission(0, 1)
	w.Player().ControlGroups = 1<<1 | 1<<6
	if got := reloadOperation(t, w).Player().ControlGroups; got != 1<<1 {
		t.Fatalf("restored control group mask %b, want group 2 only", got)
	}
}

func TestPassableButIsolatedDestination(t *testing.T) {
	w := &World{}
	u := w.spawn(Sherman, 0, 20, false)
	target := V(0, -30)
	for _, s := range []float64{-1, 1} {
		w.add(House, s*9, -30, 3, 21)
		w.add(House, 0, -30+s*9, 21, 3)
	}
	if !w.Passable(target, u) {
		t.Fatal("courtyard floor should be open")
	}
	w.MapMove([]int{0}, target, Vec{}, false, false)
	if len(u.Path) == 0 || u.Goal == target || u.Goal.Sub(target).Len() > 16 || !w.Passable(u.Goal, u) {
		t.Fatal("expected a reachable position outside the courtyard", u.Goal)
	}
}

func TestGroupArrivesFacing(t *testing.T) {
	for _, dir := range []Vec{V(0, -1), V(1, 0), V(0, 1)} {
		w := &World{}
		for _, x := range []float64{-11, 0, 11} {
			w.spawn(Sherman, x, 0, false)
		}
		w.MapMove([]int{0, 1, 2}, V(0, -60), dir, false, false)
		for range 60 * 60 {
			w.Step(Input{})
		}
		for i, u := range w.Units {
			if u.busy() || u.Pos.Sub(u.Goal).Len() > .3 || math.Abs(Delta(dir.Heading(), u.Yaw)) > .001 {
				t.Errorf("direction %v crew %d stopped at %v yaw %.2f goal %v", dir, i, u.Pos, u.Yaw, u.Goal)
			}
		}
	}
}

func TestAttackApproachesAndStopsAtRange(t *testing.T) {
	w := &World{}
	u := w.spawn(Sherman, -150, 0, false)
	enemy := w.spawn(Truck, 150, 0, true)
	w.spotEnemy(enemy, false)
	w.MapAttack([]int{0}, enemy, false)
	if len(u.Path) == 0 {
		t.Fatal("no approach route")
	}
	for range 40 * 60 {
		w.Step(Input{})
		if u.Ammo < trainingAmmo {
			break
		}
	}
	if u.Ammo == trainingAmmo || u.Speed != 0 || len(u.Path) > 0 || enemy.Pos.Sub(u.Pos).Len() > w.gunRange(u.Pos) {
		t.Fatal("failed to approach and engage", u.Pos, u.Speed, u.Ammo)
	}
}
