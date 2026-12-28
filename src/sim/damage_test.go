package sim

import (
	"math"
	"testing"
)

func TestShellDamageByTarget(t *testing.T) {
	for _, test := range []struct {
		role   string
		ap, he int
	}{
		{"TIGER", 68, 11}, {"PZ4", 68, 11}, {"STUG", 68, 11},
		{"INF", 22, 102}, {"TRUCK", 22, 102}, {"HT", 22, 102}, {"AC", 22, 102},
		{"ART", 22, 102}, {"PAK", 22, 102}, {"WESPE", 22, 102}, {"GRILLE", 22, 102},
		{"HUMMEL", 22, 102}, {"BECKER", 22, 102}, {"CAS", 22, 102},
	} {
		t.Run(test.role, func(t *testing.T) {
			for round, want := range []int{test.ap, test.he} {
				w := &World{Difficulty: 1}
				gun := w.spawn(Sherman, 0, 0, false).Gun()
				u := w.spawn(enemyType(test.role), 0, -50, true)
				u.Role, u.HP, u.Yaw = test.role, 200, math.Pi/2
				p := Projectile{Gun: gun, Round: round, Damage: gun.Damage, CheckArmour: round == armourPiercing, Dir: Forward(0)}
				w.impact(p, Hit{Unit: u, Pos: u.Pos.Add(V(0, 1)), Height: 1})
				if n := 200 - u.HP; n != want {
					t.Fatalf("round %d dealt %d, want %d", round, n, want)
				}
				if !u.hasEquipment() && u.Equipment != stocked() {
					t.Fatal("crew or fixed gun received vehicle damage")
				}
			}
		})
	}
}

func TestArmourAndEquipment(t *testing.T) {
	w := &World{Tick: 1, Difficulty: 1}
	gun := w.spawn(Sherman, 0, 0, false).Gun()
	tank := w.spawn(Tiger, 0, -50, true)
	h := Hit{Unit: tank, Pos: tank.Pos.Add(V(0, 1)), Height: 1}
	w.impact(Projectile{Gun: Heavy, MG: true, Damage: Heavy.Damage}, h)
	if tank.HP != 190 {
		t.Fatal("machine gun damaged tank hull")
	}
	w.impact(Projectile{Gun: gun, Damage: gun.Damage, CheckArmour: true, Dir: Forward(0)}, h)
	if tank.HP != 156 {
		t.Fatal("Tiger frontal armor did not reduce AP damage")
	}
	tank.Equipment = stocked()
	for i := 1; i <= 5; i++ {
		w.impact(Projectile{Gun: gun, Round: highExplosive, Damage: gun.Damage}, h)
		count := 0
		for _, part := range tank.Components() {
			if *part.Fault {
				count++
			}
		}
		if count != i || tank.HP != 156-11*i || tank.Radio || tank.Engine || tank.Tank || tank.Transmission || tank.Coax {
			t.Fatalf("HE hit %d: unexpected damage %+v, HP %d", i, tank.Equipment, tank.HP)
		}
	}
	if w.Cues.EquipmentDamage || w.Message != "" {
		t.Fatal("enemy faults triggered friendly crew alerts")
	}
	if !tank.Cannon || !tank.Traverse || !tank.Scope || !tank.Left || !tank.Right {
		t.Fatal("missing external faults")
	}
	w.Shoot(tank, tank.Gun())
	if len(w.Shots) != 0 || tank.Reload != 0 {
		t.Fatal("disabled cannon fired")
	}
	w.Shoot(tank, Light)
	if len(w.Shots) != 1 {
		t.Fatal("disabled cannon also blocked coax")
	}
	if w.Sight(tank) >= tank.Spec().Sight || tank.turretRate() >= .21 || w.speedLimit(tank) >= tank.Spec().Field {
		t.Fatal("enemy crew ignored damaged optics, traverse or tracks")
	}
	tank.maintain(w.Tick + 8*60)
	if tank.Scope || tank.Spares != 1 {
		t.Fatal("enemy crew failed to replace periscope")
	}
}

func TestBlastFalloffAndIndirectArmour(t *testing.T) {
	for _, indirect := range []bool{false, true} {
		w := &World{}
		w.spawn(Sherman, 0, 50, false)
		near := w.spawn(Tiger, 0, 2, true)
		far := w.spawn(Tiger, 0, 9, true)
		out := w.spawn(Tiger, 0, 16, true)
		soft := w.spawn(Truck, 2, 0, true)
		gun := Guns[Sherman]
		if indirect {
			gun = carrierMortar
		}
		w.impact(Projectile{Gun: gun, Round: highExplosive, Indirect: indirect, Damage: gun.Damage}, Hit{})
		if near.HP >= far.HP || far.HP >= out.HP || out.HP != 190 || near.HP < 179 || soft.HP > 0 {
			t.Fatalf("indirect %v: HP %d, %d, %d, truck %d", indirect, near.HP, far.HP, out.HP, soft.HP)
		}
		if near.Equipment == stocked() || out.Equipment != stocked() {
			t.Fatal("blast did not respect equipment radius")
		}
	}
}

func TestBuildingRounds(t *testing.T) {
	for _, kind := range []Kind{House, Church, Hangar, Bunker} {
		w := &World{}
		gun := w.spawn(Sherman, 0, 60, false).Gun()
		o := &Object{Kind: kind, HP: 200}
		h := Hit{Object: o}
		w.impact(Projectile{Gun: Heavy, MG: true, Damage: Heavy.Damage}, h)
		if o.HP != 200 {
			t.Fatal("machine gun damaged building")
		}
		w.impact(Projectile{Gun: gun, Damage: gun.Damage}, h)
		if o.HP != 178 {
			t.Fatal("wrong AP damage to building")
		}
		he := Projectile{Gun: gun, Round: highExplosive, Damage: gun.Damage}
		w.impact(he, h)
		if o.HP != 76 {
			t.Fatal("wrong HE damage to building")
		}
		o.Protected = true
		w.impact(he, h)
		if o.HP != 76 {
			t.Fatal("damaged protected building")
		}
	}
}

func TestEnemyFaultsPersist(t *testing.T) {
	w := Mission(tigerLesson, 1)
	i := w.Pilots()
	tank := w.Units[i]
	w.impact(Projectile{Gun: Guns[Sherman], Damage: 68, Round: highExplosive}, Hit{Unit: tank, Pos: tank.Pos})
	loaded := reloadOperation(t, w)
	if tank.Equipment == stocked() || loaded.Units[i].Equipment != tank.Equipment || loaded.Units[i].HP != tank.HP {
		t.Fatal("enemy equipment damage lost on resume")
	}
}

func TestEnemyVehicleFaults(t *testing.T) {
	for _, role := range []string{"HT", "AC", "PZ4", "WESPE"} {
		w := &World{Tick: 1}
		w.spawn(Sherman, 0, -92, false)
		u := w.spawn(enemyType(role), 0, 0, true)
		u.Role, u.Assault = role, V(0, 100)
		speed := w.planMarch(u).Len()
		u.Engine, u.Cannon = true, true
		if speed == 0 || w.planMarch(u).Len() >= speed {
			t.Fatalf("%s march ignored a damaged engine", role)
		}
		if u.indirectBattery() {
			w.fireMortar(u)
		} else {
			w.Shoot(u, u.Gun())
		}
		if len(w.Shots) > 0 || u.Reload > 0 {
			t.Fatalf("%s fired a damaged gun", role)
		}
	}
}

func TestTankCrewShellChoice(t *testing.T) {
	for _, test := range []struct {
		role     string
		nearAlly bool
		want     int
	}{
		{"TIGER", false, armourPiercing},
		{"ART", false, highExplosive},
		{"ART", true, armourPiercing},
	} {
		w := &World{Difficulty: 1}
		observer := w.spawn(Jeep, 40, 0, false)
		tank := w.spawn(Sherman, 0, 0, false)
		target := w.spawn(enemyType(test.role), 0, -85, true)
		target.Role = test.role
		if test.nearAlly {
			observer.Pos = target.Pos.Add(V(10, 0))
		}
		for w.Tick = 1; w.Tick < 180 && len(w.Shots) == 0; w.Tick++ {
			w.tankFire(tank)
		}
		if len(w.Shots) != 1 || w.Shots[0].Round != test.want || w.Shots[0].Damage != tank.Gun().Damage {
			t.Fatalf("target %s, nearby ally %v: wrong shell %+v", test.role, test.nearAlly, w.Shots)
		}
	}
}

func TestDamagedConvoySpeed(t *testing.T) {
	w := Mission(convoyLesson, 1)
	for _, tick := range []int{600, 12000} {
		truck := w.Units[w.Pilots()]
		truck.Engine = false
		w.Tick = tick
		w.convoy()
		from := truck.Pos
		truck.Engine = true
		w.Tick++
		w.convoy()
		if d := truck.Pos.Sub(from).Len(); math.Abs(d-5*.42*DT) > .0001 {
			t.Fatalf("damaged truck moved %f m in one tick", d)
		}
	}
}
