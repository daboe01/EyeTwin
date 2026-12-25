// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

// Package iolm liest Ausdrucke von IOLMaster 700 und 500 (Text, beim 700 auch die Kontrollbilder) und überführt sie physikalisch
// in das Augenmodell: Biometrie → Geometrie, Vorderabschnitts-OCT → Linsentrübung,
// Frontalbild → Pupillendurchmesser, Fixations-OCT → Kennwerte der Fovea (nur Hinweise).
package iolm

import (
	"regexp"
	"strconv"
	"strings"
)

// Biometry enthält die Messwerte eines Auges (fehlend = 0).
type Biometry struct {
	Eye    string  `json:"eye"`
	AL     float64 `json:"al"`
	ACD    float64 `json:"acd"`
	LT     float64 `json:"lt"`
	CCT    float64 `json:"cct"` // µm
	WTW    float64 `json:"wtw"`
	K1     float64 `json:"k1"` // dpt
	K1Axis float64 `json:"k1Axis"`
	K2     float64 `json:"k2"`
	K2Axis float64 `json:"k2Axis"`
	TK1    float64 `json:"tk1"`
	TK2    float64 `json:"tk2"`
	TKAxis float64 `json:"tkAxis"`
	RefSph float64 `json:"refSph"`
	RefCyl float64 `json:"refCyl"`
	RefAx  float64 `json:"refAxis"`
	HasRef bool    `json:"hasRef"`
	Status string  `json:"status"` // z.B. "phak", "pseudophak"
	Pupil  float64 `json:"pupil"`  // mm (gedruckt)
	Visus  float64 `json:"visus"`  // am Gerät eingetragener Visus (dezimal)
	Target float64 `json:"target"` // Zielrefraktion (dpt)
	HasTgt bool    `json:"hasTarget"`
	LVC    string  `json:"lvc"`    // Vorbehandlung laut Ausdruck: "" (unbekannt), "keine" oder z. B. "LASIK"
	Device string  `json:"device"` // "700" | "500" | ""
	Found  int     `json:"found"`
}

var num = `([-+]?[0-9]+(?:[.,][0-9]+)?)`

func pf(s string) float64 {
	v, _ := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	return v
}

func find(text string, labels []string, unit string) (float64, bool) {
	for _, l := range labels {
		re := regexp.MustCompile(`(?i)(?:^|[^A-Za-z])` + l + `\s*[:=]?\s*` + num + `\s*` + unit)
		if m := re.FindStringSubmatch(text); m != nil {
			return pf(m[1]), true
		}
	}
	return 0, false
}

// keratometry: "K1: 42,65 D @ 6°" oder "K1: 7,91 mm @ 6°"
func findK(text, label string) (val, axis float64, ok bool) {
	re := regexp.MustCompile(`(?i)(?:^|[^A-Za-z])` + label + `\s*[:=]?\s*` + num + `\s*(dpt|D|mm)?\s*(?:/\s*[0-9.,]+\s*(?:dpt|D)\s*)?(?:@|×|x|bei)?\s*` + num + `?\s*°?`)
	m := re.FindStringSubmatch(text)
	if m == nil {
		return 0, 0, false
	}
	v := pf(m[1])
	if strings.EqualFold(m[2], "mm") || (v > 4 && v < 12) {
		v = 337.5 / v // Radius → Keratometerwert
	}
	a := 0.0
	if m[3] != "" {
		a = pf(m[3])
	}
	return v, a, true
}

// ParseBiometry liest die Messwerte aus dem Text eines Auges (einer Spalte des Ausdrucks).
func ParseBiometry(text string) Biometry {
	b := Biometry{}
	t := strings.ReplaceAll(text, "\u00a0", " ")
	switch {
	case regexp.MustCompile(`(?i)Advanced Technology|Komp\.\s*AL|SNR\s*=`).MatchString(t):
		b.Device = "500"
	case regexp.MustCompile(`(?i)IOLMaster\s*700|\bZHD\b|\bLD\s*:|\bLVC\b`).MatchString(t):
		b.Device = "700"
	}
	// Zielrefraktion zuerst lesen und entfernen, damit sie nicht als gemessene Refraktion gilt
	tgt := regexp.MustCompile(`(?i)Ziel\s*-?\s*Ref\w*\.?\s*:?\s*` + num + `?\s*(?:dpt|D)?`)
	if m := tgt.FindStringSubmatch(t); m != nil && m[1] != "" {
		b.Target, b.HasTgt = pf(m[1]), true
	}
	t = tgt.ReplaceAllString(t, " ")
	set := func(dst *float64, labels []string, unit string, lo, hi float64) {
		if v, ok := find(t, labels, unit); ok && v >= lo && v <= hi {
			*dst = v
			b.Found++
		}
	}
	set(&b.AL, []string{`Komp\.\s*AL`, `AL`, `Achsl[äa]nge`, `Axial length`}, `mm`, 14, 40)
	set(&b.ACD, []string{`ACD`, `VKT`, `Vorderkammertiefe`}, `mm`, 1, 7)
	set(&b.LT, []string{`LT`, `LD`, `Linsendicke`, `Lens thickness`}, `mm`, 0.5, 8)
	set(&b.CCT, []string{`CCT`, `Hornhautdicke`, `ZHD`}, `(?:µm|um|μm)`, 250, 1300)
	set(&b.WTW, []string{`WTW`, `WZW`, `Wei[ßs]-zu-Wei[ßs]`, `White-to-white`}, `mm`, 8, 15)
	set(&b.Pupil, []string{`Pup`, `P\s*:`}, `mm`, 0.8, 10)
	b.Found -= btoi(b.Pupil > 0) // zählt nicht für die Seitenwahl
	if m := regexp.MustCompile(`(?i)(?:^|[^A-Za-z])(?:VA|Visus)\s*:\s*([0-9]+[.,][0-9]+)`).FindStringSubmatch(t); m != nil {
		if v := pf(m[1]); v > 0 && v <= 2.5 {
			b.Visus = v
		}
	}
	if m := regexp.MustCompile(`(?i)LVC\s*:\s*([A-Za-zäöü-]{3,})`).FindStringSubmatch(t); m != nil && !strings.HasPrefix(strings.ToLower(m[1]), "lvc") {
		b.LVC = m[1]
		if l := strings.ToLower(m[1]); strings.HasPrefix(l, "unbeh") || strings.HasPrefix(l, "untreat") {
			b.LVC = "keine"
		}
	}
	// Radien zuerst: Sie sind vom eingestellten Keratometerindex (1,3375 oder 1,332) unabhängig
	k := func(labels ...string) (float64, float64, bool) {
		for _, l := range labels {
			if v, a, ok := findK(t, l); ok && v > 25 && v < 75 {
				return v, a, true
			}
		}
		return 0, 0, false
	}
	if v, a, ok := k(`R1`, `K1`); ok {
		b.K1, b.K1Axis = v, a
		b.Found++
	}
	if v, a, ok := k(`R2`, `K2`); ok {
		b.K2, b.K2Axis = v, a
		b.Found++
	}
	if v, a, ok := k(`TR1`, `TK1`); ok {
		b.TK1, b.TKAxis = v, a
	}
	if v, _, ok := k(`TR2`, `TK2`); ok {
		b.TK2 = v
	}
	// Refraktion: "Ref: -1,25 D / -0,50 D @ 90°" bzw. "Ref: -1,25 -0,50 x 90"
	re := regexp.MustCompile(`(?i)(?:Ref|Refraktion|Refraction)\s*[:=]?\s*` + num + `\s*(?:dpt|D)?\s*(?:/|cyl)?\s*` + num + `?\s*(?:dpt|D)?\s*(?:@|×|x|A)?\s*` + num + `?`)
	if m := re.FindStringSubmatch(t); m != nil {
		b.RefSph = pf(m[1])
		if m[2] != "" {
			b.RefCyl = pf(m[2])
		}
		if m[3] != "" {
			b.RefAx = pf(m[3])
		}
		b.HasRef = true
	}
	// Linsenstatus: das beschriftete Feld zählt; ohne Beschriftung nur eine Zeile, die mit dem Wort beginnt. Ein bloßes
	// „IOL" am Zeilenanfang ist die Überschrift der IOL-Tabelle und kein Linsenstatus.
	for _, re := range []string{`(?im)\b(?:LS|Linsenstatus|Lens status|Status)\s*[:=]?\s*(pseudo[a-zä]*|aphak[a-z]*|phak[a-z]*|IOL\b)`, `(?im)^\s*(pseudophak[a-z]*|aphak[a-z]*|phak[a-z]*)\s*$`} {
		m := regexp.MustCompile(re).FindStringSubmatch(t)
		if m == nil {
			continue
		}
		v := strings.ToLower(m[1])
		switch {
		case strings.HasPrefix(v, "pseudo") || v == "iol":
			b.Status = "pseudophak"
		case strings.HasPrefix(v, "aphak"):
			b.Status = "aphak"
		case strings.HasPrefix(v, "phak"):
			b.Status = "phak"
		}
		break
	}
	return b
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// EyeLabel schätzt, ob ein Textblock zum rechten (OD) oder linken Auge (OS) gehört.
func EyeLabel(text string) string {
	od := len(regexp.MustCompile(`(?i)\b(OD|rechts|right)\b`).FindAllString(text, -1))
	os := len(regexp.MustCompile(`(?i)\b(OS|links|left)\b`).FindAllString(text, -1))
	if od > os {
		return "OD"
	}
	if os > od {
		return "OS"
	}
	return ""
}
