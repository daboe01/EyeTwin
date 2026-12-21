// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"fmt"
	"strings"
	"testing"

	"augenzwilling/eye"
)

// TestMDFPupil: bei Map-Dot-Fingerprint soll der bestkorrigierte Visus mit kleinerer Pupille nicht schlechter werden.
func TestMDFPupil(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, cen := range []bool{true, false} {
		va := map[float64]float64{}
		for _, pup := range []float64{2, 6} {
			c := eye.Default()
			c.View.PupilMm = pup
			c.Cornea.EBMD = eye.EBMDCfg{Enable: true, Grade: 2, Central: cen, Seed: 23}
			r, err := Simulate(c)
			if err != nil {
				t.Fatal(err)
			}
			var s, cy, ax float64
			fmt.Sscanf(metricV(r, "Refraktion"), "%f / %f × %f", &s, &cy, &ax)
			c.Spectacles.Enable, c.Spectacles.Sph, c.Spectacles.Cyl, c.Spectacles.Axis = true, s, cy, ax
			r2, err := Simulate(c)
			if err != nil {
				t.Fatal(err)
			}
			var v float64
			fmt.Sscanf(strings.Replace(metricV(r2, "Geschätzter"), ",", ".", 1), "%f", &v)
			va[pup] = v
		}
		t.Logf("zentral=%v: Visus bestkorrigiert Pupille 2 mm %.2f, 6 mm %.2f", cen, va[2], va[6])
		if va[2] < va[6] {
			t.Errorf("zentral=%v: kleine Pupille schlechter als große", cen)
		}
	}
}
