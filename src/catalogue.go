package main

import (
	"slices"
	"trackattack/src/sim"
)

// Each card selects a visual variant and its underlying simulation rules.
type vehicleCard struct {
	kind                                sim.Vehicle
	role, name, class, note, silhouette string
}

// A landing craft carries a unit and has no sim.Vehicle of its own.
const barge sim.Vehicle = -1

var catalogue = [2][]vehicleCard{
	{
		{sim.Sherman, "M4", "M4 Sherman", "Medium tank", "The backbone of the platoon. Use the 75 mm gun against armor and fixed positions. Switch to the mounted machine gun at close range.", "Rounded turret and three pairs of road wheels on each side."},
		{sim.Stuart, "", "M5 Stuart", "Light tank", "Fast across fields, the Stuart can cut off a convoy. Its 37 mm gun fires quickly, but thin armor makes tank duels risky.", "Two bogies on each side and a raised engine deck."},
		{sim.Jeep, "", "Willys MB", "Scout jeep", fmtf("Spot targets for artillery. Park within %d m of a stationary tank for %d s to repair its hull and equipment.", sim.JeepRepairRadius, sim.JeepRepairTicks/60), "Seven-slot grille and an upright spare wheel."},
		{sim.Sherman, "M4A1", "Sherman M4A1", "Medium tank", "Its 76 mm gun hits harder than the M4's but takes longer to reload.", "Cast hull with rounded shoulders and a long gun."},
		{sim.Sherman, "M4A2", "Sherman M4A2", "Medium tank", "This Sherman leads the French 2nd Armored Division with the same 76 mm gun as the M4A1.", "Straight sides and spare track links at the rear."},
		{sim.Sherman, "JUMBO", "M4A3E2 Jumbo", "Assault tank", "Lead the relief column with the Jumbo. Its extra armor helps it survive the approach to Bastogne, but it is slower than the standard Sherman.", "Sherman hull, rounded turret and short 75 mm gun."},
		{sim.Sherman, "M105", "M4 (105)", "Howitzer tank", "Use the 105 mm howitzer against defended positions. Let another tank cover you during the long reload.", "Sherman silhouette with a rounded turret and a roof gun."},
		{sim.Sherman, "FIREFLY", "Sherman Firefly", "Anti-tank variant", "The long 17-pounder and excellent spotting range make the Firefly ideal for covering the platoon's advance.", "Long barrel with a muzzle brake and a box at the back of the turret."},
		{sim.Sherman, "DD", "Sherman DD", "Amphibious tank", "Deployed on the Normandy beaches. Use the machine gun aboard the landing craft. The main gun unlocks ashore.", "Flotation screen and twin propellers at the rear."},
		{sim.Sherman, "CRAB", "Sherman Crab", "Mine flail tank", "The flail clears a lane through minefields. Cover the Crab while it works, as the flail locks the main gun.", "Long side arms and a chain drum."},
		{sim.Sherman, "DOZER", "Sherman Dozer", "Engineer tank", "Look for the broad blade at the head of the column to identify the engineer tank.", "Wide blade with a reinforced edge in front of the tracks."},
		{sim.Sherman, "RHINO", "Sherman Rhino", "Hedgerow tank", "Fitted with a hedgerow cutter, the Rhino leads the advance at the start of Operation Cobra.", "Five steel prongs on the front of the hull."},
		{sim.Sherman, "CROMWELL", "Cromwell", "Cruiser tank", "Advances alongside Fireflies. Let the 17-pounders cover the longer ranges while the Cromwells move up.", "Bolted turret plates and five large road wheels on each side."},
		{sim.Sherman, "CHURCHILL", "Churchill", "Infantry tank", "Supports the Shermans. Keep the tanks together to concentrate fire on defensive positions.", "High tracks, a side hatch and eleven small road wheels on each side."},
		{sim.Sherman, "AVRE", "Churchill AVRE", "Engineer tank", "The Petard mortar deals heavy damage but reloads slowly. Keep at least two AVREs alive at Douvres and Le Havre.", "Short, wide mortar between high tracks."},
		{sim.Sherman, "CROC", "Churchill Crocodile", "Assault tank", "Supports the engineers at Le Havre. Cover the Crabs and AVREs as they approach the fortifications.", "Two-wheeled trailer behind a long hull."},
		{sim.Sherman, "M10", "M10", "Tank destroyer", "Its 76 mm gun and long spotting range let it guard a road from a distance.", "Open turret with two rear counterweights."},
		{sim.Sherman, "M18", "M18 Hellcat", "Tank destroyer", "Use the Hellcat's road speed to take a flanking position. Fire the 76 mm gun from cover and move before the enemy can return fire.", "Open turret, sloping hull and a long gun."},
		{sim.Sherman, "M36", "M36 Jackson", "Tank destroyer", "Cover long approaches with the 90 mm gun. Place the Jackson where it can watch the road from behind the lead tanks.", "Long barrel and an open turret with rear counterweights."},
		{sim.Sherman, "ACHILLES", "Achilles", "Tank destroyer", "The 17-pounder combines accuracy and power. Hold the Achilles back with a clear view of approaching armor.", "Open turret, long barrel and muzzle brake."},
		{sim.Stuart, "AC", "Armored car", "Reconnaissance", "Scout the route ahead. Use the long spotting range to stay clear of machine guns.", "Six wheels and a small open turret."},
		{sim.Stuart, "M24", "M24 Chaffee", "Light tank", "Scout the winter roads with a 75 mm gun. Use speed and long sight lines to find a flank.", "Five large road wheels and a wide rounded gun shield."},
		{sim.Stuart, "M8", "M8 Scott", "Howitzer carriage", "Fire 75 mm HE into defended positions. Use the map to lay smoke across a road. Use the roof .50 against exposed crews.", "Stuart chassis, open turret and a short, thick gun sleeve."},
		{sim.HalfTrack, "M3", "M3 Transport", "Troop carrier", "Switch stations to man the .50. Stop and use the M3 troops key to deploy the team or pick it up within 15 m.", "Front wheels, tracked rear axle, open troop bay and a single .50."},
		{sim.HalfTrack, "M21", "M21 Mortar", "Mortar carrier", "Aim at a building, enemy or ground 65–1200 m away. Use B + click on the tactical map to fire over cover.", "A steep 81 mm tube and ammunition racks in the rear."},
		{sim.HalfTrack, "M16", "M16 Quad .50", "Gun carriage", "The four .50s fire in turn, with 500 rounds per reload. Use the reflex sight for short bursts against light targets.", "Two pairs of barrels, each gun with a round-topped ammunition chest."},
		{sim.Truck, "CONVOY", "Convoy truck", "Supply transport", "Protect the unarmed trucks at the Salm crossing and at Neffe. Keep enemy vehicles away until the road is clear.", "Long hood, enclosed cab and a canvas-covered load bed."},
		{sim.PanzerII, "HT", "Allied half-track", "Armored transport", "An Allied half-track supports the defense at Marvie. Check the contact marker before firing at a half-track in the village.", "Front wheels, rear tracks and an open compartment."},
		{barge, "LCT", "Landing craft (LCT)", "Beach landing", "Each craft carries one tank to shore and lowers its ramp. Watch for Goliaths approaching the beach.", "Bow ramp and a bridge at the stern."},
	},
	{
		{sim.PanzerII, "", "Panzer II", "Light tank", "The first tank you meet in the village. Its 20 mm gun mainly threatens light vehicles.", "Small angular turret and five road wheels on each side."},
		{sim.PanzerIV, "PZ4", "Panzer IV", "Medium tank", "Tougher than the Panzer II, it carries a long 75 mm gun. Advance while it reloads.", "Side skirts made of plates and a turret with a rear storage box."},
		{sim.Tiger, "TIGER", "Tiger I", "Heavy tank", "Its 88 mm gun and thick armor make it dangerous. Mark it for the platoon to concentrate fire.", "Vertical front plate, rounded turret and wide tracks."},
		{sim.Tiger, "TIGER2", "Tiger II", "Heavy tank", "A high-priority heavy tank. Keep tank destroyers in position to engage it at long range.", "Sloping front plate, wedge-shaped turret and a long 88 mm gun."},
		{sim.Tiger, "PANTHER", "Panther", "Medium tank", "In the campaign, it can spot targets beyond a standard Sherman's range. Use a Firefly to watch it.", "Cylindrical gun mantlet and large interleaved road wheels."},
		{sim.Tiger, "JPANTHER", "Jagdpanther", "Tank destroyer", "Its gun and armor make it dangerous on open roads. Approach under cover.", "The sloping front plate extends to the roof."},
		{sim.PanzerIV, "JPZ4", "Jagdpanzer IV", "Tank destroyer", "Watch village entrances. Avoid exposing the whole column to its fire.", "Very low superstructure and a gun without a muzzle brake."},
		{sim.PanzerIV, "STUG", "StuG III", "Assault gun", "The 75 mm gun traverses 10° to either side. Flank it to force the driver to stop and turn the hull.", "Six road wheels on each side and a low fixed gun mount."},
		{sim.PanzerIV, "BECKER", "Becker", "Self-propelled gun", "Built on a French chassis. Locate batteries on the flanks before engaging the lead tanks.", "Tall open fighting compartment on a short chassis."},
		{sim.PanzerII, "FRTANK", "Captured tank", "French light tank", "A French tank pressed into German service. Its light armor is vulnerable to the Sherman's main gun.", "Small rounded hull and a domed turret."},
		{sim.PanzerII, "HT", "Half-track", "Armored transport", "Covers infantry as they advance. The coaxial gun can destroy it, and the .50 is especially effective.", "Front wheels and tracks under an open compartment."},
		{sim.Truck, "TRUCK", "Truck", "Supply transport", "Carries supplies or accompanies infantry. Unarmed and vulnerable to a single burst from a .30.", "Long hood, tall cab and an arched canvas cover."},
		{sim.Tiger, "ERSATZ", "Ersatz M10", "Disguised Panther", "A Panther disguised as an Allied tank destroyer. Check the contact marker before engaging it in the Ardennes.", "The open turret and rear counterweights resemble an M10."},
		{sim.PanzerII, "DECOY", "Disguised Jeep", "Decoy", "Look for a hostile Jeep near Dinant. Check its allegiance through binoculars before opening fire.", "Willys body, upright windshield and spare wheel at the rear."},
		{sim.PanzerIV, "HETZER", "Hetzer", "Tank destroyer", "A low ambusher with limited traverse. Force it to turn its hull.", "Four large wheels and steeply sloped sides."},
		{sim.PanzerIV, "WIRBELWIND", "Wirbelwind", "Anti-aircraft tank", "Protect Jeeps from its rapid 20 mm fire.", "Four barrels in an open polygonal turret."},
		{sim.Pillbox, "NEB", "Nebelwerfer", "Rocket launcher", "Disperse the column when a six-rocket salvo lands. Close inside 65 m to get under the barrage.", "Six tubes in a ring on a two-wheel carriage."},
		{sim.PanzerIV, "WESPE", "Wespe", "Self-propelled gun", "A light battery firing over cover. Eliminate nearby observers or close on the gun.", "Five road wheels and a tall open rear compartment."},
		{sim.PanzerIV, "HUMMEL", "Hummel", "Heavy howitzer", "Keep moving to avoid its 150 mm shells.", "Extended chassis and long elevated barrel."},
		{sim.PanzerIV, "GRILLE", "Grille", "Infantry gun", "A short 150 mm gun fires indirectly from behind the line.", "Four large wheels and an open shield."},
		{sim.PanzerIV, "BRUMMBAR", "Brummbär", "Assault gun", "Avoid its heavy short-range fire. Approach from the side while it reloads.", "Tall fixed casemate and a stubby 150 mm gun."},
		{sim.Jeep, "GOLIATH", "Goliath", "Tracked mine", "This remote-controlled mine heads for the landing craft. Intercept it with machine-gun fire.", "Short tracks and a grille on top of the hull."},
	},
}

const (
	guideNormandy = iota
	guideArdennes
	guideAll
)

func (v vehicleCard) code() string {
	if v.role == "" && (v.kind == sim.Jeep || v.kind == sim.Stuart) {
		return (&sim.Unit{Type: v.kind}).VehicleCode()
	}
	return v.role
}

func (v vehicleCard) available(enemy, winter bool) bool {
	if !enemy {
		switch v.role {
		case "LCT":
			return !winter
		case "HT", "CONVOY":
			return winter
		}
		return slices.Contains(sim.SkirmishConfig{Winter: winter}.VehicleChoices(), v.code())
	}
	switch v.role {
	case "": // The Panzer II belongs to training.
		return false
	case "TIGER", "BECKER", "FRTANK", "GOLIATH":
		return !winter
	case "HETZER", "BRUMMBAR", "WIRBELWIND", "WESPE", "GRILLE", "HUMMEL", "ERSATZ", "DECOY":
		return winter
	}
	return true
}

// Keep the complete catalogue for training and legacy wreck identification.
func campaignCards(winter bool) [2][]vehicleCard {
	var lists [2][]vehicleCard
	for side, cards := range catalogue {
		for _, v := range cards {
			if v.available(side == 1, winter) {
				lists[side] = append(lists[side], v)
			}
		}
	}
	return lists
}

var guideLists = [3][2][]vehicleCard{
	guideNormandy: campaignCards(false),
	guideArdennes: campaignCards(true),
	guideAll:      catalogue,
}
