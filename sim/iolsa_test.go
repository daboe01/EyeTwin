// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"math"
	"testing"

	"augenzwilling/eye"
)

// TestIOLAsphericity: Die Asphärik-Modi der IOL ändern die deklarierte (paraxiale) Brechkraft nicht. Eine
// aberrationsneutrale Linse lässt die sphärische Aberration der Hornhaut übrig, eine korrigierende zieht ihren
// Betrag zusätzlich ab – über den ganzen Stärkenbereich.
func TestIOLAsphericity(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	z40 := func(c eye.Config) (float64, float64, float64) {
		pr, err := Prepare(c)
		if err != nil {
			t.Fatal(err)
		}
		pu, _, _ := pr.PupilAt(555, PupilOpts{N: 256, DTheta: 0.3 * arcminRad})
		k := FitZernike(pu.BaseOPD, pu.N, pu.DP, pr.Geo.REP, 6)
		px, _ := paraxialRefraction(pr.Model, 555)
		return k[12], pr.Model.IOLPower, px
	}
	// Hornhaut allein: aphakes Auge mit Netzhaut im paraxialen Fokus
	ca := eye.Default()
	ca.Lens.Type = "aphakic"
	ca.View.PupilMm = 6
	ca.Eye.AxialLength = 31.04
	cornea, _, _ := z40(ca)
	t.Logf("Hornhaut allein: Z(4,0) = %+.3f µm bei 6 mm", cornea)
	if cornea < 0.08 || cornea > 0.3 {
		t.Errorf("Hornhaut-SA unplausibel")
	}
	for _, al := range []float64{21.5, 23.95, 27.5} {
		c := eye.Default()
		c.Eye.AxialLength = al
		c.Lens.Type = "iol"
		c.View.PupilMm = 6
		c.Lens.IOL.AutoPower = false
		c.Lens.IOL.PowerD = map[float64]float64{21.5: 30, 23.95: 19, 27.5: 8}[al]
		var px0 float64
		for _, mode := range []string{"sphere", "neutral", "correcting"} {
			c.Lens.IOL.SAMode = mode
			c.Lens.IOL.SACorrUm = 0.2
			z, p, px := z40(c)
			t.Logf("AL %.2f, IOL %.0f dpt, %-10s: Z(4,0) %+.3f µm, paraxial %+.2f dpt", al, p, mode, z, px)
			switch mode {
			case "sphere":
				px0 = px
				if z <= cornea {
					t.Errorf("sphärische IOL sollte positive SA beitragen")
				}
			case "neutral":
				if math.Abs(z-cornea) > 0.03 {
					t.Errorf("neutral: Z40 %+.3f, erwartet ≈ Hornhaut %+.3f", z, cornea)
				}
			case "correcting":
				if math.Abs(z-(cornea-0.2)) > 0.04 {
					t.Errorf("korrigierend: Z40 %+.3f, erwartet ≈ %+.3f", z, cornea-0.2)
				}
			}
			if math.Abs(px-px0) > 0.02 {
				t.Errorf("Asphärik ändert die paraxiale Refraktion: %+.2f statt %+.2f", px, px0)
			}
		}
	}
}
