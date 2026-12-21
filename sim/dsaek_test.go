// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"strings"
	"testing"

	"augenzwilling/eye"
)

// TestDSAEKInterface zeigt den Beitrag der einzelnen Interface-/Wirtsfaktoren zum Visus.
func TestDSAEKInterface(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	cases := []struct {
		name string
		f    func(d *eye.DSAEKCfg)
	}{
		{"nur Lentikel", func(d *eye.DSAEKCfg) { d.HazeRMSUm = 0 }},
		{"Interface fein S=0.2", func(d *eye.DSAEKCfg) { d.ScatterFine = 0.2 }},
		{"Interface grob S=0.2", func(d *eye.DSAEKCfg) { d.ScatterCoarse = 0.2 }},
		{"Welligkeit 4 µm, Δn 0.005", func(d *eye.DSAEKCfg) { d.IfIrregUm = 4 }},
		{"Welligkeit 4 µm, Δn 0.02", func(d *eye.DSAEKCfg) { d.IfIrregUm = 4; d.IfDn = 0.02 }},
		{"Rückfläche 1.5 µm", func(d *eye.DSAEKCfg) { d.PostIrregUm = 1.5 }},
		{"Wirtsstroma S=0.2", func(d *eye.DSAEKCfg) { d.HostHazeS = 0.2 }},
		{"Dezentrierung 1 mm", func(d *eye.DSAEKCfg) { d.DX = 1 }},
		{"Vorlage kombiniert", func(d *eye.DSAEKCfg) {
			d.ScatterFine, d.ScatterCoarse, d.IfIrregUm, d.PostIrregUm, d.HostHazeS = 0.15, 0.15, 4, 1.5, 0.15
		}},
	}
	for _, cs := range cases {
		c := eye.Default()
		c.Keratoplasty.Type = "dsaek"
		c.View.PupilMm = 4
		cs.f(&c.Keratoplasty.DSAEK)
		r, err := Simulate(c)
		if err != nil {
			t.Fatal(err)
		}
		v := ""
		for _, m := range r.Metrics {
			if strings.HasPrefix(m.Name, "Gesch") || strings.HasPrefix(m.Name, "Strehl") || strings.HasPrefix(m.Name, "RMS") || strings.HasPrefix(m.Name, "Refraktion") {
				v += m.Value + " | "
			}
		}
		t.Logf("%-28s %s", cs.name, v)
	}
}
