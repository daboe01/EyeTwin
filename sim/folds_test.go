// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"testing"

	"augenzwilling/eye"
)

func TestFoldsAxis(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, a := range []float64{0, 2, 4, 8} {
		c := eye.Default()
		c.Cornea.Folds.Enable = a > 0
		c.Cornea.Folds.AmpUm = a
		c.Sim.GridN = 1024
		r, err := Simulate(c)
		if err != nil {
			t.Fatal(err)
		}
		v := ""
		for _, m := range r.Metrics {
			if m.Name[:4] == "Gesc" || m.Name[:4] == "Stre" || m.Name[:4] == "RMS " {
				v += m.Value + " | "
			}
		}
		t.Logf("Amplitude %.0f µm: %s", a, v)
	}
}
