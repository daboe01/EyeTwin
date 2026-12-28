// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"augenzwilling/eye"
	"fmt"
	"math"
	"strings"

	"augenzwilling/optics"
)

// Farben (validierte kategoriale Reihenfolge) und Textfarben
const (
	cS1   = "#257de0"
	cS2   = "#f47230"
	cS3   = "#00b894"
	cS4   = "#f2a600"
	cInk  = "#191919"
	cInk2 = "#666666"
	cGrid = "#e6e6e6"
	font  = `font-family="Helvetica, Arial, sans-serif"`
)

type chart struct {
	b              strings.Builder
	W, H           float64
	l, r, t, bm    float64
	x0, x1, y0, y1 float64
}

func newChart(W, H, x0, x1, y0, y1 float64) *chart {
	c := &chart{W: W, H: H, l: 52, r: 16, t: 28, bm: 40, x0: x0, x1: x1, y0: y0, y1: y1}
	fmt.Fprintf(&c.b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f"><rect width="100%%" height="100%%" fill="#ffffff"/>`, W, H, W, H)
	return c
}
func (c *chart) X(v float64) float64 { return c.l + (v-c.x0)/(c.x1-c.x0)*(c.W-c.l-c.r) }
func (c *chart) Y(v float64) float64 { return c.H - c.bm - (v-c.y0)/(c.y1-c.y0)*(c.H-c.t-c.bm) }

func (c *chart) axes(xt, yt []float64, xfmt, yfmt func(float64) string, xlabel, ylabel, title string) {
	for _, v := range yt {
		y := c.Y(v)
		fmt.Fprintf(&c.b, `<line x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f" stroke="%s" stroke-width="1"/>`, c.l, c.W-c.r, y, y, cGrid)
		fmt.Fprintf(&c.b, `<text x="%.1f" y="%.1f" font-size="11" fill="%s" text-anchor="end" %s>%s</text>`, c.l-6, y+4, cInk2, font, yfmt(v))
	}
	for _, v := range xt {
		x := c.X(v)
		fmt.Fprintf(&c.b, `<line x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f" stroke="%s" stroke-width="1"/>`, x, x, c.H-c.bm, c.H-c.bm+4, cInk2)
		fmt.Fprintf(&c.b, `<text x="%.1f" y="%.1f" font-size="11" fill="%s" text-anchor="middle" %s>%s</text>`, x, c.H-c.bm+17, cInk2, font, xfmt(v))
	}
	fmt.Fprintf(&c.b, `<line x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f" stroke="%s" stroke-width="1"/>`, c.l, c.W-c.r, c.H-c.bm, c.H-c.bm, cInk2)
	fmt.Fprintf(&c.b, `<text x="%.1f" y="%.1f" font-size="11" fill="%s" text-anchor="middle" %s>%s</text>`, (c.l+c.W-c.r)/2, c.H-6, cInk2, font, xlabel)
	fmt.Fprintf(&c.b, `<text x="12" y="%.1f" font-size="11" fill="%s" text-anchor="middle" transform="rotate(-90 12 %.1f)" %s>%s</text>`, (c.t+c.H-c.bm)/2, cInk2, (c.t+c.H-c.bm)/2, font, ylabel)
	fmt.Fprintf(&c.b, `<text x="%.1f" y="17" font-size="13" font-weight="bold" fill="%s" %s>%s</text>`, c.l, cInk, font, title)
}

func (c *chart) line(xs, ys []float64, col string, dash string, w float64) {
	var pts []string
	for i := range xs {
		if math.IsNaN(ys[i]) {
			continue
		}
		y := math.Max(c.y0, math.Min(c.y1, ys[i]))
		if c.y0 > c.y1 {
			y = math.Max(c.y1, math.Min(c.y0, ys[i]))
		}
		if xs[i] < math.Min(c.x0, c.x1)-1e-9 || xs[i] > math.Max(c.x0, c.x1)+1e-9 {
			continue
		}
		pts = append(pts, fmt.Sprintf("%.1f,%.1f", c.X(xs[i]), c.Y(y)))
	}
	da := ""
	if dash != "" {
		da = fmt.Sprintf(` stroke-dasharray="%s"`, dash)
	}
	fmt.Fprintf(&c.b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="%.1f" stroke-linejoin="round"%s/>`, strings.Join(pts, " "), col, w, da)
}

func (c *chart) legend(items [][3]string, x, y float64) {
	for i, it := range items {
		yy := y + float64(i)*16
		da := ""
		if it[2] != "" {
			da = fmt.Sprintf(` stroke-dasharray="%s"`, it[2])
		}
		fmt.Fprintf(&c.b, `<line x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f" stroke="%s" stroke-width="2"%s/>`, x, x+22, yy, yy, it[1], da)
		fmt.Fprintf(&c.b, `<text x="%.1f" y="%.1f" font-size="11" fill="%s" %s>%s</text>`, x+28, yy+4, cInk, font, it[0])
	}
}

func (c *chart) end() string { c.b.WriteString("</svg>"); return c.b.String() }

func mtfSVG(f, rad, hor, ver []float64, dl func(float64) float64) string {
	c := newChart(620, 340, 0, 60, 0, 1)
	c.axes([]float64{0, 10, 20, 30, 40, 50, 60}, []float64{0, 0.2, 0.4, 0.6, 0.8, 1},
		func(v float64) string { return fmt.Sprintf("%.0f", v) }, func(v float64) string { return fmt.Sprintf("%.1f", v) },
		"Ortsfrequenz (Zyklen/Grad)", "Modulationsübertragung", "MTF (polychromatisch, Luminanz)")
	dlv := make([]float64, len(f))
	thr := make([]float64, len(f))
	for i, v := range f {
		dlv[i] = dl(v)
		thr[i] = recognitionFactor / neuralCSF(v)
	}
	c.line(f, dlv, cInk2, "2 3", 1.5)
	c.line(f, thr, cS2, "6 3", 1.5)
	c.line(f, hor, cS3, "", 1.5)
	c.line(f, ver, cS4, "", 1.5)
	c.line(f, rad, cS1, "", 2.5)
	c.legend([][3]string{{"radial gemittelt", cS1, ""}, {"horizontal", cS3, ""}, {"vertikal", cS4, ""},
		{"beugungsbegrenzt", cInk2, "2 3"}, {"Erkennungsschwelle", cS2, "6 3"}}, 440, 46)
	return c.end()
}

func zernikeSVG(z []ZernikeTerm) string {
	terms := z
	if len(terms) > 3 {
		terms = terms[3:]
	}
	mx := 0.05
	for _, t := range terms {
		mx = math.Max(mx, math.Abs(t.Um))
	}
	mx = niceCeil(mx)
	W := 620.0
	c := newChart(W, 320, 0, float64(len(terms)), -mx, mx)
	c.bm = 58
	ticks := []float64{-mx, -mx / 2, 0, mx / 2, mx}
	c.axes(nil, ticks, nil, func(v float64) string { return fmt.Sprintf("%.2f", v) }, "", "Koeffizient (µm, OSA)", "Zernike-Koeffizienten (Basiswellenfront, 555 nm)")
	bw := (c.X(1) - c.X(0)) * 0.7
	for i, t := range terms {
		x := c.X(float64(i)+0.5) - bw/2
		y0 := c.Y(0)
		y1 := c.Y(t.Um)
		top := math.Min(y0, y1)
		h := math.Abs(y1 - y0)
		col := cS1
		if t.Um < 0 {
			col = cS2
		}
		fmt.Fprintf(&c.b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="2" fill="%s"><title>%s: %.3f µm</title></rect>`, x, top, bw, math.Max(h, 0.5), col, t.Name, t.Um)
		lx := c.X(float64(i) + 0.5)
		ly := c.H - c.bm + 10
		fmt.Fprintf(&c.b, `<text x="%.1f" y="%.1f" font-size="9" fill="%s" text-anchor="end" transform="rotate(-60 %.1f %.1f)" %s>Z%d,%d</text>`, lx, ly, cInk2, lx, ly, font, t.N, t.M)
	}
	fmt.Fprintf(&c.b, `<line x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f" stroke="%s"/>`, c.l, c.W-c.r, c.Y(0), c.Y(0), cInk2)
	return c.end()
}

func niceCeil(v float64) float64 {
	e := math.Pow(10, math.Floor(math.Log10(v)))
	for _, m := range []float64{1, 2, 2.5, 5, 10} {
		if m*e >= v {
			return m * e
		}
	}
	return 10 * e
}

func throughFocusSVG(p []TFPoint) string {
	if len(p) == 0 {
		return ""
	}
	xs := make([]float64, len(p))
	lm := make([]float64, len(p))
	vs := make([]float64, len(p))
	for i, q := range p {
		xs[i] = q.VergenceD
		lm[i] = q.LogMAR
		vs[i] = q.VSMTF
	}
	x0, x1 := xs[len(xs)-1], xs[0] // Plus links → Minus rechts? Konvention: +1 links, -4 rechts
	if x0 < x1 {
		x0, x1 = x1, x0
	}
	var ticks []float64
	for v := math.Ceil(x1); v <= x0+1e-9; v += 0.5 {
		ticks = append(ticks, v)
	}
	// Panel 1: logMAR (oben besser)
	c := newChart(640, 300, x0, x1, 1.0, -0.3)
	c.axes(ticks, []float64{1.0, 0.8, 0.6, 0.4, 0.2, 0, -0.2},
		func(v float64) string { return fmt.Sprintf("%+.1f", v) }, func(v float64) string { return fmt.Sprintf("%.1f", v) },
		"Defokus / Vergenz in Brillenebene (dpt)  –  negative Werte = Nähe", "logMAR (geschätzt)", "Defokuskurve: geschätzter Visus")
	c.line(xs, lm, cS1, "", 2.5)
	for i := range xs {
		fmt.Fprintf(&c.b, `<circle cx="%.1f" cy="%.1f" r="4" fill="%s" stroke="#fff" stroke-width="2"><title>%+.2f dpt: logMAR %.2f (Visus %.2f)</title></circle>`, c.X(xs[i]), c.Y(math.Max(-0.3, math.Min(1, lm[i]))), cS1, xs[i], lm[i], p[i].VA)
	}
	// Beschriftung typischer Distanzen
	for _, d := range []struct {
		v float64
		s string
	}{{0, "Ferne"}, {-1.5, "66 cm"}, {-2.5, "40 cm"}} {
		if d.v <= x0 && d.v >= x1 {
			fmt.Fprintf(&c.b, `<text x="%.1f" y="%.1f" font-size="10" fill="%s" text-anchor="middle" %s>%s</text>`, c.X(d.v), c.t+10, cInk2, font, d.s)
		}
	}
	s1 := c.end()
	// Panel 2: Bildqualitätsindex
	c2 := newChart(640, 220, x0, x1, 0, 1.0)
	mv := 0.0
	for _, v := range vs {
		mv = math.Max(mv, v)
	}
	if mv > 1 {
		c2.y1 = niceCeil(mv)
	}
	c2.axes(ticks, []float64{0, c2.y1 / 2, c2.y1}, func(v float64) string { return fmt.Sprintf("%+.1f", v) }, func(v float64) string { return fmt.Sprintf("%.2f", v) },
		"Defokus / Vergenz in Brillenebene (dpt)", "rel. zu beugungsbegr.", "Bildqualität (MTF gewichtet mit Kontrastempfindlichkeit)")
	c2.line(xs, vs, cS3, "", 2.5)
	s2 := c2.end()
	// beide Panels untereinander in einer SVG
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="640" height="520" viewBox="0 0 640 520"><g>%s</g><g transform="translate(0,300)">%s</g></svg>`, stripSVG(s1), stripSVG(s2))
}

func stripSVG(s string) string {
	i := strings.Index(s, ">")
	return strings.TrimSuffix(s[i+1:], "</svg>")
}

// SchematicSVG zeichnet einen Meridionalschnitt (y-z) mit Strahlengang.
func SchematicSVG(pr *Prepared) string {
	m := pr.Model
	surfs := m.Sys.Surfaces
	zmin := surfs[0].Z0 - 2
	if zmin > -2 {
		zmin = -2
	}
	zmax := m.ZRetina + 1
	W := 900.0
	sc := (W - 40) / (zmax - zmin)
	ymax := 8.0
	H := 2*ymax*sc + 40
	if H > 420 {
		sc = (420 - 40) / (2 * ymax)
		H = 420
	}
	const T = 34.0 // Kopfzeile für Titel und Beschriftungen
	X := func(z float64) float64 { return 20 + (z-zmin)*sc }
	Y := func(y float64) float64 { return T + H/2 - y*sc }
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f"><rect width="100%%" height="100%%" fill="#ffffff"/>`, W, H+T+345, W, H+T+345)
	fmt.Fprintf(&b, `<line x1="10" x2="%.0f" y1="%.1f" y2="%.1f" stroke="%s" stroke-dasharray="4 4"/>`, W-10, Y(0), Y(0), cGrid)
	colors := map[string]string{"Hornhaut": "#2370cd", "Linse": "#00a888", "IOL": "#00a888", "Add-on-IOL": "#6a4ce2", "ICL": "#6a4ce2",
		"Brille": "#666666", "Kontaktlinse": "#e24d8b", "Netzhaut": "#d28e05", "Iris": "#191919"}
	drawn := map[string]bool{}
	// Keratoplastik-Lentikel (DSAEK) als gefülltes Band zwischen Interface und Endothel
	var ifS, endoS *optics.Surface
	for _, s := range surfs {
		switch s.Tag {
		case "dsaekif":
			ifS = s
		case "endo":
			endoS = s
		}
	}
	lenticule := func(Xf func(float64) float64, Yf func(float64) float64, ylo, yhi float64, n int) string {
		var top, bot []string
		for k := 0; k <= n; k++ {
			y := ylo + (yhi-ylo)*float64(k)/float64(n)
			top = append(top, fmt.Sprintf("%.2f,%.2f", Xf(ifS.Z(0, y)), Yf(y)))
		}
		for k := n; k >= 0; k-- {
			y := ylo + (yhi-ylo)*float64(k)/float64(n)
			bot = append(bot, fmt.Sprintf("%.2f,%.2f", Xf(endoS.Z(0, y)), Yf(y)))
		}
		return strings.Join(append(top, bot...), " ")
	}
	if ifS != nil && endoS != nil {
		fmt.Fprintf(&b, `<polygon points="%s" fill="#e8743b" fill-opacity="0.45" stroke="#c2551c" stroke-width="0.8"><title>DSAEK-Lentikel</title></polygon>`, lenticule(X, Y, -5.8, 5.8, 160))
		// Beschriftung unterhalb der Hornhaut mit Hinweislinie
		ya := 0.0 // unterster Punkt, an dem das Lentikel noch gut sichtbar dick ist
		tmax := endoS.Z(0, 0) - ifS.Z(0, 0)
		for y := -5.8; y < 0; y += 0.05 {
			if endoS.Z(0, y)-ifS.Z(0, y) > 0.6*tmax {
				ya = y + 0.3
				break
			}
		}
		ax, ay := X(0.5*(ifS.Z(0, ya)+endoS.Z(0, ya))), Y(ya)
		tx, ty := ax+10, Y(-7.4)
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#c2551c" stroke-width="0.8"/>`, ax, ay, tx, ty-10)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-size="11" fill="#c2551c" text-anchor="middle" %s>DSAEK-Lentikel</text>`, tx, ty+2, font)
	}
	// Linsenkörper (Brillenglas, Kontaktlinse, IOL, Add-on, ICL, natürliche Linse) gefüllt und mit Rand:
	// zwischen erster und letzter brechender Fläche der Gruppe, bis zum kleineren Halbdurchmesser
	bodyFill := map[string]string{"Brille": "#e9e9e9", "Kontaktlinse": "#f8d9e6", "IOL": "#d3f0e8", "Add-on-IOL": "#e3dcfa", "ICL": "#e3dcfa", "Linse": "#d3f0e8"}
	groupSurf := map[string][]*optics.Surface{}
	var groupOrder []string
	for _, s := range surfs {
		if _, ok := bodyFill[s.Group]; !ok || s.Kind == optics.Dummy {
			continue
		}
		if groupSurf[s.Group] == nil {
			groupOrder = append(groupOrder, s.Group)
		}
		groupSurf[s.Group] = append(groupSurf[s.Group], s)
	}
	for _, gname := range groupOrder {
		gs := groupSurf[gname]
		if len(gs) < 2 {
			continue
		}
		a, c := gs[0], gs[len(gs)-1]
		semi := 8.0
		if gname != "Brille" {
			semi = math.Min(a.Semi, c.Semi)
			if semi <= 0 {
				semi = math.Max(a.Semi, c.Semi)
			}
			if semi <= 0 {
				semi = 4.5
			}
		}
		var pts []string
		for k := 0; k <= 80; k++ {
			y := -semi + 2*semi*float64(k)/80
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", X(a.Z(0, y)), Y(y)))
		}
		for k := 80; k >= 0; k-- {
			y := -semi + 2*semi*float64(k)/80
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", X(c.Z(0, y)), Y(y)))
		}
		stroke := "none"
		if gname != "Brille" {
			stroke = colors[gname]
		}
		fmt.Fprintf(&b, `<polygon points="%s" fill="%s" stroke="%s" stroke-width="1"><title>%s</title></polygon>`, strings.Join(pts, " "), bodyFill[gname], stroke, gname)
	}
	for _, s := range surfs {
		col := colors[s.Group]
		if col == "" {
			col = cInk2
		}
		semi := 5.8
		switch s.Group {
		case "Linse":
			semi = 4.4
		case "IOL", "Add-on-IOL", "ICL":
			semi = s.Semi
		case "Brille":
			semi = 8
		case "Kontaktlinse":
			semi = math.Min(s.Semi, 7)
			if semi == 0 {
				semi = 6.5
			}
		case "Netzhaut":
			semi = 7.5
		}
		if s.Group == "Hornhaut" && s.Tag != "tear" && s.Tag != "endo" {
			continue
		}
		if s.Group == "Iris" {
			fmt.Fprintf(&b, `<line x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f" stroke="%s" stroke-width="4"/>`, X(s.Z0), X(s.Z0), Y(s.Semi), Y(6), col)
			fmt.Fprintf(&b, `<line x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f" stroke="%s" stroke-width="4"/>`, X(s.Z0), X(s.Z0), Y(-s.Semi), Y(-6), col)
			continue
		}
		if s.Kind == optics.Dummy && s.Group != "Netzhaut" {
			continue
		}
		var pts []string
		for k := 0; k <= 80; k++ {
			y := -semi + 2*semi*float64(k)/80
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", X(s.Z(0, y)), Y(y)))
		}
		fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="1.8"><title>%s</title></polyline>`, strings.Join(pts, " "), col, s.Name)
		if !drawn[s.Group] {
			drawn[s.Group] = true
			if s.Group == "Kontaktlinse" {
				// links neben das Linsenende, damit die Beschriftung nicht die Hornhaut überdeckt
				fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-size="11" fill="%s" text-anchor="end" %s>%s</text>`, X(s.Z(0, semi))-6, Y(semi)+4, cInk, font, s.Group)
			} else {
				fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-size="11" fill="%s" text-anchor="middle" %s>%s</text>`, X(s.Z(0, semi)), Y(semi)-6, cInk, font, s.Group)
			}
		}
	}
	// CAIRS: Querschnitt des Segments im senkrechten Schnitt (nur zu sehen, wenn es den Schnitt kreuzt)
	if cr := m.CAIRS; cr != nil {
		label := false
		for _, sgn := range []float64{-1, 1} {
			var top, bot []string
			ay, az := 0.0, 0.0
			for r := 1.0; r <= 4.5; r += 0.05 {
				z0, z1 := cr.Segment(sgn * r)
				if z1 <= z0 {
					continue
				}
				top = append(top, fmt.Sprintf("%.2f,%.2f", X(z0), Y(sgn*r)))
				bot = append([]string{fmt.Sprintf("%.2f,%.2f", X(z1), Y(sgn*r))}, bot...)
				if r <= 2.5 {
					ay, az = sgn*r, 0.5*(z0+z1)
				}
			}
			if len(top) < 3 {
				continue
			}
			fmt.Fprintf(&b, `<polygon points="%s" fill="#e8743b" fill-opacity="0.75" stroke="#c2551c" stroke-width="0.8"><title>CAIRS-Segment</title></polygon>`, strings.Join(append(top, bot...), " "))
			if !label {
				label = true
				ty := Y(sgn * 7.4)
				fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#c2551c" stroke-width="0.8"/>`, X(az), Y(ay), X(az)-30, ty-sgn*-6)
				fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-size="11" fill="#c2551c" text-anchor="middle" %s>CAIRS-Segment</text>`, X(az)-34, ty+4, font)
			}
		}
	}
	// Strahlen (555 nm) in der y-z-Ebene
	for k := -3; k <= 3; k++ {
		y := pr.Geo.REP * float64(k) / 3 * 0.98
		p, d, _ := pr.Launch.ray(0, y)
		r := m.Sys.Trace(p, d, 555, optics.TraceOpts{Until: m.RetinaIdx, RecordPath: true})
		var pts []string
		for _, q := range r.Path {
			z := math.Max(q.Z, zmin)
			yy := q.Y
			if q.Z < zmin && len(r.Path) > 1 {
				yy = q.Y + d.Y/d.Z*(zmin-q.Z)
			}
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", X(z), Y(yy)))
		}
		col := cS2
		if !r.Valid {
			col = "#bbbbbb"
		}
		fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="0.9" opacity="0.85"/>`, strings.Join(pts, " "), col)
	}
	fmt.Fprintf(&b, `<text x="20" y="16" font-size="13" font-weight="bold" fill="%s" %s>Meridionalschnitt (vertikal) mit Strahlengang 555 nm</text>`, cInk, font)
	// Inset: Hornhautschichten vergrößert (zentrale ±1 mm, z gedehnt)
	iy := H + T + 10
	ih := 150.0
	iw := W - 40
	fmt.Fprintf(&b, `<rect x="20" y="%.1f" width="%.1f" height="%.1f" fill="#f9f9f9" stroke="%s"/>`, iy, iw, ih, cGrid)
	fmt.Fprintf(&b, `<text x="28" y="%.1f" font-size="12" font-weight="bold" fill="%s" %s>Hornhautschichten, zentral ±1,5 mm (Tiefe stark überhöht)</text>`, iy+16, cInk, font)
	var corn []*optics.Surface
	for _, s := range surfs {
		if s.Group == "Hornhaut" || s.Group == "Kontaktlinse" {
			corn = append(corn, s)
		}
	}
	if len(corn) > 0 {
		zlo, zhi := math.Inf(1), math.Inf(-1)
		for _, s := range corn {
			for _, y := range []float64{-1.5, 0, 1.5} {
				zz := s.Z(0, y)
				zlo = math.Min(zlo, zz)
				zhi = math.Max(zhi, zz)
			}
		}
		pad := (zhi - zlo) * 0.08
		zlo -= pad
		zhi += pad
		IX := func(y float64) float64 { return 40 + (y+1.5)/3*(iw-180) }
		IY := func(z float64) float64 { return iy + 26 + (z-zlo)/(zhi-zlo)*(ih-34) }
		if ifS != nil && endoS != nil {
			// im Inset: x = Höhe y, y = Tiefe z → Achsen vertauscht übergeben
			var top, bot []string
			for k := 0; k <= 120; k++ {
				y := -1.5 + 3*float64(k)/120
				top = append(top, fmt.Sprintf("%.1f,%.1f", IX(y), IY(ifS.Z(0, y))))
			}
			for k := 120; k >= 0; k-- {
				y := -1.5 + 3*float64(k)/120
				bot = append(bot, fmt.Sprintf("%.1f,%.1f", IX(y), IY(endoS.Z(0, y))))
			}
			fmt.Fprintf(&b, `<polygon points="%s" fill="#e8743b" fill-opacity="0.3" stroke="none"><title>DSAEK-Lentikel</title></polygon>`, strings.Join(append(top, bot...), " "))
		}
		for i, s := range corn {
			col := []string{cS1, cS3, cS2, cS4, "#6a4ce2", "#ee7fac", "#008a17", "#ec4647"}[i%8]
			var pts []string
			for k := 0; k <= 120; k++ {
				y := -1.5 + 3*float64(k)/120
				pts = append(pts, fmt.Sprintf("%.1f,%.1f", IX(y), IY(s.Z(0, y))))
			}
			fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="1.4"><title>%s</title></polyline>`, strings.Join(pts, " "), col, s.Name)
			ly := iy + 30 + float64(i)*12
			fmt.Fprintf(&b, `<line x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f" stroke="%s" stroke-width="2"/>`, iw-120, iw-100, ly, ly, col)
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-size="10" fill="%s" %s>%s</text>`, iw-96, ly+3, cInk, font, s.Name)
		}
	}
	// Pentacam-ähnliche Profile entlang des vertikalen Meridians (±4 mm): Pachymetrie und Rückflächen-Elevation
	var tearS *optics.Surface
	for _, s := range surfs {
		if s.Tag == "tear" {
			tearS = s
		}
	}
	if tearS != nil && endoS != nil {
		py := H + T + 172
		const n = 161
		ys := make([]float64, n)
		pach := make([]float64, n)
		zb := make([]float64, n)
		for k := range ys {
			y := -4 + 8*float64(k)/float64(n-1)
			ys[k] = y
			// Dicke senkrecht zur Vorderfläche (wie Pachymetrie-Geräte), nicht entlang der Achse
			z0 := tearS.Z(0, y)
			sl := (tearS.Z(0, y+1e-3) - tearS.Z(0, y-1e-3)) / 2e-3
			nn := math.Hypot(sl, 1)
			ny, nz := -sl/nn, 1/nn
			t := endoS.Z(0, y) - z0
			for it := 0; it < 12; it++ {
				f := endoS.Z(0, y+t*ny) - (z0 + t*nz)
				df := (endoS.Z(0, y+(t+1e-3)*ny)-endoS.Z(0, y+(t-1e-3)*ny))/2e-3 - nz
				if df == 0 {
					break
				}
				t -= f / df
			}
			pach[k] = t * 1000
			zb[k] = endoS.Z(0, y)
		}
		elev := eye.ElevationVsBFS(ys, zb)
		pw := (W - 60) / 2
		profilePanel(&b, 20, py, pw, 160, "Pachymetrie senkrecht zur Oberfläche (µm), vertikal", ys, pach, false)
		profilePanel(&b, 40+pw, py, pw, 160, "Rückflächen-Elevation gegen Bestfit-Sphäre 8 mm (µm)", ys, elev, true)
	}
	b.WriteString("</svg>")
	return b.String()
}

// profilePanel zeichnet ein kleines Linienprofil über y = −4 … +4 mm.
func profilePanel(b *strings.Builder, x0, y0, w, h float64, title string, ys, v []float64, zero bool) {
	lo, hi := v[0], v[0]
	for _, x := range v {
		lo, hi = math.Min(lo, x), math.Max(hi, x)
	}
	if zero {
		m := math.Max(10, math.Max(-lo, hi))
		lo, hi = -m, m
	}
	pad := math.Max(5, 0.1*(hi-lo))
	lo, hi = lo-pad, hi+pad
	step := niceStep((hi - lo) / 4)
	lo, hi = math.Floor(lo/step)*step, math.Ceil(hi/step)*step
	pl, pr, pt, pb := x0+44, x0+w-8, y0+24, y0+h-22
	X := func(y float64) float64 { return pl + (y+4)/8*(pr-pl) }
	Y := func(t float64) float64 { return pb - (t-lo)/(hi-lo)*(pb-pt) }
	fmt.Fprintf(b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="#f9f9f9" stroke="%s"/>`, x0, y0, w, h, cGrid)
	fmt.Fprintf(b, `<text x="%.1f" y="%.1f" font-size="12" font-weight="bold" fill="%s" %s>%s</text>`, x0+8, y0+16, cInk, font, title)
	for t := lo; t <= hi+1e-9; t += step {
		stroke := cGrid
		if zero && math.Abs(t) < 1e-9 {
			stroke = cInk2
		}
		fmt.Fprintf(b, `<line x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f" stroke="%s"/>`, pl, pr, Y(t), Y(t), stroke)
		fmt.Fprintf(b, `<text x="%.1f" y="%.1f" font-size="10" fill="%s" text-anchor="end" %s>%.0f</text>`, pl-4, Y(t)+3, cInk2, font, t)
	}
	for _, yy := range []float64{-4, -2, 0, 2, 4} {
		fmt.Fprintf(b, `<text x="%.1f" y="%.1f" font-size="10" fill="%s" text-anchor="middle" %s>%+.0f</text>`, X(yy), pb+13, cInk2, font, yy)
	}
	var pts []string
	for k, y := range ys {
		pts = append(pts, fmt.Sprintf("%.1f,%.1f", X(y), Y(v[k])))
	}
	fmt.Fprintf(b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="2"/>`, strings.Join(pts, " "), cS1)
	c := len(v) / 2
	if math.Abs(v[c]) < 0.5 {
		v[c] = 0
	}
	fmt.Fprintf(b, `<circle cx="%.1f" cy="%.1f" r="3" fill="%s"><title>zentral %.0f µm</title></circle>`, X(0), Y(v[c]), cS1, v[c])
	fmt.Fprintf(b, `<text x="%.1f" y="%.1f" font-size="10" fill="%s" %s>zentral %.0f µm</text>`, X(0)+6, Y(v[c])-6, cInk, font, v[c]+0.0)
}

func niceStep(x float64) float64 {
	p := math.Pow(10, math.Floor(math.Log10(x)))
	for _, m := range []float64{1, 2, 5, 10} {
		if m*p >= x {
			return m * p
		}
	}
	return 10 * p
}
