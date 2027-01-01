package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"trackattack/src/sim"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func useLanguage(t *testing.T, lang string) {
	t.Helper()
	old := language
	language = lang
	t.Cleanup(func() { language = old })
}

func TestLanguageProfile(t *testing.T) {
	useLanguage(t, english)
	path := filepath.Join(t.TempDir(), "progress.json")
	if readProfile(path).Language != english {
		t.Fatal("new profile should use English")
	}
	for _, data := range []string{`{"Nickname":"Play","Completed":2}`, `{"Nickname":"Play","Completed":2,"Language":"unknown"}`} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		a := app{p: readProfile(path), path: path}
		if a.p.Language != english || a.p.Completed != 2 {
			t.Fatal("expected English with existing progress")
		}
		a.switchLanguage()
		if tr("Settings") != "Paramètres" {
			t.Fatal("language change did not take effect immediately")
		}
		a.save()
		saved := readProfile(path)
		if saved.Language != french || saved.Nickname != "Play" || saved.Completed != 2 || saved.Keys != defaults {
			t.Fatalf("profile did not round-trip: %+v", saved)
		}
		a.switchLanguage()
		if tr("Settings") != "Settings" || a.p.Language != english {
			t.Fatal("could not restore English")
		}
	}
}

func TestFrenchContent(t *testing.T) {
	useLanguage(t, french)
	check := func(s string) {
		t.Helper()
		if tr(s) == s {
			t.Errorf("missing French text for %q", s)
		}
	}
	for _, action := range controls {
		if _, ok := frenchText[action.label]; !ok {
			t.Errorf("missing control %q", action.label)
		}
	}
	for _, cards := range catalogue {
		for _, v := range cards {
			check(v.note)
			if strings.Contains(v.description(), "%") {
				t.Errorf("unformatted description for %s", v.name)
			}
			check(v.silhouette)
		}
	}
	for i, lesson := range sim.Missions {
		check(lesson.Title)
		check(lesson.Area)
		check(lesson.Goal)
		check(lesson.Hint)
		for _, goal := range sim.Mission(i, 1).Battle.Op().Objectives {
			check(goal.Text)
		}
	}
	for _, atlas := range []*sim.Atlas{sim.Normandy, sim.ArdennesAtlas()} {
		for i, op := range atlas.Missions {
			switch op.Title {
			case "Utah Beach", "Omaha Beach – Bloody Omaha", "Villers-Bocage", "Mont Pinçon", "Vire", "Saint-Lambert-sur-Dive", "Dom Bütgenbach", "Parker's Crossroads", "Skyline Drive":
				// Proper names stay as written.
			default:
				check(op.Title)
			}
			check(op.Victory)
			check(op.Defeat)
			check(missionNote(op.ID, 0))
			for _, goal := range op.Objectives {
				check(goal.Text)
			}
			if !atlas.Winter {
				for entry := range sim.Entries(i + 1) {
					check(missionNote(op.ID, entry))
				}
			}
		}
	}
}

func TestFrenchPlaceholders(t *testing.T) {
	placeholders := regexp.MustCompile(`%[-+0-9.]*[a-z%]|\{[a-z]+\}`)
	for key, value := range frenchText {
		if value == "" || !slices.Equal(placeholders.FindAllString(key, -1), placeholders.FindAllString(value, -1)) {
			t.Errorf("translation changes placeholders: %q -> %q", key, value)
		}
	}
	for _, rule := range frenchReports {
		if strings.Count(rule.format, "%s") != rule.pattern.NumSubexp() {
			t.Errorf("invalid report format %q", rule.format)
		}
	}
}

func TestLocalReportsAndBindings(t *testing.T) {
	useLanguage(t, french)
	b := defaults
	b[cycleAmmo] = rl.KeyF8
	b[fire] = rl.KeySpace
	for source, want := range map[string]string{
		"Zoom · Center crosshair · {fire} AP":         "Zoomez · Centrez le réticule · ESPACE AP",
		"Selected ammunition empty · F to change":     "Munition épuisée · F8 pour changer",
		"Wave 2/3 · Armor NW · Next in 0:30 · 4/6":    "Vague 2/3 · Blindés au NO · Prochaine dans 0:30 · 4/6",
		"2 × M21 Mortar · Naval support":              "2 × M21 Mortier · Appui naval",
		"No. 3 · Hold the area · 20/90 s · Contested": "N° 3 · Tenez la zone · 20/90 s · Disputé",
		"M4 Sherman · Damage · Left track":            "M4 Sherman · Dégâts · Chenille gauche",
		"Recovery · No. 2 · Repairs · 3 s":            "Dépannage · N° 2 · Réparations · 3 s",
		"Unknown message":                             "Unknown message",
	} {
		if got := b.prompt(source); got != want {
			t.Errorf("%q: got %q, want %q", source, got, want)
		}
	}
	w := sim.ArdennesMission(1, 1)
	w.Notify("Objective 1 complete")
	if report(w.Message) != "Objectif 1 atteint" || w.Message != "Objective 1 complete" || w.Battle.Op().Title != "The Monschau line" {
		t.Fatal("display translation must leave shared state in English")
	}
	language = english
	if report(w.Message) != w.Message || b.prompt("{fire}") != "SPACE" {
		t.Fatal("English UI lost the original report or binding")
	}
}

func TestFieldOrdersLanguage(t *testing.T) {
	useLanguage(t, french)
	for n := 1; n <= len(sim.Normandy.Missions); n++ {
		hint := sim.FieldHint(n)
		if hint == "" {
			continue
		}
		op := sim.Normandy.FieldOpening(n).Operation
		if report(hint) == hint || report(op.Defeat) == op.Defeat {
			t.Errorf("missing field orders M%d %q", n, op.Defeat)
		}
		for _, g := range op.Objectives {
			if tr(g.Text) == g.Text {
				t.Errorf("%s: %s", op.ID, g.Text)
			}
		}
	}
	k := bindings{}
	k[passengers] = rl.KeyK
	k[areaKey] = rl.KeyY
	for _, lang := range []string{english, french} {
		language = lang
		for n, key := range map[int]string{11: "K", 8: "Y"} {
			prompt := k.prompt(sim.FieldHint(n))
			if strings.Contains(prompt, "{") || !strings.Contains(prompt, key) {
				t.Error(prompt)
			}
		}
	}
}

func TestWinterOrdersLocalized(t *testing.T) {
	useLanguage(t, french)
	for i := range sim.ArdennesAtlas().Missions {
		m := sim.ArdennesAtlas().FieldOpening(i + 1)
		for _, goal := range m.Operation.Objectives {
			if tr(goal.Text) == goal.Text {
				t.Error(goal.Text)
			}
		}
		if hint := sim.WinterHint(i + 1); tr(hint) == hint {
			t.Error(hint)
		}
		if report(m.Defeat) == m.Defeat {
			t.Error(m.Defeat)
		}
	}
	k := defaults
	k[winterOrder] = rl.KeyF8
	k[binoculars] = rl.KeyF9
	if msg := k.prompt(sim.WinterHint(8)); !strings.Contains(msg, "F9") || !strings.Contains(msg, "Jumelles") {
		t.Error(msg)
	}
	for _, n := range []int{8, 10} {
		w := sim.PrepareArdennes(n, 1, sim.Ardennes, nil).DeployDraft()
		if msg := k.prompt(w.Dispatch()); !strings.Contains(msg, k.name(winterOrder)) || strings.Contains(msg, "{") {
			t.Error(msg)
		}
	}
}
