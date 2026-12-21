// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"testing"
	"time"

	"augenzwilling/eye"
)

// Läuft die wichtigsten klinischen Szenarien durch (Zeit, Visus, Warnungen).
func TestScenarios(t *testing.T) {
	if testing.Short() {
		t.Skip("lange Laufzeit")
	}
	type sc struct {
		name string
		f    func(c *eye.Config)
	}
	list := []sc{
		{"Keratokonus", func(c *eye.Config) { c.Cornea.Keratoconus.Enable = true; c.View.PupilMm = 5 }},
		{"KK+RGP", func(c *eye.Config) {
			c.Cornea.Keratoconus.Enable = true
			c.View.PupilMm = 5
			c.Contact.Enable = true
			c.Contact.BaseCurveMm = 7.3
			c.Contact.Sph = -2.5
		}},
		{"Fuchs", func(c *eye.Config) {
			c.Cornea.Guttae.Enable = true
			c.Cornea.Guttae.Density = 800
			c.Cornea.Haze.Enable = true
			c.Sim.GridN = 1024
		}},
		{"Fuchs DMEK", func(c *eye.Config) {
			c.Cornea.Guttae.Enable = true
			c.Cornea.Guttae.Density = 1200
			c.Keratoplasty.Type = "dmek"
			c.Sim.GridN = 1024
		}},
		{"PKP", func(c *eye.Config) { c.Keratoplasty.Type = "pk" }},
		{"Trifokal nah", func(c *eye.Config) {
			c.Lens.Type = "iol"
			c.Lens.IOL.Design = "diff_trifocal"
			c.Lens.IOL.AddD = 3.5
			c.View.ObjectDistM = 0.4
			c.View.PupilMm = 3
		}},
		{"Nachstar", func(c *eye.Config) {
			c.Lens.Type = "iol"
			c.PCO.Enable = true
			c.PCO.Severity = 0.6
			c.Sim.GridN = 1024
		}},
		{"Nachstar YAG", func(c *eye.Config) {
			c.Lens.Type = "iol"
			c.PCO.Enable = true
			c.PCO.Severity = 0.6
			c.PCO.YAGMm = 3.5
			c.Sim.GridN = 1024
		}},
		{"Kernkatarakt", func(c *eye.Config) {
			c.Lens.Cataract.Enable = true
			c.Lens.Cataract.Nuclear = 0.6
			c.Lens.Cataract.Brunescence = 0.6
			c.Sim.GridN = 1024
		}},
		{"PSC", func(c *eye.Config) {
			c.Lens.Cataract.Enable = true
			c.Lens.Cataract.PSC = 0.7
			c.View.PupilMm = 3
			c.Sim.GridN = 1024
		}},
		{"Sicca", func(c *eye.Config) {
			c.Cornea.TearBreakup.Enable = true
			c.Cornea.TearBreakup.RMSUm = 0.5
			c.View.PupilMm = 5
		}},
		{"ICL", func(c *eye.Config) {
			c.Eye.AxialLength = 26.75
			c.AddOn.Enable = true
			c.AddOn.Kind = "icl"
			c.AddOn.IOL.PowerD = -8.5
			c.AddOn.IOL.N = 1.45
		}},
		{"Add-on trifokal", func(c *eye.Config) {
			c.Lens.Type = "iol"
			c.AddOn.Enable = true
			c.AddOn.IOL.Design = "diff_trifocal"
			c.AddOn.IOL.AddD = 3.5
		}},
		{"Kartenimport", func(c *eye.Config) {
			c.Cornea.Maps.Anterior.Enable = true
			c.Cornea.Maps.Anterior.CSV = eye.SampleMapCSV()
			c.Cornea.Maps.Anterior.BFSR = 7.6
			c.View.PupilMm = 5
		}},
	}
	for _, s := range list {
		c := eye.Default()
		s.f(&c)
		t0 := time.Now()
		r, err := Simulate(c)
		if err != nil {
			t.Errorf("%s: %v", s.name, err)
			continue
		}
		get := func(k string) string {
			for _, m := range r.Metrics {
				if len(m.Name) >= len(k) && m.Name[:len(k)] == k {
					return m.Value
				}
			}
			return ""
		}
		t.Logf("%-16s %6v  Ref %-22s Visus %-16s Strehl %s  Trans %s  Warn %d", s.name, time.Since(t0).Round(time.Millisecond), get("Refraktion"), get("Geschätzter"), get("Strehl"), get("Transmission"), len(r.Warnings))
		for _, w := range r.Warnings {
			t.Logf("    ⚠ %s", w)
		}
	}
}
