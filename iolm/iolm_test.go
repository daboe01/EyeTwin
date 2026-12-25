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

// printOCT bildet den Ausdruck des IOLMaster 700 nach: Signal dunkel auf Weiß, Messlinien, Achsenreflex, Iris.
func printOCT(cct, acd, lt, nuc, cornea float64, calipers bool, seed int64) (*Gray, [4]float64) {
	W, H, px := 1187, 232, 40.0
	rng := rand.New(rand.NewSource(seed))
	c0 := 44.0
	c1, l0 := c0+cct*px, c0+acd*px
	l1 := l0 + lt*px
	g := &Gray{W: W, H: H, V: make([]float64, W*H)}
	for y := 0; y < H; y++ {
		dy := float64(y) - float64(H)/2
		for x := 0; x < W; x++ {
			fx, v := float64(x), 0.02*math.Abs(rng.NormFloat64())
			b := dy * dy / 420
			if fx >= c0+b && fx < c1+b {
				v = cornea + 0.05*rng.NormFloat64()
			}
			if fx >= l0+b/2 && fx < l1-b/3 && math.Abs(dy) < 46 {
				u := (fx - l0) / (l1 - l0)
				v = nuc
				if u < 0.22 {
					v = 0.7
				} else if u > 0.86 {
					v = 0.42
				}
				v += 0.05 * rng.NormFloat64()
			}
			if math.Abs(fx-l0) < 9 && math.Abs(dy) > 46 && math.Abs(dy) < 90 {
				v = 0.95 // Iris
			}
			if math.Abs(dy) < 1.5 {
				v = math.Max(v, 0.9)
			}
			if calipers {
				for _, c := range []float64{c0, c1, l0, l1, 1008} {
					if x == int(c) {
						v = math.Max(v, 0.78)
					}
				}
			}
			g.V[y*W+x] = 1 - math.Max(0, math.Min(1, v))
		}
	}
	return g, [4]float64{c0, c1, l0, l1}
}

// TestPrintedOCT: Segmentierung im Stil des echten Ausdrucks (invertiert), mit und ohne Messlinien.
func TestPrintedOCT(t *testing.T) {
	for _, cal := range []bool{true, false} {
		last := -1.0
		for i, nuc := range []float64{0.15, 0.3, 0.45, 0.6} {
			g, w := printOCT(0.55, 3.2, 4.5, nuc, 0.68, cal, int64(i))
			r := AnalyzeAnteriorOCT(g, 0.05, 0.5)
			if !r.OK || !r.Inverted {
				t.Fatalf("nicht erkannt: %s", r.Note)
			}
			for k, v := range []int{r.CorneaX, r.CorneaX1, r.LensX0, r.LensX1} {
				if math.Abs(float64(v)-w[k]) > 5 {
					t.Errorf("Messlinien=%v Grenze %d: %d statt %.0f", cal, k, v, w[k])
				}
			}
			if math.Abs(r.NucAbs-nuc) > 0.04 || r.NucAbs <= last {
				t.Errorf("Kerndichte %.2f statt %.2f", r.NucAbs, nuc)
			}
			last = r.NucAbs
			_, dev, cct, ok := r.ScaleCheck(Biometry{ACD: 3.2, LT: 4.5})
			if !ok || dev > 0.05 || math.Abs(cct-550) > 90 {
				t.Errorf("Maßstab: Abweichung %.3f, CCT %.0f", dev, cct)
			}
			t.Logf("Messlinien=%v Kern %.2f → %.3f, CCT %.0f µm (%s)", cal, nuc, r.NucAbs, cct, r.Source)
		}
	}
	// trübe Hornhaut: der auf die Hornhaut bezogene Index sinkt, die absolute Dichte bleibt
	a, _ := printOCT(0.55, 3.2, 4.5, 0.4, 0.5, true, 9)
	b, _ := printOCT(0.55, 3.2, 4.5, 0.4, 0.85, true, 9)
	ra, rb := AnalyzeAnteriorOCT(a, 0.05, 0.5), AnalyzeAnteriorOCT(b, 0.05, 0.5)
	if ra.Index <= rb.Index || math.Abs(ra.NucAbs-rb.NucAbs) > 0.02 {
		t.Errorf("Bezug auf die Hornhaut: Index %.2f/%.2f, absolut %.2f/%.2f", ra.Index, rb.Index, ra.NucAbs, rb.NucAbs)
	}
}

// TestLensBackCaliper: Liegt die hintere Messlinie des Geräts im Glaskörper, zählt die sichtbare Linsenrückfläche. In einer
// sehr dichten Linse, deren Signal nach hinten allmählich verblasst, bleibt die Gerätelinie gültig.
func TestLensBackCaliper(t *testing.T) {
	for i, nuc := range []float64{0.3, 0.45, 0.6, 0.4} {
		cct := []float64{0.55, 0.6, 0.65, 0.4}[i] // dünne Hornhaut: Verhältnis Linse zu Hornhaut wird mit falscher Linie sehr groß
		g, w := printOCT(cct, 3.2, 4.4, nuc, 0.68, true, int64(i))
		clean := AnalyzeAnteriorOCT(g, 0.05, 0.5)
		x1, x2 := int(w[3]), int(w[3])+80 // Linie 2 mm weiter hinten, dazu schwache Glaskörperstruktur
		for y := 0; y < g.H; y++ {
			g.V[y*g.W+x1] = g.V[y*g.W+x1+4]
			g.V[y*g.W+x2] = 0.2
			if y%3 == 0 {
				g.V[y*g.W+x2-6] = 0.8
			}
		}
		r := AnalyzeAnteriorOCT(g, 0.05, 0.5)
		if !r.OK || math.Abs(float64(r.LensX1)-w[3]) > 6 || math.Abs(float64(r.LensDev-x2)) > 3 {
			t.Fatalf("Rückfläche %d statt %.0f, Gerät %d statt %d", r.LensX1, w[3], r.LensDev, x2)
		}
		if math.Abs(r.NucAbs-clean.NucAbs) > 0.03 || math.Abs(r.PostZone-clean.PostZone) > 0.06 {
			t.Errorf("Dichten: Kern %.2f/%.2f, hinten %.2f/%.2f", r.NucAbs, clean.NucAbs, r.PostZone, clean.PostZone)
		}
		lt, wrong, ok := r.LensThickness(Biometry{ACD: 3.2, LT: 6.4})
		if !ok || !wrong || math.Abs(lt-4.4) > 0.2 {
			t.Errorf("Linsendicke %.2f, Geräteabweichung %v", lt, wrong)
		}
	}
	g, w := printOCT(0.55, 3.2, 5, 0.7, 0.68, true, 5)
	for y := 0; y < g.H; y++ {
		for x := int(w[2]) + 20; x < int(w[3]); x++ { // Abschwächung nach hinten bis fast auf null
			if v := &g.V[y*g.W+x]; math.Abs(float64(y)-float64(g.H)/2) > 2 {
				*v = 1 - (1-*v)*math.Exp(-float64(x-int(w[2])-20)/45)
			}
		}
	}
	if r := AnalyzeAnteriorOCT(g, 0.05, 0.5); !r.OK || r.LensX1 != r.LensDev || math.Abs(float64(r.LensX1)-w[3]) > 5 {
		t.Errorf("dichte Linse: Rückfläche %d (Gerät %d) statt %.0f", r.LensX1, r.LensDev, w[3])
	}
}

// TestFovea: Mulde erkannt, fehlende Mulde und Zyste unterscheidbar.
func TestFovea(t *testing.T) {
	mk := func(pit float64, cyst bool) *Gray {
		W, H := 166, 320
		rng := rand.New(rand.NewSource(4))
		g := &Gray{W: W, H: H, V: make([]float64, W*H)}
		for y := 0; y < H; y++ {
			for x := 0; x < W; x++ {
				u := 2*float64(x)/float64(W) - 1
				v, fy := 0.05, float64(y)
				switch ilm := 122 + pit*math.Exp(-u*u/0.25); {
				case fy >= 166:
					v = math.Max(0.1, 0.55*math.Exp(-(fy-166)/60))
				case fy >= 155:
					v = 0.92
				case fy > ilm:
					v = 0.5
				}
				if cyst && math.Pow((float64(x)-83)/25, 2)+math.Pow((fy-138)/9, 2) < 1 {
					v = 0.06
				}
				g.V[y*W+x] = 1 - math.Max(0, math.Min(1, v+0.04*rng.NormFloat64()))
			}
		}
		return g
	}
	n, m := AnalyzeFovea(mk(12, false)), AnalyzeFovea(mk(-8, true))
	t.Logf("gesund: %s; Ödem: %s", n.Note, m.Note)
	if !n.OK || !m.OK || n.PitRel < 0.12 || m.PitRel > 0.08 || n.DarkFrac > 0.02 || m.DarkFrac < 0.1 {
		t.Fatalf("gesund %+.2f/%.2f, Ödem %+.2f/%.2f", n.PitRel, n.DarkFrac, m.PitRel, m.DarkFrac)
	}
}

// TestPrintLayouts: Beschriftungen der deutschen Ausdrucke von IOLMaster 700 und 500 (erfundene Werte).
func TestPrintLayouts(t *testing.T) {
	near := func(name string, got, want float64) {
		if math.Abs(got-want) > 0.01 {
			t.Errorf("%s: %.3f statt %.3f", name, got, want)
		}
	}
	a := ParseBiometry(`OS links
LS: Phak GS: Glaskörper
Ref: -3,25 dpt -1,25 dpt @ 170° VA: 0,50
LVC: Unbehandelt LVC-Modus: -
Ziel Ref.: -0,25 dpt SIA: +0,00 dpt @ 0°
AL: 25,10 mm SD: 8 µm WzW: 12,1 mm Ix: +0,3 mm Iy: -0,1 mm
ZHD: 561 µm SD: 4 µm P: 3,7 mm CW-Chord: 0,2 mm @ 223°
VKT: 3,61 mm SD: 6 µm
LD: 4,12 mm SD: 12 µm
R: 7,90 mm SD: 1 µm TR: 7,88 mm SD: 2 µm
R1: 8,00 mm @ 1° TR1: 7,98 mm @ 0°
R2: 7,80 mm @ 91° TR2: 7,79 mm @ 90°
ΔK: -1,08 dpt @ 1°`)
	near("700 AL", a.AL, 25.10)
	near("700 ACD", a.ACD, 3.61)
	near("700 LT", a.LT, 4.12)
	near("700 CCT", a.CCT, 561)
	near("700 WTW", a.WTW, 12.1)
	near("700 K1", a.K1, 337.5/8.00)
	near("700 Achse 2", a.K2Axis, 91)
	near("700 TK2", a.TK2, 337.5/7.79)
	near("700 Pupille", a.Pupil, 3.7)
	near("700 Ref", a.RefSph, -3.25)
	near("700 Ziel", a.Target, -0.25)
	near("700 Visus", a.Visus, 0.5)
	if a.Status != "phak" || a.LVC != "keine" || a.Device != "700" {
		t.Errorf("700: %+v", a)
	}
	b := ParseBiometry(`OS links
phak
Komp. AL: 22.91 mm (SNR = 150.1)
AL SNR AL SNR
22.95 mm 2.9
MW: 7.95/7.75 mm SD: 0.00 mm
R1: 7.95 mm x 92° 41.76 dpt
R2: 7.75 mm x 2° 42.84 dpt
VKT: 2.71 mm
WZW : 11.6 mm Pup: 2.4 mm
AL: 22.91 mm (SNR = 150.1)
R1: 7.95 mm / 41.76 dpt x 92°
Ref: 2.25 dpt -1.50 dpt x 85°
Visus: 0.6
Status: phak`)
	near("500 AL", b.AL, 22.91)
	near("500 ACD", b.ACD, 2.71)
	near("500 K2", b.K2, 337.5/7.75)
	near("500 Achse", b.K1Axis, 92)
	near("500 WTW", b.WTW, 11.6)
	near("500 Ref", b.RefSph, 2.25)
	near("500 Visus", b.Visus, 0.6)
	if b.Device != "500" || b.Status != "phak" || b.LT != 0 || b.CCT != 0 {
		t.Errorf("500: %+v", b)
	}
	if _, ax, ok := findK("R1: 7.95 mm / 41.76 dpt x 92°", `R1`); !ok || ax != 92 {
		t.Errorf("Achse hinter dpt: %v", ax)
	}
	if v := ParseBiometry("Ref: --- Ziel Ref.: -2,50 dpt"); v.HasRef || v.Target != -2.5 {
		t.Errorf("Zielrefraktion als Refraktion gelesen: %+v", v)
	}
}

// TestPseudophakicOCT: ohne natürliche Linse bleibt die Hornhaut auswertbar.
func TestPseudophakicOCT(t *testing.T) {
	for _, cal := range []bool{true, false} {
		g, w := printOCT(0.55, 3.2, 4.5, 0.4, 0.7, cal, 5)
		// Linse durch eine dünne IOL ersetzen, übrige Messlinien entfernen
		for y := 0; y < g.H; y++ {
			for x := int(w[1]) + 25; x < g.W; x++ {
				v := 0.98
				if x > 220 && x < 226 && y > 70 && y < 162 {
					v = 0.2
				}
				g.V[y*g.W+x] = v
			}
		}
		r := AnalyzeAnteriorOCT(g, 0.05, 0.5)
		t.Logf("%+v", r)
		if r.OK || !r.CorneaOK || math.Abs(r.Cornea-0.7) > 0.08 || math.Abs(float64(r.CorneaX)-w[0]) > 5 {
			t.Errorf("Messlinien=%v: Linse %v, Hornhaut %v %.2f", cal, r.OK, r.CorneaOK, r.Cornea)
		}
	}
}

// TestLensStatus: „IOL" als Tabellenüberschrift ist kein Linsenstatus.
func TestLensStatus(t *testing.T) {
	for _, c := range []struct{ txt, want string }{
		{"OD\nIOL (dpt) Ref (dpt)\n+21,00 -1,03\nLS: Phak\nAL: 23,50 mm\nLD: 4,50 mm", "phak"},
		{"OD\nIOL (dpt) Ref (dpt)\n+21,00 -1,03\nAL: 23,50 mm", ""},
		{"OD\nLS: Pseudophak Acryl\nAL: 23,50 mm\nLD: 0,80 mm", "pseudophak"},
		{"OD\nLS: Aphak\nAL: 23,50 mm", "aphak"},
		{"OD\nPseudophak\nAL: 23,50 mm", "pseudophak"},
	} {
		if b := ParseBiometry(c.txt); b.Status != c.want {
			t.Errorf("%q: %q statt %q", c.txt, b.Status, c.want)
		}
	}
}

// TestDrawnCircles: Pupille und Limbus aus den Kreisen, die der IOLMaster 700 selbst einzeichnet, auch bei weiter
// Pupille, Lid über dem oberen Rand und LED-Reflexen; ohne Kreise greift die Kantensuche.
func TestDrawnCircles(t *testing.T) {
	draw := func(rp, rl, lid float64, rings bool, seed int64) *Gray {
		W, H := 880, 660
		cx, cy, lx, ly := 450.0, 330.0, 444.0, 325.0
		rng := rand.New(rand.NewSource(seed))
		g := &Gray{W: W, H: H, V: make([]float64, W*H)}
		for y := 0; y < H; y++ {
			for x := 0; x < W; x++ {
				fx, fy := float64(x), float64(y)
				q, l := math.Hypot(fx-cx, fy-cy), math.Hypot(fx-lx, fy-ly)
				v := 0.7
				if l < rl {
					v = 0.42
				}
				if q < rp {
					v = 0.24
				}
				if fy < lid { // Oberlid
					v = 0.8
				}
				v += 0.012 * rng.NormFloat64()
				if rings {
					ang := math.Abs(math.Atan2(fy-ly, fx-lx))
					if math.Abs(q-rp) < 1.2 || (math.Abs(l-rl) < 1.2 && (ang < math.Pi/4 || ang > 3*math.Pi/4)) {
						v = 0.94
					}
				}
				for k := 0; k < 6; k++ {
					a := float64(k) * math.Pi / 3
					if math.Hypot(fx-cx-50*math.Cos(a), fy-cy+20-50*math.Sin(a)) < 6 {
						v = 1
					}
				}
				g.V[y*W+x] = math.Max(0, math.Min(1, v))
			}
		}
		return g
	}
	for i, c := range []struct{ rp, rl, lid float64 }{{70, 270, 0}, {150, 275, 90}, {200, 280, 170}, {215, 300, 200}} {
		r := AnalyzeFrontal(draw(c.rp, c.rl, c.lid, true, int64(i)), 12)
		if !r.OK || r.Source != "Gerätekreise" || math.Abs(r.PupilPx-2*c.rp) > 5 || math.Abs(r.LimbusPx-2*c.rl) > 6 {
			t.Errorf("r=%.0f/%.0f Lid %.0f: %s Pupille %.0f Limbus %.0f (%s)", c.rp, c.rl, c.lid, r.Source, r.PupilPx, r.LimbusPx, r.Note)
		}
	}
	for _, rp := range []float64{70, 190} {
		r := AnalyzeFrontal(draw(rp, 275, 0, false, 7), 12)
		if !r.OK || r.Source != "Bildkanten" || math.Abs(r.PupilPx-2*rp) > 0.1*2*rp {
			t.Errorf("ohne Kreise r=%.0f: %+v", rp, r.Note)
		}
	}
}
