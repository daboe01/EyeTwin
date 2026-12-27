// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"math"
	"testing"

	"augenzwilling/fft"
)

// TestVisusLiteratur prüft die Visusschätzung an veröffentlichten Messungen mit bekannten Abbildungsfehlern:
// Cheng, Bradley, Ravikumar, Thibos, Optom Vis Sci 2010;87:300 (PMC3144141) – Tafeln für 5 mm Pupille und 556 nm
// gerechnet, durch eine 2,5-mm-Pupille betrachtet. Dort wächst der kleinste Sehwinkel (MAR) linear mit dem Fehler:
// Defokus 4,6′ je dpt (Regel: Unschärfekreis/4 = 4,3′), Z(4,0) 3,9 (Sloan) bis 7,5′ (E-Haken) je µm, Vierblatt 0,5′ je µm.
// Ohne Fehler lagen die Beobachter derselben Arbeitsgruppe zwischen −0,23 und +0,04 logMAR (Watson & Ahumada 2008).
func TestVisusLiteratur(t *testing.T) {
	const N = 256
	dth := 0.556e-3 / 10 / arcminRad // 0,191′ je Pixel, Feld 0,8155°
	mar := func(w func(r, th float64) float64) float64 {
		a := make([]complex128, N*N)
		for j := 0; j < N; j++ {
			for i := 0; i < N; i++ {
				x, y := (float64(i)-N/2+.5)/64, (float64(j)-N/2+.5)/64
				if r := math.Hypot(x, y); r <= 1 {
					ph := 2 * math.Pi * w(r, math.Atan2(y, x)) / 0.556
					a[j*N+i] = complex(math.Cos(ph), math.Sin(ph))
				}
			}
		}
		fft.FFT2(a, N, N, false)
		for i, v := range a { // PSF, Ursprung in der Ecke
			a[i] = complex(real(v)*real(v)+imag(v)*imag(v), 0)
		}
		fft.FFT2(a, N, N, false) // OTF; dazu die beugungsbegrenzte 2,5-mm-Pupille des Beobachters
		df := 1 / (N * dth / 60)
		for j := 0; j < N; j++ {
			for i := 0; i < N; i++ {
				fy, fx := j, i
				if j >= N/2 {
					fy = j - N
				}
				if i >= N/2 {
					fx = i - N
				}
				a[j*N+i] *= complex(mtfDL(math.Hypot(float64(fx), float64(fy))*df, 2.5, 556), 0)
			}
		}
		fft.FFT2(a, N, N, true)
		p := make([]float64, N*N)
		for j := 0; j < N; j++ {
			for i := 0; i < N; i++ {
				p[j*N+i] = real(a[((j+N/2)%N)*N+(i+N/2)%N])
			}
		}
		f, _, _, _, sg := radialOTF(p, N, dth)
		return 1 / math.Max(estimateVA(f, sg), 1e-3)
	}
	m0 := mar(func(r, th float64) float64 { return 0 })
	t.Logf("ohne Fehler: logMAR %+.2f (gemessen −0,23 bis +0,04)", math.Log10(m0))
	if l := math.Log10(m0); l < -0.25 || l > 0.06 {
		t.Errorf("Visus ohne Abbildungsfehler %+.2f logMAR außerhalb des gemessenen Bereichs", l)
	}
	check := func(name string, got, lo, hi float64, lit string) {
		t.Logf("%-22s %.1f′ (gemessen %s)", name, got, lit)
		if got < lo || got > hi {
			t.Errorf("%s: %.1f′ außerhalb %.1f bis %.1f", name, got, lo, hi)
		}
	}
	for _, E := range []float64{0.5, 1} {
		c := E * 6.25 / (4 * math.Sqrt(3)) // dpt → µm RMS bei 5 mm
		check("Defokus je dpt", (mar(func(r, th float64) float64 { return c * math.Sqrt(3) * (2*r*r - 1) })-m0)/E, 3.3, 6.8, "4,6")
	}
	check("Z(4,0) je µm", (mar(func(r, th float64) float64 { return 0.5 * math.Sqrt(5) * (6*r*r*r*r - 6*r*r + 1) })-m0)/0.5, 3, 8, "3,9 bis 7,5")
	check("Vierblatt je µm", (mar(func(r, th float64) float64 { return 0.5 * math.Sqrt(10) * r * r * r * r * math.Cos(4*th) })-m0)/0.5, 0, 2, "0,5")
}
