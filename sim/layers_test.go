// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"math"
	"testing"

	"augenzwilling/eye"
	"augenzwilling/optics"
)

func gridMap(layer, kind string, f func(x, y float64) float64) eye.LayerMap {
	n, step := 600, 0.02
	x0 := -6 + step/2
	g := &optics.Grid{X0: x0, Y0: x0, DX: step, DY: step, NX: n, NY: n, V: make([]float64, n*n)}
	for j := 0; j < n; j++ {
		for i := 0; i < n; i++ {
			g.V[j*n+i] = f(x0+float64(i)*step, x0+float64(j)*step)
		}
	}
	return eye.LayerMap{Layer: layer, Kind: kind, X0: x0, Y0: x0, Step: step, NX: n, NY: n, Data: eye.EncodeGrid(g), CorrUm: 20, Seed: 5}
}

func metric(t *testing.T, c eye.Config) (Refraction, float64, []float64) {
	pr, err := Prepare(c)
	if err != nil {
		t.Fatal(err)
	}
	pu, _, err := pr.PupilAt(555, PupilOpts{N: 512, DTheta: 0.15 * arcminRad})
	if err != nil {
		t.Fatal(err)
	}
	zc := FitZernike(pu.BaseOPD, pu.N, pu.DP, pr.Geo.REP, 6)
	return RefractionFromZernike(zc, pr.Geo.REP), strehlRatio(pu), zc
}

func TestLayerMaps(t *testing.T) {
	base := eye.Default()
	r0, s0, _ := metric(t, base)
	t.Logf("ohne Karten: M %.2f Strehl %.3f", r0.M, s0)

	// 1) Falten als Karte auf der Rückfläche vs. eingebautes Faltenmodell
	cf := base
	cf.Cornea.Folds.Enable = true
	_, sf, _ := metric(t, cf)
	f := cf.Cornea.Folds
	a := f.AxisDeg * math.Pi / 180
	cm := base
	cm.Cornea.Layers = []eye.LayerMap{gridMap("back", "height", func(x, y float64) float64 {
		r := math.Hypot(x, y)
		if r > f.RadiusMm*1.5 {
			return 0
		}
		u := -x*math.Sin(a) + y*math.Cos(a)
		k := 2 * math.Pi / (f.PeriodUm * 1e-3)
		return f.AmpUm * math.Exp(-2*sq(r/f.RadiusMm)) * (math.Abs(math.Sin(k*u/2))*2 - 1.27)
	})}
	_, sm, _ := metric(t, cm)
	t.Logf("Falten: eingebaut Strehl %.3f, als Karte %.3f", sf, sm)
	if math.Abs(sf-sm) > 0.25*sf+0.01 {
		t.Errorf("Faltenkarte weicht vom eingebauten Modell ab")
	}

	// 2) Erhebung der Oberfläche unten → Myopisierung und negative vertikale Koma
	ck := base
	ck.View.PupilMm = 5
	ck.Cornea.Layers = []eye.LayerMap{gridMap("surface", "height", func(x, y float64) float64 {
		return 40 * math.Exp(-(sq(x-0.3)+sq(y+0.8))/(2*1.0*1.0))
	})}
	rk, _, zk := metric(t, ck)
	t.Logf("Oberflächen-Konus 40 µm: M %.2f, Koma vertikal %.3f µm", rk.M, zk[7])
	if rk.M > r0.M-0.5 || zk[7] > -0.1 {
		t.Errorf("Konus-Karte: unerwartetes Vorzeichen")
	}

	// 3) Stromaödem (Dicke +100 µm gleichmäßig) → kaum Refraktionsänderung
	ce := base
	ce.Cornea.Layers = []eye.LayerMap{gridMap("stroma", "thickness", func(x, y float64) float64 { return 100 })}
	re, _, _ := metric(t, ce)
	t.Logf("Stroma +100 µm: ΔM %.2f dpt", re.M-r0.M)

	// 4) Streuung und Absorption
	cs := base
	cs.Cornea.Layers = []eye.LayerMap{gridMap("stroma", "scatter", func(x, y float64) float64 { return 0.5 })}
	_, ss, _ := metric(t, cs)
	ca := base
	ca.Cornea.Layers = []eye.LayerMap{gridMap("stroma", "absorption", func(x, y float64) float64 { return 0.5 })}
	pr, _ := Prepare(ca)
	pu, _, _ := pr.PupilAt(555, PupilOpts{N: 256, DTheta: 0.3 * arcminRad})
	tr := 0.0
	for _, v := range pu.PSF() {
		tr += v
	}
	t.Logf("Streuung S=0,5: Strehl %.3f (≈ %.3f erwartet); Absorption 0,5: Transmission %.2f", ss, s0*0.5, tr)
	if tr < 0.45 || tr > 0.55 {
		t.Errorf("Absorption falsch")
	}

	// 5) Punkte (Guttae) auf der Rückfläche
	cp := base
	cp.Sim.GridN = 1024
	var pts []eye.PointSpec
	for i := 0; i < 2000; i++ {
		x := math.Mod(float64(i)*0.6180339*7.1, 7) - 3.5
		y := math.Mod(float64(i)*0.4142135*9.3, 7) - 3.5
		pts = append(pts, eye.PointSpec{X: x, Y: y, DiamUm: 20, Um: -5})
	}
	cp.Cornea.Layers = []eye.LayerMap{{Layer: "back", Kind: "points", Points: pts}}
	_, sp, _ := metric(t, cp)
	t.Logf("2000 Punkt-Guttae: Strehl %.3f", sp)
	if sp >= s0 {
		t.Errorf("Guttae ohne Wirkung")
	}
}
