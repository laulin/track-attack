package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"trackattack/src/lan"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type profile struct {
	Nickname          string
	GamePort          int
	Offline           bool
	newName           bool
	NormandyCompleted int
	Keys              bindings
	Size, Volume      int
	MusicVolume       int
	Full              bool
	Completed         int
	Training          [len(sim.Missions)]bool
	Difficulty        int
}

// Keep the retired slot empty so the wheel stays at its saved index.
// A shorter array would be indistinguishable from a pre-wheel profile.
const retiredKeySlot = 12

func (b bindings) MarshalJSON() ([]byte, error) {
	return json.Marshal(slices.Insert(b[:], retiredKeySlot, int32(0)))
}

func (b *bindings) UnmarshalJSON(data []byte) error {
	var keys []int32
	if err := json.Unmarshal(data, &keys); err != nil {
		return err
	}
	if len(keys) == retiredKeySlot+3 {
		// Before mouse aiming, two traverse keys preceded Center view.
		keys = slices.Delete(keys, centerGun, centerGun+2)
	}
	if len(keys) > retiredKeySlot {
		keys = slices.Delete(keys, retiredKeySlot, retiredKeySlot+1)
	}
	copy(b[:], keys)
	if len(keys) == openWheel {
		// Add the wheel without displacing an existing binding for W.
		for i := openWheel; i >= 0; i-- {
			if !slices.Contains(keys, defaults[i]) {
				b[openWheel] = defaults[i]
				break
			}
		}
	}
	// Shift now extends the selection and queues orders.
	if conflictsWithOrders(b[support]) {
		for _, key := range []int32{rl.KeyT, rl.KeyU, rl.KeyI, rl.KeyO, rl.KeyH, rl.KeyJ, rl.KeyK, rl.KeyF2, rl.KeyF3, rl.KeyF4, rl.KeyF7, rl.KeyF8, rl.KeyF9} {
			if !slices.Contains(b[:], key) {
				b[support] = key
				break
			}
		}
	}
	return nil
}

func readProfile(path string) profile {
	p := profile{Difficulty: 1, Keys: defaults, Volume: 6, MusicVolume: 5}
	b, err := os.ReadFile(path)
	canSaveName := os.IsNotExist(err)
	if err == nil {
		saved := p
		if json.Unmarshal(b, &saved) == nil {
			p = saved
			canSaveName = true
		}
	}
	if !lan.ValidPort(p.GamePort) {
		p.GamePort = lan.DefaultPort
	}
	if !lan.ValidName(p.Nickname) {
		p.Nickname = lan.RandomName()
		p.newName = canSaveName
	}
	p.NormandyCompleted = max(0, min(45, p.NormandyCompleted))
	p.Completed = max(0, min(len(sim.Missions), p.Completed))
	// Legacy profiles unlocked training missions in order.
	if p.Training == ([len(sim.Missions)]bool{}) {
		for i := range p.Completed {
			p.Training[i] = true
		}
	}
	p.Completed = 0
	for _, won := range p.Training {
		if won {
			p.Completed++
		}
	}
	p.Difficulty = max(0, min(2, p.Difficulty))
	p.Volume = max(0, min(10, p.Volume))
	p.MusicVolume = max(0, min(10, p.MusicVolume))
	p.Size = max(0, min(len(sizes)-1, p.Size))
	seen := map[int32]bool{}
	for _, k := range p.Keys {
		if keyName(k) == "" || seen[k] {
			p.Keys = defaults
			break
		}
		seen[k] = true
	}
	// Older profiles could bind F to the shared coax / M3 action.
	// Restore its default when free without moving any other custom keys.
	for i, k := range p.Keys {
		if !reservedShortcut(k) {
			continue
		}
		for _, fallback := range []int32{defaults[i], rl.KeyF2, rl.KeyF3, rl.KeyF4, rl.KeyF6, rl.KeyF7, rl.KeyF8, rl.KeyF9, rl.KeyF10, rl.KeyF11, rl.KeyF12, rl.KeyU, rl.KeyI, rl.KeyO} {
			if !seen[fallback] {
				p.Keys[i] = fallback
				seen[fallback] = true
				break
			}
		}
	}
	return p
}
func (p profile) save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	temp := path + ".tmp"
	if err = os.WriteFile(temp, b, 0600); err != nil {
		return err
	}
	return os.Rename(temp, path)
}

const winterSkirmishSlot = "ardennes-skirmish"

func battleSlot(b *sim.Battle) string {
	if b.Skirmish != nil && b.Skirmish.Winter {
		return winterSkirmishSlot
	}
	return b.Mode
}

// Keep the former filenames as read-only fallbacks for existing players.
func (a *app) slotPaths(mode string) (string, string) {
	dir := filepath.Dir(a.path)
	switch mode {
	case sim.Training:
		return filepath.Join(dir, "training.json"), ""
	case sim.ArdennesSingle:
		return filepath.Join(dir, "ardennes-quick.json"), ""
	case winterSkirmishSlot:
		return filepath.Join(dir, "ardennes-skirmish.json"), ""
	case sim.Ardennes:
		return filepath.Join(dir, "ardennes.json"), ""
	case sim.Skirmish:
		return filepath.Join(dir, "skirmish.json"), filepath.Join(dir, "escarmouche.json")
	case sim.Single, sim.Sequence:
		return filepath.Join(dir, "quick.json"), filepath.Join(dir, "rapide.json")
	default:
		return filepath.Join(dir, "campaign.json"), filepath.Join(dir, "normandie.json")
	}
}

func (a *app) saveFiles(mode string) []string {
	current, legacy := a.slotPaths(mode)
	if legacy == "" {
		return []string{current, current + ".bak"}
	}
	return []string{current, current + ".bak", legacy, legacy + ".bak"}
}

func (a *app) saveBattle() {
	if a.guest != nil || a.preview || a.w == nil || a.w.Battle == nil || a.w.Lost {
		return
	}
	data, err := a.w.Snapshot()
	if err == nil {
		path, _ := a.slotPaths(battleSlot(a.w.Battle))
		err = writeSlot(path, data)
	}
	if err != nil {
		a.warning = "Save failed · " + err.Error()
		return
	}
	a.warning = ""
	a.lastSave = a.w.Tick
}
func writeSlot(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	if old, err := os.ReadFile(path); err == nil {
		if _, err = sim.Restore(old); err == nil {
			if err = os.WriteFile(path+".bak", old, 0600); err != nil {
				return err
			}
		}
	}
	return os.Rename(tmp, path)
}
func (a *app) readSlot(mode string) (*sim.World, bool) {
	paths := a.saveFiles(mode)
	for _, file := range paths {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		w, err := sim.Restore(data)
		if err != nil {
			continue
		}
		if slot, _ := a.slotPaths(battleSlot(w.Battle)); slot != paths[0] {
			continue
		}
		return w, filepath.Ext(file) == ".bak"
	}
	return nil, false
}
func (a *app) resume(mode string) bool {
	if w, fallback := a.readSlot(mode); w != nil {
		a.begin(w)
		a.p.Difficulty = w.Difficulty
		if fallback {
			a.w.Notify("Previous save restored")
		}
		return true
	}
	a.warning = "Unable to load game"
	return false
}
