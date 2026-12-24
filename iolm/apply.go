// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package iolm

import (
	"fmt"
	"math"

	"augenzwilling/eye"
)

// ApplyOpts steuert, welche Befunde in die Konfiguration übernommen werden.
type ApplyOpts struct {
	Biometry bool `json:"biometry"`
	Pupil    bool `json:"pupil"`
	Cataract bool `json:"cataract"`
}

// Apply überträgt Biometrie und Bildbefunde in eine Konfiguration.
func Apply(c eye.Config, b Biometry, ld *LensDensity, pr *PupilResult, o ApplyOpts) (eye.Config, []string, []string) {
	var ch, warn []string
	add := func(f string, a ...interface{}) { ch = append(ch, fmt.Sprintf(f, a...)) }
	if o.Biometry {
		if b.CCT > 300 && b.CCT < 1200 {
			c.Cornea.CCTUm = b.CCT
			add("Pachymetrie %.0f µm", b.CCT)
		}
		if b.AL > 15 && b.AL < 40 {
			c.Eye.AxialLength = b.AL
			add("Achslänge %.2f mm", b.AL)
		}
		if b.K1 > 30 && b.K2 > 30 {
			// Keratometerwerte (n=1,3375) → Vorderflächenradien; Rückfläche nach Navarro-Verhältnis
			r1, r2 := 337.5/b.K1, 337.5/b.K2
			flat, steep, ax := r1, r2, b.K1Axis
			if r2 > r1 {
				flat, steep, ax = r2, r1, b.K2Axis
			}
			c.Cornea.AntRFlat, c.Cornea.AntRSteep, c.Cornea.AntAxis = flat, steep, ax
			c.Cornea.PostRFlat, c.Cornea.PostRSteep, c.Cornea.PostAxis = 0.842*flat, 0.842*steep, ax
			add("Hornhaut: K1 %.2f dpt @%.0f°, K2 %.2f dpt @%.0f° → R %.2f / %.2f mm (Achse flach %.0f°)", b.K1, b.K1Axis, b.K2, b.K2Axis, flat, steep, ax)
			if b.TK1 > 30 && b.TK2 > 30 {
				warn = append(warn, "Total-Keratometrie (TK) vorhanden; die Rückfläche wird dennoch aus dem Navarro-Verhältnis abgeleitet")
			}
		}
		if b.ACD > 1 && b.ACD < 6 {
			cct := c.Cornea.CCTUm / 1000
			if b.Status == "pseudophak" {
				// ACD bei Pseudophakie: Abstand Epithel – IOL-Vorderfläche
				c.Lens.Type = "iol"
				c.Lens.IOL.PositionMm = b.ACD + c.Cornea.TearUm/1000
				add("Pseudophakie erkannt: IOL-Vorderfläche bei %.2f mm", b.ACD)
			} else {
				c.Eye.ACD = b.ACD - cct
				add("Vorderkammertiefe %.2f mm (Epithel–Linse) → Kammerwasser %.2f mm", b.ACD, c.Eye.ACD)
			}
		}
		if b.LT > 2 && b.LT < 7 && b.Status != "pseudophak" {
			c.Lens.ThickMm = b.LT
			if c.Lens.Type == "grin" {
				c.Lens.Type = "navarro"
			}
			add("Linsendicke %.2f mm", b.LT)
		}
		if b.HasRef {
			add("Refraktion im Ausdruck: %+.2f / %+.2f × %.0f°", b.RefSph, b.RefCyl, b.RefAx)
		}
	}
	if o.Pupil && pr != nil && pr.OK {
		if pr.PupilMm > 1 && pr.PupilMm < 9.5 {
			c.View.PupilMm = math.Round(pr.PupilMm*10) / 10
			add("Pupille aus Frontalbild: %.1f mm", c.View.PupilMm)
			if pr.PupilMm > 6 {
				warn = append(warn, fmt.Sprintf("Pupille %.1f mm: vermutlich medikamentös erweitert. Für eine Visusvorhersage besser etwa 3 mm eintragen", pr.PupilMm))
			}
		} else {
			warn = append(warn, fmt.Sprintf("Pupillendurchmesser aus Frontalbild unplausibel (%.1f mm) – nicht übernommen", pr.PupilMm))
		}
	}
	if o.Cataract && ld != nil && ld.OK && c.Lens.Type != "iol" && c.Lens.Type != "aphakic" {
		c.Lens.Cataract.Enable = ld.Nuclear > 0.02
		c.Lens.Cataract.Nuclear = math.Round(ld.Nuclear*100) / 100
		c.Lens.Cataract.Brunescence = math.Round(0.7*ld.Nuclear*100) / 100
		add("Kernkatarakt aus OCT-Signal: Index %.2f → Kern %.2f, Brunescence %.2f", ld.Index, c.Lens.Cataract.Nuclear, c.Lens.Cataract.Brunescence)
	}
	return c, ch, warn
}
