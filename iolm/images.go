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
	"math/rand"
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

// LensDensity ist das Ergebnis der Vorderabschnitts-OCT-Auswertung (Hornhaut und Linse).
// Alle Dichten sind Grauwerte 0..1 über dem Kammerwasser (Signal hell gerechnet, auch wenn der Ausdruck invertiert ist).
type LensDensity struct {
	OK       bool    `json:"ok"`
	Index    float64 `json:"index"`   // (I_Kern - I_Kammerwasser) / (I_Hornhaut - I_Kammerwasser)
	Nuclear  float64 `json:"nuclear"` // abgeleiteter Schweregrad 0..1
	Inverted bool    `json:"inverted"`
	Calipers []int   `json:"calipers"` // senkrechte Messlinien des Geräts (Pixel)
	Source   string  `json:"source"`   // "Messlinien" | "Signal"

	CorneaX  int `json:"corneaX"`  // Hornhautvorderfläche
	CorneaX1 int `json:"corneaX1"` // Hornhautrückfläche
	LensX0   int `json:"lensX0"`
	LensX1   int `json:"lensX1"`
	AxisY    int `json:"axisY"`
	LensDev  int `json:"lensX1Device"` // Linsenrückfläche laut Messlinie des Geräts; weicht LensX1 davon ab, war die Linie falsch gesetzt

	Aqueous   float64 `json:"aqueous"`
	Cornea    float64 `json:"cornea"`    // Hornhaut, ganze Dicke
	CorneaAnt float64 `json:"corneaAnt"` // vorderes Drittel
	CorneaPos float64 `json:"corneaPost"`
	NucAbs    float64 `json:"nucAbs"` // Linsenkern, nicht auf die Hornhaut bezogen (für trübe Hornhaut)
	AntCortex float64 `json:"antCortex"`
	PostZone  float64 `json:"postZone"` // hintere Rinde/Kapsel

	CorneaOK bool `json:"corneaOk"` // Hornhaut auswertbar, auch ohne natürliche Linse (pseudophak, linsenlos)

	Overlay string `json:"overlay"`
	Note    string `json:"note"`
}

// invert liefert das Bild mit hellem Signal auf dunklem Grund. Der Ausdruck des IOLMaster 700 zeigt die
// OCT-Bilder invertiert (Signal dunkel auf Weiß).
func normalizePolarity(g *Gray) (*Gray, bool) {
	if percentile(g.V, 0.5) <= 0.5 {
		return g, false
	}
	n := &Gray{W: g.W, H: g.H, V: make([]float64, len(g.V))}
	for i, v := range g.V {
		n.V[i] = 1 - v
	}
	return n, true
}

// findLines sucht dünne, durchgehende Linien (Messlinien des Geräts): Auch die dunkelsten Bildpunkte der Linie
// sind heller als die Nachbarschaft. vertical: Spalten, sonst Zeilen. Rückgabe: Linienmitten.
func findLines(g *Gray, vertical bool) []int {
	n, m := g.W, g.H
	if !vertical {
		n, m = g.H, g.W
	}
	q := make([]float64, n)
	buf := make([]float64, m)
	for i := 0; i < n; i++ {
		for k := 0; k < m; k++ {
			if vertical {
				buf[k] = g.V[k*g.W+i]
			} else {
				buf[k] = g.V[i*g.W+k]
			}
		}
		q[i] = percentile(buf, 0.15)
	}
	var out []int
	for i := 4; i < n-4; i++ {
		nb := math.Max(math.Min(q[i-4], q[i-3]), math.Min(q[i+3], q[i+4]))
		if q[i]-nb > 0.25 && q[i] >= q[i-1] && q[i] > q[i+1] {
			if len(out) == 0 || i-out[len(out)-1] > 3 {
				out = append(out, i)
			}
		}
	}
	return out
}

// eraseColumns ersetzt Messlinien durch die Umgebung, damit sie die Dichten nicht verfälschen.
func eraseLines(g *Gray, cols []int) *Gray {
	n := &Gray{W: g.W, H: g.H, V: append([]float64(nil), g.V...)}
	for _, c := range cols {
		for x := c - 1; x <= c+1; x++ {
			for y := 0; y < g.H; y++ {
				a, b := c-3, c+3
				if a < 0 {
					a = b
				}
				if b >= g.W {
					b = a
				}
				if x >= 0 && x < g.W {
					n.V[y*g.W+x] = 0.5 * (g.V[y*g.W+a] + g.V[y*g.W+b])
				}
			}
		}
	}
	return n
}

// plausibleSegments prüft Hornhaut- und Linsengrenzen über Größenverhältnisse (Hornhautdicke : VKT : Linsendicke).
func plausibleSegments(c0, c1, l0, l1 int) bool {
	cct, acd, lt := float64(c1-c0), float64(l0-c0), float64(l1-l0)
	return cct > 3 && acd/cct > 2.5 && acd/cct < 12 && lt/cct > 3.5 && lt/cct < 24 && lt/acd > 0.6 && lt/acd < 3.5
}

// AnalyzeAnteriorOCT segmentiert Hornhaut und Linse im horizontalen Vorderabschnitts-Scan (IOLMaster 700) und
// bestimmt deren Rückstreuung. Bevorzugt werden die Messlinien des Geräts (Hornhaut vorn/hinten, Linse vorn/hinten);
// fehlen sie, entscheidet das Signalprofil. d0/d1: Kalibrierung Index → Schweregrad.
func AnalyzeAnteriorOCT(gIn *Gray, d0, d1 float64) LensDensity {
	res := LensDensity{Calipers: []int{}}
	raw, inv := normalizePolarity(gIn)
	res.Inverted = inv
	res.Calipers = append(res.Calipers, findLines(raw, true)...)
	g := eraseLines(raw, res.Calipers)
	// optische Achse: waagrechte Mess-/Fixierlinie, sonst Bildmitte
	axis := g.H / 2
	for _, y := range findLines(raw, false) {
		if y > g.H/4 && y < g.H*3/4 {
			axis = y
			break
		}
	}
	res.AxisY = axis
	// Zeilenband beiderseits der Achse: Abstand zur Linie (Reflexstreifen) und zur Iris
	var rows []int
	lo, hi := int(math.Max(4, 0.05*float64(g.H))), int(math.Max(10, 0.14*float64(g.H)))
	for d := lo; d <= hi; d++ {
		for _, y := range []int{axis - d, axis + d} {
			if y >= 0 && y < g.H {
				rows = append(rows, y)
			}
		}
	}
	prof := make([]float64, g.W)
	for x := 0; x < g.W; x++ {
		for _, y := range rows {
			prof[x] += g.V[y*g.W+x] / float64(len(rows))
		}
	}
	ps := smooth1(prof, 1)
	bg := percentile(ps, 0.10)
	mx := percentile(ps, 0.99)
	if mx-bg < 0.05 {
		res.Note = "Bild ohne ausreichenden Kontrast"
		return res
	}
	// Regionen über dem Hintergrund (Bildrand ausgenommen)
	thr := bg + math.Max(0.03, 0.10*(mx-bg))
	type seg struct{ a, b int }
	var segs []seg
	gap := g.W / 80
	for x := 3; x < g.W-3; x++ {
		if ps[x] <= thr {
			continue
		}
		if n := len(segs); n > 0 && x-segs[n-1].b <= gap {
			segs[n-1].b = x
		} else {
			segs = append(segs, seg{x, x})
		}
	}
	var wide []seg
	for _, s := range segs {
		if s.b-s.a >= 4 {
			wide = append(wide, s)
		}
	}
	// 1. Messlinien des Geräts
	for i := 0; i+3 < len(res.Calipers) && res.Source == ""; i++ {
		c := res.Calipers[i : i+4]
		// Die Netzhautlinie ganz rechts ist keine Linsenlinie, und die Hornhaut nimmt nur wenige Prozent der Bildbreite ein
		if c[1]-c[0] < g.W/18 && c[3] < g.W*6/10 && plausibleSegments(c[0], c[1], c[2], c[3]) {
			res.CorneaX, res.CorneaX1, res.LensX0, res.LensX1 = c[0], c[1], c[2], c[3]
			res.Source = "Messlinien"
		}
	}
	// Hornhaut allein: genügt bei Pseudophakie und Aphakie. Messlinien, falls sie zur ersten Signalregion passen.
	if res.Source == "" && len(wide) > 0 {
		a, b := wide[0].a, wide[0].b
		if c := res.Calipers; len(c) >= 2 && math.Abs(float64(c[0]-a)) < 0.02*float64(g.W) && c[1]-c[0] > 3 && c[1]-c[0] < g.W/12 {
			a, b = c[0], c[1]
		}
		if n := b - a; n > 3 && n < g.W/12 && b+4*n < g.W {
			m := func(x0, x1 float64) float64 {
				t, k := 0.0, 0.0
				for x := int(x0); x <= int(x1); x++ {
					t += prof[x]
					k++
				}
				return t / k
			}
			f := float64(n)
			res.CorneaX, res.CorneaX1 = a, b
			res.Aqueous = m(float64(b)+f, float64(b)+3*f)
			res.Cornea = m(float64(a)+0.2*f, float64(a)+0.9*f) - res.Aqueous
			res.CorneaAnt = m(float64(a)+0.15*f, float64(a)+0.4*f) - res.Aqueous
			res.CorneaPos = m(float64(a)+0.7*f, float64(a)+0.95*f) - res.Aqueous
			res.CorneaOK = res.Cornea > 0.02
		}
	}
	// 2. Signalprofil: Hornhaut = erste Region, Linse = breiteste Region dahinter
	if res.Source == "" {
		if len(wide) < 2 {
			res.Note = "Hornhaut und Linse nicht eindeutig abgrenzbar"
			return res
		}
		best := wide[1]
		for _, s := range wide[1:] {
			if s.b-s.a > best.b-best.a {
				best = s
			}
		}
		if best.b-best.a < g.W/12 {
			res.Note = "Linse nicht eindeutig abgrenzbar"
			return res
		}
		res.CorneaX, res.CorneaX1, res.LensX0, res.LensX1 = wide[0].a, wide[0].b, best.a, best.b
		res.Source = "Signal"
	}
	zone := func(a, b, f0, f1 float64) float64 {
		x0, x1 := int(math.Round(a+f0*(b-a))), int(math.Round(a+f1*(b-a)))
		if x1 <= x0 {
			x1 = x0 + 1
		}
		s, n := 0.0, 0.0
		for x := x0; x < x1 && x < g.W; x++ {
			s += prof[x]
			n++
		}
		return s / n
	}
	// Die hintere Messlinie des Geräts liegt manchmal nicht auf der Linsenrückfläche, sondern auf Strukturen im vorderen
	// Glaskörper. Deshalb wird sie am Signal geprüft: Die Linse endet dort, wo es über längere Strecke auf Glaskörperniveau fällt.
	res.LensDev = res.LensX1
	if res.Source == "Signal" { // Gerätelinien unvollständig erkannt: hintere Linsenlinie = letzte Linie vor der Netzhaut
		for _, c := range res.Calipers {
			if c > (res.LensX0+res.LensX1)/2 && c < g.W*6/10 && math.Abs(float64(c-res.LensX1)) > 0.02*float64(g.W) {
				res.LensDev = c
			}
		}
	}
	if e := lensEnd(ps, res.LensX0, res.LensX1, bg); res.Source == "Messlinien" && e > 0 && math.Abs(float64(e-res.LensX1)) > 0.02*float64(g.W) {
		res.LensX1 = e
		res.Source = "Messlinien, Linsenrückfläche aus dem Signal"
	}
	c0, c1, l0, l1 := float64(res.CorneaX), float64(res.CorneaX1), float64(res.LensX0), float64(res.LensX1)
	aq := zone(c1, l0, 0.3, 0.7)
	res.Aqueous = aq
	// außerhalb der Achse ist die Hornhaut nach hinten gekrümmt: Rand der Zone meiden
	res.Cornea = zone(c0, c1, 0.2, 0.9) - aq
	res.CorneaAnt = zone(c0, c1, 0.15, 0.4) - aq
	res.CorneaPos = zone(c0, c1, 0.7, 0.95) - aq
	res.NucAbs = zone(l0, l1, 0.3, 0.7) - aq
	res.AntCortex = zone(l0, l1, 0.05, 0.2) - aq
	res.PostZone = zone(l0, l1, 0.85, 0.97) - aq
	if res.Cornea <= 0.02 {
		res.Note = "ungültige Intensitäten (kein Hornhautsignal)"
		return res
	}
	res.Index = res.NucAbs / res.Cornea
	res.Nuclear = math.Max(0, math.Min(1, (res.Index-d0)/(d1-d0)))
	res.OK, res.CorneaOK = true, true
	o := overlay(gIn)
	for _, x := range []int{res.CorneaX, res.CorneaX1} {
		vline(o, x, color.RGBA{37, 125, 224, 255})
	}
	for _, x := range []int{res.LensX0, res.LensX1} {
		vline(o, x, color.RGBA{0, 184, 148, 255})
	}
	for _, y := range []int{axis - hi, axis - lo, axis + lo, axis + hi} {
		for x := int(l0 + 0.3*(l1-l0)); x <= int(l0+0.7*(l1-l0)); x++ {
			if y >= 0 && y < g.H {
				o.SetRGBA(x, y, color.RGBA{244, 114, 48, 255})
			}
		}
	}
	res.Overlay = pngURL(o)
	res.Note = fmt.Sprintf("%s: Hornhaut x=%d…%d, Linse x=%d…%d; Kernsignal %.2f relativ zur Hornhaut", res.Source, res.CorneaX, res.CorneaX1, res.LensX0, res.LensX1, res.Index)
	return res
}

func mean(v []float64) float64 {
	s := 0.0
	for _, x := range v {
		s += x
	}
	return s / math.Max(1, float64(len(v)))
}

// lensEnd sucht die Linsenrückfläche im Signalprofil ab der Vorderfläche l0. Rückgabe 0: kein klares Ende gefunden.
func lensEnd(p []float64, l0, l1 int, bg float64) int {
	W := len(p)
	// typisches Linsensignal: Median des vorderen Teils, der sicher in der Linse liegt
	a, b := l0+(l1-l0)/20, l0+(l1-l0)/2
	if b-a < 5 || b >= W {
		return 0
	}
	ref := percentile(p[a:b], 0.5) - bg
	if ref < 0.05 {
		return 0
	}
	thr, need := bg+0.3*ref, W*2/100
	end, run := 0, 0
	for x := a; x < W-3 && x < l0+W/3; x++ {
		if p[x] > thr {
			end, run = x, 0
			continue
		}
		if run++; run >= need {
			break
		}
	}
	if run < need || float64(end-l0) < 0.4*float64(l1-l0) {
		return 0
	}
	// Scharfe Kante verlangen: In sehr dichten Linsen verblasst das Signal nach hinten allmählich, dann gilt die Gerätelinie.
	k := W * 2 / 100
	if mean(p[end-k:end+1])-bg < 0.5*ref {
		return 0
	}
	// Zwischen Kante und Gerätelinie darf kein Linsengewebe mehr folgen
	if l1-end > 2*k && percentile(p[end+k/2:l1-k/2], 0.5)-bg > 0.2*ref {
		return 0
	}
	return end + 1
}

// LensThickness: Linsendicke aus dem Bild (mm), Maßstab aus der gedruckten Vorderkammertiefe. deviceWrong: Die Messlinie
// des Geräts und damit die gedruckte Linsendicke passen nicht zur sichtbaren Linse.
func (l LensDensity) LensThickness(b Biometry) (mm float64, deviceWrong, ok bool) {
	if !l.OK || b.ACD <= 1 || l.LensX0 <= l.CorneaX {
		return 0, false, false
	}
	return b.ACD / float64(l.LensX0-l.CorneaX) * float64(l.LensX1-l.LensX0), l.LensDev != l.LensX1, true
}

// ScaleCheck vergleicht die Segmentgrenzen mit den gedruckten Messwerten: Der Maßstab (mm/px) aus VKT und
// Linsendicke muss übereinstimmen. Rückgabe: Maßstab, relative Abweichung, Hornhautdicke aus dem Bild (µm).
func (l LensDensity) ScaleCheck(b Biometry) (mmPerPx, dev, cctUm float64, ok bool) {
	if !l.OK || b.ACD <= 1 || b.LT <= 1 {
		return 0, 0, 0, false
	}
	acd, lt := float64(l.LensX0-l.CorneaX), float64(l.LensDev-l.LensX0) // gedruckt ist der Wert der Gerätelinie
	mmPerPx = (b.ACD + b.LT) / (acd + lt)
	dev = math.Abs(b.ACD/acd-b.LT/lt) / mmPerPx
	return mmPerPx, dev, 1000 * mmPerPx * float64(l.CorneaX1-l.CorneaX), true
}

// FoveaResult: Kennwerte des Fixations-OCT (kurzer Foveascan). Nur Hinweise, keine Diagnostik; Längen relativ
// zur Netzhautdicke, weil der Ausdruck keinen Maßstab trägt.
type FoveaResult struct {
	OK       bool    `json:"ok"`
	ThickPx  float64 `json:"thickPx"`  // mittlere Dicke ILM–RPE
	PitRel   float64 `json:"pitRel"`   // Foveamulde: 1 − Dicke zentral / Dicke am Rand (≤ 0: Mulde fehlt)
	DarkFrac float64 `json:"darkFrac"` // Anteil signalarmer Bildpunkte in der Netzhaut (Zysten, Flüssigkeit)
	RPERough float64 `json:"rpeRough"` // Unruhe des RPE (SD zur Parabel, relativ zur Dicke)
	Contrast float64 `json:"contrast"` // Signal Netzhaut − Glaskörper
	Inverted bool    `json:"inverted"`
	Overlay  string  `json:"overlay"`
	Note     string  `json:"note"`
}

// AnalyzeFovea segmentiert innere Grenzmembran und RPE im Fixationsbild.
func AnalyzeFovea(gIn *Gray) FoveaResult {
	res := FoveaResult{}
	raw, inv := normalizePolarity(gIn)
	res.Inverted = inv
	W, H := raw.W, raw.H
	if W < 40 || H < 60 {
		res.Note = "Bild zu klein"
		return res
	}
	// glätten (Speckle): 9 × 3 Pixel
	b := &Gray{W: W, H: H, V: make([]float64, W*H)}
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			s := 0.0
			for dy := -1; dy <= 1; dy++ {
				for dx := -4; dx <= 4; dx++ {
					s += raw.at(x+dx, y+dy)
				}
			}
			b.V[y*W+x] = s / 27
		}
	}
	// RPE: hellste Zeile je Spalte, stetig verfolgt ab der hellsten Zeile des ganzen Bildes
	rowMean := make([]float64, H)
	for y := range rowMean {
		for x := 0; x < W; x++ {
			rowMean[y] += b.V[y*W+x] / float64(W)
		}
	}
	y0 := 0
	for y := 3; y < H-3; y++ {
		if rowMean[y] > rowMean[y0] {
			y0 = y
		}
	}
	vit := percentile(rowMean[:int(math.Max(4, 0.6*float64(y0)))], 0.5)
	peak := rowMean[y0]
	res.Contrast = peak - vit
	if y0 < H/8 || res.Contrast < 0.12 {
		res.Note = "Netzhaut nicht erkennbar"
		return res
	}
	rpe, ilm := make([]float64, W), make([]float64, W)
	track := func(x, from int) int {
		best, bv := from, -1.0
		for y := from - 5; y <= from+5; y++ {
			if y > 1 && y < H-1 && b.V[y*W+x]-0.004*math.Abs(float64(y-from)) > bv {
				bv, best = b.V[y*W+x]-0.004*math.Abs(float64(y-from)), y
			}
		}
		return best
	}
	mid := W / 2
	start := y0
	for y := y0 - H/8; y <= y0+H/8; y++ {
		if y > 1 && y < H-1 && b.V[y*W+mid] > b.V[start*W+mid] {
			start = y
		}
	}
	cur := start
	for x := mid; x < W; x++ {
		cur = track(x, cur)
		rpe[x] = float64(cur)
	}
	cur = start
	for x := mid; x >= 0; x-- {
		cur = track(x, cur)
		rpe[x] = float64(cur)
	}
	rpe = smooth1(rpe, 3)
	thr := vit + 0.35*(peak-vit)
	for x := 0; x < W; x++ {
		// von oben: erster Punkt, ab dem das Signal über 4 Zeilen anhält
		y := 1
		for ; y < int(rpe[x])-1; y++ {
			n := 0
			for k := 0; k < 4; k++ {
				if b.at(x, y+k) > thr {
					n++
				}
			}
			if n == 4 {
				break
			}
		}
		ilm[x] = float64(y)
	}
	ilm = smooth1(ilm, 4)
	th := make([]float64, W)
	for x := range th {
		th[x] = rpe[x] - ilm[x]
		res.ThickPx += th[x] / float64(W)
	}
	if res.ThickPx < 4 {
		res.Note = "Netzhautdicke nicht messbar"
		return res
	}
	m := W / 20
	edge := 0.5 * (percentile(th[m:m+W/8], 0.5) + percentile(th[W-m-W/8:W-m], 0.5))
	cen := edge
	for x := W * 3 / 10; x < W*7/10; x++ {
		if v := percentile(th[x-3:x+4], 0.5); v < cen {
			cen = v
		}
	}
	res.PitRel = 1 - cen/edge
	// signalarme Areale zwischen ILM und RPE
	var in []float64
	for x := m; x < W-m; x++ {
		for y := int(ilm[x]) + 3; y < int(rpe[x])-3; y++ {
			in = append(in, b.V[y*W+x])
		}
	}
	if len(in) > 0 {
		n := 0
		for _, v := range in {
			if v < vit+0.2*(peak-vit) {
				n++
			}
		}
		res.DarkFrac = float64(n) / float64(len(in))
	}
	// RPE gegen Parabel
	var s [5]float64
	var t [3]float64
	for x := m; x < W-m; x++ {
		u := 2*float64(x)/float64(W) - 1
		p := 1.0
		for k := 0; k < 5; k++ {
			s[k] += p
			if k < 3 {
				t[k] += p * rpe[x]
			}
			p *= u
		}
	}
	det := func(a, b, c, d, e, f, g, h, i float64) float64 { return a*(e*i-f*h) - b*(d*i-f*g) + c*(d*h-e*g) }
	if D := det(s[0], s[1], s[2], s[1], s[2], s[3], s[2], s[3], s[4]); math.Abs(D) > 1e-9 {
		a := det(t[0], s[1], s[2], t[1], s[2], s[3], t[2], s[3], s[4]) / D
		bb := det(s[0], t[0], s[2], s[1], t[1], s[3], s[2], t[2], s[4]) / D
		c := det(s[0], s[1], t[0], s[1], s[2], t[1], s[2], s[3], t[2]) / D
		q, n := 0.0, 0.0
		for x := m; x < W-m; x++ {
			u := 2*float64(x)/float64(W) - 1
			r := rpe[x] - (a + bb*u + c*u*u)
			q += r * r
			n++
		}
		res.RPERough = math.Sqrt(q/n) / res.ThickPx
	}
	res.OK = true
	o := overlay(gIn)
	for x := 0; x < W; x++ {
		o.SetRGBA(x, int(ilm[x]), color.RGBA{37, 125, 224, 255})
		o.SetRGBA(x, int(rpe[x]), color.RGBA{244, 114, 48, 255})
	}
	res.Overlay = pngURL(o)
	res.Note = fmt.Sprintf("Netzhaut %.0f px dick, Foveamulde %.0f %%, signalarm %.0f %%", res.ThickPx, 100*res.PitRel, 100*res.DarkFrac)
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
	Source   string  `json:"source"` // "Gerätekreise" | "Bildkanten"
	Overlay  string  `json:"overlay"`
	Note     string  `json:"note"`
}

type ringFit struct{ cx, cy, r, cover float64 }

// drawnCircles sucht die weißen Kreise, die der IOLMaster 700 selbst in das Frontalbild zeichnet: Pupille (voller Kreis,
// oben oft vom Lid überstrahlt) und Limbus (zwei seitliche Bögen von ±45°). Rückgabe in Pixeln des Originalbildes.
func drawnCircles(gIn *Gray) (pupil, limbus ringFit, okP, okL bool) {
	// Rechenbild mit höchstens 520 px Breite; Maximum statt Mittel, damit dünne Linien erhalten bleiben
	f := 1
	for gIn.W/f > 520 {
		f++
	}
	W, H := gIn.W/f, gIn.H/f
	g := &Gray{W: W, H: H, V: make([]float64, W*H)}
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			m := 0.0
			for dy := 0; dy < f; dy++ {
				for dx := 0; dx < f; dx++ {
					m = math.Max(m, gIn.V[(y*f+dy)*gIn.W+x*f+dx])
				}
			}
			g.V[y*W+x] = m
		}
	}
	// helle, dünne Linien: heller als beide Nachbarn in waagrechter oder senkrechter Richtung
	d := 3
	mask := make([]bool, W*H)
	var px, py []float64
	for y := d + 1; y < H-d-1; y++ {
		for x := d + 1; x < W-d-1; x++ {
			v := g.V[y*W+x]
			if v < 0.55 {
				continue
			}
			h := v - math.Max(g.V[y*W+x-d], g.V[y*W+x+d])
			w := v - math.Max(g.V[(y-d)*W+x], g.V[(y+d)*W+x])
			if math.Max(h, w) > 0.05 {
				mask[y*W+x] = true
				px, py = append(px, float64(x)), append(py, float64(y))
			}
		}
	}
	if len(px) < 60 {
		return
	}
	hit := func(cx, cy, r, ang float64) (in, on bool) {
		x, y := int(math.Round(cx+r*math.Cos(ang))), int(math.Round(cy+r*math.Sin(ang)))
		if x < d+2 || y < d+2 || x >= W-d-2 || y >= H-d-2 {
			return false, false
		}
		return true, mask[y*W+x] || mask[y*W+x-1] || mask[y*W+x+1] || mask[(y-1)*W+x] || mask[(y+1)*W+x]
	}
	// Anteil getroffener Winkel; außerhalb des Bildes zählt als nicht getroffen
	cover := func(cx, cy, r float64, angs []float64) float64 {
		n := 0
		for _, a := range angs {
			if _, on := hit(cx, cy, r, a); on {
				n++
			}
		}
		return float64(n) / float64(len(angs))
	}
	mk := func(lo, hi, step float64) (o []float64) {
		for a := lo; a <= hi; a += step {
			o = append(o, a*math.Pi/180)
		}
		return
	}
	full, coarse := mk(0, 358, 2), mk(0, 345, 15)
	right, left := mk(-40, 40, 2), mk(140, 220, 2)
	rng := rand.New(rand.NewSource(1))
	circle3 := func(use []int) (cx, cy, r float64, ok bool) {
		a, b, c := use[rng.Intn(len(use))], use[rng.Intn(len(use))], use[rng.Intn(len(use))]
		x1, y1, x2, y2, x3, y3 := px[a], py[a], px[b], py[b], px[c], py[c]
		D := 2 * (x1*(y2-y3) + x2*(y3-y1) + x3*(y1-y2))
		if math.Abs(D) < 200 {
			return 0, 0, 0, false
		}
		s1, s2, s3 := x1*x1+y1*y1, x2*x2+y2*y2, x3*x3+y3*y3
		cx = (s1*(y2-y3) + s2*(y3-y1) + s3*(y1-y2)) / D
		cy = (s1*(x3-x2) + s2*(x1-x3) + s3*(x2-x1)) / D
		r = math.Hypot(x1-cx, y1-cy)
		return cx, cy, r, cx > 0.2*float64(W) && cx < 0.8*float64(W) && cy > 0.2*float64(H) && cy < 0.8*float64(H)
	}
	refine := func(c ringFit, score func(x, y, r float64) float64) ringFit {
		for step := 1.0; step >= 0.25; step /= 2 {
			for better := true; better; {
				better = false
				for _, q := range [][3]float64{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}} {
					x, y, r := c.cx+step*q[0], c.cy+step*q[1], c.r+step*q[2]
					if s := score(x, y, r); s > c.cover+1e-9 {
						c, better = ringFit{x, y, r, s}, true
					}
				}
			}
		}
		// Mitte des Plateaus gleicher Trefferzahl im Radius
		lo, hi := c.r, c.r
		for score(c.cx, c.cy, lo-0.25) >= c.cover-0.02 {
			lo -= 0.25
		}
		for score(c.cx, c.cy, hi+0.25) >= c.cover-0.02 {
			hi += 0.25
		}
		c.r = (lo + hi) / 2
		return c
	}
	all := make([]int, len(px))
	for i := range all {
		all[i] = i
	}
	for it := 0; it < 60000; it++ {
		cx, cy, r, ok := circle3(all)
		if !ok || r < 0.04*float64(H) || r > 0.48*float64(H) || cover(cx, cy, r, coarse) < 0.45 {
			continue
		}
		if s := cover(cx, cy, r, full); s > pupil.cover {
			pupil = ringFit{cx, cy, r, s}
		}
	}
	if pupil.cover > 0 {
		pupil = refine(pupil, func(x, y, r float64) float64 { return cover(x, y, r, full) })
	}
	// Ein gezeichneter Kreis hebt sich von den Nachbarradien ab; Rauschen und Wimpern tun das nicht
	side := func(c ringFit, score func(x, y, r float64) float64) float64 {
		return c.cover - math.Max(score(c.cx, c.cy, c.r-5), score(c.cx, c.cy, c.r+5))
	}
	okP = pupil.cover >= 0.6 && side(pupil, func(x, y, r float64) float64 { return cover(x, y, r, full) }) > 0.35
	if okP {
		// Limbus: annähernd gleiche Mitte, beide seitlichen Bögen
		arcs := func(x, y, r float64) float64 { return math.Min(cover(x, y, r, right), cover(x, y, r, left)) }
		var out []int
		for i := range px {
			if q := math.Hypot(px[i]-pupil.cx, py[i]-pupil.cy); q > 1.12*pupil.r && q < 0.62*float64(W) && math.Abs(py[i]-pupil.cy) < 0.8*q {
				out = append(out, i)
			}
		}
		for it := 0; len(out) > 40 && it < 60000; it++ {
			cx, cy, r, ok := circle3(out)
			if !ok || r < 1.12*pupil.r || r < 0.2*float64(H) || r > 0.55*float64(W) || math.Hypot(cx-pupil.cx, cy-pupil.cy) > 0.25*r {
				continue
			}
			if s := arcs(cx, cy, r); s > limbus.cover {
				limbus = ringFit{cx, cy, r, s}
			}
		}
		if limbus.cover > 0 {
			limbus = refine(limbus, arcs)
		}
		okL = limbus.cover >= 0.5 && side(limbus, arcs) > 0.3
	}
	k := float64(f)
	up := func(c ringFit) ringFit { return ringFit{(c.cx + 0.5) * k, (c.cy + 0.5) * k, c.r * k, c.cover} }
	return up(pupil), up(limbus), okP, okL
}

// AnalyzeFrontal findet Pupille (dunkle Scheibe, LED-Reflexe ignoriert) und Limbus; Maßstab über WTW.
func AnalyzeFrontal(g *Gray, wtw float64) PupilResult {
	res := PupilResult{}
	if wtw <= 0 {
		wtw = 11.8
	}
	if p, l, okP, okL := drawnCircles(g); okP && okL {
		mm := wtw / (2 * l.r)
		res.OK, res.Source = true, "Gerätekreise"
		res.PupilPx, res.LimbusPx, res.MmPerPx, res.PupilMm = 2*p.r, 2*l.r, mm, 2*p.r*mm
		res.Cx, res.Cy, res.Width, res.Height = p.cx, p.cy, g.W, g.H
		o := overlay(g)
		circle(o, p.cx, p.cy, p.r, color.RGBA{244, 114, 48, 255})
		circle(o, l.cx, l.cy, l.r, color.RGBA{37, 125, 224, 255})
		res.Overlay = pngURL(o)
		res.Note = fmt.Sprintf("Vom Gerät eingezeichnete Kreise: Pupille Ø %.0f px, Limbus Ø %.0f px → %.3f mm/px (WTW %.1f mm)", 2*p.r, 2*l.r, mm, wtw)
		return res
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
	// Iris-Referenz: Median eines Rings um den Startpunkt
	var ring []float64
	for a := 0; a < 72; a++ {
		ang := float64(a) * math.Pi / 36
		for r := g.H / 6; r < g.H/4; r++ {
			ring = append(ring, b.atf(float64(sx)+float64(r)*math.Cos(ang), float64(sy)+float64(r)*math.Sin(ang)))
		}
	}
	iris := percentile(ring, 0.5)
	if iris-dark < 0.12 { // weite Pupille: der Ring lag noch in der Pupille
		ring = ring[:0]
		for a := 0; a < 72; a++ {
			ang := float64(a) * math.Pi / 36
			for r := g.H * 3 / 10; r < g.H*2/5; r++ {
				ring = append(ring, b.atf(float64(sx)+float64(r)*math.Cos(ang), float64(sy)+float64(r)*math.Sin(ang)))
			}
		}
		iris = percentile(ring, 0.5)
	}
	thr := dark + 0.5*(iris-dark)
	cx, cy := float64(sx), float64(sy)
	var rp float64
	for it := 0; it < 6; it++ {
		var radii []float64
		var ex, ey float64
		for a := 0; a < 90; a++ {
			ang := float64(a) * 2 * math.Pi / 90
			// Rand = erster Punkt, ab dem es über eine längere Strecke hell bleibt. LED-Reflexe in der Pupille
			// werden übersprungen, weil dahinter wieder dunkle Pupille folgt.
			run := math.Max(9, float64(g.H)/12)
			for r := 1.0; r < float64(g.H)/2; r++ {
				if g.atf(cx+r*math.Cos(ang), cy+r*math.Sin(ang)) <= thr {
					continue
				}
				above := 0.0
				for k := 0.0; k < run; k++ {
					if b.atf(cx+(r+k)*math.Cos(ang), cy+(r+k)*math.Sin(ang)) > thr {
						above++
					}
				}
				if above >= 0.9*run {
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
	res.OK, res.Source = true, "Bildkanten"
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
