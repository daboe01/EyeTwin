// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package iolm

import (
	"math"
	"math/rand"
	"testing"
)

func TestParse(t *testing.T) {
	txt := `IOLMaster 700  OD rechts  LS: Phak  AL: 23,77 mm SD: 9 µm  ACD: 3,25 mm  LT: 4,41 mm  CCT: 553 µm  WTW: 11,9 mm
K1: 42,65 D @ 6°  K2: 43,51 D @ 96°  ΔK: -0,86 D @ 6°  TK1: 42,70 D @ 5°  TK2: 43,40 D @ 95°  Ref: -1,25 D / -0,50 D @ 90°`
	b := ParseBiometry(txt)
	t.Logf("%+v eye=%s", b, EyeLabel(txt))
	if b.AL != 23.77 || b.K2Axis != 96 || b.CCT != 553 || b.LT != 4.41 || !b.HasRef || b.RefCyl != -0.5 || b.Status != "phak" {
		t.Fatal("Parser")
	}
}

func TestFrontal(t *testing.T) {
	W, H := 380, 280
	g := &Gray{W: W, H: H, V: make([]float64, W*H)}
	rng := rand.New(rand.NewSource(1))
	cx, cy := 192.0, 138.0
	pupR, limR := 28.0, 105.0 // → Pupille = 11.8*28/105 = 3.15 mm
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			r := math.Hypot(float64(x)-cx, float64(y)-cy)
			v := 0.75
			if r < limR {
				v = 0.35 + 0.05*math.Sin(r/3)
			}
			if r < pupR {
				v = 0.06
			}
			g.V[y*W+x] = v + 0.03*rng.NormFloat64()
		}
	}
	for k := 0; k < 6; k++ { // LED-Reflexe
		a := float64(k) * math.Pi / 3
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				g.V[(int(cy+12*math.Sin(a))+dy)*W+int(cx+12*math.Cos(a))+dx] = 1
			}
		}
	}
	p := AnalyzeFrontal(g, 11.8)
	t.Logf("Pupille %.2f mm (erwartet 3.15), %s", p.PupilMm, p.Note)
	if !p.OK || math.Abs(p.PupilMm-3.15) > 0.25 {
		t.Fatal("Pupille")
	}
}

func TestOCT(t *testing.T) {
	W, H := 580, 200
	for _, nuc := range []float64{0.08, 0.2, 0.35} {
		g := &Gray{W: W, H: H, V: make([]float64, W*H)}
		rng := rand.New(rand.NewSource(2))
		for y := 0; y < H; y++ {
			for x := 0; x < W; x++ {
				v := 0.08
				dy := float64(y - H/2)
				xc := 40 + dy*dy/300 // gekrümmte Hornhaut
				if math.Abs(float64(x)-xc) < 4 {
					v = 0.85
				}
				if x > 180 && x < 300 {
					v = 0.08 + nuc
					if x < 184 || x > 296 {
						v = 0.6
					}
				}
				if y == H/2 || y == H/2+1 {
					v = 0.9 // Messstrahl-Artefakt
				}
				g.V[y*W+x] = v + 0.02*rng.NormFloat64()
			}
		}
		r := AnalyzeAnteriorOCT(g, 0.05, 0.5)
		t.Logf("Kern %.2f → Index %.3f Grad %.2f ok=%v %s", nuc, r.Index, r.Nuclear, r.OK, r.Note)
	}
}
