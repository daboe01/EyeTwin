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

// TestVisusKoma: Koma verschiebt das Bild und macht es unscharf. Nur die Unschärfe darf Visus kosten; bei gleichem
// RMS-Wert soll Koma deshalb ähnlich wirken wie Trefoil (keine Bildverschiebung). Außerdem darf eine reine
// Verschiebung der Punktbildfunktion die Schätzung nicht ändern.
func TestVisusKoma(t *testing.T) {
	visus := func(f func(a, b float64) float64) float64 {
		var b strings.Builder
		b.WriteString("y\\x")
		for i := -45; i <= 45; i++ {
			fmt.Fprintf(&b, ";%.1f", float64(i)/10)
		}
		for j := 45; j >= -45; j-- {
			fmt.Fprintf(&b, "\n%.1f", float64(j)/10)
			for i := -45; i <= 45; i++ { // Höhe in µm: 0,10 µm RMS Wellenfront in 3 mm
				fmt.Fprintf(&b, ";%.4f", 0.10/0.376*f(float64(i)/15, float64(j)/15))
			}
		}
		c := eye.Default()
		c.View.PupilMm = 3
		c.Lens.Type = "iol"
		c.Lens.IOL.AutoPower, c.Lens.IOL.TargetD, c.Lens.IOL.SAMode = true, 0, "neutral"
		c.Cornea.Maps.Anterior = eye.MapCfg{Enable: true, CSV: b.String(), Kind: "elevation_bfs", Units: "um", BFSR: 7.8, Step: .1}
		best := 9.0
		for i := 0; i < 2; i++ { // zweiter Durchgang mit der gefundenen Brille
			r, err := Simulate(c)
			if err != nil {
				t.Fatal(err)
			}
			v := metricV(r, "Geschätzter Visus")
			x := 9.0
			if k := strings.Index(v, "logMAR "); k >= 0 {
				fmt.Sscanf(v[k+7:], "%f", &x)
			}
			best = math.Min(best, x)
			c.Spectacles.Enable = true
			c.Spectacles.Sph, c.Spectacles.Cyl, c.Spectacles.Axis = r.Refraction["sphSpec"], r.Refraction["cylSpec"], r.Refraction["axis"]
		}
		return best
	}
	glatt := visus(func(a, b float64) float64 { return 0 })
	koma := visus(func(a, b float64) float64 { return math.Sqrt(8) * (3*(a*a+b*b) - 2) * b })
	tre := visus(func(a, b float64) float64 { return math.Sqrt(8) * (3*a*a*b - b*b*b) })
	t.Logf("logMAR glatt %.2f, Koma 0,10 µm %.2f, Trefoil 0,10 µm %.2f", glatt, koma, tre)
	if d := koma - glatt; d < 0.03 || d > 0.15 {
		t.Errorf("Koma 0,10 µm kostet %.2f logMAR, erwartet etwa 0,1", d)
	}
	if math.Abs(koma-tre) > 0.06 {
		t.Errorf("Koma und Trefoil unterscheiden sich um %.2f logMAR", koma-tre)
	}

	const N, dth = 256, 0.25
	psf := func(x0, y0 float64) []float64 { // schiefe Punktbildfunktion aus drei Flecken
		p := make([]float64, N*N)
		for j := 0; j < N; j++ {
			for i := 0; i < N; i++ {
				x, y := float64(i-N/2)-x0, float64(j-N/2)-y0
				p[j*N+i] = math.Exp(-(x*x+y*y)/8) + .3*math.Exp(-(x*x+(y-5)*(y-5))/30) + .1*math.Exp(-(x*x+(y-12)*(y-12))/80)
			}
		}
		return p
	}
	va := func(p []float64) float64 {
		f, _, _, _, s := radialOTF(p, N, dth)
		return estimateVA(f, s)
	}
	a, b := va(psf(0, 0)), va(psf(9, -14))
	t.Logf("schiefe Punktbildfunktion: Visus %.3f, verschoben %.3f", a, b)
	if math.Abs(a-b) > 0.01*a {
		t.Errorf("Verschiebung ändert den Visus: %.3f statt %.3f", b, a)
	}
}
