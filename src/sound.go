package main

import (
	"embed"
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"trackattack/src/sim"
)

// Sources and attributions are listed in licenses/audio.md.
//
//go:embed assets/audio/*.wav
var recordings embed.FS

//go:embed musics/main_menu.mp3
var menuTrack []byte

func recording(name string) []byte {
	data, err := recordings.ReadFile("assets/audio/" + name + ".wav")
	if err != nil {
		panic(err)
	}
	return data
}

// Aliases share PCM memory while preserving the tail of the previous shot.
type voices struct {
	pool []rl.Sound
	next int
}

func (v *voices) play(volume, pan, pitch float32) {
	clip := v.pool[v.next]
	v.next = (v.next + 1) % len(v.pool)
	rl.SetSoundVolume(clip, volume)
	rl.SetSoundPan(clip, pan)
	rl.SetSoundPitch(clip, pitch)
	rl.PlaySound(clip)
}

type soundLoop struct {
	data          []byte // Keep the memory backing raylib's streaming decoder alive.
	stream        rl.Music
	pitch, volume float64
}
type sounds struct {
	music       rl.Music
	motors      [3]soundLoop
	aircraft    soundLoop
	weather     weatherAudio
	surf, river soundLoop
	fx          map[string]*voices
	nextBird    int
}

var engineNames = [3]string{"sherman", "stuart", "jeep"}
var pools = map[string]int{
	"helmet": 1, "helmet2": 1, "helmet3": 1,
	"thunder_clap": 1, "thunder_strike": 1, "thunder_roll": 1, "thunder_peals": 1,
	"thunder_distant": 1, "thunder_gentle": 1,
	"hatch_open": 1, "hatch_close": 1,
	"far_burst": 3, "far_volley": 3, "far_blast": 4,
	"artillery": 10, "incoming": 1, "cannon": 4, "explosion": 5, "case": 1, "breech": 1, "selector": 2,
	"light": 6, "m1919": 8, "heavy": 5, "mortar": 4,
	"mg42_7": 5, "mg42_10": 5, "mg42_13": 5,
	"ricochet": 5, "shell": 4, "damage": 2, "soil": 4, "hit": 1,
	"splash": 6, "plume": 4,
	"belt": 1, "brass": 4, "tree": 2, "rubble": 2, "birds": 1, "radio": 1,
}

func (s *sounds) playHatch(clip string) {
	if s == nil || clip == "" {
		return
	}
	// Reversing mid-climb cancels the previous movement and its impact.
	for _, name := range []string{"hatch_open", "hatch_close"} {
		rl.StopSound(s.fx[name].pool[0])
	}
	s.fx[clip].play(.46, 0, 1)
}

func initSounds() *sounds {
	rl.InitAudioDevice()
	if !rl.IsAudioDeviceReady() {
		return nil
	}
	s := &sounds{fx: make(map[string]*voices), nextBird: 180}
	s.music = rl.LoadMusicStreamFromMemory(".mp3", menuTrack, int32(len(menuTrack)))
	s.music.Looping = true
	for i, name := range engineNames {
		s.motors[i].load(name)
	}
	s.aircraft.load("aircraft")
	s.weather.rain.load("rainfall")
	s.weather.cabin.load("rain_cabin")
	s.weather.wind.load("wind")
	s.surf.load("surf")
	s.river.load("river")
	for name, n := range pools {
		data := recording(name)
		wave := rl.LoadWaveFromMemory(".wav", data, int32(len(data)))
		snd := rl.LoadSoundFromWave(wave)
		rl.UnloadWave(wave)
		v := &voices{pool: []rl.Sound{snd}}
		for len(v.pool) < n {
			v.pool = append(v.pool, rl.LoadSoundAlias(snd))
		}
		s.fx[name] = v
	}
	return s
}

func (s *sounds) updateMenuMusic(active bool) {
	if s == nil || !rl.IsMusicValid(s.music) {
		return
	}
	playing := rl.IsMusicStreamPlaying(s.music)
	if !active {
		if playing {
			rl.StopMusicStream(s.music)
		}
		return
	}
	if !playing {
		rl.PlayMusicStream(s.music)
		// The first downbeat follows an almost silent 4.8-second lead-in.
		rl.SeekMusicStream(s.music, 4.5)
	}
	rl.UpdateMusicStream(s.music)
}

func (s *sounds) stop() {
	if s == nil {
		return
	}
	for i := range s.motors {
		s.motors[i].stop()
	}
	s.aircraft.stop()
	s.weather.rain.stop()
	s.weather.cabin.stop()
	s.weather.wind.stop()
	s.surf.stop()
	s.river.stop()
	s.weather.previous, s.weather.nextDrop = 0, 0
	for _, v := range s.fx {
		for _, clip := range v.pool {
			rl.StopSound(clip)
		}
	}
}
func (s *sounds) close() {
	if s == nil {
		return
	}
	s.stop()
	if rl.IsMusicValid(s.music) {
		rl.UnloadMusicStream(s.music)
	}
	for _, v := range s.fx {
		for _, clip := range v.pool[1:] {
			rl.UnloadSoundAlias(clip)
		}
		rl.UnloadSound(v.pool[0])
	}
	for _, m := range s.motors {
		rl.UnloadMusicStream(m.stream)
	}
	rl.UnloadMusicStream(s.aircraft.stream)
	rl.UnloadMusicStream(s.weather.rain.stream)
	rl.UnloadMusicStream(s.weather.cabin.stream)
	rl.UnloadMusicStream(s.weather.wind.stream)
	rl.UnloadMusicStream(s.surf.stream)
	rl.UnloadMusicStream(s.river.stream)
	rl.CloseAudioDevice()
}

// Each family has a continuous idle. The closest vehicle of that type
// sets the load and direction of the background engine.
func engineFamily(u *sim.Unit) sim.Vehicle {
	if u.Type == sim.HalfTrack {
		return sim.Stuart
	}
	return u.Type
}

func engineMix(u *sim.Unit, distance float64, inside bool) (float64, float64) {
	speed := math.Abs(u.Speed) / u.Spec().Road
	load := math.Min(1, speed*1.35)
	pitch := .95 + load*.67
	gain := [3]float64{.34, .26, .18}[engineFamily(u)] + .12*load
	if distance > 0 {
		gain *= .46 / (1 + distance/10)
	}
	if inside {
		gain *= .84
	}
	if u.Engine {
		pitch *= .77
		gain *= .86
	}
	return gain, pitch
}

// Raylib pans from -1 (left) to +1 (right). Positive yaw turns right.
func stereoPan(bearing, yaw float64) float64 {
	return math.Sin(bearing - yaw)
}

func (s *sounds) engines(w *sim.World, o optics) {
	player := w.Player()
	dt := float64(rl.GetFrameTime())
	for i := range s.motors {
		m := &s.motors[i]
		volume, pitch, pan := 0., 1., 0.
		best := 52.
		for _, u := range w.Units {
			if u.HP <= 0 || int(engineFamily(u)) != i || u.Arrival > w.Tick || u.Type == sim.Jeep && !u.IsJeep() {
				continue
			}
			v := u.Pos.Sub(player.Pos)
			d := v.Len()
			if d >= best {
				continue
			}
			best = d
			volume, pitch = engineMix(u, d, o.view == sim.Main && !player.HasDriver())
			pan = 0
			if d > 1 {
				pan = .76 * stereoPan(v.Heading(), o.direction(player).Yaw)
			}
		}
		m.mix(volume, pitch, pan, dt)
	}
}

func (m *soundLoop) load(name string) {
	m.data = recording(name)
	m.stream = rl.LoadMusicStreamFromMemory(".wav", m.data, int32(len(m.data)))
	m.stream.Looping = true
	m.pitch = 1
}

func (m *soundLoop) stop() {
	rl.StopMusicStream(m.stream)
	m.volume = 0
}

func (m *soundLoop) mix(volume, pitch, pan, dt float64) {
	m.pitch += (pitch - m.pitch) * (1 - math.Exp(-dt*5))
	m.volume += (volume - m.volume) * (1 - math.Exp(-dt*10))
	if m.volume < .001 && volume == 0 {
		if rl.IsMusicStreamPlaying(m.stream) {
			rl.StopMusicStream(m.stream)
		}
		return
	}
	rl.SetMusicVolume(m.stream, float32(m.volume))
	rl.SetMusicPitch(m.stream, float32(m.pitch))
	rl.SetMusicPan(m.stream, float32(pan))
	if !rl.IsMusicStreamPlaying(m.stream) {
		rl.PlayMusicStream(m.stream)
	}
	rl.UpdateMusicStream(m.stream)
}

func (s *sounds) distant(v distantReport, u *sim.Unit, o optics) {
	if s == nil {
		return
	}
	gain := .142 * 1450 / v.distance
	if o.view == sim.Main && !u.HasDriver() {
		gain *= .76
	}
	pan := .64 * stereoPan(v.bearing, o.direction(u).Yaw)
	s.fx[v.clip].play(float32(gain), float32(pan), float32(v.pitch))
}

// A distant orbit becomes a directional fly-by. Approximate Doppler
// shift using the same slant distance as the volume attenuation.
func aircraftMix(w *sim.World, yaw float64) (gain, pitch, pan float64) {
	if r := w.Flight; r != nil {
		t := r.Time(w.Tick, 0)
		pose, next := r.Pose(t), r.Pose(t+.05)
		delta := pose.Pos.Sub(w.Player().Pos)
		d := math.Hypot(delta.Len(), pose.Height)
		approach := (d - math.Hypot(next.Pos.Sub(w.Player().Pos).Len(), next.Height)) / .05
		return .84 / (1 + d/105) * min(1, max(0, 12-t)), 343 / (343 - approach), .85 * stereoPan(delta.Heading(), yaw)
	}
	if w.AircraftReady() {
		a := float64(w.Tick) * sim.DT * .091
		return .062 + .017*math.Cos(a), .83 + .035*math.Sin(a), .43 * stereoPan(a, yaw)
	}
	return 0, 1, 0
}

func (s *sounds) update(w *sim.World, o optics) {
	if s == nil {
		return
	}
	s.engines(w, o)
	gain, pitch, pan := aircraftMix(w, o.direction(w.Player()).Yaw)
	s.aircraft.mix(gain, pitch, pan, float64(rl.GetFrameTime()))
	s.playWeather(w, o)
	c := w.Cues
	if c.Hit && !rl.IsSoundPlaying(s.fx["hit"].pool[0]) {
		s.fx["hit"].play(.18, 0, 1)
	}
	if c.EquipmentDamage {
		s.fx["damage"].play(.64, 0, 1)
	}
	if c.Radio && !rl.IsSoundPlaying(s.fx["radio"].pool[0]) {
		s.fx["radio"].play(.54, 0, 1)
	}
	if c.Incoming {
		v := c.IncomingAt.Sub(w.Player().Pos)
		pan := .78 * stereoPan(v.Heading(), o.direction(w.Player()).Yaw)
		s.fx["incoming"].play(float32(.45/(1+v.Len()/100)), float32(pan), 1+.056*float32(math.Sin(float64(w.Tick))))
	}
	if c.Selector {
		s.fx["selector"].play(.45, 0, 1)
	}
	if c.Eject {
		s.fx["case"].play(.39, -.22, .97)
	}
	if c.Breech {
		s.fx["breech"].play(.42, -.02, 1)
	}
	if c.Brass {
		s.fx["brass"].play(.105, .36, .94)
	}
	if c.Belt {
		s.fx["belt"].play(.31, -.14, 1)
	}
	if w.Tick >= s.nextBird || s.nextBird-w.Tick > 800 {
		if daylight := w.Daylight(); !w.Winter() && daylight > 0 && w.Rain() < .15 {
			s.fx["birds"].play(.115*float32(daylight), -.28, 1)
		}
		s.nextBird = w.Tick + 680 + w.Tick%221
	}
	u := w.Player()
	// One artillery salvo may hit a dozen obstacles in a single frame.
	// Keep the nearest report of each type rather than adding them all.
	var nearest [3]*sim.Event
	for i := range w.Events {
		e := &w.Events[i]
		if !e.Blast || e.Artillery || e.Impact {
			s.report(*e, u, o, w.Tick)
			continue
		}
		group := 0
		if e.Debris != nil {
			group = 1
			if e.Debris.Kind == sim.Tree || e.Debris.Kind == sim.Hedge {
				group = 2
			}
		}
		if nearest[group] == nil || nearest[group].From.Sub(u.Pos).Len() > e.From.Sub(u.Pos).Len() {
			nearest[group] = e
		}
	}
	for _, e := range nearest {
		if e != nil {
			s.report(*e, u, o, w.Tick)
		}
	}
}

func playImpact(e sim.Event, play func(string, float64, float64)) {
	if e.Water {
		if e.Heavy {
			play("plume", .76, .93)
			if e.Blast {
				play("explosion", .36, .86)
			}
		} else {
			play("splash", .34, 1.17)
		}
		return
	}
	if e.Phosphorus {
		play("explosion", .48, 1.48)
		return
	}
	// Keep the metallic crack distinct from the boom of HE on armor.
	if e.Blast {
		pitch := 1.12
		if e.Metal {
			pitch = .91
		}
		if e.Weapon == sim.Petard {
			pitch = .74
		}
		play("explosion", .92, pitch)
		return
	}
	switch {
	case e.Metal && e.Heavy:
		play("shell", .94, 1)
	case e.Soft:
		return
	case e.Metal:
		play("ricochet", .42, 1.08)
	case e.Heavy:
		play("soil", .26*1.8, 1.28*.64)
	default:
		play("soil", .26, 1.28)
	}
}

func (s *sounds) report(e sim.Event, u *sim.Unit, o optics, tick int) {
	if e.Weapon == sim.Grenade && !e.Impact {
		return
	}
	v := e.From.Sub(u.Pos)
	if e.Impact {
		v = e.To.Sub(u.Pos)
	}
	pan := 0.
	if v.Len() > 1 {
		pan = .84 * stereoPan(v.Heading(), o.direction(u).Yaw)
	}
	falloff := 49.
	if e.Artillery {
		falloff = 107
	}
	volume := 1 / (1 + v.Len()/falloff)
	if o.view == sim.Main && !u.HasDriver() {
		volume *= .82
	}
	playReport(e, tick, func(name string, gain, pitch float64) {
		s.fx[name].play(float32(volume*gain), float32(pan), float32(pitch))
	})
}

func playReport(e sim.Event, tick int, emit func(string, float64, float64)) {
	variation := 1 + .036*math.Sin(float64(tick)*1.41+e.To.X)
	play := func(name string, gain, pitch float64) {
		emit(name, gain, pitch*variation)
	}
	if e.Impact {
		playImpact(e, play)
		return
	}
	name, gain, pitch := "light", .49, 1.
	switch {
	case e.Artillery:
		name, gain, pitch = "artillery", .7, 1.05
		switch e.Mode {
		case sim.LightArtillery, sim.Mortars:
			gain, pitch = .6, 1.2
		case sim.Concentrated:
			gain, pitch = .87, .85
		case sim.Naval, sim.Bomb:
			gain, pitch = 1, .62
		}
		if e.Water {
			play("plume", .86, pitch)
			gain *= .52
		}
	case e.Debris != nil:
		name, gain = "rubble", .53
		if e.Debris.Kind == sim.Tree || e.Debris.Kind == sim.Hedge {
			name = "tree"
		}
	case e.Blast:
		name, gain = "explosion", .94
	case e.Weapon == sim.Panzerfaust:
		name, gain, pitch = "cannon", .62, 1.38
	case e.Shooter != nil && (e.Shooter.Role == "M21" || e.Shooter.Role == "MORT"):
		// Other indirect batteries share the mortar projectile.
		name, gain = "mortar", .68
	case e.Heavy:
		name, gain = "cannon", .89
		if e.Weapon == sim.Guns[sim.Stuart] {
			pitch = 1.22
		}
	case e.Weapon == sim.Guns[sim.Pillbox]:
		// One simulation event represents a burst. Pitch shifts would
		// also change the recorded 50 ms interval between shots.
		bursts := [...]string{"mg42_7", "mg42_10", "mg42_13"}
		phase := uint(math.Abs(e.From.X) + math.Abs(e.From.Z))
		emit(bursts[(uint(tick)+phase)%uint(len(bursts))], .55, 1)
		return
	case e.Weapon == sim.Heavy || e.Weapon == sim.QuadHeavy:
		name, gain = "heavy", .65
	case e.Weapon == sim.Light && (e.Shooter == nil || !e.Shooter.Enemy),
		e.Weapon == sim.Guns[sim.Jeep] && e.Shooter != nil && e.Shooter.IsJeep():
		name, gain = "m1919", .49
	}
	play(name, gain, pitch)
}
