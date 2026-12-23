package sim

// Positions use the campaign atlas axes (X east, Y north).
// After is the one-based objective number, or zero for an open approach.
type DepotSite struct {
	Name  string
	XY    XY
	Kind  DepotKind
	After int
}

type DepotKind string

const (
	AmmoDepot   DepotKind = "Ammunition"
	Workshop    DepotKind = "Repairs"
	VehiclePark DepotKind = "Army camp"
	FuelDepot   DepotKind = "Fuel"
)

// Preserve the original order and clearings for save IDs and terrain generation.
// Roadside fuel stops became camps in version 5. Retired sites stay off the map.
var depotSites = map[int][]DepotSite{
	1: {
		{"WN5 exit", XY{10280, 24860}, AmmoDepot, 1},
		{"Sainte-Marie-du-Mont road", XY{9911, 24335}, FuelDepot, 1},
	},
	2: {
		{"Bank beyond D-1", XY{15160, 23980}, AmmoDepot, 2},
		{"Colleville approach", XY{16451, 23062}, FuelDepot, 1},
	},
	3: {
		{"La Rivière exit", XY{23130, 22620}, AmmoDepot, 1},
		{"Crépon orchard", XY{22610, 22410}, Workshop, 2},
		{"Crépon track", XY{21763, 21845}, FuelDepot, 1},
	},
	4: {
		{"Bernières road", XY{24730, 21950}, AmmoDepot, 2},
		{"Oak crossroads", XY{23900, 20250}, Workshop, 2},
		{"Courseulles road", XY{23722, 21397}, FuelDepot, 1},
	},
	5: {
		{"Hillman track", XY{27730, 21000}, AmmoDepot, 1},
		{"Foot of Périers Ridge", XY{27400, 20230}, Workshop, 2},
		{"Lion-sur-Mer road", XY{27005, 21303}, FuelDepot, 1},
	},
	6: {
		{"La Fière farm", XY{7990, 25250}, Workshop, 1},
		{"Chef-du-Pont turnoff", XY{7797, 24236}, FuelDepot, 0},
	},
	7: {
		{"Authie fallback point", XY{25030, 18720}, Workshop, 0},
		{"North of Buron", XY{25272, 18970}, FuelDepot, 0},
	},
	8: {
		{"Pointe du Hoc shelter", XY{13540, 24440}, AmmoDepot, 1},
		{"Maisy road", XY{13130, 24250}, Workshop, 2},
		{"Maisy approach", XY{12309, 23575}, FuelDepot, 0},
	},
	9: {
		{"Edge of Norrey", XY{23060, 18360}, AmmoDepot, 0},
		{"Putot-en-Bessin road", XY{22293, 18983}, FuelDepot, 0},
	},
	10: {
		{"Bréville track", XY{29310, 19180}, Workshop, 1},
		{"Bréville approach", XY{30222, 19319}, FuelDepot, 0},
	},
	11: {
		{"Carentan exit", XY{9140, 21460}, Workshop, 1},
		{"Hill 30 road", XY{8761, 20882}, FuelDepot, 0},
	},
	12: {
		{"Villers-Bocage fallback point", XY{20610, 14425}, Workshop, 1},
		{"Track to fallback position", XY{19670, 14090}, AmmoDepot, 2},
		{"Villers-Bocage approach", XY{19749, 14406}, FuelDepot, 0},
	},
	13: {
		{"Lingèvres farm", XY{19830, 17170}, Workshop, 1},
		{"Lingèvres road", XY{18811, 17520}, FuelDepot, 0},
	},
	14: {
		{"Southern approach to Quinéville", XY{8570, 26660}, Workshop, 2},
		{"Montebourg exit", XY{6680, 26600}, AmmoDepot, 3},
		{"Montebourg road", XY{7794, 26707}, FuelDepot, 0},
	},
	15: {
		{"West bank of the Douve", XY{4200, 24300}, Workshop, 1},
		{"Barneville road", XY{2630, 24410}, AmmoDepot, 1},
		{"Saint-Sauveur road", XY{3504, 23857}, FuelDepot, 0},
	},
	16: {
		{"Exit from cleared lanes", XY{25560, 21080}, Workshop, 1},
		{"Douvres approach", XY{26120, 20634}, FuelDepot, 0},
	},
	17: {
		{"Landfront vehicle park", XY{3010, 27930}, VehiclePark, 1},
		{"Octeville depot", XY{3090, 28390}, Workshop, 2},
		{"Valognes road", XY{4928, 27520}, FuelDepot, 0},
	},
	18: {
		{"Rauray crossroads", XY{22060, 17160}, Workshop, 1},
		{"Fontenay-le-Pesnel road", XY{21314, 17041}, FuelDepot, 0},
	},
	19: {
		{"Cheux exit", XY{22964, 16581}, Workshop, 1},
		{"Baron-sur-Odon", XY{23970, 15900}, VehiclePark, 2},
		{"Tourmauville fallback point", XY{23480, 15610}, AmmoDepot, 3},
		{"Gavrus approach", XY{22491, 15651}, FuelDepot, 0},
	},
	20: {
		{"Mont Castre track", XY{4870, 21210}, AmmoDepot, 0},
		{"Below Hill 122", XY{4860, 20660}, Workshop, 1},
		{"Lessay road", XY{4444, 19209}, FuelDepot, 0},
	},
	21: {
		{"Northern approach to Carpiquet", XY{24550, 17700}, Workshop, 1},
		{"Saint-Manvieu road", XY{23743, 17685}, FuelDepot, 0},
	},
	22: {
		{"Saint-Jean-de-Daye exit", XY{11130, 18810}, VehiclePark, 1},
		{"Le Dézert exit", XY{10793, 18003}, FuelDepot, 0},
	},
	23: {
		{"Buron crossroads", XY{25490, 18410}, Workshop, 1},
		{"Northern approach to Caen", XY{26050, 18020}, AmmoDepot, 2},
		{"Lebisey approach", XY{26342, 18618}, FuelDepot, 0},
	},
	24: {
		{"Éterville farm", XY{25420, 16140}, Workshop, 1},
		{"Hill 112 road", XY{24910, 15860}, AmmoDepot, 2},
		{"Baron-sur-Odon road", XY{24293, 15887}, FuelDepot, 0},
	},
	25: {
		{"Hill 192 farm", XY{13796, 15989}, Workshop, 1},
		{"Martinville exit", XY{12623, 15444}, AmmoDepot, 2},
		{"Hill 192 approach", XY{13117, 16404}, FuelDepot, 0},
	},
	26: {
		{"Railway embankment", XY{28098, 16942}, VehiclePark, 1},
		{"Cagny road", XY{28550, 16810}, AmmoDepot, 2},
		{"Hubert-Folie valley", XY{28000, 16210}, Workshop, 3},
		{"Émiéville road", XY{29149, 17732}, FuelDepot, 0},
	},
	27: {
		{"Verrières road", XY{26640, 15790}, AmmoDepot, 1},
		{"May-sur-Orne road", XY{26252, 15044}, FuelDepot, 0},
	},
	28: {
		{"Approach to Saint-Gilles", XY{10810, 15240}, AmmoDepot, 1},
		{"Canisy road", XY{10500, 14680}, Workshop, 2},
		{"Marigny approach", XY{9840, 14664}, FuelDepot, 0},
	},
	29: {
		{"Saint-Denis-le-Gast road", XY{8680, 10500}, AmmoDepot, 1},
		{"Roncey turnoff", XY{8293, 11049}, FuelDepot, 0},
	},
	30: {
		{"Avranches road", XY{6689, 9596}, AmmoDepot, 1},
		{"Station north of Avranches", XY{7282, 6152}, VehiclePark, 1},
		{"South exit from Avranches", XY{7640, 4430}, Workshop, 2},
		{"Gavray–Avranches road", XY{6752, 7398}, FuelDepot, 0},
	},
	31: {
		{"Saint-Martin-des-Besaces", XY{16120, 11830}, Workshop, 1},
		{"Le Bény-Bocage track", XY{16292, 10412}, AmmoDepot, 2},
		{"Saint-Martin approach", XY{16326, 12583}, FuelDepot, 0},
	},
	32: {
		{"Mont Pinçon track", XY{20780, 11070}, Workshop, 1},
		{"Aunay-sur-Odon road", XY{20264, 11732}, FuelDepot, 0},
	},
	33: {
		{"Vire heights road", XY{14411, 10586}, AmmoDepot, 0},
		{"North entrance to Vire", XY{15258, 8302}, Workshop, 1},
		{"Vire approach", XY{15479, 9198}, FuelDepot, 0},
	},
	34: {
		{"Le Mesnil-Tôve exit", XY{13950, 4810}, VehiclePark, 1},
		{"Outskirts of Mortain", XY{14430, 4210}, AmmoDepot, 2},
		{"Juvigny-le-Tertre road", XY{12777, 4481}, FuelDepot, 0},
	},
	35: {
		{"Night column route", XY{27824, 15231}, AmmoDepot, 0},
		{"Edge of the woods", XY{28000, 14180}, Workshop, 1},
		{"Tilly-la-Campagne road", XY{27629, 14723}, FuelDepot, 0},
	},
	36: {
		{"Hill 140/111 track", XY{28970, 13370}, Workshop, 0},
		{"Hill 140 approach", XY{29261, 12961}, FuelDepot, 0},
	},
	37: {
		{"Écouves road", XY{32980, 1660}, Workshop, 1},
		{"Écouché road", XY{31683, 3241}, VehiclePark, 2},
		{"Southern approach to Écouché", XY{31320, 4600}, AmmoDepot, 2},
		{"Écouves Forest road", XY{32243, 2791}, FuelDepot, 0},
	},
	38: {
		{"Approach to the Laison", XY{29329, 12386}, AmmoDepot, 0},
		{"Potigny road", XY{30000, 11230}, Workshop, 1},
		{"Potigny exit", XY{29015, 10875}, VehiclePark, 2},
		{"Falaise approach", XY{30419, 10039}, FuelDepot, 0},
	},
	39: {
		{"Saint-Lambert farm", XY{33080, 7690}, AmmoDepot, 1},
		{"Trun road", XY{32507, 8510}, FuelDepot, 0},
	},
	40: {
		{"Far slope of Mont-Ormel", XY{34524, 7804}, Workshop, 1},
		{"Mont-Ormel approach", XY{34819, 8340}, FuelDepot, 0},
	},
	41: {
		{"Approach to Mantes", XY{41400, 11100}, Workshop, 0},
		{"Mantes approach", XY{41280, 11820}, FuelDepot, 0},
	},
	42: {
		{"Touques road", XY{32733, 14737}, AmmoDepot, 1},
		{"West entrance to Lisieux", XY{34483, 15657}, Workshop, 1},
		{"Outskirts of Lisieux", XY{35200, 16310}, VehiclePark, 1},
		{"Lisieux–Pont-l'Évêque road", XY{35472, 18967}, FuelDepot, 0},
	},
	43: {
		{"Near bank at Vernon", XY{40562, 14598}, Workshop, 1},
		{"Vernon approach", XY{39589, 14875}, FuelDepot, 0},
	},
	44: {
		{"La Londe ranger station", XY{39050, 22460}, Workshop, 2},
		{"Edge of La Londe Forest", XY{39130, 23200}, AmmoDepot, 2},
		{"South entrance to Rouen", XY{39199, 24521}, VehiclePark, 2},
		{"Elbeuf exit", XY{38862, 21490}, FuelDepot, 0},
	},
	45: {
		{"Le Havre engineer park", XY{34520, 26540}, Workshop, 1},
		{"Le Havre approach", XY{35171, 26988}, FuelDepot, 0},
	},
}

func (s DepotSite) isCamp() bool { return s.Kind == VehiclePark || s.Kind == FuelDepot }

// DepotSites lists the optional stops shown at the briefing.
func DepotSites(n int) []DepotSite {
	var sites []DepotSite
	for _, site := range depotSites[n] {
		if site.isCamp() {
			site.Kind = VehiclePark
			sites = append(sites, site)
		}
	}
	return sites
}
