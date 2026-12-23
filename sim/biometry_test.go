// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"math"
	"testing"

	"augenzwilling/eye"
)

// TestBiometryFromSurface: Das K für die IOL-Formeln stammt von der tatsächlichen Vorderfläche (Transplantat, Konus),
// nicht von der gesunden Grundform; Fuchs-Ödem geht einmal (nicht doppelt) in die Vorderkammertiefe ein.
func TestBiometryFromSurface(t *testing.T) {
	c := eye.Default()
	al0, acd0, k0 := eye.PreopBiometry(c)
	if math.Abs(k0-337.5/7.72) > 0.02 {
		t.Errorf("Standardauge: K %.2f", k0)
	}
	p := eye.Default()
	p.Keratoplasty.PK.Enable = true
	_, _, k := eye.PreopBiometry(p)
	want := (337.5/p.Keratoplasty.PK.AntRFlat + 337.5/p.Keratoplasty.PK.AntRSteep) / 2
	t.Logf("PKP: K %.2f dpt (Transplantat %.2f, Wirt %.2f)", k, want, k0)
	if math.Abs(k-want) > 0.3 {
		t.Errorf("PKP: K %.2f, erwartet %.2f", k, want)
	}
	kc := eye.Default()
	kc.Cornea.Keratoconus.Enable = true
	kc.Cornea.Keratoconus.Stage = 2
	_, _, kk := eye.PreopBiometry(kc)
	t.Logf("Keratokonus Stadium 2: K %.2f dpt", kk)
	if kk < k0+1 {
		t.Errorf("Keratokonus: K sollte deutlich steiler sein")
	}
	f := eye.Default()
	f.Cornea.Fuchs.Enable, f.Cornea.Fuchs.Grade = true, 5
	alF, acdF, _ := eye.PreopBiometry(f)
	t.Logf("Fuchs Stadium 5: VKT %+.0f µm, AL %+.0f µm", (acdF-acd0)*1000, (alF-al0)*1000)
	if math.Abs(acdF-acd0-0.060) > 0.002 {
		t.Errorf("Fuchs: Mehrdicke 60 µm sollte genau einmal eingehen")
	}
}

// TestWidePupilSampling: Auch bei 8 mm Pupille darf das Winkelraster die Pupille nicht abschneiden.
func TestWidePupilSampling(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, pup := range []float64{3, 6, 8} {
		c := eye.Default()
		c.View.PupilMm = pup
		pr, err := Prepare(c)
		if err != nil {
			t.Fatal(err)
		}
		N, dth := throughFocusGrid(pr.Geo.REP, 450)
		field := 450e-6 / (dth * arcminRad)
		t.Logf("Defokuskurve, Pupille %.0f mm: N=%d, %.3f′, Pupillenfeld %.2f mm", pup, N, dth, field)
		if field < 2*pr.Geo.REP*1.05 {
			t.Errorf("Pupille %.0f mm wird abgeschnitten (Feld %.2f mm)", pup, field)
		}
	}
	c := eye.Default()
	c.View.PupilMm = 7
	c.Sim.SampleArcmin = 0.3
	r, err := Simulate(c)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Abtastung 0,3′ bei 7 mm: %s", metricV(r, "PSF-Raster"))
	if r.ArcminPerPixel > 0.2 {
		t.Errorf("Abtastung wurde nicht verfeinert")
	}
}
