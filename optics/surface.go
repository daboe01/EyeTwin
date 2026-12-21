// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package optics

import (
	"math"
)

// SagFunc ist ein additiver Pfeilhöhenbeitrag (mm) in globalen Koordinaten (x,y in mm).
type SagFunc func(x, y float64) float64

// Biconic beschreibt eine (ggf. torische) Kegelschnittfläche.
// C1/K1 gelten entlang der um Axis gedrehten u-Achse, C2/K2 entlang v.
type Biconic struct {
	C1, C2 float64 // Krümmungen 1/mm (0 = plan)
	K1, K2 float64 // konische Konstanten (Q)
	Axis   float64 // rad
	DX, DY float64 // Dezentrierung mm
}

// Sag der Bikonik.
func (b Biconic) Sag(x, y float64) float64 {
	xd, yd := x-b.DX, y-b.DY
	ca, sa := math.Cos(b.Axis), math.Sin(b.Axis)
	u := xd*ca + yd*sa
	v := -xd*sa + yd*ca
	num := b.C1*u*u + b.C2*v*v
	disc := 1 - (1+b.K1)*b.C1*b.C1*u*u - (1+b.K2)*b.C2*b.C2*v*v
	if disc < 0 {
		disc = 0 // außerhalb des Definitionsbereichs: Rand der Kalotte
	}
	return num / (1 + math.Sqrt(disc))
}

// SphereBiconic erzeugt eine rotationssymmetrische Konikfläche.
func SphereBiconic(R, Q float64) Biconic {
	c := 0.0
	if R != 0 && !math.IsInf(R, 0) {
		c = 1 / R
	}
	return Biconic{C1: c, C2: c, K1: Q, K2: Q}
}

// ToricBiconic: R1 entlang Achse (Grad), R2 senkrecht dazu.
func ToricBiconic(R1, R2, axisDeg, Q float64) Biconic {
	b := SphereBiconic(R1, Q)
	b2 := SphereBiconic(R2, Q)
	b.C2 = b2.C1
	b.Axis = axisDeg * math.Pi / 180
	return b
}

// Override ersetzt die Fläche in einer kreisförmigen Region (z.B. PKP-Transplantat)
// mit weichem Übergang.
type Override struct {
	CX, CY float64 // Zentrum
	Radius float64 // mm
	Width  float64 // Übergangsbreite (Narbe) mm
	Shape  Biconic // Transplantatfläche (relativ zum Flächenscheitel)
	Offset float64 // z-Versatz der Transplantatfläche (mm)
	Extra  []SagFunc
}

func smoothstep(e0, e1, x float64) float64 {
	if x <= e0 {
		return 0
	}
	if x >= e1 {
		return 1
	}
	t := (x - e0) / (e1 - e0)
	return t * t * (3 - 2*t)
}

// Weight gibt den Transplantatanteil an (1 innen, 0 außen).
func (o *Override) Weight(x, y float64) float64 {
	r := math.Hypot(x-o.CX, y-o.CY)
	return 1 - smoothstep(o.Radius-o.Width/2, o.Radius+o.Width/2, r)
}

func (o *Override) Sag(x, y float64) float64 {
	s := o.Shape.Sag(x, y) + o.Offset
	for _, f := range o.Extra {
		s += f(x, y)
	}
	return s
}

// PhaseFunc liefert einen zusätzlichen optischen Weg (mm) beim Durchtritt durch die Fläche
// (dünne Phasenelemente: diffraktive Profile, Phasenschirme) am lokalen Durchstoßpunkt.
type PhaseFunc func(x, y, lambdaNm float64) float64

// AmpFunc liefert eine (wellenlängenabhängige) Amplitudentransmission (0..1).
type AmpFunc func(x, y, lambdaNm float64) float64

// SurfaceKind unterscheidet brechende Flächen von Markierungs-/Blendenflächen.
type SurfaceKind int

const (
	Refracting SurfaceKind = iota
	Dummy                  // keine Brechung, nur Durchstoßpunkt / Blende
)

// Surface ist eine Fläche der Sequenz.
type Surface struct {
	Name     string
	Group    string // für Schemazeichnung (Hornhaut, Linse, Brille ...)
	Kind     SurfaceKind
	Z0       float64 // Scheitel-z (mm)
	Base     Biconic
	Extra    []SagFunc // additive Beiträge (Karten, Kegel, ...)
	Override *Override
	// Semi: freie Öffnung (Radius). 0 = unbegrenzt.
	Semi float64
	// PassOutside: Strahlen außerhalb der Öffnung laufen ungebrochen weiter
	// (z.B. Strahlen neben der IOL-Optik). Sonst werden sie blockiert.
	PassOutside bool
	SemiCX      float64
	SemiCY      float64
	After       Medium // Medium hinter der Fläche
	// IsStop: Aperturblende (Iris). Semi = Irisradius.
	IsStop bool
	// Thin-Element-Phasen werden NICHT im Raytracing, sondern auf dem feinen Pupillenraster
	// angewandt (siehe sim). Hier nur gespeichert.
	Phase []PhaseFunc
	Amp   []AmpFunc
	Tag   string
}

// Sag liefert die Pfeilhöhe relativ zum Scheitel Z0.
func (s *Surface) Sag(x, y float64) float64 {
	h := s.Base.Sag(x, y)
	for _, f := range s.Extra {
		h += f(x, y)
	}
	if s.Override != nil {
		w := s.Override.Weight(x, y)
		if w > 0 {
			h = (1-w)*h + w*s.Override.Sag(x, y)
		}
	}
	return h
}

// Z liefert die absolute z-Koordinate der Fläche bei (x,y).
func (s *Surface) Z(x, y float64) float64 { return s.Z0 + s.Sag(x, y) }

const gradH = 2e-4 // mm, für numerische Gradienten

// Grad liefert ∂sag/∂x, ∂sag/∂y.
func (s *Surface) Grad(x, y float64) (float64, float64) {
	gx := (s.Sag(x+gradH, y) - s.Sag(x-gradH, y)) / (2 * gradH)
	gy := (s.Sag(x, y+gradH) - s.Sag(x, y-gradH)) / (2 * gradH)
	return gx, gy
}

// Intersect sucht den Schnittpunkt Strahl–Fläche (Newton). ok=false bei Nichtkonvergenz.
func (s *Surface) Intersect(p, d Vec3) (t float64, ok bool) {
	if math.Abs(d.Z) < 1e-12 {
		return 0, false
	}
	t = (s.Z0 - p.Z) / d.Z
	for i := 0; i < 60; i++ {
		q := p.AddScaled(d, t)
		f := q.Z - s.Z(q.X, q.Y)
		gx, gy := s.Grad(q.X, q.Y)
		fp := d.Z - (gx*d.X + gy*d.Y)
		if math.Abs(fp) < 1e-12 {
			return t, false
		}
		dt := f / fp
		// Dämpfung gegen Überschießen bei starken Störungen
		if math.Abs(dt) > 2 {
			dt = math.Copysign(2, dt)
		}
		t -= dt
		if math.Abs(dt) < 1e-10 {
			return t, true
		}
	}
	return t, false
}

// Normal liefert die Einheitsnormale (mit +z-Komponente).
func (s *Surface) Normal(x, y float64) Vec3 {
	gx, gy := s.Grad(x, y)
	return Vec3{-gx, -gy, 1}.Unit()
}

// Refract nach Snellius in Vektorform. ok=false bei Totalreflexion.
func Refract(d, n Vec3, n1, n2 float64) (Vec3, bool) {
	if n.Dot(d) > 0 {
		n = n.Scale(-1)
	}
	mu := n1 / n2
	cosI := -n.Dot(d)
	sin2T := mu * mu * (1 - cosI*cosI)
	if sin2T > 1 {
		return d, false
	}
	cosT := math.Sqrt(1 - sin2T)
	return d.Scale(mu).Add(n.Scale(mu*cosI - cosT)).Unit(), true
}
