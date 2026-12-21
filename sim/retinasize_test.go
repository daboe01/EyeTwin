// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"testing"

	"augenzwilling/eye"
)

// TestSpectacleMagnification: eine Minusbrille verkleinert das Netzhautbild gegenüber der Kontaktlinse
// (Brillenvergrößerung; Faustregel ≈ 1,2–1,5 % je dpt bei 12 mm Scheitelabstand).
func TestSpectacleMagnification(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, d := range []struct{ al, sp, cl float64 }{{25.05, -3, -2.9}, {27.55, -10, -9}} {
		sc := map[string]float64{}
		for _, k := range []string{"ohne", "Brille", "KL"} {
			c := eye.Default()
			c.Eye.AxialLength = d.al
			switch k {
			case "Brille":
				c.Spectacles.Enable, c.Spectacles.Sph = true, d.sp
			case "KL":
				c.Contact.Enable, c.Contact.Type, c.Contact.Sph = true, "soft", d.cl
			}
			pr, err := Prepare(c)
			if err != nil {
				t.Fatal(err)
			}
			sc[k] = pr.Geo.RetinaUmPerArcmin
			if k != "ohne" {
				r, _ := Simulate(c)
				t.Logf("%+.0f dpt %-6s %.3f µm/′ | %s | Refraktion %s", d.sp, k, sc[k], metricV(r, "Netzhautbildgröße"), metricV(r, "Refraktion"))
			}
		}
		rel := (sc["Brille"]/sc["KL"] - 1) * 100
		t.Logf("  Brille gegenüber KL: %+.1f %%", rel)
		if rel > -0.8*(-d.sp) || rel < -2.0*(-d.sp) {
			t.Errorf("Brillenverkleinerung unplausibel: %.1f %%", rel)
		}
	}
}
