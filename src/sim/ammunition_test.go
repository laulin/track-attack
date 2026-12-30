package sim

import "testing"

func TestShellSelection(t *testing.T) {
	for _, role := range []string{"M4", "M4A1", "M5", "AC", "FIREFLY", "M24", "M105", "JUMBO", "M10", "M18", "M36", "CRAB"} {
		w := &World{Battle: &Battle{Count: 1}}
		u := w.spawnAlly(role, Vec{})
		for _, want := range []int{armourPiercing, highExplosive, smoke, armourPiercing} {
			if w.SelectedRound() != want {
				t.Fatalf("%s selected round %d, want %d", role, w.SelectedRound(), want)
			}
			w.ToggleShell()
		}
		if u.Ammo != FullAmmo || u.ShellStock() != (ShellStock{23, 23, 10}) || u.Reload != 0 {
			t.Fatalf("%s switching shells consumed ammunition or started a reload", role)
		}
	}
	for _, role := range []string{"M8", "M21", "AVRE"} {
		w := &World{Battle: &Battle{Count: 1}}
		w.spawnAlly(role, Vec{})
		w.ToggleShell()
		if w.SelectedRound() != highExplosive || w.AreaSmoke() {
			t.Fatalf("%s accepted a switch from HE", role)
		}
		w.ToggleAreaRound()
		if !w.AreaSmoke() || w.SelectedRound() != highExplosive {
			t.Fatalf("%s map smoke changed the sight payload", role)
		}
	}
}

func TestIndependentTankTriggers(t *testing.T) {
	w := Mission(tigerLesson, 1)
	u := w.Player()
	w.ToggleShell()
	w.operate(u, Input{MG: true})
	if u.Belts[Main].Used != 1 || u.Ammo != FullAmmo || u.Reload != 0 || w.SelectedRound() != highExplosive {
		t.Fatal("coax trigger affected the main gun")
	}
	w.operate(u, Input{Fire: true})
	if len(w.Shots) != 2 || !w.Shots[0].MG || w.Shots[1].MG || w.Shots[1].Round != highExplosive || u.Ammo != FullAmmo-1 {
		t.Fatalf("main gun failed during a burst: %+v", w.Shots)
	}
	w.ToggleShell()
	w.ToggleShell()
	if w.SelectedRound() != armourPiercing || w.Shots[1].Round != highExplosive || u.Reload == 0 {
		t.Fatal("switching shells changed the shot in flight or skipped the reload")
	}
	u.cycle(u.Reload, nil)
	w.operate(u, Input{Fire: true, MG: true})
	if u.Belts[Main].Used != 2 || u.Ammo != FullAmmo-2 || len(w.Shots) != 4 || w.Shots[2].Round != armourPiercing || !w.Shots[3].MG {
		t.Fatal("simultaneous triggers did not fire both weapons")
	}
}

func TestSightedShellImpacts(t *testing.T) {
	for _, round := range []int{armourPiercing, highExplosive} {
		w := Mission(tigerLesson, 1)
		u := w.Player()
		victim := w.Units[w.Pilots()]
		victim.Pos = u.Pos.Add(Forward(u.Aim).Mul(65))
		victim.Yaw = u.Aim + 1.57
		near := w.spawn(Truck, victim.Pos.X+5, victim.Pos.Z, true)
		w.Battle.Round = round
		w.operate(u, Input{Fire: true})
		w.ToggleShell()
		for range 15 {
			w.advanceShots()
		}
		if len(w.Events) < 2 || !w.Events[1].Impact || !w.Events[1].Metal || w.Events[1].Blast != (round == highExplosive) {
			t.Fatalf("round %d: unexpected effects %+v", round, w.Events)
		}
		if round == armourPiercing && (near.HP != near.Spec().MaxHP || victim.HP != 190-68) {
			t.Fatal("AP failed to concentrate damage on the direct target")
		}
		if round == highExplosive && (near.HP >= near.Spec().MaxHP || victim.HP != 190-11) {
			t.Fatal("HE failed to apply blast damage")
		}
	}
}

func TestSmokeSupply(t *testing.T) {
	w := Mission(tigerLesson, 1)
	w.ToggleShell()
	w.ToggleShell()
	u := w.Player()
	for i := 1; i <= 10; i++ {
		w.operate(u, Input{Fire: true})
		if len(w.Shots) != i || w.Shots[i-1].Round != smoke || u.ShellStock() != (ShellStock{23, 23, 10 - i}) {
			t.Fatalf("shot %d, stock %v", i, u.ShellStock())
		}
		u.cycle(u.Reload, nil)
	}
	w = reloadOperation(t, w)
	u = w.Player()
	w.operate(u, Input{Fire: true})
	if w.SelectedRound() != smoke || u.ShellStock() != (ShellStock{23, 23, 0}) || u.Ammo != 46 || u.Reload != 0 || len(w.Shots) != 10 {
		t.Fatal("empty smoke rack refilled or fired a different shell")
	}
	w.ToggleShell()
	w.operate(u, Input{Fire: true})
	if u.ShellStock() != (ShellStock{22, 23, 0}) || w.Units[1].ShellStock() != (ShellStock{23, 23, 10}) {
		t.Fatal("shell selection or stock leaked between vehicles")
	}
	next := newAlly(u.VehicleCode(), Vec{})
	vehicleState(u, w.Tick).apply(next)
	if next.ShellStock() != u.ShellStock() {
		t.Fatal("campaign transfer changed shell counts")
	}
	next.rearm(FullAmmo)
	if next.ShellStock() != (ShellStock{23, 23, 10}) || next.Ammo != FullAmmo {
		t.Fatal("depot did not restore all shell types")
	}
}

func TestAreaOrdersUseVehicleStocks(t *testing.T) {
	for _, role := range []string{"M21", "M8", "M105", "AVRE"} {
		w := &World{Battle: &Battle{Count: 1}}
		u := w.spawnAlly(role, Vec{})
		if u.AreaAmmo(true) != 10 || u.Gun().HEOnly() && u.AreaAmmo(false) != 46 {
			t.Fatalf("%s initial load %v", role, u.ShellStock())
		}
		for range 9 {
			u.spendRound(smoke)
		}
		he := u.AreaAmmo(false)
		w.ToggleAreaRound()
		order := MapOrder{Kind: AreaFire, Point: V(0, -160), Smoke: w.AreaSmoke()}
		if !w.issue(0, order, false) || !w.issue(0, order, true) {
			t.Fatal("failed to issue two area orders")
		}
		w.ToggleAreaRound()
		w.completeMapOrder(u)
		w.nextOrder(0)
		if u.busy() || len(w.Shots) != 1 || w.Shots[0].Round != smoke || u.AreaAmmo(true) != 0 || u.AreaAmmo(false) != he {
			t.Fatalf("%s queued order ignored payload or remaining stock", role)
		}
		u.cycle(u.Reload, nil)
		if role == "M105" {
			w.ToggleShell()
			w.operate(u, Input{Fire: true})
			if u.Reload != 0 || len(w.Shots) != 1 {
				t.Fatal("M105 sight bypassed empty smoke stock")
			}
		}
		order.Smoke = false
		if !w.issue(0, order, false) {
			t.Fatal("HE unavailable after depleting smoke")
		}
		w.completeMapOrder(u)
		if u.AreaAmmo(false) != he-1 || w.Shots[1].Round != highExplosive {
			t.Fatal("wrong ammunition after area fire")
		}
	}
}

func TestLegacyShellTotals(t *testing.T) {
	w := Mission(tigerLesson, 1)
	for _, total := range []int{0, 1, 3, 24, FullAmmo} {
		w.Player().Ammo = total
		u := reloadOperation(t, w).Player()
		s := u.ShellStock()
		if s[0]+s[1]+s[2] != total || s[smoke] > 10 || total >= 3 && min(s[0], s[1], s[2]) == 0 {
			t.Fatalf("legacy total %d became %v", total, s)
		}
	}
}

func TestCrewWithDepletedStocks(t *testing.T) {
	w := &World{Difficulty: 1}
	ally := w.spawn(Jeep, 40, 0, false)
	tank := w.spawn(Sherman, 0, 0, false)
	target := w.spawn(Tiger, 0, -85, true)
	fire := func() {
		w.fireAtContact(tank, tank.Gun(), tank.Bore(Main), tank.EyeHeight(Main), 1, Contact{Unit: target})
	}
	tank.Ammo, tank.Shells = 11, ShellStock{0, 1, 10}
	ally.Pos = target.Pos.Add(V(5, 0))
	fire()
	if tank.Ammo != 11 {
		t.Fatal("crew fired HE near an ally after exhausting AP")
	}
	ally.Pos = V(40, 0)
	fire()
	if len(w.Shots) != 1 || w.Shots[0].Round != highExplosive || tank.hasCombatRounds() {
		t.Fatal("crew did not use the last HE shell")
	}
	tank.cycle(tank.Reload, nil)
	fire()
	if tank.Ammo != 10 || len(w.Shots) != 1 {
		t.Fatal("crew used smoke against a tank")
	}
}

func TestSmokeImpact(t *testing.T) {
	for _, indirect := range []bool{false, true} {
		w := Mission(tigerLesson, 1)
		target := w.Units[w.Pilots()]
		hp, equipment := target.HP, target.Equipment
		gun := w.Player().Gun()
		if indirect {
			gun = carrierMortar
		}
		w.impact(Projectile{Gun: gun, Round: smoke, Damage: gun.Damage, Indirect: indirect},
			Hit{Pos: target.Pos, Unit: target, Height: 1.6})
		if len(w.Events) != 1 || !w.Events[0].Phosphorus || w.Events[0].EndY != 1.6 || w.Events[0].Blast {
			t.Fatalf("incorrect smoke event: %+v", w.Events)
		}
		if w.Battle.Smoke != target.Pos || w.Battle.SmokeUntil != w.Tick+45*60 || target.HP != hp || target.Equipment != equipment {
			t.Fatal("smoke duration or target damage changed")
		}
	}
}
