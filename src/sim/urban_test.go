package sim

import (
	"math"
	"testing"
)

func TestCarentanStreetDefense(t *testing.T) {
	w := Deploy(11, 1, Single, 0, nil)
	start, center := w.Player().Pos, Normandy.Places["CARENTAN"]
	scripted := w.enemyCount("INF", false)
	for i := 1; i <= 10; i++ {
		w.Player().Pos = start.Add(center.Sub(start).Mul(float64(i) / 10))
		w.Tick += objectiveTicks
		w.battleStep()
	}
	var garrison *Unit
	street := 0
	for _, u := range w.Units {
		if u.Encounter != urbanDefense {
			continue
		}
		if !u.Enemy || !u.Infantry() || u.Group >= 0 || u.Moving {
			t.Fatalf("invalid urban defender %+v", u)
		}
		if u.Garrison != 0 {
			garrison = u
		} else {
			street++
			if w.Road(u.Pos) || !w.Passable(u.Pos, u) {
				t.Fatalf("invalid street post at %v", u.Pos)
			}
		}
	}
	if street == 0 || garrison == nil || w.enemyCount("INF", false) != scripted || !w.Battle.Done[0] {
		t.Fatal("expected street and window defenses independent of the scripted forces and crossing objective")
	}
	if len(w.Objects) == 0 {
		t.Fatal("missing urban roadblock")
	}
	for _, o := range w.Objects {
		if o.Kind != Barricade || !w.Road(o.Vec) || w.Atlas().river(o.Vec, 0) || w.Passable(o.Vec, &Unit{Type: Jeep}) {
			t.Fatalf("invalid barricade at %v", o.Vec)
		}
	}
	var house *Object
	for o := range w.Near(garrison.Pos, garrison.Pos, 8) {
		if o.ID == garrison.Garrison {
			house = o
			break
		}
	}
	if house == nil || house.Kind != House || house.HP <= 0 || house.Protected {
		t.Fatal("missing occupied house")
	}
	// The facade protects the rear and the sill covers the lower body.
	dir := house.Axis
	front := garrison.Pos.Sub(dir.Mul(4))
	if h := w.castRay(nil, front, Sight{Yaw: dir.Heading()}, 1.5, 6); h.Unit != garrison {
		t.Fatal("garrison cannot be engaged through its window")
	}
	if h := w.castRay(nil, front, Sight{Yaw: dir.Heading()}, .6, 6); h.Object != house {
		t.Fatal("shot passed through the sill")
	}
	if w.Visible(garrison, &Unit{Pos: house.Vec.Add(dir.Mul(7)), HP: 10}) {
		t.Fatal("garrison saw through the back wall")
	}
	w.damageObject(house, house.HP)
	if garrison.HP != 0 {
		t.Fatal("garrison survived collapse")
	}
	w.damageObject(&w.Objects[0], 100)
	units, objects := len(w.Units), len(w.Objects)
	w = reloadOperation(t, w)
	w.Player().Pos = start
	w.defendStreets()
	w.Player().Pos = center
	w.defendStreets()
	if len(w.Units) != units || len(w.Objects) != objects || w.Objects[0].HP != 0 {
		t.Fatal("defenses respawned on return after reload")
	}
}

func TestUrbanTransfer(t *testing.T) {
	w := travelWorld(t)
	w.Player().Pos = Normandy.Places["CAEN"]
	w.Tick += objectiveTicks
	w.battleStep()
	for _, u := range w.Units {
		if u.Encounter == urbanDefense && u.Garrison != 0 && u.Pos.Sub(w.Player().Pos).Len() > 50 {
			return
		}
	}
	t.Fatal("manual transfer through Caen had no garrison")
}

func TestCrushBarricade(t *testing.T) {
	for _, test := range []struct {
		kind  Vehicle
		role  string
		crush bool
	}{{Sherman, "M4", true}, {Stuart, "", true}, {PanzerIV, "STUG", true}, {Stuart, "AC", false}, {Jeep, "", false}, {Truck, "TRUCK", false}} {
		w := &World{}
		dir := Forward(.72)
		o := Object{Kind: Barricade, Rect: Rect{Vec{}, 12, 2}, Axis: V(-dir.Z, dir.X), HP: 55}
		w.Objects = []Object{o}
		u := w.spawn(test.kind, -dir.X*7, -dir.Z*7, false)
		u.Yaw, u.Role = .72, test.role
		if w.clearLine(u, u.Pos, dir.Mul(7)) != test.crush || w.Objects[0].HP != 55 {
			t.Fatalf("%s: wrong route or destruction during planning", u.Label())
		}
		for range 100 {
			w.Drive(u, 1, 0)
		}
		if (w.Objects[0].HP == 0) != test.crush || (u.Pos.dot(dir) > 0) != test.crush || w.Passable(Vec{}, &Unit{Type: Jeep}) != test.crush {
			t.Fatalf("%s: unexpected state after driving into a barricade", u.Label())
		}
	}
}

func TestSquadWeapons(t *testing.T) {
	for _, role := range []string{"INF", "PZG"} {
		for _, test := range []struct {
			distance float64
			reload   float64
			want     Weapon
		}{{50.01, 0, Guns[Jeep]}, {50, 0, Panzerfaust}, {49.99, 0, Panzerfaust}, {25.01, 4, Guns[Jeep]}, {25, 4, Grenade}, {24.99, 4, Grenade}} {
			w := &World{Difficulty: 1, Tick: 1}
			tank := w.spawn(Sherman, 0, -test.distance, false)
			squad := w.spawn(Jeep, 0, 0, true)
			squad.Role, squad.Aim, squad.Reload = role, 0, test.reload
			w.autoFire(squad)
			if len(w.Shots) != 1 || w.Shots[0].Gun != test.want {
				t.Fatalf("%s at %.2f m: wanted %s, got %+v", role, test.distance, test.want.Name, w.Shots)
			}
			if test.want == Guns[Jeep] {
				continue
			}
			p := w.Shots[0]
			if p.Gun == Grenade {
				_, apex := p.At(p.Limit / 2)
				_, ground := p.At(p.Limit)
				if apex <= 3 || math.Abs(ground) > .001 || p.Limit > 25 || squad.GrenadeAt <= w.Tick {
					t.Fatal("invalid throw")
				}
			} else if p.Limit != 50 || squad.Reload <= 0 {
				t.Fatal("invalid Panzerfaust launch")
			}
			for range 120 {
				w.advanceShots()
			}
			if tank.HP == tank.Spec().MaxHP || squad.HP != squad.Spec().MaxHP || len(w.Shots) > 0 {
				t.Fatalf("%s failed to reach the tank", test.want.Name)
			}
		}
	}
}

func TestSquadCoverAndRange(t *testing.T) {
	w := &World{Tick: 1, Difficulty: 1}
	tank := w.spawn(Sherman, 0, -45, false)
	squad := w.spawn(Jeep, 0, 0, true)
	squad.Role, squad.Aim = "INF", 0
	w.add(House, 0, -18, 8, 8)
	w.autoFire(squad)
	if len(w.Shots) > 0 || squad.Reload > 0 {
		t.Fatal("fired through a building")
	}
	w.Objects = nil
	w.autoFire(squad)
	tank.Pos = V(0, -53)
	for range 60 {
		w.advanceShots()
	}
	if tank.HP != tank.Spec().MaxHP || len(w.Shots) != 0 {
		t.Fatal("Panzerfaust continued beyond 50 m")
	}
}

func TestTankOrderClearsRoad(t *testing.T) {
	w := travelWorld(t)
	tank := w.Player()
	goal := Normandy.Places["BRETTEVILLE"]
	if !w.Order(0, goal) {
		t.Fatal("missing tank order")
	}
	at := w.travelAhead(tank, Forward(tank.Yaw), 240)
	if !w.encounter(roadblock, tank.Pos, at) {
		t.Fatal("missing roadblock")
	}
	block := &w.Objects[0]
	if block.HP == 0 || !w.Passable(block.Vec, tank) {
		t.Fatal("tank should be able to ram the intact barricade")
	}
	for i := 0; i < 40*60 && block.HP > 0; i++ {
		w.Tick++
		w.follow(tank)
	}
	if block.HP > 0 || !w.Passable(block.Vec, &Unit{Type: Jeep}) || tank.Goal != goal {
		t.Fatal("ordered tank failed to clear the road for scouts")
	}
}

func TestGrenadeInFlight(t *testing.T) {
	w := travelWorld(t)
	tank := w.Player()
	at := w.travelAhead(tank, Forward(tank.Yaw), 20)
	squad := w.spawn(Jeep, at.X, at.Z, true)
	squad.Role, squad.Aim, squad.Reload = "INF", tank.Pos.Sub(at).Heading(), 4
	w.autoFire(squad)
	if len(w.Shots) != 1 || w.Shots[0].Gun != Grenade {
		t.Fatal("expected grenade during launcher reload")
	}
	w = reloadOperation(t, w)
	squad = w.Units[1]
	w.Player().Pos = w.Player().Pos.Add(V(3, 0))
	for range 120 {
		w.advanceShots()
	}
	if w.Player().HP >= tank.HP || squad.HP != squad.Spec().MaxHP || squad.GrenadeAt == 0 {
		t.Fatal("lost grenade splash, thrower or cooldown on reload")
	}
}
