// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package iolm

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"math"
	"sort"
	"strings"
)

// Gray ist ein Graustufenbild 0..1.
type Gray struct {
	W, H int
	V    []float64
}

// atf liest den nächstgelegenen Pixel zu Fließkommakoordinaten.
func (g *Gray) atf(x, y float64) float64 { return g.at(int(math.Floor(x+0.5)), int(math.Floor(y+0.5))) }

func (g *Gray) at(x, y int) float64 {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x >= g.W {
		x = g.W - 1
	}
	if y >= g.H {
		y = g.H - 1
	}
	return g.V[y*g.W+x]
}

// DecodeGray dekodiert eine Data-URL (PNG/JPEG) in Graustufen.
func DecodeGray(dataURL string) (*Gray, error) {
	i := strings.Index(dataURL, ",")
	if i < 0 {
		return nil, fmt.Errorf("ungültige Data-URL")
	}
	raw, err := base64.StdEncoding.DecodeString(dataURL[i+1:])
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	g := &Gray{W: b.Dx(), H: b.Dy(), V: make([]float64, b.Dx()*b.Dy())}
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			r, gg, bb, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			g.V[y*g.W+x] = (0.299*float64(r) + 0.587*float64(gg) + 0.114*float64(bb)) / 65535
		}
	}
	return g, nil
}

func percentile(v []float64, p float64) float64 {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	k := int(p * float64(len(s)-1))
	return s[k]
}

func smooth1(v []float64, r int) []float64 {
	out := make([]float64, len(v))
	for i := range v {
		s, n := 0.0, 0
		for k := i - r; k <= i+r; k++ {
			if k >= 0 && k < len(v) {
				s += v[k]
				n++
			}
		}
		out[i] = s / float64(n)
	}
	return out
}

// overlay erzeugt ein RGBA-Bild des Graustufenbilds zum Einzeichnen.
func overlay(g *Gray) *image.RGBA {
	o := image.NewRGBA(image.Rect(0, 0, g.W, g.H))
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			v := uint8(255 * math.Max(0, math.Min(1, g.V[y*g.W+x])))
			o.SetRGBA(x, y, color.RGBA{v, v, v, 255})
		}
	}
	return o
}

func vline(o *image.RGBA, x int, c color.RGBA) {
	for y := 0; y < o.Bounds().Dy(); y++ {
		for dx := 0; dx < 2; dx++ {
			o.SetRGBA(x+dx, y, c)
		}
	}
}

func circle(o *image.RGBA, cx, cy, r float64, c color.RGBA) {
	n := int(2*math.Pi*r) + 16
	for k := 0; k < n; k++ {
		a := 2 * math.Pi * float64(k) / float64(n)
		for d := -0.6; d <= 0.6; d += 0.6 {
			o.SetRGBA(int(cx+(r+d)*math.Cos(a)), int(cy+(r+d)*math.Sin(a)), c)
		}
	}
}

func pngURL(img image.Image) string {
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// LensDensity ist das Ergebnis der Vorderabschnitts-OCT-Auswertung.
type LensDensity struct {
	OK      bool    `json:"ok"`
	Index   float64 `json:"index"`   // (I_Kern - I_Kammerwasser) / (I_Hornhaut - I_Kammerwasser)
	Nuclear float64 `json:"nuclear"` // abgeleiteter Schweregrad 0..1
	CorneaX int     `json:"corneaX"`
	LensX0  int     `json:"lensX0"`
	LensX1  int     `json:"lensX1"`
	Overlay string  `json:"overlay"`
	Note    string  `json:"note"`
}

// AnalyzeAnteriorOCT schätzt die Kerndichte aus dem horizontalen Vorderabschnitts-Scan.
// Annahme (IOLMaster 700): Strahlrichtung horizontal, Hornhaut auf der helleren Seite des Profils,
// Linse als ausgedehnte Region erhöhter Rückstreuung. d0/d1: Kalibrierung Index → Schweregrad.
func AnalyzeAnteriorOCT(g *Gray, d0, d1 float64) LensDensity {
	res := LensDensity{}
	// Zeilen mit horizontalen Artefaktlinien (Messstrahl/Fixierlinie) ausschließen
	rowMean := make([]float64, g.H)
	for y := 0; y < g.H; y++ {
		s := 0.0
		for x := 0; x < g.W; x++ {
			s += g.V[y*g.W+x]
		}
		rowMean[y] = s / float64(g.W)
	}
	med := percentile(rowMean, 0.5)
	mad := 0.0
	for _, v := range rowMean {
		mad += math.Abs(v - med)
	}
	mad /= float64(len(rowMean))
	var rows []int
	for y := g.H / 5; y < g.H*4/5; y++ {
		if rowMean[y] < med+3*mad+0.02 {
			rows = append(rows, y)
		}
	}
	if len(rows) < 5 {
		res.Note = "zu wenige auswertbare Zeilen"
		return res
	}
	prof := make([]float64, g.W)
	col := make([]float64, len(rows))
	for x := 0; x < g.W; x++ {
		for i, y := range rows {
			col[i] = g.V[y*g.W+x]
		}
		prof[x] = percentile(col, 0.5)
	}
	ps := smooth1(prof, 2)
	bg := percentile(ps, 0.10)
	mx := percentile(ps, 0.995)
	if mx-bg < 0.05 {
		res.Note = "Bild ohne ausreichenden Kontrast"
		return res
	}
	// Hornhaut: erstes deutliches Maximum vom Rand mit der hellsten Spitze her
	thrC := bg + 0.45*(mx-bg)
	cx := -1
	for x := 0; x < g.W; x++ {
		if ps[x] > thrC {
			cx = x
			for x+1 < g.W && ps[x+1] >= ps[x] {
				x++
				cx = x
			}
			break
		}
	}
	if cx < 0 {
		res.Note = "Hornhaut nicht gefunden"
		return res
	}
	iCornea := ps[cx]
	// Linse: längste zusammenhängende Region oberhalb bg + 0.12·(mx-bg) hinter der Hornhaut
	thrL := bg + 0.12*(mx-bg)
	bestA, bestB := -1, -1
	start := -1
	// zunächst Hornhautregion verlassen
	x := cx
	for x < g.W && ps[x] > thrL {
		x++
	}
	cEnd := x
	for ; x <= g.W; x++ {
		in := x < g.W && ps[x] > thrL
		if in && start < 0 {
			start = x
		}
		if !in && start >= 0 {
			if x-start > bestB-bestA {
				bestA, bestB = start, x-1
			}
			start = -1
		}
	}
	if bestA < 0 || bestB-bestA < g.W/12 {
		res.Note = "Linse nicht eindeutig abgrenzbar"
		return res
	}
	aq := bg
	if bestA-cEnd > 3 {
		aq = percentile(ps[cEnd:bestA], 0.5)
	}
	n0 := bestA + (bestB-bestA)/4
	n1 := bestB - (bestB-bestA)/4
	sum := 0.0
	for x := n0; x <= n1; x++ {
		sum += ps[x]
	}
	iNuc := sum / float64(n1-n0+1)
	den := iCornea - aq
	if den <= 0 {
		res.Note = "ungültige Intensitäten"
		return res
	}
	res.Index = (iNuc - aq) / den
	res.Nuclear = math.Max(0, math.Min(1, (res.Index-d0)/(d1-d0)))
	res.CorneaX, res.LensX0, res.LensX1 = cx, bestA, bestB
	res.OK = true
	o := overlay(g)
	vline(o, cx, color.RGBA{37, 125, 224, 255})
	vline(o, bestA, color.RGBA{0, 184, 148, 255})
	vline(o, bestB, color.RGBA{0, 184, 148, 255})
	for y := 0; y < g.H; y += 6 {
		for x := n0; x <= n1; x++ {
			o.SetRGBA(x, y, color.RGBA{244, 114, 48, 255})
		}
	}
	res.Overlay = pngURL(o)
	res.Note = fmt.Sprintf("Hornhaut bei x=%d, Linse x=%d…%d; Kernsignal %.2f relativ zur Hornhaut", cx, bestA, bestB, res.Index)
	return res
}

// PupilResult ist das Ergebnis der Frontalbild-Auswertung.
type PupilResult struct {
	OK       bool    `json:"ok"`
	PupilMm  float64 `json:"pupilMm"`
	PupilPx  float64 `json:"pupilPx"`
	LimbusPx float64 `json:"limbusPx"`
	MmPerPx  float64 `json:"mmPerPx"`
	Cx       float64 `json:"cx"` // Pupillenzentrum (Pixel)
	Cy       float64 `json:"cy"`
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	Overlay  string  `json:"overlay"`
	Note     string  `json:"note"`
}

// AnalyzeFrontal findet Pupille (dunkle Scheibe, LED-Reflexe ignoriert) und Limbus; Maßstab über WTW.
func AnalyzeFrontal(g *Gray, wtw float64) PupilResult {
	res := PupilResult{}
	if wtw <= 0 {
		wtw = 11.8
	}
	// geglättetes Bild
	b := &Gray{W: g.W, H: g.H, V: make([]float64, len(g.V))}
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			s := 0.0
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					s += g.at(x+dx, y+dy)
				}
			}
			b.V[y*g.W+x] = s / 25
		}
	}
	// Startpunkt: dunkelster Bereich im zentralen Bildteil
	sx, sy, best := g.W/2, g.H/2, 2.0
	for y := g.H / 5; y < g.H*4/5; y++ {
		for x := g.W / 5; x < g.W*4/5; x++ {
			if v := b.V[y*g.W+x]; v < best {
				best, sx, sy = v, x, y
			}
		}
	}
	dark := best
	led := percentile(g.V, 0.995)
	// Iris-Referenz: Median eines Rings um den Startpunkt
	var ring []float64
	for a := 0; a < 72; a++ {
		ang := float64(a) * math.Pi / 36
		for r := g.H / 6; r < g.H/4; r++ {
			ring = append(ring, b.atf(float64(sx)+float64(r)*math.Cos(ang), float64(sy)+float64(r)*math.Sin(ang)))
		}
	}
	iris := percentile(ring, 0.5)
	thr := dark + 0.5*(iris-dark)
	cx, cy := float64(sx), float64(sy)
	var rp float64
	for it := 0; it < 3; it++ {
		var radii []float64
		var ex, ey float64
		for a := 0; a < 90; a++ {
			ang := float64(a) * 2 * math.Pi / 90
			// Rand = erster Punkt, ab dem 8 von 9 Folgepunkten heller als die Schwelle sind
			// (kurze LED-Reflexe in der Pupille werden so übersprungen)
			for r := 1.0; r < float64(g.H)/2; r++ {
				if v0 := g.atf(cx+r*math.Cos(ang), cy+r*math.Sin(ang)); v0 <= thr {
					continue
				}
				above := 0
				for k := 0.0; k < 9; k++ {
					v := g.atf(cx+(r+k)*math.Cos(ang), cy+(r+k)*math.Sin(ang))
					if v > thr && v < 0.8*led+0.2*iris {
						above++
					}
				}
				if above >= 8 {
					rr := r - 0.25
					radii = append(radii, rr)
					ex += cx + rr*math.Cos(ang)
					ey += cy + rr*math.Sin(ang)
					break
				}
			}
		}
		if len(radii) < 30 {
			res.Note = "Pupillenrand nicht gefunden"
			return res
		}
		rp = percentile(radii, 0.5)
		cx, cy = ex/float64(len(radii)), ey/float64(len(radii))
	}
	// Limbus: stärkster Helligkeitsanstieg (Iris → Sklera) in horizontalen Sektoren
	maxR := int(math.Min(float64(g.W)/2, cx*0.98))
	if w := float64(g.W) - cx; w < float64(maxR) {
		maxR = int(w * 0.98)
	}
	prof := make([]float64, maxR)
	for r := 0; r < maxR; r++ {
		s, n := 0.0, 0
		for a := -30; a <= 30; a += 3 {
			for _, side := range []float64{0, math.Pi} {
				ang := side + float64(a)*math.Pi/180
				s += b.atf(cx+float64(r)*math.Cos(ang), cy+float64(r)*math.Sin(ang))
				n++
			}
		}
		prof[r] = s / float64(n)
	}
	ps := smooth1(prof, 2)
	rl, gmax := 0.0, 0.0
	for r := int(rp*1.8) + 3; r < maxR-3; r++ {
		if gr := ps[r+3] - ps[r-3]; gr > gmax {
			gmax, rl = gr, float64(r)
		}
	}
	if rl == 0 {
		res.Note = "Limbus nicht gefunden – Maßstab unbekannt"
		return res
	}
	mm := wtw / (2 * rl)
	res.OK = true
	res.PupilPx, res.LimbusPx, res.MmPerPx = 2*rp, 2*rl, mm
	res.PupilMm = 2 * rp * mm
	res.Cx, res.Cy, res.Width, res.Height = cx, cy, g.W, g.H
	o := overlay(g)
	circle(o, cx, cy, rp, color.RGBA{244, 114, 48, 255})
	circle(o, cx, cy, rl, color.RGBA{37, 125, 224, 255})
	res.Overlay = pngURL(o)
	res.Note = fmt.Sprintf("Pupille Ø %.0f px, Limbus Ø %.0f px → %.3f mm/px (WTW %.1f mm)", 2*rp, 2*rl, mm, wtw)
	return res
}
