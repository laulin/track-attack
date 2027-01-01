package sim

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
)

const snapshotVersion = 6

type snapshot struct {
	Streets, Batteries, Countryside, MappedRoads, Bridges bool
	Version                                               int
	World                                                 World
	Seed                                                  uint32
	Ready                                                 [fireModeCount]int
}

func (w *World) Snapshot() ([]byte, error) {
	if w.Battle == nil {
		return nil, errors.New("no operation in progress")
	}
	data := w.snapshot()
	data.World.Events = nil
	data.World.Cues = Cues{}
	return json.Marshal(data)
}

func (w *World) snapshot() snapshot {
	return snapshot{Bridges: true, MappedRoads: true, Countryside: true, Version: snapshotVersion, Batteries: !w.Battle.legacyBunkers, Streets: !w.Battle.legacyRoads, World: *w, Seed: w.seed, Ready: w.readyAt}
}
func Restore(data []byte) (*World, error) {
	var s snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return restore(s)
}
func restore(s snapshot) (*World, error) {
	w := &s.World
	b := w.Battle
	invalid := errors.New("invalid or incompatible game save")
	if s.Version < 1 || s.Version > snapshotVersion || w.Tick < 0 || w.Lost && w.Won || b == nil || b.Number < 0 || b.Number > len(Normandy.Missions) || b.Start < 0 || b.Start >= len(Entries(b.Number)) || b.Mode != Training && w.Mission != b.Number-1 || w.Difficulty < 0 || w.Difficulty > 2 {
		return nil, invalid
	}
	if s.Version < 4 {
		// Objective 1 was the opening strongpoint. Keep its credit in
		// the new optional slot without revoking an earlier victory.
		migrate := func(n int, done []bool, won bool) []bool {
			if n >= 1 && n <= LastLanding && len(done) == len(Normandy.Missions[n-1].Objectives)-1 {
				done = append(done, done[0])
				done[0] = won
			}
			return done
		}
		for i := range b.History {
			r := &b.History[i]
			r.Achieved = migrate(r.Number, r.Achieved, true)
		}
		b.Done = migrate(b.Number, b.Done, w.Won)
		if b.Number >= 1 && b.Number <= LastLanding {
			b.Held = append(b.Held, 0)
		}
	}
	if s.Version == 1 {
		restoreEnglishLabels(w)
	}
	b.legacyBunkers = !s.Batteries
	winterOperation := b.Mode == Ardennes || b.Mode == ArdennesSingle
	if b.Mode == Training {
		if b.Number != 0 || w.Mission < 0 || w.Mission >= len(Missions) || b.Start != 0 || b.WinterMission != 0 || b.Skirmish != nil || b.Plan != nil || b.Liaison || len(b.History) > 0 {
			return nil, invalid
		}
		roles := trainingRoster(w.Mission)
		if b.Count != len(roles) {
			return nil, invalid
		}
		w.trainingField(roles)
	} else if winterOperation || b.WinterMission != 0 {
		n := b.WinterMission
		if !winterOperation || b.Mode == ArdennesSingle && len(b.History) > 0 || b.Number != 0 || n < 1 || n >= len(winterPlans) || b.Skirmish != nil || b.Plan != nil || b.Start != 0 || len(b.History) >= n {
			return nil, invalid
		}
		if (b.Winter != nil) != (b.Assembly != nil) {
			return nil, invalid
		}
		if f := b.Winter; f != nil {
			if len(f.Roads) > 8 || f.Challenge < 0 || f.Work < 0 || f.Start < 0 || f.CutTicks < 0 || f.Via != (Vec{}) && !ArdennesAtlas().Inside(f.Via) {
				return nil, invalid
			}
			for _, r := range f.Roads {
				if r.Tick < 0 || r.Tick > w.Tick || !ArdennesAtlas().Inside(r.From) || !ArdennesAtlas().Inside(r.To) {
					return nil, invalid
				}
			}
		} else if b.Count != len(strings.Fields(winterPlans[n].roster)) && b.Count != len(winterRoster(n)) {
			return nil, invalid
		}
		if b.EscortSlot < 0 || b.EscortSlot > b.Count || b.EscortSlot > 0 && n != 14 {
			return nil, invalid
		}
		w.winterSetup(n)
	} else if b.Number == 0 {
		if b.Mode != Skirmish || b.Skirmish == nil || b.Start != 0 || b.Count != len(b.Skirmish.Vehicles) {
			return nil, invalid
		}
		b.legacyRoads = !s.Streets
		initial := newSkirmish(*b.Skirmish, w.Difficulty, b.legacyRoads, b.Plan)
		// Rifle teams are appended when a transport unloads. They do
		// not belong to the procedurally generated roster.
		count := len(w.Units)
		for count > 0 && w.Units[count-1] != nil && w.Units[count-1].Role == "RIFLES" {
			count--
		}
		if initial == nil || len(initial.Units) < count {
			return nil, invalid
		}
		// Earlier scenarios predate the appended infantry and transports.
		for _, u := range initial.Units[count:] {
			if !u.Infantry() && !u.Escort {
				return nil, invalid
			}
		}
		w.atlas = initial.atlas
		b.operation = initial.Battle.operation
		b.skirmishSites = initial.Battle.skirmishSites
		if b.Plan != nil {
			b.Plan.effects = initial.Battle.Plan.effects
			if b.legacyRoads || b.Plan.Priority < 0 || b.Plan.Priority >= b.Skirmish.Objectives {
				return nil, invalid
			}
			for i, ticks := range b.Plan.Overrun {
				if ticks < 0 || ticks > 30*60 || i >= b.Skirmish.Objectives && ticks != 0 {
					return nil, invalid
				}
			}
		}
	} else if b.Mode == Skirmish || b.Skirmish != nil || b.Plan != nil {
		return nil, invalid
	}
	if a := b.Assembly; a != nil {
		if a.Winter != b.WinterMission || !winterOperation && (b.Mode != Campaign && b.Mode != Single || b.Number < 1) || b.Field == nil || a.validate(b.Number, !a.Editing) != "" {
			return nil, invalid
		}
		if !winterOperation {
			b.fieldOrders()
		} else if !a.Editing && b.Count != len(a.Roles) {
			return nil, invalid
		}
	}
	if f := b.Field; f != nil {
		if f.Arrived < 0 || f.Required < 0 || f.Required > 2 || f.Serial < 0 || f.Serial > 12 || b.Raids < 0 || b.Raids > 4 || f.Hits < 0 || f.Hits > 3 {
			return nil, invalid
		}
		if r := f.Raid; r != nil {
			if b.Number != 41 || b.Raids >= 4 || r.Mode != Bomb || math.Abs(r.Axis.Len()-1) > .001 || r.Target != w.goal(1) || len(r.Points) > 1 || len(r.Points) == 0 && f.Hits < 3 {
				return nil, invalid
			}
		}
	}
	if (b.Winter != nil && !winterOperation) || (b.Field != nil) != (b.Assembly != nil) {
		return nil, invalid
	}
	if w.Waypoint != nil && !w.Atlas().Inside(*w.Waypoint) {
		return nil, invalid
	}
	if b.Count <= 0 || b.Count > len(w.Units) || w.Active < 0 || w.Active >= b.Count || len(b.Done) != len(b.Op().Objectives) || len(b.Held) != len(b.Done) || b.Damage == nil || w.Fire.Mode < 0 || w.Fire.Mode >= fireModeCount || w.Fire.Fired < 0 || w.Fire.Fired > len(w.Fire.Points) {
		return nil, invalid
	}
	if b.Waves < 0 || b.Waves > 3 || b.Raids < 0 || b.Raids > 4 || b.TimeShift < 0 || b.TimeShift > 36*minute {
		return nil, invalid
	}
	day := days[b.Number]
	if winterOperation {
		day = winterDays[b.WinterMission]
	}
	if b.Round < 0 || b.Round > 2 || b.Count > 9 || b.Day != day || b.Fast < 0 || b.Fast > 16 || b.Liaison && !w.CanTransfer() {
		return nil, invalid
	}
	for _, p := range w.Shots {
		if p.Tracer && !p.MG || p.Round < armourPiercing || p.Round > smoke || p.Speed <= 0 || p.Distance <= 0 || p.Distance >= p.Limit || math.Abs(p.Dir.Len()-1) > .001 {
			return nil, invalid
		}
	}
	for i, v := range b.Reserve {
		if b.Mode != Campaign || (b.Number != 16 && b.Number != 45) || i < 0 || i >= b.Count || !v.valid() {
			return nil, invalid
		}
	}
	missions := w.Atlas().Missions
	next := b.Number
	if b.WinterMission > 0 {
		next = b.WinterMission
	}
	for i := len(b.History) - 1; i >= 0; i-- {
		r := b.History[i]
		// Earlier campaigns played every landing in sequence. New runs
		// move straight from the selected beach to the first inland mission.
		landing := b.Mode == Campaign && next == LastLanding+1 && r.Number <= LastLanding
		if r.Number < 1 || (!landing && r.Number+1 != next) || len(r.Achieved) != len(missions[r.Number-1].Objectives) {
			return nil, invalid
		}
		if r.Crews != ([9]int{}) {
			for _, xp := range r.Crews {
				if xp < recruit || xp > veteran {
					return nil, invalid
				}
			}
		}
		if len(r.Squad) > 0 {
			if b.Mode != Campaign && b.Mode != Ardennes || len(r.Squad) > 9 || r.Active < 0 || r.Active >= len(r.Squad) {
				return nil, invalid
			}
			for _, v := range r.Squad {
				if winterOperation && !v.validFor(winterVehicles) || !winterOperation && !v.valid() {
					return nil, invalid
				}
			}
		}
		next = r.Number
	}
	if w.Won {
		for i, done := range b.Done {
			if b.Required(i) && !done {
				return nil, invalid
			}
		}
	}
	if !b.restoreDepots(s.Version) || !w.validRecovery() {
		return nil, invalid
	}
	b.inherit()
	if b.Mode != Campaign && b.Mode != Single && b.Mode != Sequence && b.Mode != Skirmish && b.Mode != Training && !winterOperation {
		return nil, invalid
	}
	for i, u := range w.Units {
		if u == nil || u.Type < 0 || int(u.Type) >= len(Specs) || !w.Atlas().Inside(u.Pos) {
			return nil, invalid
		}
		if !u.Shells.valid(u.Ammo) {
			return nil, invalid
		}
		if (u.Type == HalfTrack) != (u.Role == "M3" || u.Role == "M16" || u.Role == "M21") || u.Role == "M8" && u.Type != Stuart {
			return nil, invalid
		}
		if i < b.Count && (u.Enemy || u.Infantry() || u.Type != Sherman && u.Type != Stuart && u.Type != HalfTrack && !u.IsJeep()) {
			return nil, invalid
		}
		for _, belt := range u.Belts {
			if belt.Used < 0 || belt.Used > u.BeltCapacity() || belt.TracerPhase < 0 || belt.TracerPhase >= TracerInterval {
				return nil, invalid
			}
		}
		if u.RepairCrew != 0 || u.RepairTicks != 0 {
			if i >= b.Count || !u.IsJeep() || u.RepairCrew < 1 || u.RepairCrew > b.Count || u.RepairTicks <= 0 || u.RepairTicks >= JeepRepairTicks {
				return nil, invalid
			}
		}
		// Older saves can list several control groups. Keep the lowest numbered one.
		u.ControlGroups &= -u.ControlGroups
		if u.Experience == 0 {
			u.Experience = crewExperience(u.Enemy, uint32(b.Number)*37, i)
		}
		// Early Ardennes saves used the German role for all towed AT guns.
		if winterOperation && !u.Enemy && u.Role == "PAK" {
			groups := winterData().missions[b.WinterMission-1].Groups
			if u.Group > 0 && u.Group <= len(groups) && groups[u.Group-1].Side == "A" {
				u.Role = winterRoles[groups[u.Group-1].Type]
			}
		}
		if u.CasemateGun() {
			// Old saves allowed the gun to point anywhere around the hull.
			u.limitStuGGun()
		}
		if u.Experience < recruit || u.Experience > veteran || u.Tactics.Action < hold || u.Tactics.Action > support {
			return nil, invalid
		}
		// Legacy mortar crews used the concrete pillbox chassis.
		if u.Enemy && u.Role == "MORT" && u.Type == Pillbox {
			u.Type = Jeep
			u.HP = min(u.HP, u.Spec().MaxHP)
		}
		// Old saves scheduled reserves by the clock. Preserve any wave
		// already in the field and attach pending ones to their trigger.
		if b.WinterMission == 0 && u.Enemy && u.Arrival > w.Tick && u.Arrival != pendingWave {
			u.Arrival, _ = w.wave(u.Group)
		}
	}
	// Older saves put infantry and paratroopers after the playable crews.
	// Their landing craft disappear with them, including any craft losses.
	w.Units = slices.DeleteFunc(w.Units, func(u *Unit) bool {
		if s.Version >= 4 || u.Enemy || !u.Infantry() {
			return false
		}
		if u.Craft != nil && u.Craft.Sunk && b.LCT > 0 {
			b.LCT--
		}
		return true
	})
	// Saves from the first campaign build have no persistent craft.
	if b.Number >= 1 && b.Number <= 5 && b.Landfall == (Vec{}) {
		w.launchCraft(true)
		for i := 0; i < b.LCT && i < len(w.Units); i++ {
			if c := w.Units[i].Craft; c != nil {
				c.Sunk = true
			}
		}
		w.Until = 0
	}
	for _, c := range b.TroopCraft {
		if b.Number < 1 || b.Number > LastLanding || !Inside(c.Pos) || !Inside(c.Ramp) || math.Abs(c.Dir.Len()-1) > .001 {
			return nil, invalid
		}
	}
	for _, u := range w.Units {
		if a := u.Detail; a != nil {
			if a.CheckUntil < 0 || a.CheckUntil > 0 && (!a.Uncertain || a.Name != "check" || a.CheckUntil-w.Tick > checkDuration) {
				return nil, invalid
			}
			if a.Name != "" {
				if b.Winter == nil || a.Duty != winterParty && a.Duty != passenger || len(a.Stops) > 3 || a.Leg < 0 || a.Leg > 4 || a.Team < 0 || !w.Atlas().Inside(a.Destination) || a.Uncertain && (b.WinterMission != 8 || u.Enemy || u.Role != "M10") {
					return nil, invalid
				}
			}
			if b.Field == nil || a.Cadence != 0 && a.Cadence != 1 && a.Cadence != 5 && a.Cadence != objectiveTicks || a.Duty < assaultTeam || a.Duty > winterParty || a.Duty == winterParty && b.Winter == nil || a.Carrier < 0 || a.Carrier > b.Count || a.Carrier > 0 && (!u.Escaped || a.Duty != passenger) || u.Landing || u.Craft != nil {
				return nil, invalid
			}
			continue
		}
		if u.Role == "RIFLES" {
			if u.Enemy || u.Type != Jeep || u.Group < 1 || u.Group > b.Count || u.Landing || u.Craft != nil {
				return nil, invalid
			}
			continue
		}
		if !winterOperation && !u.Enemy && u.Infantry() {
			if u.Group < 1 || u.Group > len(b.TroopCraft) || u.Craft != nil {
				return nil, invalid
			}
			continue
		}
		if u.Landing && (u.Craft == nil || u.Infantry()) || u.Craft != nil && (!Inside(u.Craft.Pos) || !Inside(u.Craft.Ramp) || u.Craft.Dir.Len() < .999 || u.Craft.Dir.Len() > 1.001) {
			return nil, invalid
		}
	}
	// The previous aviation button shared the training 105 mm slot.
	// Keep an in-progress legacy barrage on its original impact schedule.
	if b.Calls[Barrage] != Unlimited {
		if b.FireNames[Concentrated] == "Tir naval" {
			s.Ready[Naval], s.Ready[Concentrated] = s.Ready[Concentrated], 0
		}
		if b.FireNames[Barrage] == "Aviation" {
			for m := Strafe; m <= Bomb; m++ {
				s.Ready[m] = s.Ready[Barrage]
			}
			s.Ready[Barrage] = 0
		}
		mortars := b.FireNames[Mortars] != ""
		b.setSupport()
		if mortars {
			b.FireNames[Mortars], b.Calls[Mortars] = Mortars.Profile().Name, Unlimited
		}
	}
	if w.HasAircraft() {
		for m := Strafe; m <= Bomb; m++ {
			if b.Calls[m] < 0 || b.Calls[m] > airLoad[m] || s.Ready[m] != s.Ready[Strafe] {
				return nil, invalid
			}
		}
	}
	if w.RefuelUntil != 0 && (!w.HasAircraft() || w.RefuelUntil <= w.Tick || w.RefuelUntil != s.Ready[Strafe]) {
		return nil, invalid
	}
	if r := w.Flight; r != nil {
		if !w.HasAircraft() || !r.Mode.Aircraft() || len(r.Points) != r.Mode.Profile().Count || math.Abs(r.Axis.Len()-1) > .001 || !w.Atlas().Inside(r.Target) {
			return nil, invalid
		}
	}
	if w.Fire.Active() && w.Fire.Mode.Aircraft() && (w.Flight == nil || w.Flight.Mode != w.Fire.Mode || w.Flight.Start != w.Fire.Start || !slices.Equal(w.Flight.Points, w.Fire.Points)) {
		return nil, invalid
	}
	newRoads := !s.MappedRoads && b.Skirmish == nil
	if !s.Bridges || !s.Streets || newRoads || !s.Countryside && b.Skirmish == nil {
		// A new street frontage or farm may occupy a saved vehicle position.
		for _, u := range w.Units {
			if u.HP <= 0 || u.Escaped || u.Landing || w.Passable(u.Pos, u) {
				continue
			}
			// Former crossings allowed vehicles to stop in the water beside a bridge.
			offDeck := !s.Bridges && w.Atlas().river(u.Pos, 0) && !w.Road(u.Pos)
			if offDeck || !s.Streets || newRoads && !u.Enemy {
				w.place(u, u.Pos)
				continue
			}
			if s.Countryside || b.Skirmish != nil {
				continue
			}
			// Existing emplacements may intentionally overlap other scenery.
			for o := range w.Near(u.Pos, u.Pos, Radius) {
				if o.Rural != 0 && o.Blocks(u.Pos, Radius) {
					w.place(u, u.Pos)
					break
				}
			}
		}
	}
	w.initCamps()
	if b.WinterMission == 2 {
		w.prepareKrinkelt()
	}
	if newRoads || !s.Bridges {
		// Old waypoints may now lead through buildings or across open water.
		for _, u := range w.Units[:w.Pilots()] {
			if u.HP > 0 && !u.Landing && !u.Escaped && len(u.Path) > 0 {
				u.Path = w.path(u, u.Goal)
				u.Wait = 0
			}
		}
	}
	// Older M13 saves point to the Panther approach instead of the village.
	if b.Liaison || b.Number == 13 && b.Next() == 1 ||
		s.Version < 4 && b.Number >= 1 && b.Number <= LastLanding {
		w.Flag = w.Target()
	}
	w.seed, w.readyAt = s.Seed, s.Ready
	return w, nil
}

// Earlier saves used display text for modes, weather, and some vehicle labels.
func restoreEnglishLabels(w *World) {
	// Do not replay a transient notification in the old language.
	w.Message, w.Until = "", 0
	b := w.Battle
	if b.Mode == "campagne" {
		b.Mode = Campaign
	}
	if b.Mode == "escarmouche" {
		b.Mode = Skirmish
	}
	if c := b.Skirmish; c != nil {
		switch c.Kind {
		case "Percée":
			c.Kind = Breakthrough
		case "Défense mobile":
			c.Kind = Defence
		}
		switch c.Weather {
		case "Clair":
			c.Weather = Clear
		case "Pluie":
			c.Weather = Rain
		case "Brouillard":
			c.Weather = Fog
		case "Tempête":
			c.Weather = Storm
		}
	}
	for _, m := range []FireMode{Mortars, Strafe, Rockets, Bomb} {
		if b.FireNames[m] != "" {
			b.FireNames[m] = m.Profile().Name
		}
	}
	labels := map[string]string{
		"Automitrailleuse":    "Armored car",
		"Tigre I":             "Tiger I",
		"Semi-chenillé":       "Half-track",
		"Camion":              "Truck",
		"Mortier":             "Mortar",
		"Nid de mitrailleuse": "Machine gun nest",
		"Casemate":            "Pillbox",
	}
	update := func(wrecks []Wreck) {
		for i, wreck := range wrecks {
			if name, ok := labels[wreck.Label]; ok {
				wrecks[i].Label = name
			}
		}
	}
	update(b.Replaced)
	for _, result := range b.History {
		update(result.Wrecks)
	}
}
