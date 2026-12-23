package sim

import "testing"

func TestTracerSequence(t *testing.T) {
	w := &World{Tick: 1}
	tank := w.spawn(Sherman, 0, 0, false)
	enemy := w.spawn(Pillbox, 100, 0, true)
	enemy.Role = "MG"
	for i := 1; i <= 105; i++ {
		for _, shot := range []struct {
			u   *Unit
			gun Weapon
		}{{tank, Light}, {tank, Heavy}, {enemy, enemy.Gun()}} {
			w.Shots = nil
			w.Shoot(shot.u, shot.gun)
			w.Shoot(shot.u, shot.gun) // Still on cooldown.
			if len(w.Shots) != 1 || w.Shots[0].Tracer != (i%3 == 0) {
				t.Fatalf("%s round %d: unexpected tracer sequence", shot.gun.Name, i)
			}
		}
		if i == 53 {
			w.ReloadMG(Main)
			w.ReloadMG(Mounted)
		}
		if i == 77 {
			tank.rearm(FullAmmo)
		}
		w.Tick += 120
		tank.cycle(2, nil)
		enemy.cycle(2, nil)
	}
}

func TestTracerAtShortRange(t *testing.T) {
	w := &World{Tick: 1}
	u := w.spawn(Sherman, 0, 0, false)
	w.spawn(PanzerIV, 0, -10, true)
	for i := 1; i <= 3; i++ {
		u.cycle(1, nil)
		w.fireWithSpread(u, Light, Sight{}, 1.5, false, 0)
		if len(w.Shots) != 0 || len(w.TracerEnds) != i/3 {
			t.Fatalf("round %d: unexpected close impact", i)
		}
	}
	if d := w.TracerEnds[0].Distance; d <= 0 || d >= 10 {
		t.Fatalf("tracer continued past impact: %f", d)
	}
	w.ClearEvents()
	if len(w.TracerEnds) > 0 {
		t.Fatal("terminal flash persisted")
	}
}

func TestExposedCrewsUnderFire(t *testing.T) {
	for _, role := range []string{"INF", "PZG", "PSK", "SNP", "MORT", "MG", "ART", "FLAK88", "FLAK20", "PAK", "NEB"} {
		t.Run(role, func(t *testing.T) {
			w := &World{Tick: 1}
			u := w.spawn(Sherman, 0, 0, false)
			v := w.spawn(enemyType(role), 0, -12, true)
			v.Role = role
			v.March = V(0, 3)
			w.fireWithSpread(u, Light, Sight{}, 1.4, false, 0)
			if v.HP <= 0 || !v.Suppressed(w.Tick) || v.March != (Vec{}) {
				t.Fatal("a direct hit failed to pin the crew")
			}
			w.Tick += 12
			if v.Cover(w.Tick) != 1 {
				t.Fatal("crew did not duck")
			}
			w.ClearEvents()
			w.autoFire(v)
			w.Shoot(v, v.Gun())
			if len(w.Events) != 0 || v.Reload > 0 {
				t.Fatal("suppressed crew fired")
			}
			w.Tick = v.SuppressedUntil
			w.Shoot(v, v.Gun())
			if len(w.Events) == 0 || v.Cover(w.Tick) != 0 {
				t.Fatal("crew did not recover")
			}
		})
	}
}

func TestSuppressionNearMiss(t *testing.T) {
	w := &World{Tick: 1}
	u := w.spawn(Sherman, 0, 0, false)
	v := w.spawn(Jeep, 2, -10, true)
	v.Role, v.Moving, v.Assault = "INF", true, V(2, -100)
	shot := func(height float64) {
		u.cycle(1, nil)
		w.fireWithSpread(u, Heavy, Sight{}, height, false, 0)
	}
	shot(5)
	if v.Suppressed(w.Tick) {
		t.Fatal("high round suppressed infantry")
	}
	shot(1.5)
	if !v.Suppressed(w.Tick) || v.HP != v.Spec().MaxHP {
		t.Fatal("close miss should suppress without damage")
	}
	first := v.SuppressedUntil
	w.Tick += 30
	w.march()
	if v.Pos != V(2, -10) || v.hitHeight(w.Tick) > 1 {
		t.Fatal("pinned infantry kept marching or standing")
	}
	shot(1.5)
	if !v.Suppressed(first) || v.Cover(w.Tick) != 1 {
		t.Fatal("sustained fire should extend cover")
	}
	w.Tick = v.SuppressedUntil
	w.march()
	if v.Pos == V(2, -10) {
		t.Fatal("infantry did not resume its orders")
	}
}

func TestProtectedTargets(t *testing.T) {
	for _, role := range []string{"PZ4", "TIGER", "HT", "AC", "CAS", "BUNK", "GOLIATH"} {
		w := &World{Tick: 1}
		u := w.spawn(Sherman, 0, 0, false)
		v := w.spawn(enemyType(role), 0, -12, true)
		v.Role = role
		w.Shoot(u, Light)
		if v.Suppressed(w.Tick) {
			t.Fatalf("suppressed %s", role)
		}
	}
	w := &World{Tick: 1}
	u := w.spawn(Sherman, 0, 0, false)
	w.add(House, 0, -9, 6, 1)
	v := w.spawn(Jeep, 0, -11, true)
	v.Role = "INF"
	w.Shoot(u, Heavy)
	if v.Suppressed(w.Tick) {
		t.Fatal("suppressed a crew through a building")
	}
}

func TestBatteryAndMortarSuppression(t *testing.T) {
	w := &World{Tick: 1}
	w.spawn(Sherman, 0, 0, false)
	gun := w.spawn(Pillbox, 20, -90, true)
	gun.Role, gun.Group = "ART", 2
	crew := w.spawn(Jeep, 0, -90, true)
	crew.Role, crew.Group = "MORT", 2
	w.suppress(crew)
	w.suppress(gun)
	w.fireMortar(crew)
	if len(w.Shots) != 0 || w.batteryReady(2) {
		t.Fatal("suppressed crews provided indirect fire")
	}
	w.Tick += suppressionTicks
	w.fireMortar(crew)
	if len(w.Shots) != 1 || !w.batteryReady(2) {
		t.Fatal("indirect fire did not recover")
	}
}

func TestSuppressionAndTracerSave(t *testing.T) {
	w := Deploy(1, 1, Campaign, 0, nil)
	w.Tick = 90
	var crew int
	for i, u := range w.Units {
		if u.Role == "MG" {
			crew = i
			w.suppress(u)
			break
		}
	}
	for i := 1; i <= 3; i++ {
		w.Player().cycle(1, nil)
		w.fireWithSpread(w.Player(), Heavy, Sight{Pitch: .2}, 3, false, 0)
		w = reloadOperation(t, w)
		if len(w.Shots) != i || w.Shots[i-1].Tracer != (i == 3) {
			t.Fatalf("round %d: lost tracer sequence on resume", i)
		}
	}
	if crew == 0 || !w.Units[crew].Suppressed(w.Tick) || w.Units[crew].Cover(w.Tick+8) != 1 {
		t.Fatal("lost crew suppression on resume")
	}
}
