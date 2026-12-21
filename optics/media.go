// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package optics

import "math"

// Medium liefert den Brechungsindex. Für homogene Medien ist Pos irrelevant.
type Medium interface {
	N(lambdaNm float64) float64
	IsGRIN() bool
}

// Cauchy beschreibt ein homogenes Medium über n_d (587.6 nm) und Abbe-Zahl V_d.
// Daraus wird eine Zwei-Term-Cauchy-Dispersion n(λ)=A+B/λ² abgeleitet.
type Cauchy struct {
	Name string
	Nd   float64
	Vd   float64
}

const (
	lamD = 587.56
	lamF = 486.13
	lamC = 656.27
)

func (c Cauchy) coeffs() (A, B float64) {
	if c.Vd <= 0 {
		return c.Nd, 0
	}
	l := func(x float64) float64 { return 1 / (x * x * 1e-6) } // 1/λ² mit λ in µm
	B = (c.Nd - 1) / c.Vd / (l(lamF) - l(lamC))
	A = c.Nd - B*l(lamD)
	return
}

func (c Cauchy) N(lambdaNm float64) float64 {
	A, B := c.coeffs()
	lu := lambdaNm * 1e-3
	return A + B/(lu*lu)
}
func (c Cauchy) IsGRIN() bool { return false }

// Delta liefert n(λ)-n_d, für die Dispersion von GRIN-Medien.
func (c Cauchy) Delta(lambdaNm float64) float64 { return c.N(lambdaNm) - c.Nd }

// GRIN ist ein Gradientenindex-Medium nach Liou & Brennan (1997):
// n(r,z) = N00 + N01*(z-Z0) + N02*(z-Z0)² + N10*r²  (+ Dispersions-Offset)
type GRIN struct {
	Name               string
	Z0                 float64
	N00, N01, N02, N10 float64
	Disp               Cauchy // nur für λ-Abhängigkeit (Offset relativ zu n_d)
}

func (g GRIN) IsGRIN() bool { return true }

// N am Linsenscheitel (für Anzeige).
func (g GRIN) N(lambdaNm float64) float64 { return g.N00 + g.Disp.Delta(lambdaNm) }

// At liefert n und ∇n an Position p.
func (g GRIN) At(p Vec3, dn float64) (n float64, grad Vec3) {
	z := p.Z - g.Z0
	r2 := p.X*p.X + p.Y*p.Y
	n = g.N00 + g.N01*z + g.N02*z*z + g.N10*r2 + dn
	grad = Vec3{2 * g.N10 * p.X, 2 * g.N10 * p.Y, g.N01 + 2*g.N02*z}
	return
}

// Air ist Luft (n=1, vernachlässigte Dispersion).
var Air = Cauchy{Name: "Luft", Nd: 1.0, Vd: 0}

// MediumIndex gibt den Index an einem Ort zurück (für GRIN ortsabhängig).
func MediumIndex(m Medium, p Vec3, lambda float64) float64 {
	if g, ok := m.(GRIN); ok {
		n, _ := g.At(p, g.Disp.Delta(lambda))
		return n
	}
	return m.N(lambda)
}

func sq(x float64) float64 { return x * x }

var _ = math.Pi
