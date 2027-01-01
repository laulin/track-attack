package main

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	english = "en"
	french  = "fr"
)

// Only the local UI reads this setting. Worlds and LAN packets always keep
// their English strings, even when the host changes language during play.
var language = english

func tr(s string) string {
	if language == french {
		if t, ok := frenchText[s]; ok {
			return t
		}
	}
	return s
}

func (a *app) switchLanguage() {
	if a.p.Language == french {
		a.p.Language = english
	} else {
		a.p.Language = french
	}
	language = a.p.Language
}

func dateLabel(s string) string {
	date, _, _ := strings.Cut(s, ", ")
	if language == french {
		return frenchMonths.Replace(tr(date))
	}
	return date
}

var frenchMonths = strings.NewReplacer(
	"June", "juin", "July", "juillet", "August", "août",
	"September", "septembre", "Dec ", "déc. ", "Jan ", "janv. ",
)

// Reports can arrive preformatted from the host or a saved game. Translate
// complete sentences first, then individual fields in composite reports.
// Never pass player input (names, addresses, invitations) through this path.
func report(s string) string {
	if language != french || s == "" {
		return s
	}
	if t, ok := frenchText[s]; ok {
		return t
	}
	if strings.Contains(s, " · ") {
		fields := strings.Split(s, " · ")
		for i, field := range fields {
			fields[i] = report(strings.TrimSpace(field))
		}
		return strings.Join(fields, " · ")
	}
	for _, rule := range frenchReports {
		if match := rule.pattern.FindStringSubmatch(s); match != nil {
			args := make([]any, len(match)-1)
			for i, value := range match[1:] {
				args[i] = tr(value)
			}
			return fmt.Sprintf(rule.format, args...)
		}
	}
	return s
}

type reportRule struct {
	pattern *regexp.Regexp
	format  string
}

func reportPattern(pattern, format string) reportRule {
	return reportRule{regexp.MustCompile("^" + pattern + "$"), format}
}

var frenchReports = []reportRule{
	reportPattern(`Return scout #([0-9]+) to the trail`, "Ramenez l’éclaireur n°%s au sentier"),
	reportPattern(`([0-9]+) × (.+)`, "%s × %s"),
	reportPattern(`(.+) AT gun`, "Canon AC de %s"),
	reportPattern(`Main gun (.+)`, "Canon %s"),
	reportPattern(`(.+) lost`, "Perte de %s"),
	reportPattern(`(.+) lost in ([0-9]+) s`, "Perte de %s dans %s s"),
	reportPattern(`Return within ([0-9]+) m`, "Revenez à moins de %s m"),
	reportPattern(`Send a unit within ([0-9]+) m`, "Envoyez une unité à moins de %s m"),
	reportPattern(`Vehicle ([0-9]+)`, "Véhicule %s"),
	reportPattern(`Group ([0-9]+)`, "Groupe %s"),
	reportPattern(`Group ([0-9]+) is empty`, "Le groupe %s est vide"),
	reportPattern(`([0-9]+) vehicles`, "%s véhicules"),
	reportPattern(`First impact in ([0-9]+) s`, "Premier impact dans %s s"),
	reportPattern(`Wave ([0-9]+/[0-9]+)`, "Vague %s"),
	reportPattern(`Wave ([0-9]+) of 3`, "Vague %s sur 3"),
	reportPattern(`Armor from ([A-Z]+)`, "Blindés venant du %s"),
	reportPattern(`Armor ([A-Z]+)`, "Blindés au %s"),
	reportPattern(`(.+) approaching from ([A-Z]+)`, "%s en approche du %s"),
	reportPattern(`Reach Höfen or wait ([0-9:]+)`, "Rejoignez Höfen ou attendez %s"),
	reportPattern(`Next in ([0-9:]+)`, "Prochaine dans %s"),
	reportPattern(`([0-9.:]+) s left`, "Encore %s s"),
	reportPattern(`([0-9:]+) left`, "Reste %s"),
	reportPattern(`Hostiles within 150 m: ([0-9]+)`, "Ennemis à moins de 150 m · %s"),
	reportPattern(`Outside target ([0-9]+)`, "Hors de la cible %s"),
	reportPattern(`Objective ([0-9]+) complete`, "Objectif %s atteint"),
	reportPattern(`Air raid ([0-9]+)/4`, "Raid aérien %s/4"),
	reportPattern(`Bridge ([0-9]+) HP`, "Pont %s PV"),
	reportPattern(`([0-9]+) HP`, "%s PV"),
	reportPattern(`([0-9]+) remaining`, "Encore %s"),
	reportPattern(`([0-9]+) m to deployment`, "Déploiement à %s m"),
	reportPattern(`([0-9]+) m to deployment    \{travel\}   Travel options`, "Déploiement à %s m    {travel}   Trajet"),
	reportPattern(`\{travel\}   Travel to ([MA][0-9]+)    \{confirm\}   Report    Camps available`, "{travel}   Rejoindre %s    {confirm}   Bilan    Camps ouverts"),
	reportPattern(`Return within ([0-9]+) m of Lingèvres`, "Revenez à moins de %s m de Lingèvres"),
	reportPattern(`Clear enemies within ([0-9]+) m of Lingèvres`, "Éliminez les ennemis à moins de %s m de Lingèvres"),
	reportPattern(`Panthers left: ([0-9]+)`, "Panther restants · %s"),
	reportPattern(`The bridge is destroyed or still in enemy hands after ([0-9]+) min\.`, "Le pont est détruit ou reste aux mains de l’ennemi après %s min."),
	reportPattern(`Vehicle ([0-9]+) repaired`, "Véhicule %s réparé"),
	reportPattern(`Repairing vehicle ([0-9]+)`, "Réparation du véhicule %s"),
	reportPattern(`No\. ([0-9]+)`, "N° %s"),
	reportPattern(`Retake the position within ([0-9]+) s`, "Reprenez la position en moins de %s s"),
	reportPattern(`Keep the exercise vehicle in slot ([0-9]+)`, "Gardez le véhicule de l’exercice en position %s"),
	reportPattern(`Keep the escort Jeep in slot ([0-9]+)`, "Gardez la Jeep d’escorte en position %s"),
	reportPattern(`Unknown vehicle in slot ([0-9]+)`, "Véhicule inconnu en position %s"),
	reportPattern(`Park vehicle ([0-9]+) at camp`, "Garez le véhicule %s au camp"),
	reportPattern(`Clear space at camp for vehicle ([0-9]+)`, "Faites de la place au camp pour le véhicule %s"),
	reportPattern(`Cannot host on UDP port ([0-9]+)`, "Hébergement impossible sur le port UDP %s"),
}
