// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"testing"

	"augenzwilling/eye"
	"augenzwilling/optics"
)

// TestOrientation (Scheiner-Prinzip): Im myopen Auge kreuzen die Strahlen vor der Netzhaut. Bleibt nur die obere
// Pupillenhälfte offen, fällt das Licht auf die untere Netzhaut und wird OBEN wahrgenommen; nur die (aus Sicht des
// Untersuchers) rechte Hälfte offen → Netzhaut links → vom Patienten LINKS wahrgenommen. Geprüft wird die ganze
// Kette Pupille → PSF → Ausschnitt → Faltung gegen das geometrische Raytracing.
func TestOrientation(t *testing.T) {
	c := eye.Default()
	c.Eye.AxialLength = 25.05
	c.View.PupilMm = 4
	pr, err := Prepare(c)
	if err != nil {
		t.Fatal(err)
	}
	p, d, _ := pr.Launch.ray(0, 1.2)
	r := pr.Model.Sys.Trace(p, d, 555, optics.TraceOpts{Until: pr.Model.RetinaIdx, IgnoreStop: true})
	if dy := r.Hits[pr.Model.RetinaIdx].Y - pr.P.Y; dy >= 0 {
		t.Fatalf("myopes Auge: Strahl durch die obere Pupille sollte unten auftreffen (dy=%.4f)", dy)
	}
	const W = 129
	dot := make([]float64, W*W)
	dot[(W/2)*W+W/2] = 1
	for _, tc := range []struct {
		name   string
		keep   func(i, j, n int) bool
		sx, sy float64 // erwartetes Vorzeichen des Schwerpunkts im Bild (x nach rechts, y nach unten)
	}{
		{"obere Pupillenhälfte offen", func(i, j, n int) bool { return j > n/2 }, 0, -1},
		{"rechte Pupillenhälfte offen", func(i, j, n int) bool { return i > n/2 }, -1, 0},
	} {
		pu, _, err := pr.PupilAt(555, PupilOpts{N: 256, DTheta: 0.3 * arcminRad})
		if err != nil {
			t.Fatal(err)
		}
		for j := 0; j < pu.N; j++ {
			for i := 0; i < pu.N; i++ {
				if !tc.keep(i, j, pu.N) {
					pu.Re[j*pu.N+i], pu.Im[j*pu.N+i] = 0, 0
				}
			}
		}
		crop, _, _ := cropPSF(pu.PSF(), pu.N, 128)
		out := Convolve(dot, W, W, crop, 128, 0)
		var mx, my, s float64
		for y := 0; y < W; y++ {
			for x := 0; x < W; x++ {
				v := out[y*W+x]
				mx += v * float64(x-W/2)
				my += v * float64(y-W/2)
				s += v
			}
		}
		mx, my = mx/s, my/s
		t.Logf("%s: Schwerpunkt im wahrgenommenen Bild x=%+.1f px, y=%+.1f px (y nach unten)", tc.name, mx, my)
		if (tc.sy != 0 && my*tc.sy < 5) || (tc.sx != 0 && mx*tc.sx < 5) {
			t.Errorf("%s: falsche Orientierung", tc.name)
		}
	}
}
