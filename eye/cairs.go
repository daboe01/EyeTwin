// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package eye

import (
	"fmt"
	"math"

	"augenzwilling/optics"
)

// CAIRSCfg: allogenes intrastromales Ringsegment (CAIRS) bei Keratokonus, Zustand etwa 6 Monate nach dem Eingriff.
//
// Keratokonus bzw. Hornhautkarten beschreiben weiterhin den Zustand VOR dem Eingriff. Das Segment verändert die Form
// in drei Teilen: (1) allgemeine Abflachung, (2) teilweise Rückbildung des Konus, (3) Mehrdicke über dem Segment.
// Teil 1 und 2 sind empirisch: eingestellt an den mittleren Änderungen von K1, K2, Kmax und Koma bei 47 Augen
// (Veselý et al. 2026, Preprint, doi 10.21203/rs.3.rs-12095553/v1), keine Biomechanik-Rechnung.
type CAIRSCfg struct {
	Enable    bool    `json:"enable"`
	AutoAxis  bool    `json:"autoAxis"`  // Segment auf die Konusseite legen
	AxisDeg   float64 `json:"axisDeg"`   // Mitte des Segments (°, 0 = rechts, 90 = oben, 270 = unten), wenn nicht automatisch
	ArcDeg    float64 `json:"arcDeg"`    // Bogenlänge (°)
	InnerMm   float64 `json:"innerMm"`   // Innendurchmesser
	OuterMm   float64 `json:"outerMm"`   // Außendurchmesser
	ThickUm   float64 `json:"thickUm"`   // Segmentdicke (µm)
	DepthUm   float64 `json:"depthUm"`   // Tunneltiefe (µm)
	EffectPct float64 `json:"effectPct"` // Wirkung im Einzelfall (% des Mittelwerts)
	FrontPct  float64 `json:"frontPct"`  // Anteil der Segmentdicke, der an der Vorderfläche sichtbar bleibt
	BackPct   float64 `json:"backPct"`   // Anteil, der die Rückfläche vorwölbt; den Rest gleicht die Kompression des Gewebes aus
	CentralUm float64 `json:"centralUm"` // Zunahme der zentralen Hornhautdicke (µm)
	HazeGrade float64 `json:"hazeGrade"` // Trübung am Segment, Grad 0–4
	Seed      int64   `json:"seed"`
}

// Wirkung eines Standardsegments (Ø 4/6 mm, 160°, 470 µm), siehe TestCAIRSVesely
const (
	cairsFlatD    = 3.2 // allgemeine Abflachung am Scheitel (dpt)
	cairsFlatMm   = 2.2 // Breite σ der allgemeinen Abflachung (mm)
	cairsConeFrac = 0.33
	cairsRefUm    = 470.0
	cairsRefArc   = 160.0
	cairsRefDiam  = 5.0
)

// coneShape: Konus der Vorderfläche als Gaußglocke (Höhe A in mm)
type coneShape struct{ A, X, Y, S float64 }

// dose: Wirkung relativ zum Standardsegment. Annahme: proportional zu Dicke und Bogenlänge, umgekehrt zum Quadrat des mittleren Durchmessers.
func (cs CAIRSCfg) dose() float64 {
	d := math.Max((cs.InnerMm+cs.OuterMm)/2, 2)
	return math.Max(cs.ThickUm, 0) / cairsRefUm * math.Min(math.Max(cs.ArcDeg, 0), 360) / cairsRefArc * sq(cairsRefDiam/d) * math.Max(cs.EffectPct, 0) / 100
}

// mask: 1 im Bereich des Segments, weiche Ränder.
func (cs CAIRSCfg) mask(axis float64) optics.SagFunc {
	ri, ra := cs.InnerMm/2, cs.OuterMm/2
	half := math.Min(cs.ArcDeg, 360) / 2
	return func(x, y float64) float64 {
		r := math.Hypot(x, y)
		w := smooth(ri-0.4, ri+0.4, r) * (1 - smooth(ra-0.4, ra+0.4, r))
		if w <= 0 || half >= 180 {
			return w
		}
		return w * (1 - smooth(half-12, half+12, math.Abs(angleDiff(math.Atan2(y, x)*180/math.Pi, axis))))
	}
}

func angleDiff(a, b float64) float64 { return math.Mod(math.Mod(a-b+180, 360)+360, 360) - 180 }

// cairsEffect liefert die Formänderungen (mm, + = nach hinten) für Vorder- und Rückfläche sowie die Segmentmaske.
func cairsEffect(cs CAIRSCfg, cone coneShape) (front, back, mask optics.SagFunc, axis, frac, flat float64) {
	axis = cs.AxisDeg
	hasCone := cone.A > 0.002
	if cs.AutoAxis && hasCone && math.Hypot(cone.X, cone.Y) > 0.1 {
		axis = math.Mod(math.Atan2(cone.Y, cone.X)*180/math.Pi+360, 360)
	}
	d := cs.dose()
	flat = cairsFlatD * d
	if hasCone {
		// Ein Segment auf der falschen Seite bildet den Konus nicht zurück (Annahme: Kosinus der Abweichung)
		al := 1.0
		if math.Hypot(cone.X, cone.Y) > 0.1 {
			al = math.Max(0, math.Cos((axis-math.Atan2(cone.Y, cone.X)*180/math.Pi)*math.Pi/180))
		}
		frac = math.Min(cairsConeFrac*d*al, 1.2) // über 1: Überkorrektur, der Konus wird zur Mulde
	}
	mask = cs.mask(axis)
	D := flat * cairsFlatMm * cairsFlatMm / 337.5
	dep := func(x, y float64) float64 {
		return D*gauss2(x, y, 0, 0, cairsFlatMm) + frac*cone.A*gauss2(x, y, cone.X, cone.Y, cone.S)
	}
	hf := cs.ThickUm * 1e-3 * cs.FrontPct / 100
	hb := cs.ThickUm * 1e-3 * cs.BackPct / 100
	front = func(x, y float64) float64 { return dep(x, y) - hf*mask(x, y) }
	back = func(x, y float64) float64 { return dep(x, y) + hb*mask(x, y) }
	return
}

// fitCone sucht in einer gemessenen Vorderfläche den Konus: glatte Grundform (torisch, asphärisch) plus eine Gaußglocke,
// kleinste Quadrate innerhalb von 3,2 mm Radius.
func fitCone(f optics.SagFunc) coneShape {
	const nb = 8
	var px, py, pz []float64
	for x := -3.2; x <= 3.2001; x += 0.2 {
		for y := -3.2; y <= 3.2001; y += 0.2 {
			if math.Hypot(x, y) <= 3.2 {
				px, py, pz = append(px, x), append(py, y), append(pz, f(x, y))
			}
		}
	}
	best, bestS := math.Inf(1), coneShape{}
	try := func(cx, cy, s float64) {
		var M [nb][nb + 1]float64
		zz := 0.0
		for i := range px {
			x, y := px[i], py[i]
			r2 := x*x + y*y
			b := [nb]float64{1, x, y, r2, x*x - y*y, x * y, r2 * r2, -gauss2(x, y, cx, cy, s)}
			for a := 0; a < nb; a++ {
				for c := 0; c < nb; c++ {
					M[a][c] += b[a] * b[c]
				}
				M[a][nb] += b[a] * pz[i]
			}
			zz += pz[i] * pz[i]
		}
		rhs := [nb]float64{}
		for a := range rhs {
			rhs[a] = M[a][nb]
		}
		for a := 0; a < nb; a++ { // Gauß-Jordan mit Pivot
			p := a
			for c := a + 1; c < nb; c++ {
				if math.Abs(M[c][a]) > math.Abs(M[p][a]) {
					p = c
				}
			}
			if math.Abs(M[p][a]) < 1e-12 {
				return
			}
			M[a], M[p] = M[p], M[a]
			for c := 0; c < nb; c++ {
				if c != a {
					q := M[c][a] / M[a][a]
					for k := a; k <= nb; k++ {
						M[c][k] -= q * M[a][k]
					}
				}
			}
		}
		sse := zz
		for a := 0; a < nb; a++ {
			sse -= M[a][nb] / M[a][a] * rhs[a]
		}
		if A := M[nb-1][nb] / M[nb-1][nb-1]; A > 0 && A < 0.25 && sse < best {
			best, bestS = sse, coneShape{A, cx, cy, s}
		}
	}
	for _, s := range []float64{0.7, 0.9, 1.1, 1.3} {
		for cx := -2.0; cx <= 2.001; cx += 0.25 {
			for cy := -2.0; cy <= 2.001; cy += 0.25 {
				if math.Hypot(cx, cy) <= 2.1 {
					try(cx, cy, s)
				}
			}
		}
	}
	return bestS
}

// Keratometry: simulierte Keratometrie der Vorderfläche wie am Topographen (axiale Krümmung zur Scheitelnormalen, n = 1,3375):
// flacher und steiler Meridian auf dem Ring Ø 3 mm und größter Wert innerhalb von 4 mm Radius.
func Keratometry(f optics.SagFunc) (k1, k2, kmax float64) {
	const h, nt = 0.02, 72
	gx, gy := (f(h, 0)-f(-h, 0))/(2*h), (f(0, h)-f(0, -h))/(2*h)
	axial := func(r, t float64) float64 {
		z := func(q float64) float64 {
			x, y := q*math.Cos(t), q*math.Sin(t)
			return f(x, y) - gx*x - gy*y
		}
		p := (z(r+h) - z(r-h)) / (2 * h)
		return 337.5 * p / (r * math.Sqrt(1+p*p))
	}
	var m, c, s float64
	for i := 0; i < nt; i++ {
		t := 2 * math.Pi * float64(i) / nt
		k := axial(1.5, t)
		m += k / nt
		c += 2 * k * math.Cos(2*t) / nt
		s += 2 * k * math.Sin(2*t) / nt
		for r := 0.3; r <= 4.001; r += 0.1 {
			kmax = math.Max(kmax, axial(r, t))
		}
	}
	j := math.Hypot(c, s)
	return m - j, m + j, kmax
}

// CAIRSResult: Kennzahlen und Lage des Segments (für Kennzahlen und Schnittbild).
type CAIRSResult struct {
	Before, After [3]float64                       // K1, K2, Kmax (dpt)
	Segment       func(y float64) (z0, z1 float64) // Vorder- und Rückgrenze im senkrechten Schnitt (z1 ≤ z0: kein Segment)
}

func (cs CAIRSCfg) notes(axis, frac, flat, pachySeg float64, cone coneShape, b, a [3]float64) (notes, warns []string) {
	notes = append(notes, fmt.Sprintf("CAIRS: Segment Ø %.1f/%.1f mm, %.0f°, %.0f µm dick, Mitte bei %.0f°, Tiefe %.0f µm; Wirkung %.0f %% des Standardsegments",
		cs.InnerMm, cs.OuterMm, cs.ArcDeg, cs.ThickUm, axis, cs.DepthUm, cs.dose()*100))
	notes = append(notes, fmt.Sprintf("CAIRS: K1 %.1f → %.1f, K2 %.1f → %.1f, Kmax %.1f → %.1f dpt (Abflachung %.1f dpt, Konus um %.0f %% zurückgebildet; Mittelwert nach 6 Monaten, der Einzelfall streut stark)",
		b[0], a[0], b[1], a[1], b[2], a[2], flat, frac*100))
	if cone.A <= 0.002 {
		warns = append(warns, "CAIRS: Kein Konus in der Vorderfläche gefunden – gerechnet wird nur die allgemeine Abflachung, die Lage des Segments ist von Hand zu setzen")
	} else if frac <= 0.05*cs.dose() {
		warns = append(warns, "CAIRS: Das Segment liegt nicht auf der Konusseite – der Konus bildet sich nicht zurück")
	}
	if frac > 0.9 || a[0] < 38 {
		warns = append(warns, "CAIRS: Überkorrektur – der Konus wird vollständig abgeflacht oder die Hornhaut sehr flach")
	}
	if pachySeg-cs.DepthUm < 150 {
		warns = append(warns, fmt.Sprintf("CAIRS: Hornhaut am Segment nur %.0f µm dick, unter dem Tunnel bleiben %.0f µm (Modellgrenze 150 µm)", pachySeg, pachySeg-cs.DepthUm))
	}
	return
}
