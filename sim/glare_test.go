// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"fmt"
	"testing"

	"augenzwilling/eye"
)

// TestGlare: Streulicht log(s) steigt mit dem Alter und mit Katarakt; die Nachtszene läuft durch.
func TestGlare(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	ls := func(f func(c *eye.Config)) float64 {
		c := eye.Default()
		c.View.PupilMm = 4
		f(&c)
		r, err := Simulate(c)
		if err != nil {
			t.Fatal(err)
		}
		var v float64
		fmt.Sscanf(metricV(r, "Streulicht"), "%f", &v)
		return v
	}
	young := ls(func(c *eye.Config) { c.Sim.Glare.AgeY = 25 })
	old := ls(func(c *eye.Config) { c.Sim.Glare.AgeY = 75 })
	cat := ls(func(c *eye.Config) {
		c.Sim.Glare.AgeY = 75
		c.Lens.Cataract.Enable = true
		c.Lens.Cataract.Nuclear = 0.6
	})
	night := ls(func(c *eye.Config) { c.Image.Source = "night" })
	t.Logf("log(s): 25 J. %.2f, 75 J. %.2f, 75 J. mit Kernkatarakt 0,6 %.2f; Nachtszene (40 J.) %.2f", young, old, cat, night)
	if !(young > 0.7 && young < 1.0 && old > young+0.2 && cat > old+0.15) {
		t.Errorf("Streulicht unplausibel")
	}
}
