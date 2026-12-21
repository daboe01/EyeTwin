// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"testing"

	"augenzwilling/eye"
)

func TestSeveritySweep(t *testing.T) {
	if testing.Short() {
		t.Skip("lange Laufzeit")
	}
	for _, kind := range []string{"Kern", "Nachstar", "PSC"} {
		s := kind + ":"
		for _, g := range []float64{0, 0.2, 0.4, 0.6, 0.8, 1.0} {
			c := eye.Default()
			c.Sim.GridN = 1024
			switch kind {
			case "Kern":
				c.Lens.Cataract.Enable = true
				c.Lens.Cataract.Nuclear = g
				c.Lens.Cataract.Brunescence = 0
			case "Nachstar":
				c.Lens.Type = "iol"
				c.PCO.Enable = true
				c.PCO.Severity = g
			case "PSC":
				c.View.PupilMm = 3
				c.Lens.Cataract.Enable = true
				c.Lens.Cataract.PSC = g
				c.Lens.Cataract.Nuclear = 0
				c.Lens.Cataract.Brunescence = 0
			}
			pr, _ := Prepare(c)
			pu, _, _ := pr.PupilAt(555, PupilOpts{N: 512, DTheta: 0.15 * arcminRad, StilesCraw: true})
			f, _, _, _, sg := radialOTF(pu.PSF(), 512, 0.15)
			s += " " + fmtF(g) + "→" + fmtF(estimateVA(f, sg))
		}
		t.Log(s)
	}
}
