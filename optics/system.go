// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package optics

import "math"

// System ist eine Flächensequenz. Medium vor der ersten Fläche: Start.
type System struct {
	Surfaces []*Surface
	Start    Medium
}

// TraceOpts steuert das Raytracing.
type TraceOpts struct {
	Until      int  // Index der letzten zu verfolgenden Fläche (inkl.), -1 = alle
	IgnoreStop bool // Irisblende ignorieren
	RecordPath bool // Polygonzug speichern (für Zeichnung)
}

// TraceResult enthält den Zustand nach der letzten Fläche.
type TraceResult struct {
	P, D    Vec3
	OPL     float64
	Valid   bool
	Blocked bool   // an Blende/Öffnung blockiert
	Hits    []Vec3 // Durchstoßpunkte je Fläche
	Inside  []bool // innerhalb der freien Öffnung (für PassOutside-Flächen)
	Path    []Vec3
	Medium  Medium
	StopR   float64 // radialer Abstand an der Blende
}

// Trace verfolgt einen Strahl ab Punkt p mit Richtung d (Einheitsvektor) bei Wellenlänge lam.
func (s *System) Trace(p, d Vec3, lam float64, o TraceOpts) TraceResult {
	n := len(s.Surfaces)
	until := o.Until
	if until < 0 || until >= n {
		until = n - 1
	}
	res := TraceResult{Hits: make([]Vec3, until+1), Inside: make([]bool, until+1), Valid: true}
	m := s.Start
	if m == nil {
		m = Air
	}
	if o.RecordPath {
		res.Path = append(res.Path, p)
	}
	opl := 0.0
	for i := 0; i <= until; i++ {
		sf := s.Surfaces[i]
		if g, ok := m.(GRIN); ok {
			var ok2 bool
			var dl float64
			p, d, dl, ok2 = propagateGRIN(g, sf, p, d, lam, o.RecordPath, &res.Path)
			if !ok2 {
				res.Valid = false
				break
			}
			opl += dl
		} else {
			t, ok := sf.Intersect(p, d)
			if !ok || t < -1e-3 {
				res.Valid = false
				break
			}
			p = p.AddScaled(d, t)
			opl += m.N(lam) * t
		}
		if o.RecordPath {
			res.Path = append(res.Path, p)
		}
		res.Hits[i] = p
		inside := true
		if sf.Semi > 0 {
			r := math.Hypot(p.X-sf.SemiCX, p.Y-sf.SemiCY)
			if sf.IsStop {
				res.StopR = r
			}
			if r > sf.Semi {
				inside = false
			}
		}
		res.Inside[i] = inside
		if !inside {
			if sf.IsStop && !o.IgnoreStop {
				res.Valid = false
				res.Blocked = true
				break
			}
			if !sf.IsStop && !sf.PassOutside {
				res.Valid = false
				res.Blocked = true
				break
			}
			// außerhalb: Medium bleibt, keine Brechung
			continue
		}
		if sf.Kind == Refracting && sf.After != nil {
			n1 := MediumIndex(m, p, lam)
			n2 := MediumIndex(sf.After, p, lam)
			if n1 != n2 {
				nd, ok := Refract(d, sf.Normal(p.X, p.Y), n1, n2)
				if !ok {
					res.Valid = false
					break
				}
				d = nd
			}
			m = sf.After
		} else if sf.After != nil {
			m = sf.After
		}
	}
	res.P, res.D, res.OPL, res.Medium = p, d, opl, m
	return res
}

// propagateGRIN integriert die Strahlgleichung (Sharma-Verfahren, RK4) bis zur Fläche sf.
func propagateGRIN(g GRIN, sf *Surface, p, d Vec3, lam float64, rec bool, path *[]Vec3) (Vec3, Vec3, float64, bool) {
	dn := g.Disp.Delta(lam)
	n0, _ := g.At(p, dn)
	R := p
	T := d.Scale(n0)
	L := 0.0
	gfun := func(q Vec3) float64 { return q.Z - sf.Z(q.X, q.Y) }
	deriv := func(R, T Vec3) (Vec3, Vec3, float64) {
		n, gr := g.At(R, dn)
		return T, gr.Scale(n), n * n
	}
	step := func(R, T Vec3, L, h float64) (Vec3, Vec3, float64) {
		k1r, k1t, k1l := deriv(R, T)
		k2r, k2t, k2l := deriv(R.AddScaled(k1r, h/2), T.AddScaled(k1t, h/2))
		k3r, k3t, k3l := deriv(R.AddScaled(k2r, h/2), T.AddScaled(k2t, h/2))
		k4r, k4t, k4l := deriv(R.AddScaled(k3r, h), T.AddScaled(k3t, h))
		Rn := R.AddScaled(k1r.Add(k2r.Scale(2)).Add(k3r.Scale(2)).Add(k4r), h/6)
		Tn := T.AddScaled(k1t.Add(k2t.Scale(2)).Add(k3t.Scale(2)).Add(k4t), h/6)
		Ln := L + h/6*(k1l+2*k2l+2*k3l+k4l)
		return Rn, Tn, Ln
	}
	ds := 0.05
	g0 := gfun(R)
	if g0 > 1e-9 {
		return R, d, 0, false
	}
	for it := 0; it < 4000; it++ {
		n, _ := g.At(R, dn)
		h := ds / n
		Rn, Tn, Ln := step(R, T, L, h)
		if gfun(Rn) >= 0 {
			lo, hi := 0.0, h
			for k := 0; k < 50; k++ {
				mid := (lo + hi) / 2
				Rm, _, _ := step(R, T, L, mid)
				if gfun(Rm) >= 0 {
					hi = mid
				} else {
					lo = mid
				}
				if hi-lo < 1e-12 {
					break
				}
			}
			Rf, Tf, Lf := step(R, T, L, hi)
			return Rf, Tf.Unit(), Lf, true
		}
		R, T, L = Rn, Tn, Ln
		if rec && it%4 == 0 {
			*path = append(*path, R)
		}
	}
	return R, d, L, false
}
