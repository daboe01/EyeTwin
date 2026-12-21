// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"fmt"
	"math"
	"testing"

	"augenzwilling/eye"
)

// TestToricRotationAndReversal: Restzylinder bei Verdrehung ≈ 2·C·sin(θ); verkehrt implantierte IOL → Myopisierung.
func TestToricRotationAndReversal(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	refr := func(c eye.Config) (float64, float64) {
		r, err := Simulate(c)
		if err != nil {
			t.Fatal(err)
		}
		var s, cy float64
		fmt.Sscanf(metricV(r, "Refraktion"), "%f / %f", &s, &cy)
		return s, cy
	}
	tor := func(rot float64) eye.Config {
		c := eye.Default()
		c.View.PupilMm = 3
		c.Cornea.AntRFlat, c.Cornea.AntRSteep, c.Cornea.AntAxis = 7.85, 7.55, 0
		c.Lens.Type = "iol"
		c.Lens.IOL.CylD, c.Lens.IOL.CylAxis, c.Lens.IOL.RotationDeg = 2.5, 90, rot
		return c
	}
	_, c0 := refr(tor(0))
	_, c10 := refr(tor(10))
	_, c30 := refr(tor(30))
	// korrigierter Zylinder (Hornhautebene) ≈ Restzylinder bei 30° (2·sin 30° = 1)
	t.Logf("Restzylinder 0° %.2f, 10° %.2f, 30° %.2f dpt", c0, c10, c30)
	if math.Abs(c0) > 0.25 || math.Abs(c10/c30-2*math.Sin(10*math.Pi/180)) > 0.08 {
		t.Errorf("Rotation unplausibel")
	}
	c := eye.Default()
	c.View.PupilMm = 3
	c.Lens.Type = "iol"
	s0, _ := refr(c)
	c.Lens.IOL.Reversed = true
	s1, _ := refr(c)
	t.Logf("verkehrt herum: Sphäre %+.2f → %+.2f dpt", s0, s1)
	if s1-s0 > -0.2 {
		t.Errorf("verkehrt implantierte IOL sollte myopisieren")
	}
}
