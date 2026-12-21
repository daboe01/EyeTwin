// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package cornoct

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"math"
	"strings"
)

func pngURL(img image.Image) string {
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// profileSVG zeichnet die axiale Dicke (OCT gegen Modell) entlang der Meridiane.
func profileSVG(scans []ScanResult) string {
	const W, H, L, R, T, B = 640.0, 300.0, 60.0, 20.0, 30.0, 44.0
	umin, umax, tmin, tmax := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, s := range scans {
		for i, u := range s.U {
			umin, umax = math.Min(umin, u), math.Max(umax, u)
			for _, v := range []float64{s.TOCT[i], s.TModel[i]} {
				if !math.IsNaN(v) {
					tmin, tmax = math.Min(tmin, v), math.Max(tmax, v)
				}
			}
		}
	}
	if math.IsInf(umin, 0) || math.IsInf(tmin, 0) {
		return ""
	}
	tmin = math.Floor(tmin/100) * 100
	tmax = math.Ceil(tmax/100) * 100
	if tmax-tmin < 200 {
		tmax = tmin + 200
	}
	px := func(u float64) float64 { return L + (u-umin)/(umax-umin)*(W-L-R) }
	py := func(t float64) float64 { return H - B - (t-tmin)/(tmax-tmin)*(H-T-B) }
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" font-family="Helvetica,Arial,sans-serif" font-size="11">`, W, H)
	fmt.Fprintf(&b, `<rect width="100%%" height="100%%" fill="white"/>`)
	fmt.Fprintf(&b, `<text x="%.0f" y="18" font-size="12" font-weight="bold" fill="#222">Axiale Hornhautdicke entlang des Schnitts</text>`, L)
	for t := tmin; t <= tmax+1e-9; t += 100 {
		fmt.Fprintf(&b, `<line x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f" stroke="#e5e5e5"/>`, L, W-R, py(t), py(t))
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="end" fill="#555">%.0f</text>`, L-6, py(t)+4, t)
	}
	for u := math.Ceil(umin); u <= umax+1e-9; u++ {
		fmt.Fprintf(&b, `<line x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f" stroke="#e5e5e5"/>`, px(u), px(u), T, H-B)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="middle" fill="#555">%.0f</text>`, px(u), H-B+15, u)
	}
	fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="middle" fill="#333">Position im Meridian (mm, + = Richtung Meridianwinkel)</text>`, (L+W-R)/2, H-8)
	fmt.Fprintf(&b, `<text transform="translate(14,%.1f) rotate(-90)" text-anchor="middle" fill="#333">Dicke (µm)</text>`, (T+H-B)/2)
	cols := []string{"#1f5fbf", "#c0392b", "#2e8b57", "#8e44ad", "#d35400", "#16a085"}
	path := func(us, vs []float64) string {
		var p strings.Builder
		pen := false
		for i := range us {
			if math.IsNaN(vs[i]) {
				pen = false
				continue
			}
			c := "L"
			if !pen {
				c = "M"
			}
			fmt.Fprintf(&p, "%s%.1f,%.1f", c, px(us[i]), py(vs[i]))
			pen = true
		}
		return p.String()
	}
	ly := T + 6.0
	for k, s := range scans {
		if !s.OK {
			continue
		}
		c := cols[k%len(cols)]
		fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="%s" stroke-width="1" stroke-dasharray="5,4" opacity="0.8"/>`, path(s.U, s.TModel), c)
		fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="%s" stroke-width="2"/>`, path(s.U, s.TOCT), c)
		fmt.Fprintf(&b, `<line x1="%.0f" x2="%.0f" y1="%.1f" y2="%.1f" stroke="%s" stroke-width="2"/><text x="%.0f" y="%.1f" fill="#222">%s (%.0f°) OCT</text>`, W-R-190, W-R-170, ly, ly, c, W-R-165, ly+4, xmlEsc(s.Label), s.AngleDeg)
		ly += 15
		fmt.Fprintf(&b, `<line x1="%.0f" x2="%.0f" y1="%.1f" y2="%.1f" stroke="%s" stroke-dasharray="5,4"/><text x="%.0f" y="%.1f" fill="#222">Modell vorher</text>`, W-R-190, W-R-170, ly, ly, c, W-R-165, ly+4)
		ly += 17
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func xmlEsc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
