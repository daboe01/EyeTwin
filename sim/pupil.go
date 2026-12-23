// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

// Package sim berechnet Wellenfront, PSF, Netzhautbild und Kennzahlen.
package sim

import (
	"fmt"
	"math"

	"augenzwilling/eye"
	"augenzwilling/fft"
	"augenzwilling/optics"
)

const zStart = -40.0 // Startebene der Strahlen (vor Brille)

// Geometry: Pupillen- und Bezugsgrößen eines Modells.
type Geometry struct {
	ZEP               float64 // Eintrittspupille (z)
	MagEP             float64 // Pupillenvergrößerung (EP-Radius / Irisradius)
	ZXP               float64 // Austrittspupille (z) im Glaskörper
	IrisR             float64
	REP               float64 // EP-Radius (mm)
	RetinaUmPerArcmin float64
	BareUmPerArcmin   float64 // ohne Brille/Kontaktlinse (Vergrößerung durch die Korrektur)
}

// Launch erzeugt einen Strahl auf den EP-Punkt (x,y) für Feldwinkel / Objektabstand.
type Launch struct {
	ThX, ThY float64 // Feldwinkel rad
	ObjDist  float64 // mm vor Hornhautscheitel, 0 = unendlich
	ZEP      float64
}

func (l Launch) ray(x, y float64) (optics.Vec3, optics.Vec3, float64) {
	q := optics.Vec3{X: x, Y: y, Z: l.ZEP}
	if l.ObjDist <= 0 {
		d := optics.Vec3{X: math.Tan(l.ThX), Y: math.Tan(l.ThY), Z: 1}.Unit()
		s := (q.Z - zStart) / d.Z
		p := q.AddScaled(d, -s)
		return p, d, p.Dot(d) // OPL-Offset: Abstand zur Wellenfrontebene durch den Ursprung
	}
	// gleiche Vorzeichenkonvention wie im Unendlichen: positiver Feldwinkel = Strahl läuft nach +x/+y
	o := optics.Vec3{X: -l.ObjDist * math.Tan(l.ThX), Y: -l.ObjDist * math.Tan(l.ThY), Z: -l.ObjDist}
	d := q.Sub(o).Unit()
	return o, d, 0
}

// findPupils bestimmt Eintritts-/Austrittspupille numerisch (Hauptstrahl durch Irismitte).
func findPupils(m *eye.Model, lam float64) (zEP, magEP, zXP float64, err error) {
	sys := m.Sys
	ii := m.IrisIdx
	th := 0.5 * math.Pi / 180
	d := optics.Vec3{X: 0, Y: math.Sin(th), Z: math.Cos(th)}
	f := func(y0 float64) (float64, optics.TraceResult) {
		r := sys.Trace(optics.Vec3{X: 0, Y: y0, Z: zStart}, d, lam, optics.TraceOpts{Until: -1, IgnoreStop: true})
		if !r.Valid || len(r.Hits) <= ii {
			return math.NaN(), r
		}
		return r.Hits[ii].Y, r
	}
	// Sekantenverfahren
	y0 := -math.Tan(th) * (3 - zStart)
	y1 := y0 + 0.1
	f0, _ := f(y0)
	f1, _ := f(y1)
	for k := 0; k < 40 && math.Abs(f1) > 1e-10; k++ {
		if math.IsNaN(f0) || math.IsNaN(f1) || f1 == f0 {
			return 0, 0, 0, fmt.Errorf("Pupillenbestimmung fehlgeschlagen")
		}
		y2 := y1 - f1*(y1-y0)/(f1-f0)
		y0, f0 = y1, f1
		y1 = y2
		f1, _ = f(y1)
	}
	zEP = zStart - y1/math.Tan(th)
	_, rc := f(y1)
	// Austrittspupille: Hauptstrahl im Glaskörper bis zur Achse verlängert
	last := m.RetinaIdx - 1
	rr := sys.Trace(optics.Vec3{X: 0, Y: y1, Z: zStart}, d, lam, optics.TraceOpts{Until: last, IgnoreStop: true})
	_ = rc
	if rr.Valid && math.Abs(rr.D.Y) > 1e-12 {
		zXP = rr.P.Z - rr.P.Y*rr.D.Z/rr.D.Y
	} else {
		zXP = sys.Surfaces[last].Z0
	}
	// Vergrößerung: achsparalleler Strahl kleiner Höhe
	h := 0.05
	r2 := sys.Trace(optics.Vec3{X: 0, Y: h, Z: zStart}, optics.Vec3{Z: 1}, lam, optics.TraceOpts{Until: ii, IgnoreStop: true})
	if !r2.Valid || r2.Hits[ii].Y == 0 {
		return 0, 0, 0, fmt.Errorf("Pupillenvergrößerung nicht bestimmbar")
	}
	magEP = h / r2.Hits[ii].Y
	return
}

// Pupil enthält die Pupillenfunktion auf dem feinen Raster.
type Pupil struct {
	N       int
	DP      float64 // Abtastung (mm) in der EP
	Lambda  float64
	Re, Im  []float64 // komplexe Pupillenfunktion
	BaseOPD []float64 // glatte (geometrische) OPD in mm, NaN außerhalb
	Ideal   float64   // Σ A_ideal² (Normierung)
	REP     float64
	Valid   int
	Lost    int
}

// coarseData: grobes Raster mit OPD und Durchstoßpunkten.
type coarseData struct {
	n      int
	x0, dc float64
	opd    []float64
	hx, hy [][]float64 // je Schirmfläche
	ix, iy []float64   // Iris-Durchstoß
}

// traceCoarse verfolgt ein grobes Strahlraster durch das System.
func traceCoarse(m *eye.Model, g Geometry, l Launch, lam float64, nC int, screens []int, P optics.Vec3, R float64) (*coarseData, float64, error) {
	sys := m.Sys
	last := m.RetinaIdx - 1
	rc := g.REP*1.06 + 0.05
	dc := 2 * rc / float64(nC-1)
	cd := &coarseData{n: nC + 4, x0: -rc - 2*dc, dc: dc}
	n := cd.n
	cd.opd = make([]float64, n*n)
	cd.ix = make([]float64, n*n)
	cd.iy = make([]float64, n*n)
	cd.hx = make([][]float64, len(screens))
	cd.hy = make([][]float64, len(screens))
	for k := range screens {
		cd.hx[k] = make([]float64, n*n)
		cd.hy[k] = make([]float64, n*n)
	}
	toSphere := func(r optics.TraceResult) float64 {
		nv := optics.MediumIndex(r.Medium, r.P, lam)
		qp := r.P.Sub(P)
		b := r.D.Dot(qp)
		c := qp.Dot(qp) - R*R
		disc := b*b - c
		if disc < 0 {
			return math.NaN()
		}
		t := -b - math.Sqrt(disc)
		return r.OPL + nv*t
	}
	// Hauptstrahl
	p0, d0, off0 := l.ray(0, 0)
	rcf := sys.Trace(p0, d0, lam, optics.TraceOpts{Until: last, IgnoreStop: true})
	if !rcf.Valid {
		return nil, 0, fmt.Errorf("Hauptstrahl ungültig")
	}
	opl0 := toSphere(rcf) + off0
	fft.ParallelFor(n, func(lo, hi int) {
		for j := lo; j < hi; j++ {
			y := cd.x0 + float64(j)*dc
			for i := 0; i < n; i++ {
				x := cd.x0 + float64(i)*dc
				k := j*n + i
				if math.Hypot(x, y) > rc+2.5*dc {
					cd.opd[k] = math.NaN()
					continue
				}
				p, d, off := l.ray(x, y)
				r := sys.Trace(p, d, lam, optics.TraceOpts{Until: last, IgnoreStop: true})
				if !r.Valid {
					cd.opd[k] = math.NaN()
					continue
				}
				cd.opd[k] = toSphere(r) + off - opl0
				cd.ix[k] = r.Hits[m.IrisIdx].X
				cd.iy[k] = r.Hits[m.IrisIdx].Y
				for s, si := range screens {
					cd.hx[s][k] = r.Hits[si].X
					cd.hy[s][k] = r.Hits[si].Y
				}
			}
		}
	})
	return cd, opl0, nil
}

// interp interpoliert ein grobes Feld (bikubisch, NaN-tolerant).
func (cd *coarseData) interp(f []float64, x, y float64) (float64, bool) {
	fx := (x - cd.x0) / cd.dc
	fy := (y - cd.x0) / cd.dc
	i := int(math.Floor(fx))
	j := int(math.Floor(fy))
	if i < 1 || j < 1 || i >= cd.n-2 || j >= cd.n-2 {
		return 0, false
	}
	tx := fx - float64(i)
	ty := fy - float64(j)
	n := cd.n
	all := true
	for b := -1; b <= 2 && all; b++ {
		for a := -1; a <= 2; a++ {
			if math.IsNaN(f[(j+b)*n+i+a]) {
				all = false
				break
			}
		}
	}
	if all {
		var col [4]float64
		for b := -1; b <= 2; b++ {
			r := (j + b) * n
			col[b+1] = catmull(f[r+i-1], f[r+i], f[r+i+1], f[r+i+2], tx)
		}
		return catmull(col[0], col[1], col[2], col[3], ty), true
	}
	// bilinear über gültige Nachbarn
	sw, s := 0.0, 0.0
	for b := 0; b <= 1; b++ {
		for a := 0; a <= 1; a++ {
			v := f[(j+b)*n+i+a]
			if math.IsNaN(v) {
				continue
			}
			w := (1 - math.Abs(float64(a)-tx)) * (1 - math.Abs(float64(b)-ty))
			sw += w
			s += w * v
		}
	}
	if sw < 0.25 {
		return 0, false
	}
	return s / sw, true
}

func catmull(p0, p1, p2, p3, t float64) float64 {
	return p1 + 0.5*t*(p2-p0+t*(2*p0-5*p1+4*p2-p3+t*(3*(p1-p2)+p3-p0)))
}

// PupilOpts: Optionen für die feine Pupillenfunktion.
type PupilOpts struct {
	N            int
	DTheta       float64 // rad
	StilesCraw   bool
	ExtraDefocus float64 // Vergenz (1/mm) in der EP-Ebene (für Defokuskurve)
	NoScreens    bool
}

// buildPupil setzt die Pupillenfunktion bei Wellenlänge lam zusammen.
func buildPupil(m *eye.Model, g Geometry, cd *coarseData, screens []int, lam float64, o PupilOpts) *Pupil {
	N := o.N
	lamMM := lam * 1e-6
	dp := lamMM / (float64(N) * o.DTheta)
	pu := &Pupil{N: N, DP: dp, Lambda: lam, Re: make([]float64, N*N), Im: make([]float64, N*N), BaseOPD: make([]float64, N*N), REP: g.REP}
	irisR := g.IrisR
	rho := 0.05 // Stiles-Crawford (mm⁻²)
	surfs := m.Sys.Surfaces
	k2 := 2 * math.Pi / lamMM
	idealSum := 0.0
	type acc struct {
		ideal       float64
		valid, lost int
	}
	nw := 8
	parts := make([]acc, nw)
	chunk := (N + nw - 1) / nw
	fft.ParallelFor(nw, func(lo, hi int) {
		for w := lo; w < hi; w++ {
			a := &parts[w]
			for j := w * chunk; j < (w+1)*chunk && j < N; j++ {
				y := (float64(j) - float64(N/2)) * dp
				for i := 0; i < N; i++ {
					x := (float64(i) - float64(N/2)) * dp
					k := j*N + i
					pu.BaseOPD[k] = math.NaN()
					r2 := x*x + y*y
					if r2 > sq(g.REP*1.06) {
						continue
					}
					apod := 1.0
					if o.StilesCraw {
						apod = math.Pow(10, -rho*r2/2)
					}
					if r2 <= g.REP*g.REP {
						a.ideal += apod * apod
					}
					ix, ok1 := cd.interp(cd.ix, x, y)
					iy, ok2 := cd.interp(cd.iy, x, y)
					if !ok1 || !ok2 || math.Hypot(ix, iy) > irisR {
						continue
					}
					opd, ok := cd.interp(cd.opd, x, y)
					if !ok {
						a.lost++
						continue
					}
					pu.BaseOPD[k] = opd
					amp := apod
					if !o.NoScreens {
						for s, si := range screens {
							hx, _ := cd.interp(cd.hx[s], x, y)
							hy, _ := cd.interp(cd.hy[s], x, y)
							sf := surfs[si]
							for _, ph := range sf.Phase {
								opd += ph(hx, hy, lam)
							}
							for _, af := range sf.Amp {
								amp *= af(hx, hy, lam)
							}
						}
					}
					if o.ExtraDefocus != 0 {
						opd += -o.ExtraDefocus * r2 / 2
					}
					ph := k2 * opd
					pu.Re[k] = amp * math.Cos(ph)
					pu.Im[k] = amp * math.Sin(ph)
					a.valid++
				}
			}
		}
	})
	for _, a := range parts {
		idealSum += a.ideal
		pu.Valid += a.valid
		pu.Lost += a.lost
	}
	pu.Ideal = idealSum
	return pu
}

// PSF berechnet die (zentrierte) PSF; Summe = transmittierter Anteil.
func (pu *Pupil) PSF() []float64 {
	N := pu.N
	a := make([]complex128, N*N)
	for k := range a {
		a[k] = complex(pu.Re[k], pu.Im[k])
	}
	fft.FFT2(a, N, N, false)
	out := make([]float64, N*N)
	norm := float64(N) * float64(N) * pu.Ideal
	for k, v := range a {
		out[k] = (real(v)*real(v) + imag(v)*imag(v)) / norm
	}
	return fft.Shift2(out, N, N)
}

func sq(x float64) float64 { return x * x }

// irisHitR: radialer Abstand an der Iris für einen achsparallelen Strahl bei (h, φ).
func irisHitR(m *eye.Model, h, phi, lam float64) float64 {
	p := optics.Vec3{X: h * math.Cos(phi), Y: h * math.Sin(phi), Z: zStart}
	r := m.Sys.Trace(p, optics.Vec3{Z: 1}, lam, optics.TraceOpts{Until: m.IrisIdx, IgnoreStop: true})
	if !r.Valid {
		return math.NaN()
	}
	q := r.Hits[m.IrisIdx]
	return math.Hypot(q.X, q.Y)
}

// irisFromEP: Irisradius, der im Mittel über 8 Richtungen den EP-Radius rEP ergibt.
func irisFromEP(m *eye.Model, rEP, lam float64) float64 {
	s, n := 0.0, 0
	for k := 0; k < 8; k++ {
		v := irisHitR(m, rEP, float64(k)*math.Pi/4, lam)
		if !math.IsNaN(v) {
			s += v
			n++
		}
	}
	if n == 0 {
		return rEP / 1.13
	}
	return s / float64(n)
}

// epFromIris: mittlerer EP-Radius für gegebenen Irisradius (Sekantenverfahren je Richtung).
func epFromIris(m *eye.Model, irisR, lam float64) float64 {
	s, n := 0.0, 0
	for k := 0; k < 8; k++ {
		phi := float64(k) * math.Pi / 4
		h0, h1 := irisR, irisR*1.15
		f0 := irisHitR(m, h0, phi, lam) - irisR
		f1 := irisHitR(m, h1, phi, lam) - irisR
		for it := 0; it < 30 && math.Abs(f1) > 1e-7; it++ {
			if math.IsNaN(f0) || math.IsNaN(f1) || f1 == f0 {
				break
			}
			h2 := h1 - f1*(h1-h0)/(f1-f0)
			h0, f0 = h1, f1
			h1 = h2
			f1 = irisHitR(m, h1, phi, lam) - irisR
		}
		if !math.IsNaN(f1) && math.Abs(f1) < 1e-4 {
			s += h1
			n++
		}
	}
	if n == 0 {
		return math.NaN()
	}
	return s / float64(n)
}
