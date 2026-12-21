// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

// Package cornoct segmentiert Hornhaut-Schnittbilder eines Vorderabschnitts-OCT
// (z. B. Tomey CASIA) und leitet daraus Dickenprofile und Dickenkarten ab.
//
// Das Bild muss brechungskorrigiert sein (Standardanzeige des CASIA) und
// gleich große Pixel in x und y haben. Farbige Beschriftungen und die
// Lineale am Bildrand werden unterdrückt.
package cornoct

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"sort"
	"strings"
)

// Img ist ein Graustufenbild 0..1 (Minimum der Farbkanäle, damit farbige Schrift verschwindet).
type Img struct {
	W, H int
	V    []float64
}

func (g *Img) at(x, y int) float64 {
	if x < 0 {
		x = 0
	} else if x >= g.W {
		x = g.W - 1
	}
	if y < 0 {
		y = 0
	} else if y >= g.H {
		y = g.H - 1
	}
	return g.V[y*g.W+x]
}

// Decode liest eine Data-URL (PNG, JPEG, GIF, BMP) und schneidet auf den Bereich
// [x0,x1]×[y0,y1] (Anteile 0..1) zu. Rückgabe auch die Breite des Originalbilds.
func Decode(dataURL string, crop [4]float64) (*Img, int, error) {
	i := strings.Index(dataURL, ",")
	if i < 0 {
		return nil, 0, fmt.Errorf("ungültige Data-URL")
	}
	raw, err := base64.StdEncoding.DecodeString(dataURL[i+1:])
	if err != nil {
		return nil, 0, err
	}
	im, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, 0, fmt.Errorf("Bild nicht lesbar: %v", err)
	}
	b := im.Bounds()
	if crop[1] <= crop[0] || crop[3] <= crop[2] {
		crop = [4]float64{0, 1, 0, 1}
	}
	cx0, cx1 := int(crop[0]*float64(b.Dx())), int(math.Ceil(crop[1]*float64(b.Dx())))
	cy0, cy1 := int(crop[2]*float64(b.Dy())), int(math.Ceil(crop[3]*float64(b.Dy())))
	cx0, cy0 = imax(0, cx0), imax(0, cy0)
	cx1, cy1 = imin(b.Dx(), cx1), imin(b.Dy(), cy1)
	if cx1-cx0 < 50 || cy1-cy0 < 30 {
		return nil, 0, fmt.Errorf("Bildausschnitt zu klein")
	}
	g := &Img{W: cx1 - cx0, H: cy1 - cy0}
	g.V = make([]float64, g.W*g.H)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			r, gg, bb, _ := im.At(b.Min.X+cx0+x, b.Min.Y+cy0+y).RGBA()
			m := math.Min(float64(r), math.Min(float64(gg), float64(bb)))
			g.V[y*g.W+x] = m / 65535
		}
	}
	return g, b.Dx(), nil
}

func imax(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func imin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Seg ist das Segmentierergebnis in Pixeln (Spalte x, Zeile y nach unten).
type Seg struct {
	Ant, Post []float64 // Grenzflächen je Spalte (NaN = ungültig)
	Valid     []bool
	ApexX     float64 // Spalte des Scheitels (Mittelpunkt des angepassten Kreises)
	RPx       float64 // Krümmungsradius der Vorderfläche in Pixeln (zentral)
	Panel     [4]int  // erkannter OCT-Bildbereich x0,x1,y0,y1
	Note      string
}

// gauss1 glättet eine Folge (Randwerte wiederholt).
func gauss1(v []float64, s float64) []float64 {
	if s <= 0.3 {
		return append([]float64(nil), v...)
	}
	r := int(math.Ceil(3 * s))
	k := make([]float64, 2*r+1)
	sum := 0.0
	for i := range k {
		d := float64(i - r)
		k[i] = math.Exp(-d * d / (2 * s * s))
		sum += k[i]
	}
	out := make([]float64, len(v))
	n := len(v)
	for i := range v {
		a := 0.0
		for j := -r; j <= r; j++ {
			p := i + j
			if p < 0 {
				p = 0
			} else if p >= n {
				p = n - 1
			}
			a += k[j+r] * v[p]
		}
		out[i] = a / sum
	}
	return out
}

func blur(g *Img, sx, sy float64) *Img {
	o := &Img{W: g.W, H: g.H, V: make([]float64, len(g.V))}
	row := make([]float64, g.W)
	for y := 0; y < g.H; y++ {
		copy(row, g.V[y*g.W:(y+1)*g.W])
		copy(o.V[y*g.W:], gauss1(row, sx))
	}
	col := make([]float64, g.H)
	for x := 0; x < g.W; x++ {
		for y := 0; y < g.H; y++ {
			col[y] = o.V[y*g.W+x]
		}
		c := gauss1(col, sy)
		for y := 0; y < g.H; y++ {
			o.V[y*g.W+x] = c[y]
		}
	}
	return o
}

func percentile(v []float64, p float64) float64 {
	if len(v) == 0 {
		return math.NaN()
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return s[int(p*float64(len(s)-1))]
}

// findPanel sucht den dunklen OCT-Bildbereich (Bildschirmfotos haben oft weiße Ränder).
func findPanel(g *Img) [4]int {
	dark := func(vals []float64) bool { return percentile(vals, 0.5) < 0.35 }
	rows := make([]bool, g.H)
	buf := make([]float64, imax(g.W, g.H))
	for y := 0; y < g.H; y++ {
		rows[y] = dark(g.V[y*g.W : (y+1)*g.W])
	}
	cols := make([]bool, g.W)
	for x := 0; x < g.W; x++ {
		for y := 0; y < g.H; y++ {
			buf[y] = g.V[y*g.W+x]
		}
		cols[x] = dark(buf[:g.H])
	}
	longest := func(b []bool) (int, int) {
		// kurze Unterbrechungen (Reflexlinie, Schrift) überbrücken
		b = append([]bool(nil), b...)
		maxGap := imax(3, len(b)/40)
		last := -1
		for i := range b {
			if b[i] {
				if last >= 0 && i-last > 1 && i-last-1 <= maxGap {
					for k := last + 1; k < i; k++ {
						b[k] = true
					}
				}
				last = i
			}
		}
		bs, be, s := 0, -1, -1
		for i := 0; i <= len(b); i++ {
			if i < len(b) && b[i] {
				if s < 0 {
					s = i
				}
			} else if s >= 0 {
				if i-1-s > be-bs {
					bs, be = s, i-1
				}
				s = -1
			}
		}
		return bs, be
	}
	x0, x1 := longest(cols)
	y0, y1 := longest(rows)
	if x1-x0 < g.W/3 || y1-y0 < g.H/3 {
		return [4]int{0, g.W - 1, 0, g.H - 1}
	}
	return [4]int{x0, x1, y0, y1}
}

// suppressRulers löscht gestrichelte Lineale (viele kurze helle Abschnitte in einer Zeile/Spalte)
// nahe am Rand des OCT-Bereichs.
func suppressRulers(g *Img, p [4]int) {
	var vals []float64
	for y := p[2]; y <= p[3]; y += 3 {
		for x := p[0]; x <= p[1]; x += 3 {
			vals = append(vals, g.V[y*g.W+x])
		}
	}
	th := percentile(vals, 0.4) + 0.25*(percentile(vals, 0.98)-percentile(vals, 0.4))
	runs := func(get func(i int) float64, n int) (int, float64) {
		r, on, cnt := 0, false, 0
		for i := 0; i < n; i++ {
			b := get(i) > th
			if b {
				cnt++
			}
			if b && !on {
				r++
			}
			on = b
		}
		return r, float64(cnt) / float64(n)
	}
	w, h := p[1]-p[0]+1, p[3]-p[2]+1
	bandY, bandX := imax(4, h/40), imax(4, w/40)
	for y := p[2]; y <= p[3]; y++ {
		if y-p[2] > bandY && p[3]-y > bandY {
			continue
		}
		r, f := runs(func(i int) float64 { return g.V[y*g.W+p[0]+i] }, w)
		if r >= 10 && f < 0.6 {
			for yy := imax(p[2], y-2); yy <= imin(p[3], y+2); yy++ {
				for x := p[0]; x <= p[1]; x++ {
					g.V[yy*g.W+x] = 0
				}
			}
		}
	}
	for x := p[0]; x <= p[1]; x++ {
		if x-p[0] > bandX && p[1]-x > bandX {
			continue
		}
		r, f := runs(func(i int) float64 { return g.V[(p[2]+i)*g.W+x] }, h)
		if r >= 8 && f < 0.6 {
			for xx := imax(p[0], x-2); xx <= imin(p[1], x+2); xx++ {
				for y := p[2]; y <= p[3]; y++ {
					g.V[y*g.W+xx] = 0
				}
			}
		}
	}
}

// dpPath sucht je Spalte eine Zeile im Band [lo,hi] mit minimalen Kosten und
// begrenztem Sprung |Δy| ≤ jump, Strafe lam·|Δy|.
func dpPath(w int, lo, hi []int, cost func(x, y int) float64, jump int, lam float64) []int {
	H := 0
	for x := 0; x < w; x++ {
		H = imax(H, hi[x]+1)
	}
	inf := math.Inf(1)
	acc := make([][]float64, w)
	from := make([][]int32, w)
	for x := 0; x < w; x++ {
		acc[x] = make([]float64, H)
		from[x] = make([]int32, H)
		for y := range acc[x] {
			acc[x][y] = inf
		}
		for y := lo[x]; y <= hi[x]; y++ {
			c := cost(x, y)
			if x == 0 {
				acc[x][y] = c
				continue
			}
			best, bi := inf, -1
			for d := -jump; d <= jump; d++ {
				yp := y + d
				if yp < 0 || yp >= H {
					continue
				}
				v := acc[x-1][yp] + lam*math.Abs(float64(d))
				if v < best {
					best, bi = v, yp
				}
			}
			if bi < 0 {
				// Band springt: an nächstgelegene gültige Zeile anschließen
				for yp := 0; yp < H; yp++ {
					v := acc[x-1][yp] + lam*math.Abs(float64(y-yp)) + 2
					if v < best {
						best, bi = v, yp
					}
				}
			}
			acc[x][y] = c + best
			from[x][y] = int32(bi)
		}
	}
	path := make([]int, w)
	best, by := inf, lo[w-1]
	for y := lo[w-1]; y <= hi[w-1]; y++ {
		if acc[w-1][y] < best {
			best, by = acc[w-1][y], y
		}
	}
	path[w-1] = by
	for x := w - 1; x > 0; x-- {
		path[x-1] = int(from[x][path[x]])
	}
	return path
}

// fitCircle passt einen Kreis (Kåsa) an Punkte an.
func fitCircle(xs, ys []float64) (cx, cy, r float64, ok bool) {
	n := float64(len(xs))
	if n < 5 {
		return 0, 0, 0, false
	}
	var mx, my float64
	for i := range xs {
		mx += xs[i]
		my += ys[i]
	}
	mx /= n
	my /= n
	var suu, svv, suv, suuu, svvv, suvv, svuu float64
	for i := range xs {
		u, v := xs[i]-mx, ys[i]-my
		suu += u * u
		svv += v * v
		suv += u * v
		suuu += u * u * u
		svvv += v * v * v
		suvv += u * v * v
		svuu += v * u * u
	}
	det := suu*svv - suv*suv
	if math.Abs(det) < 1e-12 {
		return 0, 0, 0, false
	}
	b1, b2 := 0.5*(suuu+suvv), 0.5*(svvv+svuu)
	uc := (b1*svv - b2*suv) / det
	vc := (suu*b2 - suv*b1) / det
	r = math.Sqrt(uc*uc + vc*vc + (suu+svv)/n)
	return uc + mx, vc + my, r, true
}

// hmedian filtert jede Zeile mit einem gleitenden Median (entfernt senkrechte Artefaktlinien und Schrift).
func hmedian(g *Img, r int) *Img {
	o := &Img{W: g.W, H: g.H, V: make([]float64, len(g.V))}
	win := make([]float64, 0, 2*r+1)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			win = win[:0]
			for k := x - r; k <= x+r; k++ {
				win = append(win, g.at(k, y))
			}
			sort.Float64s(win)
			o.V[y*g.W+x] = win[len(win)/2]
		}
	}
	return o
}

// Segment findet Vorder- und Rückfläche der Hornhaut.
func Segment(src *Img) (*Seg, error) {
	p := findPanel(src)
	g := &Img{W: src.W, H: src.H, V: make([]float64, len(src.V))}
	for y := p[2]; y <= p[3]; y++ {
		copy(g.V[y*g.W+p[0]:y*g.W+p[1]+1], src.V[y*g.W+p[0]:y*g.W+p[1]+1])
	}
	s := math.Max(1.2, float64(p[1]-p[0])/700)
	suppressRulers(g, p)
	med := hmedian(g, imax(2, int(2.5*s)))
	sm := blur(med, 2.5*s, 0.8*s)
	W := p[1] - p[0] + 1
	margin := imax(2, int(0.015*float64(p[3]-p[2])))
	y0, y1 := p[2]+margin, p[3]-margin

	// Spaltenweise Präfixsummen für Stufendetektor
	pre := make([][]float64, W)
	for i := 0; i < W; i++ {
		x := p[0] + i
		c := make([]float64, g.H+1)
		for y := 0; y < g.H; y++ {
			c[y+1] = c[y] + sm.V[y*g.W+x]
		}
		pre[i] = c
	}
	mean := func(i, a, b int) float64 { // [a,b)
		a, b = imax(0, a), imin(g.H, b)
		if b <= a {
			return 0
		}
		return (pre[i][b] - pre[i][a]) / float64(b-a)
	}
	step := func(i, y, w int) float64 { return mean(i, y, y+w) - mean(i, y-w, y) }

	var vals []float64
	for y := p[2]; y <= p[3]; y += 2 {
		for x := p[0]; x <= p[1]; x += 2 {
			vals = append(vals, sm.V[y*g.W+x])
		}
	}
	bg, hi := percentile(vals, 0.4), percentile(vals, 0.97)
	th := bg + 0.3*(hi-bg)
	gn := math.Max(1e-3, hi-bg)

	// Vorderfläche: dunkel→hell-Stufe, über der noch kein Gewebe liegt
	cum := make([][]float64, W)
	lo, hiY := make([]int, W), make([]int, W)
	for i := 0; i < W; i++ {
		x := p[0] + i
		c := make([]float64, g.H+1)
		for y := 0; y < g.H; y++ {
			b := 0.0
			if y >= y0 && sm.V[y*g.W+x] > th {
				b = 1
			}
			c[y+1] = c[y] + b
		}
		cum[i] = c
		lo[i], hiY[i] = y0, y1
	}
	wA := imax(2, int(3*s))
	tol := 3 * s
	costA := func(i, y int) float64 {
		above := cum[i][imax(0, y-wA)]
		return -math.Max(0, step(i, y, wA))/gn + 1.5*math.Min(1, above/tol)
	}
	ant := dpPath(W, lo, hiY, costA, imax(2, int(2.5*s)), 0.01)

	// grobe Dicke aus dem Gewebeband unter der Vorderfläche (Mitte)
	var runs []float64
	for i := W / 3; i < 2*W/3; i++ {
		x := p[0] + i
		n, gap := 0, 0
		for y := ant[i] + 1; y < p[3]; y++ {
			if sm.V[y*g.W+x] > th {
				n += gap + 1
				gap = 0
			} else if gap++; gap > int(2*s) {
				break
			}
		}
		runs = append(runs, float64(n))
	}
	tc := math.Max(6*s, percentile(runs, 0.5))
	for i := 0; i < W; i++ {
		lo[i] = imin(y1, ant[i]+int(0.35*tc))
		hiY[i] = imin(y1, ant[i]+int(2.0*tc))
		if hiY[i] < lo[i] {
			hiY[i] = lo[i]
		}
	}
	wP := imax(2, int(math.Max(2*s, 0.2*tc)))
	wB := imax(2, int(0.4*tc))
	costP := func(i, y int) float64 {
		below := math.Max(0, mean(i, y+wP, y+wP+wB)-bg) / gn
		return step(i, y, wP)/gn + 1.5*below
	}
	post := dpPath(W, lo, hiY, costP, imax(2, int(0.3*tc)), 0.004)

	// Feinlage: stärkster lokaler Gradient nahe der DP-Lage, Subpixel per Parabel
	d := imax(1, int(math.Round(s)))
	gy := func(x, y int) float64 { return sm.at(x, y+d) - sm.at(x, y-d) }
	refine := func(x, y0 int, sign float64, r int) float64 {
		by, bv := y0, math.Inf(-1)
		for y := y0 - r; y <= y0+r; y++ {
			if v := sign * gy(x, y); v > bv {
				by, bv = y, v
			}
		}
		a, b, c := sign*gy(x, by-1), bv, sign*gy(x, by+1)
		off := 0.0
		if den := a - 2*b + c; den < 0 {
			off = math.Max(-1, math.Min(1, 0.5*(a-c)/den))
		}
		return float64(by) + off
	}
	seg := &Seg{Ant: make([]float64, g.W), Post: make([]float64, g.W), Valid: make([]bool, g.W), Panel: p}
	for x := range seg.Ant {
		seg.Ant[x], seg.Post[x] = math.NaN(), math.NaN()
	}
	var ga, gp []float64
	for i := 0; i < W; i++ {
		ga = append(ga, step(i, ant[i], wA))
		gp = append(gp, -step(i, post[i], wP))
	}
	ma, mp := percentile(ga, 0.5), percentile(gp, 0.5)
	for i := 0; i < W; i++ {
		x := p[0] + i
		seg.Ant[x] = refine(x, ant[i], 1, wA/2)
		seg.Post[x] = refine(x, post[i], -1, wP/2)
		seg.Valid[x] = ga[i] > 0.35*ma && gp[i] > 0.35*mp && ga[i] > 0.05*gn && gp[i] > 0.04*gn
	}
	// senkrechte Artefaktlinien (Scheitelreflex) ausblenden: Spalten, die über die ganze Höhe heller sind
	colMean := make([]float64, W)
	for i := 0; i < W; i++ {
		colMean[i] = mean(i, (p[2]+p[3])/2, p[3])
	}
	nb := imax(6, int(8*s))
	for i := 0; i < W; i++ {
		var nbv []float64
		for k := i - nb; k <= i+nb; k++ {
			if k >= 0 && k < W && (k < i-2 || k > i+2) {
				nbv = append(nbv, colMean[k])
			}
		}
		if colMean[i]-percentile(nbv, 0.5) > 0.04 {
			for k := imax(0, i-int(2*s)-1); k <= imin(W-1, i+int(2*s)+1); k++ {
				seg.Valid[p[0]+k] = false
			}
		}
	}
	seg.Valid = cleanMask(seg.Valid, imax(5, int(4*s)))

	// Scheitel und Radius aus Kreis an die zentrale Vorderfläche
	fit := func(frac float64) (float64, float64, float64, bool) {
		var xs, ys []float64
		for x := p[0] + int(frac*float64(W)); x < p[1]-int(frac*float64(W)); x++ {
			if seg.Valid[x] {
				xs = append(xs, float64(x))
				ys = append(ys, seg.Ant[x])
			}
		}
		// getrimmte Anpassung: die schlechtesten 30 % (Schrift, Reflexe) verwerfen
		cx, cy, r, ok := fitCircle(xs, ys)
		for k := 0; k < 4 && ok; k++ {
			res := make([]float64, len(xs))
			for i := range xs {
				res[i] = math.Abs(math.Hypot(xs[i]-cx, ys[i]-cy) - r)
			}
			lim := percentile(res, 0.7)
			var x2, y2 []float64
			for i := range xs {
				if res[i] <= lim {
					x2 = append(x2, xs[i])
					y2 = append(y2, ys[i])
				}
			}
			cx, cy, r, ok = fitCircle(x2, y2)
		}
		return cx, cy, r, ok
	}
	cx, cy, r, ok := fit(0.2)
	if !ok || cx < float64(p[0]) || cx > float64(p[1]) {
		return seg, fmt.Errorf("keine Hornhautvorderfläche erkannt")
	}
	// Ausreißer: Vorderfläche weit weg vom angepassten Kreis (Toleranz wächst zur Peripherie,
	// weil die Hornhaut asphärisch abflacht) → ungültig, z. B. Beschriftungen
	base := append([]bool(nil), seg.Valid...)
	for it := 0; it < 3; it++ {
		lim := math.Max(4*s, 0.15*tc)
		for x := p[0]; x <= p[1]; x++ {
			u := (float64(x) - cx) / r
			dy := float64(x) - cx
			if math.Abs(dy) >= r {
				seg.Valid[x] = false
				continue
			}
			yc := cy - math.Sqrt(r*r-dy*dy)
			seg.Valid[x] = base[x] && math.Abs(seg.Ant[x]-yc) < lim+0.08*r*u*u*u*u
		}
		seg.Valid = cleanMask(seg.Valid, imax(5, int(4*s)))
		var xs, ys []float64
		for x := p[0]; x <= p[1]; x++ {
			if seg.Valid[x] && math.Abs(float64(x)-cx) < 0.6*r {
				xs = append(xs, float64(x))
				ys = append(ys, seg.Ant[x])
			}
		}
		if c1, c2, c3, ok := fitCircle(xs, ys); ok {
			cx, cy, r = c1, c2, c3
		}
	}
	seg.ApexX, seg.RPx = cx, r
	n := 0
	for _, v := range seg.Valid {
		if v {
			n++
		}
	}
	seg.Note = fmt.Sprintf("%d von %d Spalten segmentiert, zentrale Dicke ≈ %.0f px, Vorderflächenradius ≈ %.0f px", n, W, seg.Post[int(cx)]-seg.Ant[int(cx)], r)
	return seg, nil
}

// cleanMask entfernt gültige Abschnitte, die kürzer als minRun sind.
func cleanMask(v []bool, minRun int) []bool {
	out := append([]bool(nil), v...)
	s := -1
	for i := 0; i <= len(v); i++ {
		if i < len(v) && v[i] {
			if s < 0 {
				s = i
			}
		} else if s >= 0 {
			if i-s < minRun {
				for k := s; k < i; k++ {
					out[k] = false
				}
			}
			s = -1
		}
	}
	return out
}
