// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"strings"
	"testing"

	"augenzwilling/eye"
)

func metricV(r *Result, prefix string) string {
	for _, m := range r.Metrics {
		if strings.HasPrefix(m.Name, prefix) {
			return m.Value
		}
	}
	return ""
}

// TestDiseaseStages: Stadien der Krankheitsbilder (Startwerte) – Visus soll mit dem Stadium abnehmen.
func TestDiseaseStages(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	run := func(name string, f func(c *eye.Config)) {
		c := eye.Default()
		c.View.PupilMm = 4
		f(&c)
		r, err := Simulate(c)
		if err != nil {
			t.Fatal(name, err)
		}
		note := ""
		for _, n := range r.Notes {
			if strings.Contains(n, "gekoppelt") || strings.HasPrefix(n, "Fuchs") || strings.HasPrefix(n, "Sicca:") || strings.HasPrefix(n, "Map-Dot") {
				note = n
			}
		}
		t.Logf("%-22s Refr %-22s Visus %-18s Strehl %s | %s", name, metricV(r, "Refraktion"), metricV(r, "Gesch"), metricV(r, "Strehl"), note)
	}
	for g := 0; g <= 6; g++ {
		g := g
		run("Fuchs "+string(rune('0'+g)), func(c *eye.Config) { c.Cornea.Fuchs.Enable = true; c.Cornea.Fuchs.Grade = g })
	}
	for _, cct := range []float64{550, 575, 600, 625, 650, 675, 700, 725, 750} {
		cct := cct
		run("Fuchs 4 Pachy "+itoa(int(cct)), func(c *eye.Config) {
			c.Cornea.Fuchs.Enable = true
			c.Cornea.Fuchs.Grade = 4
			c.Cornea.Fuchs.MeasuredCCTUm = cct
		})
	}
	for s := 1; s <= 4; s++ {
		s := s
		run("Keratokonus St. "+string(rune('0'+s)), func(c *eye.Config) {
			c.Cornea.Keratoconus.Enable = true
			c.Cornea.Keratoconus.Stage = s
		})
	}
	for g := 0; g <= 5; g++ {
		g := g
		run("Sicca Oxford "+string(rune('0'+g)), func(c *eye.Config) {
			c.Cornea.Sicca.Enable = true
			c.Cornea.Sicca.Oxford = g
			c.Cornea.Sicca.TBUTs, c.Cornea.Sicca.BlinkS = 10, 3
		})
	}
	for g := 1; g <= 3; g++ {
		for _, cen := range []bool{false, true} {
			g, cen := g, cen
			name := "MDF " + string(rune('0'+g))
			if cen {
				name += " zentral"
			}
			run(name, func(c *eye.Config) { c.Cornea.EBMD = eye.EBMDCfg{Enable: true, Grade: g, Central: cen, Seed: 23} })
		}
	}
	for st := int64(0); st < 5; st++ {
		st := st
		run("MDF 2 zentral Tag "+string(rune('0'+st)), func(c *eye.Config) {
			c.Cornea.EBMD = eye.EBMDCfg{Enable: true, Grade: 2, Central: true, Seed: 23, State: st}
		})
	}
	for _, bl := range []float64{2, 5, 8, 12} {
		bl := bl
		run("Sicca TBUT 3 s, Lidschlag "+string(rune('0'+int(bl)%10)), func(c *eye.Config) {
			c.Cornea.Sicca.Enable = true
			c.Cornea.Sicca.Oxford = 0
			c.Cornea.Sicca.TBUTs, c.Cornea.Sicca.BlinkS = 3, bl
		})
	}
}
