package sim

import (
	"fmt"
	"slices"
)

// These overrides belong to newly issued operations. Old battles keep their
// objective numbering and original victory checks until the next handover.
type fieldBrief struct {
	task                int
	order, hint, defeat string
}

var fieldBriefs = map[int]fieldBrief{
	7:  {1, "Cover the withdrawal of two trucks and fall back to Les Buissons", "Keep the road clear until two trucks escape.", "Too few trucks survive or Les Buissons falls."},
	8:  {0, "Cover two rifle teams into Pointe du Hoc", "Use {area} for mortar support. Smoke screens the crossing.", "Fewer than two assault teams survive."},
	11: {0, "Evacuate two groups of the 101st to Carentan by M3", "Stop within 15 m and use {passengers} to load or unload.", "Two groups can no longer reach Carentan or the town falls."},
	12: {3, "Return the stranded crew to Amaye by M3", "Stop within 15 m and use {passengers} to load or unload.", platoonLost},
	14: {0, "Locate and silence Azeville and its mobile mortar", "Watch for mortar flashes along the battery flank.", platoonLost},
	15: {1, "Escort two supply trucks into Barneville", "Meet the trucks on the approach and clear their route.", "Fewer than two trucks survive."},
	20: {0, "Support two infantry teams onto Hill 122", "Suppress the defenders or screen the advance with smoke.", "Fewer than two assault teams survive."},
	26: {1, "Link up with the flanking platoon at Le Mesnil-Frémentel", "Keep at least one allied tank on the move.", "The flanking platoon is lost."},
	28: {1, "Open the Saint-Gilles route for two following trucks", "Break the roadblock or clear a detour for the column.", "Fewer than two trucks survive."},
	32: {2, "Report the summit patrol and return a scout to the trail", "Bring a Jeep or armored car to the summit, then return.", "All scouts are lost."},
	34: {2, "Deliver two loads of ammunition to Hill 314", "Cover the trucks for five seconds while they unload.", "Insufficient supplies reach Hill 314 or the hill falls."},
	41: {1, "Repel four raids and get a truck across the bridge", "Lead incoming aircraft with the Quad .50 before bomb release.", "The bridge or the entire convoy is lost."},
}

func FieldHint(n int) string {
	return fieldBriefs[n].hint
}
func (b *Battle) fieldOrders() {
	info, ok := fieldBriefs[b.Number]
	op := Normandy.Missions[b.Number-1]
	op.Allies = deploymentList(*b, Issue(b.Number).Standard)
	b.operation = &op
	if !ok {
		return
	}
	op.Objectives = slices.Clone(op.Objectives)
	op.Objectives[info.task].Text = info.order
	op.Defeat = info.defeat
	if b.Number == 32 {
		op.Objectives[1].Text = "Observe the summit patrol with a scout"
		op.Victory = info.order
		op.Objectives[2].XY = op.Objectives[0].XY
	}
	if b.Number == 41 {
		op.Victory = info.order
	}
	if b.Number == 11 {
		op.Objectives[2].Text = "Bring all three groups back to Carentan"
		op.Objectives[2].XY = op.Objectives[0].XY
	}
}

type FrontActivity struct {
	SpareBonus                     bool
	Delivered                      int // optional supply loads
	Arrived, Required, Released    int
	Drop                           Vec
	NextRadio, NextTraffic, Serial int
	LastStop, DeliverySite         Vec
	TrafficSites                   []Vec
	LastTraffic                    int
	Raid                           *AirRun
	Hits, Repulsed                 int
	Observed                       [9]bool
}

type fieldDuty int

const (
	assaultTeam fieldDuty = iota + 1
	passenger
	supply
	flank
	patrol
	courier
	mobileMortar
	summitPatrol
	winterParty
)

type detachment struct {
	CheckUntil                                                  int    `json:",omitempty"`
	Name                                                        string `json:",omitempty"`
	Stops                                                       []Vec  `json:",omitempty"`
	Towed, Cleared, Uncertain, Infiltrator, Disabled, Surrender bool   `json:",omitempty"`
	Leg                                                         int    `json:",omitempty"`
	Duty                                                        fieldDuty
	Destination, Origin                                         Vec
	Team, Cadence                                               int
	Route                                                       []Vec
	Ready, Retry, Carrier, Hold, Start                          int
	Finished, Blocked                                           bool
}

func (u *Unit) FieldLabel() string {
	a := u.Detail
	if a == nil {
		return ""
	}
	if a.Name != "" {
		return u.winterLabel()
	}
	if a.Finished {
		if a.Duty == courier || a.Duty == supply {
			return "Delivered"
		}
		return ""
	}
	if a.Blocked {
		return "Pinned"
	}
	switch a.Duty {
	case passenger:
		if a.Team > 0 && a.Team <= 3 {
			return []string{"Pickup A", "Pickup B", "Pickup C"}[a.Team-1]
		}
		return "Pickup"
	case assaultTeam:
		return "Assault"
	case supply:
		return "Convoy"
	case flank:
		return "Flank"
	case patrol:
		return "Patrol"
	case courier:
		return "Supply"
	}
	return ""
}
func (w *World) fieldGoal(i int) (bool, bool) {
	b := w.Battle
	f := b.Field
	if f == nil {
		return false, false
	}
	switch b.Number*10 + i {
	case 71:
		return f.Arrived >= 2 && w.allies(w.goal(i), 58, "") > 0 && w.enemyCount("PZ4", true) >= 6, true
	case 80, 110, 151, 200, 281, 342:
		return f.Arrived >= 2, true
	case 112:
		return f.Arrived >= 3, true
	case 123:
		return f.Arrived > 0, true
	case 140:
		return w.targetsDestroyed(destructionTargets[140]) && w.groupDown(-700), true
	case 261:
		return f.Arrived > 0 && w.allies(w.goal(i), 100, "") > 0, true
	case 321, 322:
		for slot, u := range w.Units[:b.Count] {
			if f.Observed[slot] && w.present(u) && (u.IsJeep() || u.Role == "AC") && (i == 1 || u.Pos.Sub(w.goal(0)).Len() <= 100) {
				return true, true
			}
		}
		return false, true
	case 411:
		return b.Raids == 4 && b.BridgeHP > 0 && f.Arrived > 0, true
	}
	return false, false
}

// A scout must see the patrol, or inspect the summit after it has been
// cleared. A second scout can recover a lost report by going up again.
func (w *World) observeSummit() {
	b := w.Battle
	f := b.Field
	live := false
	for i, u := range w.Units[:b.Count] {
		if !w.present(u) || (!u.IsJeep() && u.Role != "AC") {
			f.Observed[i] = false
			continue
		}
		live = true
		distance := u.Pos.Sub(w.goal(1)).Len()
		if !b.Done[0] || f.Observed[i] || distance > 145 {
			continue
		}
		seen, clear := false, true
		for _, e := range w.Units[b.Count:] {
			if e.Detail == nil || e.Detail.Duty != summitPatrol || !w.present(e) {
				continue
			}
			clear = false
			if w.Visible(u, e) {
				seen = true
				break
			}
		}
		if seen || clear && distance <= 45 {
			f.Observed[i] = true
			w.fieldRadio("Report ready · Return the scout to the trail", u.Pos)
		}
	}
	if !live {
		w.fail(b.Op().Defeat)
	}
}

func (w *World) fieldDispatch() string {
	b := w.Battle
	f := b.Field
	if f == nil || w.Won || w.Lost {
		return ""
	}
	if b.Number == 32 && b.Done[1] && !b.Done[2] {
		for i, seen := range f.Observed {
			if seen {
				return fmt.Sprintf("Return scout #%d to the trail", i+1)
			}
		}
		return "Send another scout to the summit"
	}
	if b.Number == 41 && b.Done[0] && !b.Done[1] {
		return fmt.Sprintf("Air raid %d/4 · Bridge %d HP · %d / 1", b.Raids, max(b.BridgeHP, 0), f.Arrived)
	}
	info, ok := fieldBriefs[b.Number]
	if !ok || b.Done[info.task] || f.Required == 0 || b.Number == 12 && (!b.Done[0] || !w.HasPassengers(w.Active)) {
		return ""
	}
	if info.task > 0 && b.Number != 12 && !b.Done[info.task-1] {
		return ""
	}
	if b.Number == 11 || b.Number == 12 {
		for _, u := range w.Units {
			if a := u.Detail; a != nil && a.Duty == passenger && a.Carrier == w.Active+1 {
				return u.FieldLabel() + " · Passengers aboard · " + info.hint
			}
		}
	}
	if b.Number == 11 && w.Player().Role == "M3" {
		return fmt.Sprintf("M3 empty · %s · %d / %d", info.hint, f.Arrived, f.Required)
	}
	return fmt.Sprintf("%s · %d / %d", info.hint, f.Arrived, f.Required)
}
