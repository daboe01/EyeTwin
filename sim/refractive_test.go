// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"fmt"
	"strings"
	"testing"

	"augenzwilling/eye"
)

func vaOf(r *Result) float64 {
	var v float64
	fmt.Sscanf(strings.Replace(metricV(r, "Geschätzter"), ",", ".", 1), "%f", &v)
	return v
}

// bestkorrigierter Visus (Brille aus der Zernike-Refraktion)
func vaCorrected(t *testing.T, c eye.Config) (sc, cc float64, refr string) {
	r, err := Simulate(c)
	if err != nil {
		t.Fatal(err)
	}
	var s, cy, ax float64
	refr = metricV(r, "Refraktion")
	fmt.Sscanf(refr, "%f / %f × %f", &s, &cy, &ax)
	c.Spectacles.Enable, c.Spectacles.Sph, c.Spectacles.Cyl, c.Spectacles.Axis = true, s, cy, ax
	r2, err := Simulate(c)
	if err != nil {
		t.Fatal(err)
	}
	return vaOf(r), vaOf(r2), refr
}

// TestRefractiveSurgery: −5-dpt-Auge nach LASIK um −5 dpt ist nahezu emmetrop; Komplikationen verschlechtern
// den bestkorrigierten Visus, eine formstabile KL gleicht Makrostriae weitgehend aus.
func TestRefractiveSurgery(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	base := func() eye.Config {
		c := eye.Default()
		c.Eye.AxialLength = 25.7
		c.View.PupilMm = 3
		c.Cornea.Refractive.Enable = true
		c.Cornea.Refractive.SphD = -5
		return c
	}
	c := base()
	sc0, cc0, refr := vaCorrected(t, c)
	var se float64
	fmt.Sscanf(refr, "%f", &se)
	t.Logf("LASIK −5: Refraktion %s, Visus sc %.2f cc %.2f", refr, sc0, cc0)
	if se < -0.75 || se > 0.5 || sc0 < 0.8 {
		t.Errorf("Korrektur unplausibel")
	}
	for _, k := range []struct {
		name string
		mod  func(c *eye.Config)
	}{
		{"Makrostriae", func(c *eye.Config) { c.Cornea.Refractive.Striae = "macro" }},
		{"DLK Grad 3", func(c *eye.Config) { c.Cornea.Refractive.InterfaceHaze = 3 }},
		{"PRK-Haze 3", func(c *eye.Config) { c.Cornea.Refractive.Type = "prk"; c.Cornea.Refractive.HazeGrade = 3 }},
		{"Dezentrierung 1 mm", func(c *eye.Config) { c.Cornea.Refractive.Dx = 1 }},
	} {
		c := base()
		k.mod(&c)
		_, cc, _ := vaCorrected(t, c)
		t.Logf("%-20s Visus cc %.2f", k.name, cc)
		if cc > cc0-0.05 {
			t.Errorf("%s verschlechtert den Visus nicht", k.name)
		}
	}
	c = base()
	c.Cornea.Refractive.Striae = "macro"
	_, ccM, _ := vaCorrected(t, c)
	c.Contact.Enable, c.Contact.Type = true, "rgp"
	_, ccR, _ := vaCorrected(t, c)
	t.Logf("Makrostriae: Brille %.2f, formstabile KL %.2f", ccM, ccR)
	if ccR < ccM+0.1 {
		t.Errorf("RGP sollte Makrostriae ausgleichen")
	}
}

// TestRefractiveBiometry: nach myoper LASIK sinkt das gemessene K; Formeln mit diesem K unterschätzen die
// IOL-Stärke gegenüber dem Raytracing (hypermetrope Überraschung).
func TestRefractiveBiometry(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	k := eye.IOLConstants{SRKt: 119.0, A0: -0.769, A1: 0.234, A2: 0.217, HofferQ: 5.64, Holl1: 1.84}
	c := eye.Default()
	c.Eye.AxialLength = 25.7
	c.Lens.Type = "iol"
	c.Lens.IOL.Const = k
	c.Lens.IOL.HaigisPos = true
	_, _, k0 := eye.PreopBiometry(c)
	c.Cornea.Refractive.Enable = true
	c.Cornea.Refractive.SphD = -5
	c.Cornea.Refractive.AutoAL = false // Achsenlänge ist hier vorgegeben (wie gemessen)
	al, acd, k1 := eye.PreopBiometry(c)
	p, err := SolveIOL(c)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("K %.2f → %.2f dpt, ACD %.2f mm; IOL Raytracing %.2f dpt", k0, k1, acd, p)
	if k0-k1 < 3 || k0-k1 > 5 {
		t.Errorf("K-Änderung unplausibel")
	}
	for _, f := range eye.FormulaPowers(k, al, acd, k1, 0) {
		d := f[1].(float64) - p
		t.Logf("  %-10s %+.2f dpt gegenüber Raytracing", f[0], d)
		if f[0] == "SRK/T" && d > -1 {
			t.Errorf("SRK/T sollte deutlich unterschätzen")
		}
	}
}
