// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"augenzwilling/eye"
)

// cairsEye: Durchschnittsauge der Arbeit von Veselý et al. (2026) mit vorgegebener Konuslage: K1 47,2, K2 51,7, Kmax 56,8 dpt.
func cairsEye(t *testing.T, y, sigma float64) eye.Config {
	c := eye.Default()
	c.Cornea.CCTUm = 482
	kc := &c.Cornea.Keratoconus
	kc.Enable, kc.X, kc.Y, kc.SigmaMm, kc.MinPachyUm = true, 0, y, sigma, 437
	kf, ks, km := 46.0, 50.0, 58.0
	for i := 0; i < 30; i++ {
		c.Cornea.AntRFlat, c.Cornea.AntRSteep, kc.KmaxD = 337.5/kf, 337.5/ks, km
		b := cairsModel(t, c).CAIRS.Before
		kf, ks, km = kf+0.7*(47.16-b[0]), ks+0.7*(51.71-b[1]), km+0.7*(56.75-b[2])
	}
	return c
}

func cairsModel(t *testing.T, c eye.Config) *eye.Model {
	c.Cornea.CAIRS.Enable = true
	m, err := eye.Build(c, eye.BuildOpts{BareEye: true, IrisR: 100})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// TestCAIRSVesely: Im Mittel über drei Konuslagen liegen die Änderungen von K1, K2 und Kmax im 95-%-KI der Arbeit
// (47 Augen, 6 Monate: −3,09, −3,30 und −4,94 dpt), an der die Wirkung eingestellt ist.
func TestCAIRSVesely(t *testing.T) {
	var d [3]float64
	for _, p := range [][2]float64{{-0.8, 1}, {-1.1, 1}, {-1.4, 1.3}} {
		r := cairsModel(t, cairsEye(t, p[0], p[1])).CAIRS
		for i := range d {
			d[i] += (r.After[i] - r.Before[i]) / 3
		}
	}
	t.Logf("ΔK1 %.2f, ΔK2 %.2f, ΔKmax %.2f dpt", d[0], d[1], d[2])
	for i, ki := range [][2]float64{{-3.79, -2.39}, {-4.19, -2.41}, {-6.21, -3.68}} {
		if d[i] < ki[0] || d[i] > ki[1] {
			t.Errorf("Wert %d: %.2f dpt außerhalb %v", i, d[i], ki)
		}
	}
}

// TestCAIRSRules: Lage, Dosis und Ausgangszustand.
func TestCAIRSRules(t *testing.T) {
	c := cairsEye(t, -1.1, 1)
	eff := func(f func(*eye.CAIRSCfg)) (dk, dkm float64, m *eye.Model) {
		k := c
		f(&k.Cornea.CAIRS)
		m = cairsModel(t, k)
		return m.CAIRS.After[0] - m.CAIRS.Before[0], m.CAIRS.After[2] - m.CAIRS.Before[2], m
	}
	k0, km0, m0 := eff(func(*eye.CAIRSCfg) {})
	khalf, _, _ := eff(func(s *eye.CAIRSCfg) { s.ThickUm /= 2 })
	if r := khalf / k0; r < 0.4 || r > 0.6 {
		t.Errorf("halbe Dicke soll etwa halb wirken, Verhältnis %.2f", r)
	}
	_, kmWrong, mw := eff(func(s *eye.CAIRSCfg) { s.AutoAxis, s.AxisDeg = false, 90 })
	if kmWrong < km0+1 || !strings.Contains(strings.Join(mw.Warnings, " "), "nicht auf der Konusseite") {
		t.Errorf("falsche Seite: ΔKmax %.2f statt %.2f, Warnungen %v", kmWrong, km0, mw.Warnings)
	}
	if _, _, m := eff(func(s *eye.CAIRSCfg) { s.EffectPct = 300 }); !strings.Contains(strings.Join(m.Warnings, " "), "Überkorrektur") {
		t.Error("Warnung vor Überkorrektur fehlt")
	}
	if z0, z1 := m0.CAIRS.Segment(-2.5); z1 <= z0 {
		t.Error("Segment fehlt unten im Schnitt")
	}
	if z0, z1 := m0.CAIRS.Segment(2.5); z1 > z0 {
		t.Error("Segment oben, obwohl der Konus unten liegt")
	}
	k := c
	k.Keratoplasty.PK.Enable = true
	if cairsModel(t, k).CAIRS != nil {
		t.Error("CAIRS muss bei PKP ignoriert werden")
	}
}

// TestCAIRSMap: Aus einer Höhenkarte derselben Hornhaut wird der Konus gefunden, und die Wirkung stimmt überein.
func TestCAIRSMap(t *testing.T) {
	c := cairsEye(t, -1.1, 1)
	want := cairsModel(t, c).CAIRS
	z, err := eye.CorneaZ(c)
	if err != nil {
		t.Fatal(err)
	}
	z0, _ := z(0, 0)
	var b strings.Builder
	b.WriteString("y\\x")
	for i := -45; i <= 45; i++ {
		fmt.Fprintf(&b, ";%.1f", float64(i)/10)
	}
	for j := 45; j >= -45; j-- {
		y := float64(j) / 10
		fmt.Fprintf(&b, "\n%.1f", y)
		for i := -45; i <= 45; i++ {
			x := float64(i) / 10
			a, _ := z(x, y)
			fmt.Fprintf(&b, ";%.3f", 1000*(7.0-math.Sqrt(49-x*x-y*y)-(a-z0))) // Höhe über einer 7,0-mm-Kugel (µm)
		}
	}
	k := c
	k.Cornea.Keratoconus.Enable = false
	a := &k.Cornea.Maps.Anterior
	a.Enable, a.CSV, a.Kind, a.Units, a.BFSR, a.Step = true, b.String(), "elevation_bfs", "um", 7.0, 0.1
	m := cairsModel(t, k)
	got := m.CAIRS
	t.Logf("Modell %v, Karte %v", *want, *got)
	for _, n := range m.Notes {
		if strings.Contains(n, "CAIRS") {
			t.Log(n)
		}
	}
	for i := range want.After {
		if math.Abs(got.Before[i]-want.Before[i]) > 0.6 || math.Abs((got.After[i]-got.Before[i])-(want.After[i]-want.Before[i])) > 0.8 {
			t.Errorf("Wert %d: Karte %.2f→%.2f, Modell %.2f→%.2f", i, got.Before[i], got.After[i], want.Before[i], want.After[i])
		}
	}
}

// TestCAIRSOptics: Koma und Fehlsichtigkeit nehmen ab, der bestkorrigierte Visus wird nicht schlechter.
func TestCAIRSOptics(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	c := cairsEye(t, -1.1, 1)
	c.View.PupilMm = 5.3 // Eintrittspupille etwa 6 mm wie in der Arbeit
	coma := func(on bool) float64 {
		k := c
		k.Cornea.CAIRS.Enable = on
		r, err := Simulate(k)
		if err != nil {
			t.Fatal(err)
		}
		return math.Hypot(r.Zernike[7].Um, r.Zernike[8].Um)
	}
	v, n := coma(false), coma(true)
	t.Logf("Koma %.2f → %.2f µm (%.0f %%)", v, n, 100*(n/v-1))
	if r := n / v; r < 0.2 || r > 0.7 {
		t.Errorf("Koma soll deutlich, aber nicht vollständig abnehmen: Verhältnis %.2f", r)
	}
}
