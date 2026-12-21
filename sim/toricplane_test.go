// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"fmt"
	"testing"

	"augenzwilling/eye"
)

// TestToricCornealPlane: Umrechnung IOL-Zylinder → Hornhautebene im Vergleich mit der Tabelle von Alcon für Clareon
// Toric (3,00 dpt IOL-Ebene ↔ 1,96 dpt Hornhautebene, Verhältnis 0,65; Position aus A 119,1).
func TestToricCornealPlane(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	c := eye.Default()
	c.View.PupilMm = 3
	c.Lens.Type = "iol"
	c.Lens.IOL.N, c.Lens.IOL.V = 1.55, 37
	c.Lens.IOL.CylD, c.Lens.IOL.CylAxis = 3, 90
	c.Lens.IOL.Const = eye.IOLConstants{SRKt: 119.1, A0: 1.958, A1: 0.4, A2: 0.1}
	c.Lens.IOL.HaigisPos = true
	r, err := Simulate(c)
	if err != nil {
		t.Fatal(err)
	}
	var s, cy float64
	fmt.Sscanf(metricV(r, "Refraktion"), "%f / %f", &s, &cy)
	toC := func(p float64) float64 { return p / (1 - 0.012*p) }
	ratio := -(toC(s+cy) - toC(s)) / 3
	t.Logf("Verhältnis Hornhautebene/IOL-Ebene: %.3f (Alcon: 0,653)", ratio)
	if ratio < 0.6 || ratio > 0.75 {
		t.Errorf("Umrechnung unplausibel")
	}
}
