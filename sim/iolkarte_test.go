// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"augenzwilling/eye"
)

// TestIOLMitKarte: Eine kleine Unebenheit in der Mitte einer eingelesenen Karte (Körnung) darf die automatische
// IOL-Stärke nicht verschieben; das Auge muss bei 3 mm Pupille nahe der Zielrefraktion bleiben.
func TestIOLMitKarte(t *testing.T) {
	karte := func(amp float64) string {
		var b strings.Builder
		b.WriteString("y\\x")
		for i := -45; i <= 45; i++ {
			fmt.Fprintf(&b, ";%.1f", float64(i)/10)
		}
		for j := 45; j >= -45; j-- {
			fmt.Fprintf(&b, "\n%.1f", float64(j)/10)
			for i := -45; i <= 45; i++ {
				x, y := float64(i)/10, float64(j)/10
				fmt.Fprintf(&b, ";%.3f", amp*math.Exp(-(x*x+y*y)/(2*0.15*0.15)))
			}
		}
		return b.String()
	}
	stark := func(amp float64) (float64, float64) {
		c := eye.Default()
		c.View.PupilMm = 3
		c.Lens.Type = "iol"
		c.Lens.IOL.AutoPower, c.Lens.IOL.TargetD = true, 0
		c.Cornea.Maps.Anterior = eye.MapCfg{Enable: true, CSV: karte(amp), Kind: "elevation_bfs", Units: "um", BFSR: 7.8, Step: .1}
		p, err := SolveIOL(c)
		if err != nil {
			t.Fatal(err)
		}
		r, err := Simulate(c)
		if err != nil {
			t.Fatal(err)
		}
		return p, r.Refraction["M"]
	}
	p0, m0 := stark(0)
	p1, m1 := stark(0.3)
	t.Logf("glatt %.2f dpt (SÄ %+.2f), mit Unebenheit 0,3 µm %.2f dpt (SÄ %+.2f)", p0, m0, p1, m1)
	if math.Abs(p1-p0) > 0.5 {
		t.Errorf("Unebenheit verschiebt die IOL-Stärke um %+.2f dpt", p1-p0)
	}
	if math.Abs(m0) > 0.6 || math.Abs(m1) > 0.6 {
		t.Errorf("Restrefraktion %+.2f und %+.2f dpt, erwartet nahe 0", m0, m1)
	}
}
