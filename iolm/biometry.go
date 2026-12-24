// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

// Package iolm liest IOLMaster-700-Ausdrucke (Text + Kontrollbilder) und überführt sie physikalisch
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
	re := regexp.MustCompile(`(?i)(?:^|[^A-Za-z])` + label + `\s*[:=]?\s*` + num + `\s*(D|dpt|mm)?\s*(?:@|×|x|bei)?\s*` + num + `?\s*°?`)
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
	set := func(dst *float64, labels []string, unit string) {
		if v, ok := find(t, labels, unit); ok {
			*dst = v
			b.Found++
		}
	}
	set(&b.AL, []string{`AL`, `Achsl[äa]nge`, `Axial length`}, `mm`)
	set(&b.ACD, []string{`ACD`, `VKT`, `Vorderkammertiefe`}, `mm`)
	set(&b.LT, []string{`LT`, `Linsendicke`, `Lens thickness`}, `mm`)
	set(&b.CCT, []string{`CCT`, `Hornhautdicke`, `ZHD`}, `(?:µm|um|μm)`)
	set(&b.WTW, []string{`WTW`, `WZW`, `Wei[ßs]-zu-Wei[ßs]`, `White-to-white`}, `mm`)
	if v, a, ok := findK(t, `K1`); ok {
		b.K1, b.K1Axis = v, a
		b.Found++
	}
	if v, a, ok := findK(t, `K2`); ok {
		b.K2, b.K2Axis = v, a
		b.Found++
	}
	if v, a, ok := findK(t, `TK1`); ok {
		b.TK1, b.TKAxis = v, a
	}
	if v, _, ok := findK(t, `TK2`); ok {
		b.TK2 = v
	}
	// Refraktion: "Ref: -1,25 D / -0,50 D @ 90°" bzw. "Ref: -1,25 -0,50 x 90"
	re := regexp.MustCompile(`(?i)(?:Ref|Refraktion|Refraction)\s*[:=]?\s*` + num + `\s*(?:D|dpt)?\s*(?:/|cyl)?\s*` + num + `?\s*(?:D|dpt)?\s*(?:@|×|x|A)?\s*` + num + `?`)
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
	if m := regexp.MustCompile(`(?i)(?:LS|Linsenstatus|Lens status)\s*[:=]?\s*([A-Za-zä]+)`).FindStringSubmatch(t); m != nil {
		v := strings.ToLower(m[1])
		switch {
		case strings.HasPrefix(v, "pseudo") || v == "iol":
			b.Status = "pseudophak"
		case strings.HasPrefix(v, "aphak"):
			b.Status = "aphak"
		case strings.HasPrefix(v, "phak"):
			b.Status = "phak"
		}
	}
	return b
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
