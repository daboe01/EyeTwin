// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"fmt"
	"math"
	"testing"
	"time"

	"augenzwilling/eye"
)

func refr(t *testing.T, c eye.Config) (Refraction, *Prepared, float64) {
	pr, err := Prepare(c)
	if err != nil {
		t.Fatal(err)
	}
	pu, _, err := pr.PupilAt(555, PupilOpts{N: 256, DTheta: 0.3 * arcminRad})
	if err != nil {
		t.Fatal(err)
	}
	zc := FitZernike(pu.BaseOPD, pu.N, pu.DP, pr.Geo.REP, 6)
	rf := RefractionFromZernike(zc, pr.Geo.REP)
	d := (pr.Geo.ZEP + 12) / 1000
	rf.Sph, rf.Cyl = Vertex(rf.Sph, d), Vertex(rf.Sph+rf.Cyl, d)-Vertex(rf.Sph, d)
	rf.M = Vertex(rf.M, d)
	px, _ := paraxialRefraction(pr.Model, 555)
	return rf, pr, px
}

func TestPhysics(t *testing.T) {
	c := eye.Default()
	c.View.PupilMm = 3
	rf, pr, px := refr(t, c)
	t.Logf("Standardauge: Zernike S %.3f C %.3f A %.1f | paraxial %.3f | EP z=%.3f mag=%.3f XP=%.2f µm/' %.2f", rf.Sph, rf.Cyl, rf.Axis, px, pr.Geo.ZEP, pr.Geo.MagEP, pr.Geo.ZXP, pr.Geo.RetinaUmPerArcmin)

	c2 := c
	c2.Eye.AxialLength += 1
	rf2, _, px2 := refr(t, c2)
	t.Logf("AL+1mm: Zernike M %.3f | paraxial %.3f (erwartet ≈ -2.7, Vorzeichen negativ)", rf2.M, px2)

	c3 := c
	c3.Spectacles.Enable = true
	c3.Spectacles.Sph = 0
	c3.Spectacles.Cyl = -1
	c3.Spectacles.Axis = 30
	rf3, _, _ := refr(t, c3)
	t.Logf("Brille 0/-1x30 vor emmetropem Auge → Überrefraktion S %.2f C %.2f A %.1f (erwartet +1.00/-1.00x120)", rf3.Sph, rf3.Cyl, rf3.Axis)

	c4 := c
	c4.Spectacles.Enable = true
	c4.Spectacles.Sph = -2
	rf4, _, _ := refr(t, c4)
	t.Logf("Brille -2 sph → Überrefraktion M %.2f (erwartet +2.0)", rf4.M)

	c5 := c
	c5.Cornea.AntRSteep = 7.5
	c5.Cornea.AntAxis = 180
	rf5, _, _ := refr(t, c5)
	t.Logf("Hornhaut flach 180°, steil 90° (with-the-rule): S %.2f C %.2f A %.1f (erwartet Minuszyl Achse ~180)", rf5.Sph, rf5.Cyl, rf5.Axis)

	// LCA
	pr6, _ := Prepare(c)
	p450, _ := paraxialRefraction(pr6.Model, 450)
	p650, _ := paraxialRefraction(pr6.Model, 650)
	t.Logf("LCA 450–650 nm: %.2f dpt (Literatur ~1.2–1.5)", p450-p650)

	// Akkommodation
	c7 := c
	c7.View.AccommodationD = 3
	_, _, p7 := refr(t, c7)
	t.Logf("Navarro A=3: paraxial %.2f (erwartet ≈ +... Fernpunkt näher: ~ -2.5 bis -3)", p7)

	// GRIN
	c8 := c
	c8.Lens.Type = "grin"
	rf8, _, p8 := refr(t, c8)
	t.Logf("GRIN Liou-Brennan: paraxial %.2f, Zernike M %.2f", p8, rf8.M)

	// IOL
	c9 := c
	c9.Lens.Type = "iol"
	rf9, pr9, p9 := refr(t, c9)
	t.Logf("IOL auto: Stärke %.2f dpt, paraxial %.2f, Zernike M %.2f", pr9.Model.IOLPower, p9, rf9.M)

	// DSAEK
	c10 := c
	c10.Keratoplasty.Type = "dsaek"
	_, _, p10 := refr(t, c10)
	t.Logf("DSAEK 100/180 µm: Shift paraxial %+.2f (Hyperopieshift erwartet ~ +0.5..+1.2)", p10-px)
	c10.Keratoplasty.Type = "dmek"
	_, _, p10b := refr(t, c10)
	t.Logf("DMEK: Shift %+.2f", p10b-px)
	c10.Keratoplasty.Type = "pk"
	rf10, _, p10c := refr(t, c10)
	t.Logf("PKP: paraxial %+.2f, Zyl %.2f @ %.0f", p10c, rf10.Cyl, rf10.Axis)

	// Keratokonus HOA, mit RGP
	c11 := c
	c11.View.PupilMm = 5
	c11.Cornea.Keratoconus.Enable = true
	pr11, _ := Prepare(c11)
	pu11, _, _ := pr11.PupilAt(555, PupilOpts{N: 256, DTheta: 0.3 * arcminRad})
	z11 := FitZernike(pu11.BaseOPD, 256, pu11.DP, pr11.Geo.REP, 6)
	c12 := c11
	c12.Contact.Enable = true
	pr12, _ := Prepare(c12)
	pu12, _, _ := pr12.PupilAt(555, PupilOpts{N: 256, DTheta: 0.3 * arcminRad})
	z12 := FitZernike(pu12.BaseOPD, 256, pu12.DP, pr12.Geo.REP, 6)
	h := func(z []float64) float64 {
		s := 0.0
		for j, v := range z {
			if n, _ := ZernikeNM(j); n >= 3 {
				s += v * v
			}
		}
		return math.Sqrt(s)
	}
	t.Logf("Keratokonus 5mm: HOA %.3f µm, Koma v %.3f | mit RGP: HOA %.3f µm", h(z11), z11[7], h(z12))
	c13 := c11
	c13.Contact.Enable = true
	c13.Contact.Type = "soft"
	pr13, _ := Prepare(c13)
	pu13, _, _ := pr13.PupilAt(555, PupilOpts{N: 256, DTheta: 0.3 * arcminRad})
	z13 := FitZernike(pu13.BaseOPD, 256, pu13.DP, pr13.Geo.REP, 6)
	t.Logf("  mit weicher KL: HOA %.3f µm", h(z13))

	// Simulation Zeit
	t0 := time.Now()
	res, err := Simulate(eye.Default())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Simulate default: %v, Bild %dx%d", time.Since(t0), res.ImageWidth, res.ImageHeight)
	for _, kv := range res.Metrics {
		t.Logf("  %s: %s", kv.Name, kv.Value)
	}
	for _, w := range res.Warnings {
		t.Logf("  WARN %s", w)
	}
}

func TestMultifocal(t *testing.T) {
	c := eye.Default()
	c.Lens.Type = "iol"
	c.View.PupilMm = 3
	for _, d := range []string{"monofocal", "diff_bifocal", "diff_trifocal", "edof_sa", "refr_zonal"} {
		c.Lens.IOL.Design = d
		t0 := time.Now()
		tf, err := ThroughFocus(c, -3.5, 1, 0.25)
		if err != nil {
			t.Fatal(err)
		}
		s := ""
		for _, p := range tf.Points {
			s += " " + fmtF(p.VergenceD) + ":" + fmtF(p.LogMAR)
		}
		t.Logf("%s (%v):%s", d, time.Since(t0).Round(time.Millisecond), s)
	}
}

func fmtF(v float64) string { return fmt.Sprintf("%.2f", v) }
