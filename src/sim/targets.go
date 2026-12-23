package sim

// The key is the operation number times ten plus the zero-based objective.
// Group numbers follow the enemy roster in the mission data.
// Only the named weapons count, even when infantry defend the same position.
type objectiveTarget struct {
	group int
	role  string
}

var destructionTargets = map[int][]objectiveTarget{
	13:  {{7, "ART"}},                          // Brécourt
	15:  {{1, "CAS"}, {2, "CAS"}, {2, "BUNK"}}, // WN5
	22:  {{4, "CAS"}},                          // WN65
	24:  {{5, "CAS"}, {6, "CAS"}},              // WN62 and WN61
	26:  {{1, "CAS"}},                          // WN72
	31:  {{2, "ART"}},                          // Mont-Fleury
	33:  {{3, "CAS"}},                          // WN37
	35:  {{1, "CAS"}},                          // WN33
	41:  {{2, "PAK"}},                          // WN28
	43:  {{3, "CAS"}},                          // WN27
	45:  {{1, "CAS"}},                          // WN31
	51:  {{2, "BUNK"}},                         // Hillman
	56:  {{1, "CAS"}, {1, "PAK"}},              // Cod
	81:  {{2, "ART"}},                          // Pointe du Hoc
	82:  {{4, "ART"}},                          // Maisy
	102: {{3, "PAK"}},                          // Merville
	140: {{1, "CAS"}},                          // Azeville
	174: {{4, "ART"}},                          // Hamburg
	353: {{4, "FLAK88"}},                       // Bretteville-sur-Laize
	431: {{1, "MG"}},                           // Vernon
}

func (w *World) targetsDestroyed(targets []objectiveTarget) bool {
	for _, target := range targets {
		found := false
		for _, u := range w.Units {
			if !u.Enemy || u.Escort || u.Group != target.group || u.Role != target.role {
				continue
			}
			if u.HP > 0 {
				return false
			}
			found = true
		}
		if !found {
			return false
		}
	}
	return true
}
