// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"fmt"
	"strings"
	"testing"

	"augenzwilling/eye"
)

// TestRGPRegularizes: Formstabile KL gleicht Oberflächen-Irregularitäten aus (Tränenlinse), weiche nicht.
// Verglichen wird der bestkorrigierte Visus (berechnete Refraktion als Brille).
func TestRGPRegularizes(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	bcva := func(c eye.Config) (float64, string) {
		r, err := Simulate(c)
		if err != nil {
			t.Fatal(err)
		}
		c.Spectacles.Enable = true
		c.Spectacles.Sph, c.Spectacles.Cyl, c.Spectacles.Axis = r.Refraction["sphSpec"], r.Refraction["cylSpec"], r.Refraction["axis"]
		r2, err := Simulate(c)
		if err != nil {
			t.Fatal(err)
		}
		v := metricV(r2, "Gesch")
		var f float64
		fmt.Sscanf(strings.Replace(strings.Fields(v)[0], ",", ".", 1), "%g", &f)
		return f, v
	}
	for _, cs := range []struct {
		name string
		f    func(c *eye.Config)
	}{
		{"MDF 3 zentral", func(c *eye.Config) { c.Cornea.EBMD = eye.EBMDCfg{Enable: true, Grade: 3, Central: true, Seed: 23} }},
		{"Sicca Oxford V", func(c *eye.Config) {
			c.Cornea.Sicca = eye.SiccaCfg{Enable: true, Oxford: 5, TBUTs: 10, BlinkS: 3, Seed: 17}
		}},
	} {
		c := eye.Default()
		c.View.PupilMm = 4
		cs.f(&c)
		v0, s0 := bcva(c)
		c.Contact.Enable = true
		c.Contact.Type = "rgp"
		v1, s1 := bcva(c)
		t.Logf("%-16s bestkorrigiert ohne KL %s, mit RGP %s", cs.name, s0, s1)
		if v1 < v0+0.15 {
			t.Errorf("%s: RGP verbessert zu wenig (%.2f → %.2f)", cs.name, v0, v1)
		}
	}
}
