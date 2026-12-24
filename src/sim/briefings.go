package sim

// The original atlas supplies the initial positions and objective types. These orders
// describe the playable scenarios, including their simplified objectives.
type briefing struct {
	title, date, unit, victory, defeat string
	objectives                         []string
}

func applyBriefings(a *Atlas) {
	for i := range a.Missions {
		op := &a.Missions[i]
		b, ok := briefings[op.ID]
		if !ok || len(b.objectives) != len(op.Objectives) {
			panic("missing or incomplete briefing for " + op.ID)
		}
		op.Title, op.Date, op.Unit = b.title, b.date, b.unit
		op.Victory, op.Defeat, op.Allies = b.victory, b.defeat, deployment(i+1)
		for j, text := range b.objectives {
			op.Objectives[j].Text = text
		}
	}
}

const platoonLost = "All platoon vehicles are lost."

var briefings = map[string]briefing{
	"M01": {
		"Utah Beach", "6 June 1944, 06:30", "70th Tank Battalion (US), B Company – Sherman DD",
		"Break through to the causeways beyond WN5.", platoonLost,
		[]string{
			"Silence WN5 and its pillboxes on Utah Beach",
			"Open Causeway 1 and secure Pouppeville",
			"Open Causeway 2 toward Sainte-Marie-du-Mont",
			"Destroy the 105 mm battery at Brécourt Manor",
			"Stop the Goliaths before they reach the landing craft",
		},
	},
	"M02": {
		"Omaha Beach – Bloody Omaha", "6 June 1944, 06:30", "743rd Tank Battalion (US), C Company – Sherman by LCT (Dog Green)",
		"Get a tank off Dog Green toward Vierville.", platoonLost,
		[]string{
			"Destroy the WN72 88 mm pillbox covering Dog Green",
			"Open exit D-1 and reach Vierville",
			"Silence WN65 and open exit E-1",
			"Open exit D-3 at Les Moulins",
			"Silence WN62 and the WN61 88 mm gun at Fox Green",
			"Reach Colleville and Saint-Laurent by nightfall",
		},
	},
	"M03": {
		"Gold Beach – King Sector", "6 June 1944, 07:25", "4th/7th Royal Dragoon Guards (8th Armoured Bde) – Sherman DD",
		"Cross King Sector toward La Rivière.", "The platoon is lost or Crépon falls after capture.",
		[]string{
			"Destroy the 88 mm pillbox at WN33 in La Rivière",
			"Silence the four 122 mm guns at Mont-Fleury",
			"Take Crépon and repel Kampfgruppe Meyer",
			"Silence the WN37 75 mm pillbox at Le Hamel",
			"Reach the N13 near Bayeux",
		},
	},
	"M04": {
		"Juno Beach – Objective Oak", "6 June 1944, 07:45", "1st Hussars (6th Canadian Armoured Regiment) – Sherman DD",
		"Break through the beach defenses at Courseulles.", platoonLost,
		[]string{
			"Clear the 88 mm and 75 mm guns at WN31 in Courseulles",
			"Silence WN28 at Bernières",
			"Reach the Oak line at Bretteville with two tanks",
			"Silence the WN27 50 mm gun at Saint-Aubin",
			"Scout Douvres radar station without attacking it",
		},
	},
	"M05": {
		"Sword Beach and Périers Ridge", "6 June 1944, 07:25", "Staffordshire Yeomanry (27th Armoured Bde) – Sherman Firefly",
		"Get a tank inland from La Brèche.", platoonLost,
		[]string{
			"Silence the guns at Cod strongpoint in La Brèche",
			"Silence the Hillman bunkers",
			"Hold Périers Ridge against the 21st Panzer Division",
			"Take the casino at Riva Bella",
			"Secure Pegasus Bridge",
			"Intercept the column heading for Lion-sur-Mer",
		},
	},
	"M06": {
		"Sainte-Mère-Église and La Fière Bridge", "7–9 June 1944", "746th Tank Battalion (US) – Sherman M4",
		"Hold Sainte-Mère-Église and establish a bridgehead west of the Merderet.", "The enemy holds Sainte-Mère-Église unopposed for 60 s.",
		[]string{
			"Repel the counterattack from the north",
			"Cover the crossing at La Fière causeway",
			"Destroy the captured French tanks",
			"Clear Chef-du-Pont",
		},
	},
	"M07": {
		"Authie and Buron – The Hitlerjugend attack", "7 June 1944", "Sherbrooke Fusiliers (27th Canadian Armoured Regiment) – Sherman",
		"Hold the Les Buissons line and destroy six Panzer IVs.", "The enemy holds Les Buissons unopposed for 60 s.",
		[]string{
			"Reach Authie",
			"Survive the counterattack and fall back to Les Buissons",
			"Destroy at least six Panzer IVs",
			"Hold Buron until reinforcements arrive",
		},
	},
	"M08": {
		"Pointe du Hoc and Maisy Battery", "7–9 June 1944", "743rd Tank Battalion (US) – Sherman M4",
		"Clear Pointe du Hoc and take Maisy.", platoonLost,
		[]string{
			"Reach Pointe du Hoc",
			"Destroy the 155 mm guns hidden in the sunken lane",
			"Silence Maisy Battery at Les Perruques",
			"Liberate Grandcamp",
		},
	},
	"M09": {
		"Norrey, Bretteville and Le Mesnil-Patry", "8–11 June 1944", "1st Hussars (6th Canadian Armoured Regiment) – Sherman Firefly",
		"Hold Bretteville until the attack on Norrey is defeated.", "Enemies hold Bretteville for 60 s with no allied unit within 120 m.",
		[]string{
			"Repel the night attack or secure Bretteville at dawn (06:00)",
			"Destroy the Panthers attacking Norrey at dawn",
			"Attack Le Mesnil-Patry and return",
			"Protect Putot-en-Bessin",
		},
	},
	"M10": {
		"Bréville – The airborne bridgehead", "10–12 June 1944", "13th/18th Royal Hussars – Sherman",
		"Take Bréville.", "The enemy holds Ranville unopposed for 60 s.",
		[]string{
			"Reach Ranville and repel the immediate attack",
			"Take Bréville-les-Monts",
			"Silence the reoccupied Merville Battery",
		},
	},
	"M11": {
		"Carentan and Bloody Gulch", "12–13 June 1944", "66th Armored Regiment, 2nd Armored Division (US) – Sherman M4",
		"Break the counterattack.", "The enemy holds Carentan unopposed for 60 s.",
		[]string{
			"Cross Carentan and reach the southwestern front",
			"Break the counterattack on Hill 30 at Bloody Gulch",
			"Destroy at least five assault guns",
		},
	},
	"M12": {
		"Villers-Bocage", "13 June 1944", "4th County of London Yeomanry (22nd Armoured Bde, 7th Armoured Div.) – Sherman Firefly",
		"Destroy two Tigers and withdraw.", platoonLost,
		[]string{
			"Survive the ambush on the road to Point 213",
			"Ambush the Tigers in the town center",
			"Withdraw to the island position at Amaye-sur-Seulles",
			"Rescue the regimental headquarters crew",
		},
	},
	"M13": {
		"Lingèvres and Tilly-sur-Seulles", "14–19 June 1944", "4th/7th Royal Dragoon Guards – Sherman Firefly",
		"Hold Lingèvres against the Panthers.", "The enemy holds Lingèvres unopposed for 60 s.",
		[]string{
			"Take Lingèvres",
			"Hold Lingèvres against the Panther counterattack",
			"Take Tilly-sur-Seulles",
			"Clear Hottot-les-Bagues",
		},
	},
	"M14": {
		"Cotentin batteries and the road to Valognes", "9–20 June 1944", "746th Tank Battalion (US) – Sherman M4",
		"Reach Valognes.", platoonLost,
		[]string{
			"Silence Azeville Battery",
			"Take Crisbecq Battery",
			"Liberate Montebourg",
			"Enter Valognes",
			"Clear the coastal defenses at Quinéville",
		},
	},
	"M15": {
		"Cutting off the Cotentin", "14–18 June 1944", "Sherman M4 supporting the 9th Infantry Division (US)",
		"Reach Barneville.", platoonLost,
		[]string{
			"Cross the Douve at Saint-Sauveur-le-Vicomte",
			"Reach the coast at Barneville",
			"Intercept the southbound columns at Portbail",
		},
	},
	"M16": {
		"Douvres radar station", "17 June 1944", "22nd Dragoons (79th Armoured Division) – Sherman Crab mine flail",
		"Capture the radar station.", "All Crabs are lost before the mines are clear, or fewer than two AVREs survive.",
		[]string{
			"Use the flails to clear two lanes through the mines",
			"Escort at least two AVREs to the bunkers",
			"Destroy the three 20 mm guns without losing an AVRE",
		},
	},
	"M17": {
		"Fortress Cherbourg", "21–29 June 1944", "70th Tank Battalion (US) – Sherman M4A1",
		"Break through the Landfront and take Fort du Roule and Octeville.", platoonLost,
		[]string{
			"Breach the Landfront bunker belt",
			"Take Fort du Roule",
			"Capture von Schlieben's headquarters at Octeville",
			"Take Maupertus airfield",
			"Silence the four 240 mm guns at Battery Hamburg",
			"Clear the last defenses at La Hague",
		},
	},
	"M18": {
		"Martlet – Fontenay and Rauray", "25 June 1944", "24th Lancers (8th Armoured Bde) – Sherman",
		"Take Rauray.", platoonLost,
		[]string{
			"Take Fontenay-le-Pesnel in the fog",
			"Capture Rauray Ridge at Tessel Wood",
			"Destroy the Panthers on the ridge",
		},
	},
	"M19": {
		"Epsom – The Odon and Hill 112", "26–30 June 1944", "23rd Hussars (29th Armoured Bde, 11th Armoured Div.) – Sherman",
		"Hold Tourmauville Bridge through day four.", "The enemy holds Tourmauville Bridge unopposed for 60 s.",
		[]string{
			"Cross the start line and advance through Cheux",
			"Cross the Odon at Tourmauville Bridge",
			"Reach the top of Hill 112",
			"Defend the corridor against II SS Panzer Corps",
			"Take Baron-sur-Odon",
		},
	},
	"M20": {
		"La Haye-du-Puits and Mont Castre", "3–11 July 1944", "712th Tank Battalion (US) – Sherman M4",
		"Take Mont Castre and La Haye-du-Puits.", platoonLost,
		[]string{
			"Take Hill 122 on Mont Castre",
			"Clear La Haye-du-Puits",
			"Reach the Ay River near Lessay",
		},
	},
	"M21": {
		"Windsor – Carpiquet airfield", "4 July 1944", "Fort Garry Horse (10th Canadian Armoured Regiment) – Sherman",
		"Capture the village and the northern hangars.", platoonLost,
		[]string{
			"Take Carpiquet village",
			"Take the northern hangars",
			"Take the southern hangars and control tower",
		},
	},
	"M22": {
		"Vire-Taute and Le Dézert", "7–11 July 1944", "743rd Tank Battalion (US) – Sherman M4",
		"Hold Le Dézert.", "The enemy holds Saint-Jean-de-Daye unopposed for 60 s.",
		[]string{
			"Cross the Vire and secure Saint-Jean-de-Daye",
			"Repel the Panzer Lehr counterattack at Le Dézert",
			"Capture the bridge at Pont-Hébert",
		},
	},
	"M23": {
		"Charnwood – Northern Caen", "8–9 July 1944", "Sherbrooke Fusiliers (27th Canadian Armoured Regiment) – Sherman",
		"Reach the Orne.", platoonLost,
		[]string{
			"Take Buron",
			"Take Ardenne Abbey",
			"Reach the Orne near the castle in central Caen",
			"Take Lebisey Wood",
		},
	},
	"M24": {
		"Jupiter – Hill 112 and Maltot", "10–11 July 1944", "Royal Scots Greys (4th Armoured Bde) – Sherman",
		"Hold Éterville and the north slope of Hill 112.", platoonLost,
		[]string{
			"Take Éterville",
			"Take and hold Maltot",
			"Hold the north slope of Hill 112",
			"Capture Hill 113 and Évrecy during Greenline",
		},
	},
	"M25": {
		"Hill 192 and Saint-Lô", "11–19 July 1944", "741st Tank Battalion (Hill 192), then 747th Tank Battalion (Saint-Lô) – Sherman",
		"Take Saint-Lô.", platoonLost,
		[]string{
			"Take Hill 192",
			"Follow Martinville Ridge",
			"Enter Saint-Lô with Task Force C",
			"Hold the square under artillery fire for 60 seconds",
		},
	},
	"M26": {
		"Goodwood – The armored advance", "18–20 July 1944", "2nd Fife and Forfar Yeomanry (29th Armoured Bde, 11th Armoured Div.) – Sherman",
		"Reach Hubert-Folie with at least one vehicle.", platoonLost,
		[]string{
			"Cross the British minefields and the railway",
			"Advance past Le Mesnil-Frémentel",
			"Silence or bypass the 88 mm guns at Cagny",
			"Reach Hubert-Folie and Bras",
			"Reach Bourguébus Ridge",
			"Take Caen-Vaucelles on the right flank",
		},
	},
	"M27": {
		"Atlantic and Spring – Verrières Ridge", "18–25 July 1944", "2nd Canadian Armoured Brigade – Sherman",
		"Hold Verrières.", platoonLost,
		[]string{
			"Take Saint-Martin-de-Fontenay and seal the mine shafts",
			"Take and hold Verrières village",
			"Take May-sur-Orne",
			"Take Tilly-la-Campagne",
		},
	},
	"M28": {
		"Cobra – The breakout", "25–27 July 1944", "66th Armored Regiment, CCA 2nd Armored Division (US) – Sherman Rhino",
		"Reach Canisy.", platoonLost,
		[]string{
			"Cross the bomb craters",
			"Take Saint-Gilles",
			"Reach Canisy",
			"Seize the Le Mesnil-Herman crossroads",
			"Support the capture of Marigny",
		},
	},
	"M29": {
		"The Roncey pocket and the night at Saint-Denis-le-Gast", "28–30 July 1944", "2nd Armored Division (US) – Sherman M4",
		"Hold the roadblock until dawn.", "Five armored vehicles break through.",
		[]string{
			"Block the road at Notre-Dame-de-Cenilly",
			"Repel the night breakout at Saint-Denis-le-Gast",
			"Finish off the Roncey column with air support",
		},
	},
	"M30": {
		"Avranches and Pontaubault Bridge", "30–31 July 1944", "4th Armored Division (US), Combat Command B – Sherman M4A1",
		"Capture Pontaubault Bridge intact.", "The bridge is destroyed before capture.",
		[]string{
			"Cross Coutances",
			"Take Avranches",
			"Seize Pontaubault Bridge intact before demolition",
			"Repel the counterattack on Avranches",
			"Scout Granville",
		},
	},
	"M31": {
		"Bluecoat – Souleuvre Bridge", "30 July–2 August 1944", "23rd Hussars (11th Armoured Div.) – Sherman",
		"Liberate Le Bény-Bocage.", "The enemy holds Souleuvre Bridge unopposed for 60 s.",
		[]string{
			"Take Saint-Martin-des-Besaces",
			"Hold Souleuvre Bridge",
			"Liberate Le Bény-Bocage",
			"Attack Estry",
		},
	},
	"M32": {
		"Mont Pinçon", "5–6 August 1944", "13th/18th Royal Hussars – Sherman",
		"Hold the summit.", platoonLost,
		[]string{
			"Scout the trail to the top",
			"Reach the summit of Mont Pinçon",
			"Repel the dawn counterattack at the summit",
		},
	},
	"M33": {
		"Vire", "2–7 August 1944", "747th Tank Battalion (US) – Sherman M4",
		"Take Vire.", platoonLost,
		[]string{
			"Capture the heights north of Vire",
			"Enter Vire and cross the river",
		},
	},
	"M34": {
		"Lüttich – Mortain and Hill 314", "7–12 August 1944", "743rd Tank Battalion (US) – Sherman M4",
		"Relieve Hill 314.", "The enemy holds Hill 314 unopposed for 60 s.",
		[]string{
			"Stop the 2nd Panzer Division at Le Mesnil-Tôve",
			"Hold Saint-Barthélemy against the 1st SS",
			"Break the siege of Hill 314",
			"Retake Mortain",
			"Resupply Hill 314 with a smoke round",
		},
	},
	"M35": {
		"Totalize – The night attack and the fall of Wittmann", "7–8 August 1944", "1st Northamptonshire Yeomanry (33rd Armoured Bde) – Sherman Firefly",
		"Repel the Tigers.", "The enemy holds Saint-Aignan unopposed for 60 s.",
		[]string{
			"Follow the night column to Saint-Aignan",
			"Ambush the Tigers on the N158 from the woods",
			"Take Cintheaux",
			"Silence the 88 mm gun at Bretteville-sur-Laize",
		},
	},
	"M36": {
		"Worthington Force and Hill 195", "9–10 August 1944", "British Columbia Regiment (28th Canadian Armoured Regiment) – Sherman",
		"Hold the hill and destroy at least four armored vehicles.", platoonLost,
		[]string{
			"Survive on Hill 140/111 until Polish forces arrive",
			"Destroy at least four enemy armored vehicles",
			"Take Hill 195 at night",
			"Scout Quesnay Wood",
		},
	},
	"M37": {
		"French 2nd Armored Division – Alençon to Écouché", "11–13 August 1944", "501st Tank Regiment, French 2nd Armored Division – Sherman M4A2",
		"Hold Écouché.", platoonLost,
		[]string{
			"Liberate Alençon and seize the Sarthe bridge",
			"Clear Écouves Forest",
			"Capture Écouché and the Orne bridge",
			"Take Carrouges Castle",
			"Scout Argentan without attacking",
		},
	},
	"M38": {
		"Tractable and Falaise", "14–17 August 1944", "Governor General's Foot Guards (4th Canadian Armoured Div.) – Sherman",
		"Take Falaise.", platoonLost,
		[]string{
			"Advance through the smoke and cross the Laison",
			"Take Potigny",
			"Take Hill 159",
			"Liberate Falaise at Saint-Jean School",
			"Seize the bridges over the Dives at Jort",
		},
	},
	"M39": {
		"Saint-Lambert-sur-Dive", "18–21 August 1944", "South Alberta Regiment (29th Canadian Armoured Reconnaissance Regiment) – Sherman",
		"Repel all three waves.", "Ten vehicles break through or the village falls for 60 s.",
		[]string{
			"Take Saint-Lambert-sur-Dive",
			"Hold the village against three breakout waves",
			"Block the bridge at Moissy",
			"Take at least 50 prisoners",
		},
	},
	"M40": {
		"Chambois and Mont-Ormel (Maczuga)", "18–21 August 1944", "2nd Armored Regiment, 1st Polish Armored Division – Sherman",
		"Hold Hill 262 through the siege.", "The enemy holds Hill 262 unopposed for 60 s.",
		[]string{
			"Occupy Hill 262 at Mont-Ormel",
			"Link up with American forces at Chambois",
			"Hold Mont-Ormel for three days against attacks from both sides",
			"Call artillery on the Corridor of Death",
		},
	},
	"M41": {
		"Mantes – First crossing of the Seine", "19–20 August 1944", "749th Tank Battalion (US) – Sherman M4",
		"Protect the bridge through all four raids.", "The bridge is destroyed.",
		[]string{
			"Secure Mantes",
			"Cover bridge construction against four air raids",
			"Cross to the east bank",
		},
	},
	"M42": {
		"Pursuit through Lisieux to the Touques", "17–24 August 1944", "5th Royal Inniskilling Dragoon Guards (7th Armoured Div.) – Sherman Firefly",
		"Liberate Lisieux.", platoonLost,
		[]string{
			"Cross the Dives at Mézidon",
			"Liberate Lisieux without damaging the basilica",
			"Take Pont-l'Évêque",
			"Join the Piron Brigade at Honfleur",
		},
	},
	"M43": {
		"Vernon – Crossing the Seine", "25–28 August 1944", "4th/7th Royal Dragoon Guards (8th Armoured Bde) – Sherman",
		"Expand the bridgehead.", "The bridge is destroyed.",
		[]string{
			"Cover the assault boats with direct fire from the west bank",
			"Destroy the machine gun nests on the northern cliffs",
			"Cross the Bailey bridge and repel the counterattack",
		},
	},
	"M44": {
		"Elbeuf, La Londe Forest and Rouen", "24–30 August 1944", "2nd Armored Division (US) at Elbeuf, then 2nd Canadian Armoured Brigade – Sherman",
		"Reach Rouen.", platoonLost,
		[]string{
			"Take Elbeuf",
			"Clear La Londe Forest",
			"Enter Rouen",
			"Destroy the German ferries on the Seine",
		},
	},
	"M45": {
		"Bonus – Fortress Le Havre", "10–12 September 1944", "30th Armoured Brigade (79th Armoured Div.) – Sherman Crab",
		"Reach the harbor.", "All Crabs are lost before the mines are clear, or fewer than two AVREs survive.",
		[]string{
			"Clear lanes through the mines and anti-tank ditch",
			"Escort the AVREs and Crocodiles to the forts",
			"Reach the harbor",
		},
	},
}

// Retain local proper names while translating landmark descriptions.
var landmarkNames = map[string]string{
	"MAUPERTUS":    "Maupertus Airfield",
	"CRISBECQ":     "Crisbecq Battery",
	"AZEVILLE":     "Azeville Battery",
	"STMARCOUF":    "Saint-Marcouf Islands",
	"BRECOURT":     "Brécourt Manor",
	"LAFIERE":      "La Fière Bridge",
	"BLOODYGULCH":  "Bloody Gulch (Hill 30)",
	"MAISY":        "Maisy Battery",
	"LONGUES":      "Longues-sur-Mer Battery",
	"DOUVRES":      "Douvres Radar Station",
	"PERIERSRIDGE": "Périers-sur-le-Dan Ridge",
	"MERVILLE":     "Merville Battery",
	"LEBISEY":      "Lebisey Wood",
	"VAUCELLES":    "Caen-Vaucelles (south bank)",
	"COLOMBELLES":  "Colombelles (steelworks)",
	"ARDENNE":      "Ardenne Abbey",
	"CARPIQUET":    "Carpiquet Airfield",
	"TOURMAUVILLE": "Tourmauville Bridge (Odon)",
	"HILL112":      "Hill 112",
	"HILL113":      "Hill 113 / Évrecy",
	"VERRIERES":    "Verrières Ridge",
	"BOURGUEBUS":   "Bourguébus Ridge",
	"CERISY":       "Cerisy Forest",
	"PINCON":       "Mont Pinçon (Hill 365)",
	"GRIMBOSQ":     "Grimbosq (Orne bridgehead)",
	"SOULEUVRE":    "Souleuvre Bridge (Dickie's Bridge)",
	"HILL192":      "Hill 192",
	"MARTINVILLE":  "Martinville Ridge",
	"RONCEY":       "Roncey (pocket)",
	"MONTCASTRE":   "Mont Castre (Hill 122)",
	"PONTAUBAULT":  "Pontaubault Bridge",
	"HILL314":      "Hill 314 (Mortain)",
	"HILL195":      "Hill 195",
	"HILL140":      "Hill 140 / 111 (Worthington Force)",
	"QUESNAY":      "Quesnay Wood",
	"LAISON":       "Laison Crossing (Rouvres)",
	"HILL159":      "Hill 159 (north of Falaise)",
	"MOISSY":       "Moissy (Corridor of Death)",
	"ORMEL":        "Mont-Ormel (Hill 262, Maczuga)",
	"GOUFFERN":     "Gouffern Forest",
	"ECOUVES":      "Écouves Forest",
	"LALONDE":      "La Londe Forest",
}
