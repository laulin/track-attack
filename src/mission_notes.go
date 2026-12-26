package main

import "trackattack/src/sim"

// Tactical context for the orders screen. Keep the numbered tasks and their
// victory rules in the simulation so the map and briefing agree.
var missionNotes = map[string]string{
	"M01": "WN5 covers the beach. Use naval fire to open a route inland.",
	"M02": "Use naval fire to silence WN72 on Dog Green.",
	"M03": "Send the Crabs ahead under cover of naval fire.",
	"M04": "The Courseulles guns cover the landing. Bring the AVRE up against the bunkers.",
	"M05": "Cover the DD tanks with the Fireflies as they pass Cod.",
	"M06": "Keep a guard in Sainte-Mère-Église as the rest of the platoon heads west.",
	"M07": "Leave a route back to Les Buissons. Expect Panzer IVs on the way out of Authie.",
	"M08": "The sunken lane hides the guns. Scout it before committing the Shermans.",
	"M09": "Leave a crew within 120 m of Bretteville when the Panthers move on Norrey.",
	"M10": "Ranville protects the bridgehead. Leave a guard there before moving on Bréville.",
	"M11": "Keep Carentan covered while the main force takes up positions on Hill 30.",
	"M12": "Two Tigers must go down. Use the Fireflies from cover and keep the withdrawal route open.",
	"M13": "The Panthers will counterattack. Set up crossing fields of fire before they arrive.",
	"M14": "The coastal batteries guard the road inland. Use naval fire against the emplacements.",
	"M15": "If the Douve bridge falls, use the detour to keep moving west.",
	"M16": "Lead with the Crabs. Keep the AVREs behind the flails until the lanes are clear.",
	"M17": "Use naval fire to break the bunker belt.",
	"M18": "Use the fog to close on Fontenay. Watch the ridge as the mist lifts.",
	"M19": "Leave a guard at Tourmauville Bridge when you move toward Hill 112.",
	"M20": "Rain limits the view from Mont Castre. Cover the approaches from Hill 122.",
	"M21": "The village gives cover for the approach to the hangars. Keep the Crocodiles close.",
	"M22": "Destroy a Panther to unlock air support. Leave a guard at Saint-Jean-de-Daye.",
	"M23": "Use the abbey as a staging point before entering the streets of Caen.",
	"M24": "Maltot sits on the approach to Hill 112. Protect the flank as the tanks climb.",
	"M25": "Use the ridge to cover the advance into Saint-Lô.",
	"M26": "Bypass Cagny by heading for Hubert-Folie.",
	"M27": "Watch the mine shafts on the approach to Verrières. Keep a reserve for the village.",
	"M28": "The craters slow the advance. Let the Rhinos lead through the hedgerows.",
	"M29": "The breakout comes after dark. Cover both ends of the road.",
	"M30": "Send a fast detachment through Avranches ahead of the main column.",
	"M31": "Leave a guard at Souleuvre Bridge while the rest push on to Le Bény-Bocage.",
	"M32": "Use the night to climb Mont Pinçon. Set up on the summit before first light.",
	"M33": "The heights overlook Vire. Keep a tank there to cover the river crossing.",
	"M34": "Fog masks the approach. A smoke round on Hill 314 can resupply the defenders.",
	"M35": "Use the woods beside the N158 to get side shots on the Tigers.",
	"M36": "Ammunition is short. Save armor-piercing rounds for the vehicles climbing the hill.",
	"M37": "Scout the forest road before sending the column through to the Orne.",
	"M38": "The smoke screen will lift. Get the lead tanks across the Laison while it lasts.",
	"M39": "The breakout comes in three waves. Keep a reserve between the village and Moissy.",
	"M40": "The siege cuts off resupply. Conserve shells and watch both sides of the hill.",
	"M41": "Keep the crossing covered until the fourth raid has passed.",
	"M42": "Keep artillery away from the basilica. Use direct fire in the streets of Lisieux.",
	"M43": "Use the west bank to suppress the cliffs before the crossing.",
	"M44": "The trees limit sight lines. Scout the forest road before advancing on Rouen.",
	"M45": "The Crabs must open a route for the AVREs. Keep the Crocodiles close to the forts.",

	"A01": "Move within 120 m of Höfen to draw out the first pair of StuGs.",
	"A02": "Two M10s cover the north of Krinkelt. Flank the Panthers coming from the northeast.",
	"A03": "Reserves follow the first attack. Keep a tank near the flag to finish clearing the village.",
	"A04": "Keep one Sherman out of sight for the move to Recht. Catch the Panther from two sides.",
	"A05": "Keep fire away from the fuel stocks. Leave a tank at the crossing until demolition is complete.",
	"A06": "The snow favors a close ambush. Cover the station from two directions.",
	"A07": "The pocket is closing. Draw the defenders out before sending a tank into La Gleize.",
	"A08": "Look for Panthers dressed up as American tank destroyers.",
	"A09": "The attacks come in waves. Keep a pair of tanks together for the withdrawal west.",
	"A10": "The convoy needs the road through Poteau. Clear it before moving to the Salm.",
	"A11": "A single enemy at the flag resets the clock. Cover the crossroads from the flanks.",
	"A12": "Take the villages in order. Cover the road to Manhay from Grandmenil.",
	"A13": "The bridge is the key to Hotton. Scout with the Stuart and cover it with the Sherman.",
	"A14": "Keep the pickup Jeep under escort. A second Jeep cannot take over the return trip.",
	"A15": "The defenders are trapped in the village. Watch for artillery behind the armor.",
	"A16": "Use each village to cover the move to the next. Keep a tank ready to enter the flag area.",
	"A17": "The supply trucks are at Conneux. Cut the road there before closing on Celles.",
	"A18": "The Jeep is a decoy. Keep the Firefly in cover for the armor behind it.",
	"A19": "Cover the road out of Clervaux. Keep one tank free to break away toward Allerborn.",
	"A20": "A scout can report from both villages. Keep the Shermans ready for the armor.",
	"A21": "Keep a tank on the flag for eight uninterrupted minutes. Clear any enemy that closes in.",
	"A22": "Save two vehicles for the withdrawal. A Jeep can make the run to Foy.",
	"A23": "The convoy is exposed until Magéret is clear. Cover the trucks before turning toward Neffe.",
	"A24": "Expect a second group of Panzer IVs after dark. Keep a reserve near Marvie.",
	"A25": "Use the Hellcat to cover a flank while the Shermans block the road to Champs.",
	"A26": "The relief column needs a clear road. Secure each village before pushing north.",
	"A27": "Get around the StuGs to hit their sides. Keep the flag clear for a full minute.",
	"A28": "Lead with the Jumbo. The other Shermans can engage anything that threatens the road.",
	"A29": "Hold fire until the armor closes. Keep a tank ready to move on Heiderscheid.",
	"A30": "Scout with the Stuart. Send a tank to the flag once the road is clear.",
	"A31": "Let the column enter the ambush before firing. Cover both ends of the road.",
	"A32": "Use the Chaffee to locate the Tigers. Bring the Shermans around to their flanks.",
	"A33": "Move the Chaffee ahead to check the road between the villages.",
	"A34": "The blizzard hides incoming StuGs. Keep a tank on the flag for ten uninterrupted minutes.",
	"A35": "Scout the road through Samrée before committing the column to the descent.",
	"A36": "Bring a Jeep with a working radio alongside a tank at the flag.",
	"A37": "Use Ondenval to regroup before the final push into Saint-Vith.",
	"A38": "The column is caught at the bottleneck. Trucks count toward the total.",
}

func init() {
	for i, lesson := range sim.Missions {
		missionNotes[fmtf("T%02d", i+1)] = lesson.Hint
	}
}

func missionNote(id string, entry int) string {
	switch id {
	case "M14":
		if entry >= 2 {
			return "The batteries are silent. Keep the road to Valognes open."
		}
	case "M19":
		if entry == 4 {
			return "Keep a tank within 175 m of the bridge and repel both counterattacks."
		}
	case "M30":
		if entry >= 2 {
			return "Leave the counterattack to the rear guard. Head straight for Pontaubault."
		}
	case "M42":
		if entry == 2 {
			return "Lisieux is secure. Follow the Touques toward the coast."
		}
	}
	return missionNotes[id]
}
