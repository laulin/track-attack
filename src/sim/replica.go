package sim

import (
	"errors"
	"slices"
)

// A replica includes transient effects omitted from disk saves. Marshal on
// the game thread before the next tick mutates the shared world slices.
type Replica struct {
	State    snapshot
	Shooters []int
	Bunkers  []Vec
	Cues     [MaxPlayers]Cues
	Tracers  []Projectile
}

func (w *World) Replica(events []Event, tracers []Projectile) Replica {
	r := Replica{State: w.snapshot(), Tracers: tracers}
	r.State.World.Events = events
	r.State.World.Waypoint = nil
	for _, e := range events {
		r.Shooters = append(r.Shooters, slices.Index(w.Units, e.Shooter))
	}
	for v := range w.seenBunkers {
		r.Bunkers = append(r.Bunkers, v)
	}
	if w.team != nil {
		for i := range w.team {
			r.Cues[i] = w.team[i].cues
			w.team[i].cues = Cues{}
		}
	}
	return r
}

// Rebuild procedural maps only on entry or mission change. Keep local
// render caches and unit identity between authoritative updates.
func (r *Replica) Apply(prev *World, slot int) (*World, error) {
	w := &r.State.World
	b := w.Battle
	invalid := errors.New("invalid LAN state")
	if !w.CanHost() || slot <= 0 || slot >= MaxPlayers || b.Count < 1 || b.Count > 9 || b.Count > len(w.Units) || w.Active < 0 || w.Active >= b.Count || len(w.Events) != len(r.Shooters) {
		return nil, invalid
	}
	for _, u := range w.Units {
		if u == nil || u.Type < 0 || int(u.Type) >= len(Specs) || u.Landing && !u.Infantry() && u.Craft == nil {
			return nil, invalid
		}
	}
	// Control groups are personal shortcuts. Keep each guest's assignments
	// across updates without inheriting the host's saved groups.
	for i, u := range w.Units[:b.Count] {
		u.ControlGroups = 0
		if prev != nil && i < prev.Pilots() && prev.Units[i].VehicleCode() == u.VehicleCode() {
			u.ControlGroups = prev.Units[i].ControlGroups
		}
	}
	if prev == nil {
		var err error
		w, err = restore(r.State)
		if err != nil {
			return nil, err
		}
	} else {
		old := prev.Battle
		if (b.Winter != nil) != (old.Winter != nil) || (b.Assembly == nil) != (old.Assembly == nil) || b.Assembly != nil && (b.Assembly.Winter != b.WinterMission || b.Assembly.validate(b.Number, !b.Assembly.Editing) != "" || b.Field == nil) {
			return nil, invalid
		}
		if b.Mode != old.Mode || b.Number != old.Number || b.WinterMission != old.WinterMission || (b.Plan == nil) != (old.Plan == nil) || (b.Skirmish == nil) != (old.Skirmish == nil) || len(b.Done) != len(old.Done) || len(b.Held) != len(old.Held) || len(b.Logistics.Sites) != len(old.Logistics.Sites) {
			return nil, invalid
		}
		w.atlas, w.seed, w.readyAt = prev.atlas, r.State.Seed, r.State.Ready
		b.operation, b.skirmishSites, b.inherited = old.operation, old.skirmishSites, old.inherited
		b.legacyBunkers, b.legacyRoads = old.legacyBunkers, old.legacyRoads
		if b.Plan != nil {
			b.Plan.effects = old.Plan.effects
		}
		for i, d := range old.Logistics.Sites {
			d.Held = b.Logistics.Sites[i].Held
			b.Logistics.Sites[i] = d
		}
		// Damage only accumulates within an operation. Invalidate the
		// affected tiles without rebuilding the entire visible terrain.
		w.cache = prev.cache
		for id, hp := range b.Damage {
			if before, ok := old.Damage[id]; !ok || before != hp {
				n := id/slotsPerTile - 1
				delete(w.cache, TileID{n % (Width / TileSize), n / (Width / TileSize)})
			}
		}
		for i, v := range w.Units {
			if i < len(prev.Units) {
				u := prev.Units[i]
				if u.Type == v.Type && u.Role == v.Role && u.Enemy == v.Enemy {
					*u = *v
					w.Units[i] = u
				}
			}
		}
		w.trails = prev.trails
		if w.Winter() {
			w.recordTracks()
		}
		w.Waypoint = prev.Waypoint
	}
	w.seenBunkers = map[Vec]bool{}
	for _, v := range r.Bunkers {
		w.seenBunkers[v] = true
	}
	for i, j := range r.Shooters {
		if j >= 0 && j < len(w.Units) {
			w.Events[i].Shooter = w.Units[j]
		} else if w.Events[i].Weapon == QuadHeavy && !w.Events[i].Impact {
			return nil, invalid
		}
	}
	w.TracerEnds = r.Tracers
	w.Cues = r.Cues[slot]
	w.replica = true
	return w, nil
}

// Guest reports whether this world is a local copy of a LAN battle.
func (w *World) Guest() bool { return w.replica }
