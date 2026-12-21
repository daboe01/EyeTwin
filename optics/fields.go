// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package optics

import (
	"math"
	"math/rand"

	"augenzwilling/fft"
)

// Grid ist ein reguläres 2D-Raster (z.B. Höhen- oder Dickenkarte) mit bikubischer Interpolation.
type Grid struct {
	X0, Y0, DX, DY float64 // Koordinate des ersten Werts, Abstände (mm)
	NX, NY         int
	V              []float64 // row-major, Zeile = y
}

func (g *Grid) at(i, j int) float64 {
	if i < 0 {
		i = 0
	}
	if j < 0 {
		j = 0
	}
	if i >= g.NX {
		i = g.NX - 1
	}
	if j >= g.NY {
		j = g.NY - 1
	}
	return g.V[j*g.NX+i]
}

func catmull(p0, p1, p2, p3, t float64) float64 {
	return p1 + 0.5*t*(p2-p0+t*(2*p0-5*p1+4*p2-p3+t*(3*(p1-p2)+p3-p0)))
}

// Eval interpoliert bikubisch (Catmull-Rom); außerhalb wird der Randwert gehalten.
func (g *Grid) Eval(x, y float64) float64 {
	fx := (x - g.X0) / g.DX
	fy := (y - g.Y0) / g.DY
	if fx < 0 {
		fx = 0
	}
	if fy < 0 {
		fy = 0
	}
	if fx > float64(g.NX-1) {
		fx = float64(g.NX - 1)
	}
	if fy > float64(g.NY-1) {
		fy = float64(g.NY - 1)
	}
	i := int(math.Floor(fx))
	j := int(math.Floor(fy))
	tx := fx - float64(i)
	ty := fy - float64(j)
	var col [4]float64
	for k := -1; k <= 2; k++ {
		col[k+1] = catmull(g.at(i-1, j+k), g.at(i, j+k), g.at(i+1, j+k), g.at(i+2, j+k), tx)
	}
	return catmull(col[0], col[1], col[2], col[3], ty)
}

// EvalBilinear interpoliert bilinear (für verrauschte Phasenschirme).
func (g *Grid) EvalBilinear(x, y float64) float64 {
	fx := (x - g.X0) / g.DX
	fy := (y - g.Y0) / g.DY
	if fx < 0 || fy < 0 || fx > float64(g.NX-1) || fy > float64(g.NY-1) {
		return 0
	}
	i := int(fx)
	j := int(fy)
	tx := fx - float64(i)
	ty := fy - float64(j)
	return (1-tx)*(1-ty)*g.at(i, j) + tx*(1-ty)*g.at(i+1, j) + (1-tx)*ty*g.at(i, j+1) + tx*ty*g.at(i+1, j+1)
}

// FillNaN füllt fehlende Werte durch iterative Nachbarmittelung (Diffusion), Rand mit 0-Gradient.
func (g *Grid) FillNaN() int {
	missing := 0
	for _, v := range g.V {
		if math.IsNaN(v) {
			missing++
		}
	}
	if missing == 0 {
		return 0
	}
	if missing == len(g.V) {
		for i := range g.V {
			g.V[i] = 0
		}
		return missing
	}
	known := make([]bool, len(g.V))
	for i, v := range g.V {
		known[i] = !math.IsNaN(v)
		if !known[i] {
			g.V[i] = 0
		}
	}
	// erst Nachbarn propagieren (BFS-artig), dann glätten
	for changed := true; changed; {
		changed = false
		next := append([]float64(nil), g.V...)
		nk := append([]bool(nil), known...)
		for j := 0; j < g.NY; j++ {
			for i := 0; i < g.NX; i++ {
				k := j*g.NX + i
				if known[k] {
					continue
				}
				s, c := 0.0, 0
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					ii, jj := i+d[0], j+d[1]
					if ii < 0 || jj < 0 || ii >= g.NX || jj >= g.NY {
						continue
					}
					if known[jj*g.NX+ii] {
						s += g.V[jj*g.NX+ii]
						c++
					}
				}
				if c > 0 {
					next[k] = s / float64(c)
					nk[k] = true
					changed = true
				}
			}
		}
		g.V, known = next, nk
	}
	return missing
}

// RandomField erzeugt ein gaußsch korreliertes Zufallsfeld (Mittel 0, RMS 1)
// auf einem Raster der Kantenlänge size (mm) mit n×n Punkten und Korrelationslänge corr (mm).
func RandomField(n int, size, corr float64, seed int64) *Grid {
	rng := rand.New(rand.NewSource(seed))
	a := make([]complex128, n*n)
	for i := range a {
		a[i] = complex(rng.NormFloat64(), 0)
	}
	fft.FFT2(a, n, n, false)
	dx := size / float64(n)
	// Gauß-Filter im Frequenzraum: exp(-(2π f corr)²/4) → Autokorrelation ~ exp(-r²/corr²)
	for j := 0; j < n; j++ {
		fy := float64(j)
		if j > n/2 {
			fy -= float64(n)
		}
		fy /= float64(n) * dx
		for i := 0; i < n; i++ {
			fx := float64(i)
			if i > n/2 {
				fx -= float64(n)
			}
			fx /= float64(n) * dx
			f2 := fx*fx + fy*fy
			w := math.Exp(-math.Pi * math.Pi * f2 * corr * corr / 2)
			a[j*n+i] *= complex(w, 0)
		}
	}
	fft.FFT2(a, n, n, true)
	v := make([]float64, n*n)
	s2 := 0.0
	for i := range a {
		v[i] = real(a[i])
		s2 += v[i] * v[i]
	}
	rms := math.Sqrt(s2 / float64(len(v)))
	if rms > 0 {
		for i := range v {
			v[i] /= rms
		}
	}
	return &Grid{X0: -size / 2, Y0: -size / 2, DX: dx, DY: dx, NX: n, NY: n, V: v}
}

// Bumps: Menge gaußförmiger Erhebungen (z.B. Guttae) mit Raumhash für schnelle Auswertung.
type Bumps struct {
	cell  float64
	cells map[[2]int][]bump
	cut   float64
}

type bump struct{ x, y, h, s2 float64 }

// NewBumps verteilt zufällig Erhebungen mit Dichte (1/mm²) im Kreis radius,
// mittlerem Durchmesser diam (mm, FWHM) und Höhe h (mm) — Größen streuen ±40%.
// cluster>0 erhöht die Dichte zum Zentrum hin (typisch für Fuchs-Dystrophie).
func NewBumps(density, radius, diam, h float64, centralWeight float64, seed int64) *Bumps {
	rng := rand.New(rand.NewSource(seed))
	b := &Bumps{cell: math.Max(diam*2, 0.02), cells: map[[2]int][]bump{}}
	area := math.Pi * radius * radius
	n := int(density * area)
	for k := 0; k < n; k++ {
		// Ablehnungsmethode für zentrale Häufung
		var x, y float64
		for {
			x = (rng.Float64()*2 - 1) * radius
			y = (rng.Float64()*2 - 1) * radius
			r := math.Hypot(x, y)
			if r > radius {
				continue
			}
			p := 1 - centralWeight*(r/radius)
			if rng.Float64() < p {
				break
			}
		}
		d := diam * (0.6 + 0.8*rng.Float64())
		s := d / 2.3548
		hh := h * (0.6 + 0.8*rng.Float64())
		key := [2]int{int(math.Floor(x / b.cell)), int(math.Floor(y / b.cell))}
		b.cells[key] = append(b.cells[key], bump{x, y, hh, s * s})
		if 3*s > b.cut {
			b.cut = 3 * s
		}
	}
	return b
}

// Height liefert die summierte Bump-Höhe bei (x,y).
func (b *Bumps) Height(x, y float64) float64 {
	cx := int(math.Floor(x / b.cell))
	cy := int(math.Floor(y / b.cell))
	r := int(math.Ceil(b.cut/b.cell)) + 1
	h := 0.0
	for j := cy - r; j <= cy+r; j++ {
		for i := cx - r; i <= cx+r; i++ {
			for _, bb := range b.cells[[2]int{i, j}] {
				d2 := sq(x-bb.x) + sq(y-bb.y)
				if d2 < 9*bb.s2 {
					h += bb.h * math.Exp(-d2/(2*bb.s2))
				}
			}
		}
	}
	return h
}

// Count gibt die Anzahl der Erhebungen zurück.
func (b *Bumps) Count() int {
	n := 0
	for _, c := range b.cells {
		n += len(c)
	}
	return n
}

// NewBumpsFrom erzeugt Erhebungen aus einer Punktliste {x, y, Durchmesser (FWHM, mm), Höhe (mm)}.
func NewBumpsFrom(pts [][4]float64) *Bumps {
	maxD := 0.01
	for _, p := range pts {
		maxD = math.Max(maxD, p[2])
	}
	b := &Bumps{cell: maxD * 2, cells: map[[2]int][]bump{}}
	for _, p := range pts {
		s := p[2] / 2.3548
		if s <= 0 {
			continue
		}
		key := [2]int{int(math.Floor(p[0] / b.cell)), int(math.Floor(p[1] / b.cell))}
		b.cells[key] = append(b.cells[key], bump{p[0], p[1], p[3], s * s})
		if 3*s > b.cut {
			b.cut = 3 * s
		}
	}
	return b
}
