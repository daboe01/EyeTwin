// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package cornoct

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"strconv"
	"strings"
)

// ScanReq ist ein OCT-Schnittbild mit Meridian.
type ScanReq struct {
	Data     string     `json:"data"`     // Data-URL (PNG/JPEG)
	Crop     [4]float64 `json:"crop"`     // x0,x1,y0,y1 als Anteile 0..1
	AngleDeg float64    `json:"angleDeg"` // Meridian: 0 = horizontal, 90 = vertikal
	Mirror   bool       `json:"mirror"`   // rechte Bildseite zeigt in Richtung Meridian+180°
	Label    string     `json:"label"`
}

// Opts steuert Maßstab und Auswertebereich.
type Opts struct {
	Calib   string  `json:"calib"`   // horizontal: "radius" (Vorderflächenradius des Modells) oder "width" (Bildbreite mm)
	WidthMm float64 `json:"widthMm"` // Breite des ganzen Bildes (vor Zuschnitt) in mm
	PachyUm float64 `json:"pachyUm"` // > 0: vertikaler Maßstab aus der zentralen Hornhautdicke (µm), sonst quadratische Pixel
	RMaxMm  float64 `json:"rMaxMm"`  // Auswerteradius
}

// ModelCornea liefert die axiale Lage von Vorder- und Rückfläche des Modells.
type ModelCornea func(x, y float64) (zFront, zBack float64)

// ScanResult ist das Ergebnis je Bild.
type ScanResult struct {
	Label    string  `json:"label"`
	OK       bool    `json:"ok"`
	Note     string  `json:"note"`
	Overlay  string  `json:"overlay"`
	MmPerPx  float64 `json:"mmPerPx"`  // horizontal
	MmPerPxY float64 `json:"mmPerPxY"` // vertikal
	RFrontMm float64 `json:"rFrontMm"` // gemessener zentraler Vorderflächenradius (nur sinnvoll ohne Radius-Kalibrierung)
	CCTUm    float64 `json:"cctUm"`
	ModelCCT float64 `json:"modelCctUm"`
	Steps    []Step  `json:"steps"`
	U        Floats  `json:"u"`      // Position entlang des Meridians (mm, + = Richtung Meridianwinkel)
	TOCT     Floats  `json:"tOct"`   // axiale Dicke (µm), NaN (JSON null) = Lücke
	TModel   Floats  `json:"tModel"` // axiale Dicke des Modells (µm)
	AngleDeg float64 `json:"angleDeg"`
}

// Floats wird als JSON-Feld mit null statt NaN geschrieben.
type Floats []float64

// MarshalJSON schreibt NaN als null.
func (f Floats) MarshalJSON() ([]byte, error) {
	var b strings.Builder
	b.WriteByte('[')
	for i, v := range f {
		if i > 0 {
			b.WriteByte(',')
		}
		if math.IsNaN(v) || math.IsInf(v, 0) {
			b.WriteString("null")
		} else {
			b.WriteString(strconv.FormatFloat(v, 'g', 5, 64))
		}
	}
	b.WriteByte(']')
	return []byte(b.String()), nil
}

// Step ist eine Stufe der Rückfläche (z. B. Lentikelrand bei DSAEK).
type Step struct {
	U  float64 `json:"u"`
	Um float64 `json:"um"` // Dickenänderung über die Stufe (µm, + = nach außen dicker)
}

// Result fasst alle Bilder und die Dickenkarte zusammen.
type Result struct {
	Scans []ScanResult `json:"scans"`
	Map   []float64    `json:"-"` // ΔDicke in µm auf dem Zielraster
	NX    int          `json:"nx"`
	X0    float64      `json:"x0"`
	Step  float64      `json:"step"`
	Note  string       `json:"note"`
	SVG   string       `json:"svg"`
}

type half struct {
	phi  float64   // Richtung (rad)
	dr   float64   // Schrittweite r
	v    []float64 // ΔDicke µm je r (NaN = Lücke)
	rEnd float64
}

// Analyze wertet die Bilder aus und erzeugt eine Dickendifferenzkarte (OCT − Modell, µm)
// auf einem quadratischen Raster nx×nx mit Mittelpunkt des ersten Punkts bei x0 und Schritt step.
func Analyze(scans []ScanReq, o Opts, model ModelCornea, nx int, x0, step float64) (*Result, error) {
	if len(scans) == 0 {
		return nil, fmt.Errorf("kein OCT-Bild")
	}
	if o.RMaxMm <= 0 {
		o.RMaxMm = 4.5
	}
	res := &Result{NX: nx, X0: x0, Step: step}
	var halves []half
	for k, sc := range scans {
		lab := sc.Label
		if lab == "" {
			lab = fmt.Sprintf("Bild %d", k+1)
		}
		r := ScanResult{Label: lab, AngleDeg: sc.AngleDeg}
		hs, err := analyzeOne(sc, o, model, &r)
		if err != nil {
			r.Note = err.Error()
		} else {
			r.OK = true
			halves = append(halves, hs...)
		}
		res.Scans = append(res.Scans, r)
	}
	if len(halves) == 0 {
		return res, fmt.Errorf("in keinem Bild konnte die Hornhaut segmentiert werden")
	}
	sort.Slice(halves, func(i, j int) bool { return halves[i].phi < halves[j].phi })
	res.Map = make([]float64, nx*nx)
	taper := 0.75
	for j := 0; j < nx; j++ {
		y := x0 + float64(j)*step
		for i := 0; i < nx; i++ {
			x := x0 + float64(i)*step
			rr := math.Hypot(x, y)
			phi := math.Atan2(y, x)
			if phi < 0 {
				phi += 2 * math.Pi
			}
			res.Map[j*nx+i] = interpAngle(halves, rr, phi, o.RMaxMm, taper)
		}
	}
	res.SVG = profileSVG(res.Scans)
	var parts []string
	for _, s := range res.Scans {
		if s.OK {
			parts = append(parts, fmt.Sprintf("%s (%.0f°): zentral %.0f µm (Modell %.0f µm)", s.Label, s.AngleDeg, s.CCTUm, s.ModelCCT))
		}
	}
	mode := "rotationssymmetrisch zwischen den Halbmeridianen interpoliert"
	if len(halves) == 2 {
		mode = "aus einem Schnitt: zwischen den beiden Halbmeridianen linear über den Winkel interpoliert"
	}
	res.Note = strings.Join(parts, "; ") + fmt.Sprintf(". Karte bis r = %.1f mm, %s.", o.RMaxMm, mode)
	return res, nil
}

func valueAt(h half, r, rmax, taper float64) float64 {
	re := math.Min(h.rEnd, rmax)
	w := 1.0
	if r > re {
		w = 0
		if r < re+taper {
			c := math.Cos(0.5 * math.Pi * (r - re) / taper)
			w = c * c
		}
		r = re
	}
	k := r / h.dr
	i := int(k)
	if i >= len(h.v)-1 {
		return w * h.v[len(h.v)-1]
	}
	f := k - float64(i)
	a, b := h.v[i], h.v[i+1]
	if math.IsNaN(a) {
		return w * b
	}
	if math.IsNaN(b) {
		return w * a
	}
	return w * (a + f*(b-a))
}

func interpAngle(hs []half, r, phi, rmax, taper float64) float64 {
	// gültige Halbmeridiane bei diesem r
	type cand struct{ phi, v float64 }
	var cs []cand
	for _, h := range hs {
		v := valueAt(h, r, rmax, taper)
		if !math.IsNaN(v) {
			cs = append(cs, cand{h.phi, v})
		}
	}
	if len(cs) == 0 {
		return 0
	}
	if len(cs) == 1 {
		return cs[0].v
	}
	// Nachbarn im Umlauf suchen
	lo, hi := -1, -1
	for i, c := range cs {
		if c.phi <= phi {
			lo = i
		}
		if c.phi >= phi && hi < 0 {
			hi = i
		}
	}
	if lo < 0 {
		lo = len(cs) - 1
	}
	if hi < 0 {
		hi = 0
	}
	a, b := cs[lo], cs[hi]
	da := math.Mod(phi-a.phi+4*math.Pi, 2*math.Pi)
	span := math.Mod(b.phi-a.phi+4*math.Pi, 2*math.Pi)
	if span < 1e-9 {
		return a.v
	}
	return a.v + (b.v-a.v)*da/span
}

func analyzeOne(sc ScanReq, o Opts, model ModelCornea, r *ScanResult) ([]half, error) {
	g, origW, err := Decode(sc.Data, sc.Crop)
	if err != nil {
		return nil, err
	}
	seg, err := Segment(g)
	if err != nil {
		r.Overlay = drawOverlay(g, seg, nil)
		return nil, err
	}
	th := sc.AngleDeg * math.Pi / 180
	ct, st := math.Cos(th), math.Sin(th)
	sign := 1.0
	if sc.Mirror {
		sign = -1
	}
	mT := func(u float64) float64 { // axiale Modelldicke in µm
		zf, zb := model(u*ct, u*st)
		return 1000 * (zb - zf)
	}
	// Maßstab: horizontal sx, vertikal sy (Bildschirmfotos sind oft nicht quadratisch skaliert)
	var us, zs []float64
	for u := -3.0; u <= 3.0; u += 0.1 {
		zf, _ := model(u*ct, u*st)
		us = append(us, u)
		zs = append(zs, zf)
	}
	_, _, rm, ok := fitCircle(us, zs)
	if !ok {
		return nil, fmt.Errorf("Modellradius nicht bestimmbar")
	}
	// Radius der Vorderfläche (|u| ≤ 3 mm) bei gegebenen Maßstäben
	radius := func(sx, sy float64) (float64, bool) {
		var xs, ys []float64
		for x := range seg.Ant {
			if seg.Valid[x] && math.Abs(float64(x)-seg.ApexX)*sx <= 3 {
				xs = append(xs, float64(x)*sx)
				ys = append(ys, seg.Ant[x]*sy)
			}
		}
		if len(xs) < 20 {
			return 0, false
		}
		cx, _, rr, ok := fitCircle(xs, ys)
		if ok {
			seg.ApexX = cx / sx
		}
		return rr, ok
	}
	var sx, sy float64
	switch o.Calib {
	case "width":
		if o.WidthMm <= 0 {
			return nil, fmt.Errorf("Bildbreite in mm fehlt")
		}
		sx = o.WidthMm / float64(origW)
	case "radius", "":
		sx = rm / seg.RPx
	default:
		return nil, fmt.Errorf("unbekannte Kalibrierung %q", o.Calib)
	}
	sy = sx
	vert := func() error {
		if o.PachyUm <= 0 {
			sy = sx
			return nil
		}
		t := centralPx(seg, 0.3/sx)
		if math.IsNaN(t) || t <= 0 {
			return fmt.Errorf("zentrale Dicke nicht messbar")
		}
		sy = o.PachyUm / 1000 / t
		return nil
	}
	if err := vert(); err != nil {
		return nil, err
	}
	if o.Calib != "width" {
		// sx so bestimmen, dass der gemessene Radius dem Modell entspricht (sy folgt ggf. aus der Pachymetrie)
		for it := 0; it < 8; it++ {
			rr, ok := radius(sx, sy)
			if !ok {
				return nil, fmt.Errorf("zu wenig Vorderfläche im zentralen Bereich")
			}
			// Pfeilhöhe y = x²/2R → R ∝ sx²/sy: quadratische Pixel R ∝ sx, feste Vertikale R ∝ sx²
			f := rm / rr
			if o.PachyUm <= 0 {
				sx *= f
			} else {
				sx *= math.Sqrt(f)
			}
			if err := vert(); err != nil {
				return nil, err
			}
			if math.Abs(f-1) < 1e-4 {
				break
			}
		}
	} else {
		radius(sx, sy)
	}
	rr, _ := radius(sx, sy)
	mm := sx
	r.MmPerPx, r.MmPerPxY = sx, sy
	r.RFrontMm = rr
	// Profil
	n := len(seg.Ant)
	tPx := make([]float64, n)
	for x := 0; x < n; x++ {
		tPx[x] = math.NaN()
		if seg.Valid[x] {
			tPx[x] = seg.Post[x] - seg.Ant[x]
		}
	}
	tPx = median3(tPx)
	r.CCTUm = 1000 * sy * centralPx(seg, 0.3/mm)
	r.ModelCCT = mT(0)
	// Stufen der Rückfläche: mittlere Dicke links/rechts eines Fensters vergleichen
	win := imax(4, int(math.Round(0.15/mm)))
	gap := imax(3, int(math.Round(0.1/mm)))
	thr := math.Max(60, 4000*sy)
	// lineare Anpassung der Dicke über [a,b), ausgewertet bei xe (Trend der Dicke hebt sich auf)
	lineAt := func(a, b int, xe float64) float64 {
		var sx1, sy1, sxx, sxy, n float64
		for x := a; x < b; x++ {
			if x >= 0 && x < len(tPx) && !math.IsNaN(tPx[x]) {
				fx := float64(x)
				sx1 += fx
				sy1 += tPx[x]
				sxx += fx * fx
				sxy += fx * tPx[x]
				n++
			}
		}
		if n < 0.7*float64(b-a) {
			return math.NaN()
		}
		den := n*sxx - sx1*sx1
		if den == 0 {
			return math.NaN()
		}
		k := (n*sxy - sx1*sy1) / den
		return (sy1-k*sx1)/n + k*xe
	}
	type cand struct{ x, d float64 }
	var cs []cand
	for x := win + gap; x < n-win-gap; x++ {
		a, b := lineAt(x-gap-win, x-gap, float64(x)), lineAt(x+gap, x+gap+win, float64(x))
		if math.IsNaN(a) || math.IsNaN(b) {
			continue
		}
		d := (b - a) * sy * 1000
		if math.Abs(d) >= thr {
			cs = append(cs, cand{float64(x), d})
		}
	}
	for i := 0; i < len(cs); {
		j, best := i, i
		for j < len(cs) && cs[j].x-cs[i].x < 2*float64(win) {
			if math.Abs(cs[j].d) > math.Abs(cs[best].d) {
				best = j
			}
			j++
		}
		u := sign * (cs[best].x - seg.ApexX) * mm
		d := cs[best].d * sign
		if u < 0 {
			d = -d
		}
		if math.Abs(u) <= o.RMaxMm+1 {
			r.Steps = append(r.Steps, Step{U: round2(u), Um: math.Round(d)})
		}
		i = j
	}
	// nur die vier deutlichsten Stufen
	sort.Slice(r.Steps, func(i, j int) bool { return math.Abs(r.Steps[i].Um) > math.Abs(r.Steps[j].Um) })
	if len(r.Steps) > 4 {
		r.Steps = r.Steps[:4]
	}
	sort.Slice(r.Steps, func(i, j int) bool { return r.Steps[i].U < r.Steps[j].U })
	// Halbmeridiane
	dr := 0.02
	nr := int(o.RMaxMm/dr) + 1
	mk := func(dir float64) half {
		h := half{dr: dr, v: make([]float64, nr)}
		last := -1.0
		for k := 0; k < nr; k++ {
			u := float64(k) * dr * dir
			x := seg.ApexX + sign*u/mm
			h.v[k] = math.NaN()
			xi := int(math.Floor(x))
			if xi < 0 || xi+1 >= n {
				continue
			}
			f := x - float64(xi)
			a, b := tPx[xi], tPx[xi+1]
			var v float64
			switch {
			case !math.IsNaN(a) && !math.IsNaN(b):
				v = a + f*(b-a)
			case !math.IsNaN(a) && f < 0.5:
				v = a
			case !math.IsNaN(b) && f >= 0.5:
				v = b
			default:
				continue
			}
			h.v[k] = 1000*v*sy - mT(u)
			last = float64(k) * dr
		}
		// Lücken bis 0,4 mm linear füllen
		fillGaps(h.v, int(0.4/dr))
		// Lücke am Scheitel (Reflexlinie) vom Gegenstück aus füllen wird in interpAngle erledigt
		h.rEnd = last
		h.phi = th
		if dir < 0 {
			h.phi = th + math.Pi
		}
		h.phi = math.Mod(h.phi+4*math.Pi, 2*math.Pi)
		return h
	}
	var hs []half
	for _, dir := range []float64{1, -1} {
		h := mk(dir)
		if h.rEnd > 0.5 {
			hs = append(hs, h)
		}
	}
	if len(hs) == 0 {
		return nil, fmt.Errorf("zu wenig gültige Spalten")
	}
	// Scheitelwert: zentrale Lücke aus beiden Seiten schließen
	c0 := math.NaN()
	for _, h := range hs {
		for k, v := range h.v {
			if !math.IsNaN(v) {
				if math.IsNaN(c0) || float64(k)*dr < 0.3 {
					c0 = v
				}
				break
			}
		}
	}
	for _, h := range hs {
		if math.IsNaN(h.v[0]) {
			h.v[0] = c0
			fillGaps(h.v, int(0.6/dr))
		}
		// Speckle-Rauschen der Segmentierung glätten (σ = 0,08 mm), sonst wirkt es als Schein-Aberration
		smoothValid(h.v, 0.08/dr)
	}
	// Profil für die Anzeige
	for u := -o.RMaxMm - 0.5; u <= o.RMaxMm+0.5+1e-9; u += 0.05 {
		x := seg.ApexX + sign*u/mm
		xi := int(math.Round(x))
		v := math.NaN()
		if xi >= 0 && xi < n && !math.IsNaN(tPx[xi]) {
			v = 1000 * tPx[xi] * sy
		}
		r.U = append(r.U, round2(u))
		r.TOCT = append(r.TOCT, v)
		r.TModel = append(r.TModel, mT(u))
	}
	r.Overlay = drawOverlay(g, seg, func(x int) bool { return math.Abs(float64(x)-seg.ApexX)*mm <= o.RMaxMm })
	nv := 0
	for x := range seg.Valid {
		if seg.Valid[x] && math.Abs(float64(x)-seg.ApexX)*mm <= o.RMaxMm {
			nv++
		}
	}
	r.Note = fmt.Sprintf("Maßstab %.1f µm/px horizontal, %.1f µm/px vertikal, Vorderflächenradius %.2f mm, %d gültige Spalten im Auswertebereich", 1000*sx, 1000*sy, r.RFrontMm, nv)
	if len(r.Steps) > 0 {
		var ss []string
		for _, s := range r.Steps {
			ss = append(ss, fmt.Sprintf("%+.2f mm (%+.0f µm)", s.U, s.Um))
		}
		r.Note += "; mögliche Stufen der Rückfläche (Lentikelrand?) bei " + strings.Join(ss, ", ")
	}
	return hs, nil
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// centralPx: mittlere Dicke (px) der gültigen Spalten innerhalb ±w px um den Scheitel.
func centralPx(s *Seg, w float64) float64 {
	sum, n := 0.0, 0
	for x := int(s.ApexX - 3*w); x <= int(s.ApexX+3*w); x++ {
		if x < 0 || x >= len(s.Ant) || !s.Valid[x] {
			continue
		}
		if math.Abs(float64(x)-s.ApexX) <= w || n == 0 {
			sum += s.Post[x] - s.Ant[x]
			n++
		}
	}
	if n == 0 {
		return math.NaN()
	}
	return sum / float64(n)
}

func median3(v []float64) []float64 {
	o := append([]float64(nil), v...)
	for i := 1; i < len(v)-1; i++ {
		a, b, c := v[i-1], v[i], v[i+1]
		if math.IsNaN(a) || math.IsNaN(b) || math.IsNaN(c) {
			continue
		}
		o[i] = math.Max(math.Min(a, b), math.Min(math.Max(a, b), c))
	}
	return o
}

func fillGaps(v []float64, maxGap int) {
	last := -1
	for i := range v {
		if math.IsNaN(v[i]) {
			continue
		}
		if last >= 0 && i-last > 1 && i-last-1 <= maxGap {
			for k := last + 1; k < i; k++ {
				f := float64(k-last) / float64(i-last)
				v[k] = v[last] + f*(v[i]-v[last])
			}
		}
		last = i
	}
}

func drawOverlay(g *Img, s *Seg, inRange func(x int) bool) string {
	o := image.NewRGBA(image.Rect(0, 0, g.W, g.H))
	for i, v := range g.V {
		c := uint8(255 * math.Max(0, math.Min(1, v)))
		o.Pix[4*i], o.Pix[4*i+1], o.Pix[4*i+2], o.Pix[4*i+3] = c, c, c, 255
	}
	if s == nil {
		return pngURL(o)
	}
	dot := func(x int, y float64, c color.RGBA) {
		yi := int(math.Round(y))
		for d := 0; d < 2; d++ {
			if yi+d >= 0 && yi+d < g.H {
				o.SetRGBA(x, yi+d, c)
			}
		}
	}
	for x := 0; x < g.W; x++ {
		if math.IsNaN(s.Ant[x]) {
			continue
		}
		ca, cp := color.RGBA{70, 150, 255, 255}, color.RGBA{60, 220, 90, 255}
		if !s.Valid[x] {
			ca, cp = color.RGBA{230, 60, 60, 255}, color.RGBA{230, 60, 60, 255}
		} else if inRange != nil && !inRange(x) {
			ca, cp = color.RGBA{120, 140, 170, 255}, color.RGBA{110, 160, 120, 255}
		}
		dot(x, s.Ant[x], ca)
		dot(x, s.Post[x], cp)
	}
	if s.RPx > 0 {
		for y := 0; y < g.H; y += 4 {
			o.SetRGBA(int(s.ApexX), y, color.RGBA{255, 170, 0, 255})
			o.SetRGBA(int(s.ApexX), y+1, color.RGBA{255, 170, 0, 255})
		}
	}
	return pngURL(o)
}

// smoothValid glättet zusammenhängende gültige Abschnitte (NaN bleibt NaN).
func smoothValid(v []float64, sigma float64) {
	i := 0
	for i < len(v) {
		if math.IsNaN(v[i]) {
			i++
			continue
		}
		j := i
		for j < len(v) && !math.IsNaN(v[j]) {
			j++
		}
		copy(v[i:j], gauss1(v[i:j], sigma))
		i = j
	}
}
