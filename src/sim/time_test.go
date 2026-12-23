package sim

import "testing"

func speedTestWorld() *World {
	w := Deploy(7, 1, Single, 0, nil)
	w.Battle.Count, w.Battle.Fast = 1, 16
	w.Units = w.Units[:1]
	w.Player().Pos = V(25148, 7639)
	return w
}

func TestGunfireResetsSpeed(t *testing.T) {
	w := speedTestWorld()
	w.Step(Input{Fire: true})
	if w.TimeScale() != 1 || w.Player().Reload == 0 {
		t.Fatal("player shot did not interrupt accelerated time")
	}
	w.Battle.Fast = 8
	w.Step(Input{Fire: true})
	if w.TimeScale() != 8 {
		t.Fatal("holding the trigger while reloading interrupted time")
	}

	ally := w.spawn(Sherman, 25168, 7639, false)
	w.Battle.Count++
	w.Shoot(ally, Light)
	if w.TimeScale() != 1 {
		t.Fatal("allied machine gun did not interrupt accelerated time")
	}
	enemy := w.spawn(PanzerIV, 25248, 7639, true)
	w.Battle.Fast = 4
	w.Shoot(enemy, enemy.Gun())
	if w.TimeScale() != 1 || enemy.Seen {
		t.Fatal("enemy fire should reset time without revealing the shooter")
	}
}

func TestNewContactResetsSpeed(t *testing.T) {
	w := speedTestWorld()
	enemy := w.spawn(Truck, 25168, 7639, true)
	w.Step(Input{})
	if !enemy.Seen || enemy.ProximityOnly || w.TimeScale() != 1 {
		t.Fatal("first sighting did not interrupt accelerated time")
	}
	w.Battle.Fast = 16
	for range 10 {
		w.Step(Input{})
	}
	if !enemy.Seen || w.TimeScale() != 16 {
		t.Fatal("an existing contact prevented manual acceleration")
	}
	enemy.Escaped = true
	w.observe(Main)
	if enemy.Seen || w.TimeScale() != 16 {
		t.Fatal("losing sight of the enemy interrupted time")
	}
	enemy.Escaped = false
	w.Battle.Smoke, w.Battle.SmokeUntil = enemy.Pos, w.Tick+60
	w.observe(Main)
	if !enemy.ProximityOnly || w.TimeScale() != 1 {
		t.Fatal("reacquiring a contact through smoke did not reset time")
	}
}

func TestIndirectFireResetsSpeed(t *testing.T) {
	w := speedTestWorld()
	team := w.spawn(enemyType("MORT"), 25248, 7639, true)
	team.Role = "MORT"
	w.fireMortar(team)
	if w.TimeScale() != 1 || len(w.Shots) != 1 {
		t.Fatal("mortar fire should reset time while the shell is still in flight")
	}
	w.Battle.Fast = 8
	w.Fire = FireOrder{Mode: LightArtillery, Start: w.Tick, Points: []Vec{team.Pos}}
	w.bombard()
	if w.TimeScale() != 1 {
		t.Fatal("off-map artillery did not reset time on impact")
	}
}

func TestBunkerContactResetsSpeedOnce(t *testing.T) {
	w := speedTestWorld()
	w.add(Bunker, 25168, 7639, 6, 6)
	w.observe(Main)
	if w.TimeScale() != 1 {
		t.Fatal("new bunker contact did not reset time")
	}
	w.Battle.Fast = 2
	w.observe(Main)
	if w.TimeScale() != 2 {
		t.Fatal("unchanged bunker contact reset time twice")
	}
}

func TestSightContactResetsSpeedWithoutSharing(t *testing.T) {
	w := speedTestWorld()
	enemy := w.spawn(PanzerIV, 25248, 7639, true)
	enemy.Encounter, enemy.Reload = tankAmbush, 30
	in := Input{View: Glasses, Sight: &Sight{Yaw: V(1, 0).Heading(), Pitch: -.02}}
	w.Step(in)
	if w.TimeScale() != 1 || enemy.Seen || enemy.Reported {
		t.Fatal("a distant sighting should slow time without revealing the ambush to the platoon")
	}
	w.Battle.Fast = 4
	for range 10 {
		w.Step(in)
	}
	if w.TimeScale() != 4 {
		t.Fatal("keeping the same contact in the sight reset time twice")
	}
}
