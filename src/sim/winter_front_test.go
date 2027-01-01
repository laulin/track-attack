package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"testing"
)

func winterTest(n int) *World { return PrepareArdennes(n, 1, Ardennes, nil).DeployDraft() }
func partyMembers(w *World, name string) []*Unit {
	var group []*Unit
	for _, u := range w.Units {
		if u.Detail != nil && u.Detail.Name == name {
			group = append(group, u)
		}
	}
	return group
}

func TestWinterAssemblyAndTransfers(t *testing.T) {
	draft := PrepareArdennes(1, 1, Ardennes, nil)
	for n := 1; n <= 38; n++ {
		t.Run(fmt.Sprintf("A%02d", n), func(t *testing.T) {
			if draft == nil || draft.Battle.WinterMission != n || !draft.Battle.Assembly.Editing {
				t.Fatal("missing handover")
			}
			a := draft.Battle.Assembly
			m := draft.Atlas().FieldOpening(n)
			if m.Start == (Vec{}) || m.Target == (Vec{}) || m.Operation.Victory != draft.Battle.Op().Victory {
				t.Fatal("opening")
			}
			a.Resize(0, 9)
			a.Lead = 8
			if issue := a.Check(0); issue != "" {
				t.Fatal(issue)
			}
			w := reloadOperation(t, draft).DeployDraft()
			if w.Pilots() != 9 || w.Active != 8 || !slices.Equal(w.SquadRoster(), a.Roles) {
				t.Fatal("roster")
			}
			for range 60 {
				w.Step(Input{})
			}
			w = reloadOperation(t, w)
			if !slices.Equal(w.Restart().SquadRoster(), a.Roles) {
				t.Fatal("restart")
			}
			for i := range w.Battle.Done {
				w.Battle.Done[i] = true
			}
			if n == 26 {
				w.Battle.BridgeHP = 300
			}
			w.Won = true
			if w.CanContinueCampaign() {
				if w.TravelTarget().Sub(w.Player().Pos).Len() > RendezvousRadius && len(w.TransferRoute()) == 0 {
					t.Error("road missing")
				}
				w.Transfer()
				w = reloadOperation(t, w)
				if !w.Battle.Liaison {
					t.Fatal("transfer lost")
				}
			}
			draft = w.Advance()
		})
		if draft == nil && n < 38 {
			t.Fatal(n)
		}
	}
	if draft != nil {
		t.Fatal("past Dasburg")
	}
}
func TestWinterSpecialists(t *testing.T) {
	for _, n := range []int{2, 9, 14, 28, 36} {
		w := PrepareArdennes(n, 1, ArdennesSingle, nil)
		w.Battle.Assembly.Roles = []string{"M4", "M3"}
		if w.DeployDraft() != nil {
			t.Fatal(n)
		}
		w = reloadOperation(t, w)
		w.Battle.Assembly.Reset(0)
		if w.DeployDraft() == nil {
			t.Fatal(n)
		}
	}
	w := winterTest(2)
	w.Player().Experience = veteran
	w.Won = true
	if w.Advance().Battle.Assembly.Experience[0] != veteran {
		t.Fatal("crew lost")
	}
	w = w.Advance().DeployDraft()
	w.Won = true
	if w.Advance().Battle.Assembly.Experience[0] == veteran {
		t.Fatal("veteran crossed commands")
	}
}

func TestWinterSalm(t *testing.T) {
	w := winterTest(10)
	for _, u := range w.Units {
		if u.Enemy {
			u.HP = 0
		}
	}
	trucks := partyMembers(w, "salm")
	trucks[0].Engine = true
	start := trucks[0].Pos
	for range 30 {
		w.Tick += 15
		w.winterStep()
		w.march()
	}
	if !trucks[0].Detail.Disabled || trucks[0].Pos != start {
		t.Fatal("stalled truck")
	}
	w.IssueWinterOrder()
	if !w.Battle.Winter.Recall || w.Won {
		t.Fatal("recall")
	}
	saved := false
	for w.Tick < minute*15 {
		w.Tick++
		w.march()
		if w.Tick%15 != 0 {
			continue
		}
		w.winterStep()
		w.evaluateWinter()
		if w.Lost {
			t.Fatal(w.Battle.Reason)
		}
		count := w.tally("salm").Arrived
		if count >= 4 && !saved {
			w = reloadOperation(t, w)
			saved = true
			if w.tally("salm").Arrived != count {
				t.Fatal("lost passage on reload")
			}
		}
		if count == 12 {
			break
		}
	}
	if !saved || w.tally("salm").Arrived != 12 || w.Won {
		t.Fatal(w.CrossingStatus())
	}
	w.IssueWinterOrder()
	if w.Won {
		t.Fatal("demolition without tank")
	}
	deck := winterDeck(10)
	w.Player().Pos = salmExit
	w.Units[1].Pos = deck
	w.IssueWinterOrder()
	if w.Won || w.Battle.BridgeHP == 0 {
		t.Fatal("occupied deck")
	}
	w.Units[1].Pos = salmExit
	w.IssueWinterOrder()
	if w.Won {
		t.Fatal("no warning")
	}
	w.IssueWinterOrder()
	if !w.Won || w.Passable(deck, w.Player()) || !w.Result().Relief.Recovery {
		t.Fatal("demolition", w.Message)
	}
	w = reloadOperation(t, w)
	if w.Passable(deck, w.Player()) || !w.Advance().Battle.Winter.Recovery {
		t.Fatal("closure or aid lost")
	}
}
func TestWinterCasualtiesAndClosure(t *testing.T) {
	w := winterTest(10)
	for _, u := range partyMembers(w, "salm")[:3] {
		u.HP = 0
	}
	w.evaluateWinter()
	if !w.Lost {
		t.Fatal("cannot deliver ten")
	}
	w = winterTest(5)
	w.Battle.BridgeHP = 0
	if w.Passable(winterDeck(5), w.Player()) || !w.Passable(XY{17764, 19255}.Pos(), w.Player()) {
		t.Fatal("wrong Stavelot crossing")
	}
	w = winterTest(26)
	if w.Passable(winterDeck(26), w.Player()) {
		t.Fatal("bridge already open")
	}
	w.Player().Pos = winterDeck(26).Add(V(0, 60))
	for _, u := range w.Units {
		if u.Enemy {
			u.HP = 0
		}
	}
	for range 45 * 4 {
		w.evaluateWinter()
	}
	if !w.Passable(winterDeck(26), w.Player()) || w.Battle.Done[0] {
		t.Fatal("repairs alone cannot deliver the column")
	}
}

func TestWinterCheckpoint(t *testing.T) {
	w := winterTest(8)
	crew := w.Player()
	for _, u := range w.Units {
		if u.Enemy {
			u.HP = 0
		}
	}
	suspects := partyMembers(w, "check")
	if len(suspects) != 7 {
		t.Fatal(len(suspects))
	}
	for _, u := range suspects {
		if !u.Uncertain() || u.Enemy || u.Label() != "Unidentified" || w.Visible(crew, u) {
			t.Fatal("leak")
		}
	}
	if c, _ := w.nearestContact(crew); c != nil {
		t.Fatal("automatic targeting")
	}
	// Only the first M10 is in view. It must brake, wait for the
	// radio exchange and continue after a save made during the call.
	lead := suspects[5]
	for range 60 {
		w.Step(Input{})
	}
	if !lead.Moving || !w.CheckpointContact(crew, lead, Main) || math.Abs(Delta(lead.Pos.Sub(crew.Pos).Heading(), crew.Yaw)) > .5 {
		t.Fatal("first vehicle missing from the viewing port")
	}
	at := lead.Pos
	w.IssueWinterOrder()
	if !lead.Checking() || lead.Moving || !w.Cues.Radio {
		t.Fatal("no immediate halt or radio call")
	}
	until := lead.Detail.CheckUntil
	for range 30 {
		w.Step(Input{})
	}
	w.IssueWinterOrder()
	if lead.Detail.CheckUntil != until || lead.Pos != at {
		t.Fatal("repeating the order reset the timer or moved the column")
	}
	w = reloadOperation(t, w)
	suspects = partyMembers(w, "check")
	lead = suspects[5]
	for w.Tick < until {
		w.Step(Input{})
	}
	if lead.Uncertain() || lead.Enemy || !lead.Moving || lead.Role != "M10" {
		t.Fatal("friendly reply did not release the M10")
	}
	for _, u := range suspects {
		if u != lead && (!u.Uncertain() || u.Checking()) {
			t.Fatal("challenge revealed a later vehicle beyond sight")
		}
	}

	// The next vehicle runs the checkpoint instead of obeying the halt.
	for w.Tick < 24*60 {
		w.Step(Input{})
	}
	fake := suspects[0]
	at = fake.Pos
	w.IssueWinterOrder()
	if !fake.Checking() || !fake.Moving || w.Attack([]int{0}, fake) {
		t.Fatal("pending contact")
	}
	for fake.Checking() && w.Tick < 28*60 {
		w.Step(Input{})
	}
	if !fake.Enemy || !fake.Seen || fake.Role != "ERSATZ" || fake.Pos == at || !w.Attack([]int{0}, fake) {
		t.Fatal("infiltrator should be moving, identified and targetable")
	}
}

func TestCheckpointBinoculars(t *testing.T) {
	w := winterTest(8)
	v := w.Player()
	v.Radio = true
	suspects := partyMembers(w, "check")
	w.IssueWinterOrder()
	if suspects[5].Checking() {
		t.Fatal("broken radio issued an order")
	}
	u := suspects[0]
	u.Pos = v.Pos.Add(Forward(v.Yaw).Mul(30))
	d := u.Pos.Sub(v.Pos)
	s := Sight{Yaw: d.Heading(), Pitch: math.Atan2(1.5-v.EyeHeight(Glasses), d.Len())}
	w.inspectColumn(Input{View: Glasses, Sight: &Sight{Yaw: s.Yaw, Pitch: .5}})
	if !u.Uncertain() {
		t.Fatal("looking at the sky identified a vehicle")
	}
	w.Battle.Smoke, w.Battle.SmokeUntil = u.Pos, 60
	w.inspectColumn(Input{View: Glasses, Sight: &s})
	if !u.Uncertain() {
		t.Fatal("identified through smoke")
	}
	w.Battle.SmokeUntil = 0
	w.inspectColumn(Input{View: Glasses, Sight: &s})
	if !u.Enemy || !u.Seen || !suspects[1].Uncertain() {
		t.Fatal("binoculars should identify one silhouette without a radio")
	}
}

func TestCheckpointLateWarning(t *testing.T) {
	w := winterTest(8)
	u := partyMembers(w, "check")[0]
	u.Pos = w.goal(0).Add(V(-105, 0))
	w.winterStep()
	if !u.Checking() || u.Enemy || u.Seen {
		t.Fatal("missing last warning")
	}
	w.Tick = u.Detail.CheckUntil
	w.winterStep()
	if !u.Enemy || u.Reload == 0 {
		t.Fatal("gun opened fire without a reaction window")
	}
}

func TestWinterHoganGuideAndTransport(t *testing.T) {
	d := PrepareArdennes(14, 1, Ardennes, nil)
	d.Battle.Assembly.Roles = append(d.Battle.Assembly.Roles, "M3")
	w := d.DeployDraft()
	jeep := w.Units[2]
	jeep.Pos = w.goal(0)
	w.evaluateWinter()
	jeep.Pos = jeep.Pos.Add(V(-80, 0))
	w.winterStep()
	if !w.Battle.Winter.Alternate {
		t.Fatal("Hotton")
	}
	jeep.HP = 0
	w.evaluateWinter()
	w.winterStep()
	group := partyMembers(w, "hogan")
	if w.Lost || group[0].Moving {
		t.Fatal("wait for another guide")
	}
	w.Units[3].Pos = group[0].Pos
	w.winterStep()
	if !group[0].Moving {
		t.Fatal("relief Jeep")
	}
	w.Active = 5
	w.Player().Pos = group[0].Pos
	w.TogglePassengers()
	w = reloadOperation(t, w)
	if !w.HasPassengers(5) {
		t.Fatal("transport")
	}
	w.Player().Pos = w.goal(1)
	w.TogglePassengers()
	if w.tally("hogan").Arrived != 1 {
		t.Fatal("drop")
	}
	for _, u := range partyMembers(w, "hogan")[1:6] {
		u.Detail.Finished = true
	}
	w.evaluateWinter()
	if !w.Won {
		t.Fatal("six groups")
	}
}

func TestWinterNovilleReplica(t *testing.T) {
	w := winterTest(22)
	w.Join(1)
	w.Units[0].Pos = w.goal(0)
	w.evaluateWinter()
	w.winterStep()
	party := partyMembers(w, "foy")
	party[2].HP = 0
	data, err := json.Marshal(w.Replica(nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	var r Replica
	if err = json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	replica, err := r.Apply(nil, 1)
	if err != nil || replica.tally("foy") != w.tally("foy") || replica.Battle.Winter != nil && !replica.Battle.Winter.Released {
		t.Fatal("replication", err)
	}
	for _, u := range party {
		if u.Infantry() && u.HP > 0 {
			u.Detail.Finished = true
		}
	}
	w.Units[0].Pos = w.goal(1)
	w.evaluateWinter()
	if w.Won {
		t.Fatal("only one vehicle")
	}
	w.Units[1].Pos = w.goal(1)
	w.evaluateWinter()
	if !w.Won {
		t.Fatal("withdrawal should not require clearing Noville")
	}
}

func TestWinterDatedRelief(t *testing.T) {
	w := winterTest(23)
	for _, u := range partyMembers(w, "supply") {
		u.HP = 0
	}
	partyMembers(w, "radio")[0].Detail.Finished = true
	w.evaluateWinter()
	if !w.Won || w.Result().Relief.Supply || !w.Result().Relief.Radio {
		t.Fatal("alternative rescue")
	}
	next := reloadOperation(t, w.Advance())
	if !next.Battle.Winter.Alert || next.Battle.Winter.Recovery {
		t.Fatal("wrong reward")
	}
	w = winterTest(25)
	w.Won = true
	history := []Result{w.Result(), {Number: 26, Day: 1222}, {Number: 27, Day: 1223}}
	for _, n := range []int{26, 27, 28, 31, 32} {
		b := Battle{WinterMission: n, Day: winterDays[n], History: history}
		if b.winterAid().Recovery != (n == 28 || n == 31) {
			t.Fatal(n)
		}
	}
}

// Simulate the road legs without combat. Move only player crews to the
// order markers. All allied cargo has to drive or walk the actual route.
func TestWinterColumnRoutes(t *testing.T) {
	for _, n := range []int{4, 7, 8, 9, 11, 13, 14, 15, 16, 18, 19, 20, 21, 22, 23, 26, 27, 29, 31, 32, 33, 35, 36, 37} {
		t.Run(fmt.Sprintf("A%02d", n), func(t *testing.T) {
			d := PrepareArdennes(n, 1, Ardennes, nil)
			d.Battle.Assembly.Resize(0, 9)
			w := d.DeployDraft()
			b := w.Battle
			for _, u := range w.Units {
				if u.Enemy || u.Uncertain() && u.Detail.Infiltrator {
					u.HP = 0
				}
			}
			for w.Tick = 15; w.Tick < minute*30 && !w.Won && !w.Lost; {
				focus := w.goal(b.Next())
				w.Units[0].Pos = focus.Add(V(25, 0))
				w.Units[1].Pos = focus.Add(V(25, 10))
				switch n {
				case 14:
					if !b.Done[0] {
						w.Units[2].Pos = w.goal(0)
					} else if b.Winter.Via == (Vec{}) {
						w.Units[2].Pos = w.goal(0).Add(V(-85, 0))
					} else if tail := w.ColumnTail(); tail != nil {
						w.Units[2].Pos = tail.Pos
					}
				case 23:
					w.Units[0].Pos = w.goal(1)
				case 26:
					if !b.Done[0] {
						w.Units[0].Pos = focus.Add(V(55, 0))
						w.Units[1].Pos = focus.Add(V(55, 12))
					}
				case 36:
					w.Units[4].Pos = focus.Add(V(30, 20))
				}
				w.winterStep()
				for range 15 {
					w.march()
					w.Tick++
				}
				w.evaluateWinter()
			}
			if !w.Won || w.Lost {
				for _, u := range w.Units {
					if a := u.Detail; a != nil && !a.Finished && w.present(u) {
						t.Log(a.Name, u.Pos, a.Destination, len(a.Route), a.Blocked)
					}
				}
				t.Fatal(w.Dispatch(), b.Done, b.Reason)
			}
		})
	}
}

func TestWinterQueueAndTow(t *testing.T) {
	w := winterTest(10)
	lead := partyMembers(w, "salm")[0]
	lead.Pos = salmGate
	lead.Detail.Leg = 1
	lead.Detail.Destination = winterDeck(10)
	lead.Detail.Stops = []Vec{salmExit}
	w.Player().Pos = salmExit
	if w.releaseParty(lead) {
		t.Fatal("truck entered with a blocked exit")
	}
	w.Player().Pos = salmExit.Add(V(-80, 15))
	if !w.releaseParty(lead) {
		t.Fatal("controller failed to release a clear deck")
	}
	lead.Pos = winterDeck(10)
	lead.Engine = true
	for range 64 {
		w.Tick += objectiveTicks
		w.marchParty(lead)
	}
	if !lead.Detail.Towed || lead.Detail.Disabled || !w.deckBusy() {
		t.Fatal("recovery skipped deck")
	}
	w = reloadOperation(t, w)
	lead = partyMembers(w, "salm")[0]
	if !lead.Detail.Towed || w.tally("salm").Arrived != 0 {
		t.Fatal("recovery lost on reload")
	}
}

func TestWinterReliefAndRetreat(t *testing.T) {
	w := winterTest(23)
	for _, u := range partyMembers(w, "supply")[:4] {
		u.Detail.Finished = true
	}
	w.evaluateWinter()
	if !w.Won || w.Result().Relief.Radio || !w.Result().Relief.Supply {
		t.Fatal("trucks alone should be enough")
	}
	partyMembers(w, "radio")[0].Detail.Finished = true
	w.evaluateWinter()
	next := w.Advance()
	if !next.Battle.Winter.Alert || len(partyMembers(next, "battery")) != 1 {
		t.Fatal("full rescue lost")
	}
	if len(partyMembers(winterTest(24), "battery")) != 0 {
		t.Fatal("direct start inherited an unearned bonus")
	}

	w = winterTest(28)
	w.Tick = 5*minute - objectiveTicks
	w.Player().Pos = w.goal(0)
	w.evaluateWinter()
	w.winterStep()
	if !w.Won || w.ReadyForDebrief() || len(partyMembers(w, "ambulance")) != 2 || len(partyMembers(w, "relief")) != 3 {
		t.Fatal("relief scene")
	}
	w = reloadOperation(t, w)
	w.winterStep()
	if len(partyMembers(w, "ambulance")) != 2 {
		t.Fatal("duplicated relief scene")
	}
	w = winterTest(28)
	w.Tick = 5 * minute
	w.evaluateWinter()
	if !w.Lost {
		t.Fatal("Cobra King deadline")
	}

	w = winterTest(38)
	units := partyMembers(w, "retreat")
	for _, u := range units[2:] {
		u.HP = 0
	}
	units[0].Escaped = true
	units[1].Escaped = true
	units[1].Detail.Surrender = true
	w.evaluateWinter()
	if !w.Won || w.tally("retreat").Escaped != 1 || w.tally("retreat").Surrendered != 1 {
		t.Fatal(w.WinterReport())
	}
}

func TestCheckpointEngagement(t *testing.T) {
	// Play from the starting post with the issued platoon. Use the same
	// radio and attack orders as a player, including the actual gun crews.
	w := winterTest(8)
	var target *Unit
	for i := range 3 * minute {
		if i%180 == 60 {
			w.IssueWinterOrder()
		}
		if i%30 == 0 && (target == nil || target.HP == 0) {
			for _, u := range partyMembers(w, "check") {
				if u.Enemy && u.HP > 0 && u.Seen && w.Attack([]int{0, 1}, u) {
					target = u
					break
				}
			}
		}
		w.Step(Input{})
		w.ClearEvents()
		if w.Won || w.Lost {
			break
		}
	}
	passed, stopped := w.CheckpointScore()
	if !w.Won || passed != 2 || stopped != 5 {
		t.Fatalf("M10s through %d, infiltrators stopped %d, result %s", passed, stopped, w.Battle.Reason)
	}
}

func TestGuestCheckpointOrder(t *testing.T) {
	w := winterTest(8)
	if !w.Join(1) {
		t.Fatal("guest")
	}
	w.Player().Radio = true
	w.RemoteControl(1, w.Vehicle(1), Control{WinterOrder: true})
	data, err := json.Marshal(w.Replica(nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	var r Replica
	if err = json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	guest, err := r.Apply(nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, world := range []*World{w, guest} {
		contacts := partyMembers(world, "check")
		if !contacts[5].Checking() || contacts[0].Checking() {
			t.Fatal("radio order not shared or leaked to unseen vehicles")
		}
	}
}
