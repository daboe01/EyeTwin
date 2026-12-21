// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package eye

import (
	"fmt"
	"math"
	"math/rand"

	"augenzwilling/optics"
)

// addCataract versieht die phake Linse mit Trübungen als dünne Phasen-/Amplitudenelemente:
//   - Kern: feinkörnige Streuung (Phasenschirm) + Brunescence (blaubetonte Absorption)
//   - Rinde: keilförmige Speichen von der Peripherie zur Mitte (Amplitude + Phase)
//   - hintere subkapsuläre Trübung: zentrale Plaque mit starker Streuung
//
// Die Zuordnung der Schweregrade (0..1) zu optischen Größen ist eine Modellannahme und
// sollte an klinischen Daten (z. B. LOCS III, Straylight-Messung) kalibriert werden.
func addCataract(m *Model, ct CataractCfg, ant, nuc, post *optics.Surface, dx, dy float64) {
	cl := func(v float64) float64 { return math.Max(0, math.Min(1, v)) }
	N, B, C, P := cl(ct.Nuclear), cl(ct.Brunescence), cl(ct.Cortical), cl(ct.PSC)
	if N > 0 || B > 0 {
		// zwei Skalen: feinkörnig (Weitwinkel-Streulicht/Schleier) und grob (Kleinwinkelstreuung,
		// senkt den Visus), jeweils bis 40 % bzw. 1-exp(-3·Grad) Streuanteil
		f := cachedField(fmt.Sprintf("nuc%d", ct.Seed), 8, 0.025, ct.Seed+1)
		fc := cachedField(fmt.Sprintf("nucC%d", ct.Seed), 8, 0.15, ct.Seed+11)
		rms := OPDForScatter(0.4 * N)
		rmsC := OPDForScatter(1 - math.Exp(-3*N))
		nuc.Phase = append(nuc.Phase, func(x, y, lam float64) float64 {
			r := math.Hypot(x-dx, y-dy)
			w := math.Exp(-sq(r/2.6) * 2)
			return w * (rms*f.EvalBilinear(x, y) + rmsC*fc.EvalBilinear(x, y))
		})
		nuc.Amp = append(nuc.Amp, func(x, y, lam float64) float64 {
			// optische Dichte der Kernfärbung, stark zum Blauen ansteigend
			od := B * 1.1 * math.Exp(-(lam-420)/55)
			return math.Pow(10, -od/2) * (1 - 0.12*N)
		})
	}
	if C > 0 {
		rng := rand.New(rand.NewSource(ct.Seed + 7))
		ns := 7 + rng.Intn(6)
		type spoke struct{ a, w, len float64 }
		sp := make([]spoke, ns)
		for i := range sp {
			sp[i] = spoke{rng.Float64() * 2 * math.Pi, (8 + 14*rng.Float64()) * math.Pi / 180, (0.6 + 0.4*rng.Float64()) * C}
		}
		f := cachedField(fmt.Sprintf("cort%d", ct.Seed), 10, 0.03, ct.Seed+2)
		mask := func(x, y float64) float64 {
			xd, yd := x-dx, y-dy
			r := math.Hypot(xd, yd)
			a := math.Atan2(yd, xd)
			v := 0.0
			for _, s := range sp {
				d := math.Abs(math.Remainder(a-s.a, 2*math.Pi))
				// Keil wird zur Mitte schmaler
				wd := s.w * math.Min(1, r/3)
				if d > wd {
					continue
				}
				rin := 4.6 - 4.0*s.len
				if r < rin {
					continue
				}
				e := smooth(rin, rin+0.4, r) * (1 - d/math.Max(wd, 1e-6))
				v = math.Max(v, e)
			}
			return v
		}
		ant.Phase = append(ant.Phase, func(x, y, lam float64) float64 {
			v := mask(x, y)
			if v == 0 {
				return 0
			}
			return OPDForScatter(0.5) * v * f.EvalBilinear(x, y)
		})
		ant.Amp = append(ant.Amp, func(x, y, lam float64) float64 { return 1 - 0.85*mask(x, y) })
	}
	if P > 0 {
		f := cachedField(fmt.Sprintf("psc%d", ct.Seed), 6, 0.04, ct.Seed+3)
		rp := 0.5 + 1.3*P
		post.Phase = append(post.Phase, func(x, y, lam float64) float64 {
			r := math.Hypot(x-dx, y-dy)
			w := 1 - smooth(rp*0.7, rp, r)
			if w == 0 {
				return 0
			}
			return OPDForScatter(1-math.Exp(-4*P)) * w * f.EvalBilinear(x, y)
		})
		post.Amp = append(post.Amp, func(x, y, lam float64) float64 {
			r := math.Hypot(x-dx, y-dy)
			return 1 - 0.3*P*(1-smooth(rp*0.7, rp, r))
		})
	}
	// Weitwinkel-Streulicht (Startwerte, an Straylight-Messungen zu kalibrieren)
	m.addWide(0.25 * N)
	m.addWide(0.15 * C)
	m.addWide(0.2 * P)
	m.note("Katarakt: Kern %.2f, Brunescence %.2f, Rinde %.2f, hintere subkapsulär %.2f (Modellannahme, nicht kalibriert)", N, B, C, P)
}

// OPDForScatter liefert die RMS-Weglängenschwankung (mm) eines feinkörnigen Phasenschirms,
// die bei 555 nm den Streuanteil S (0..1) aus dem ungestreuten Bild entfernt: S = 1 - exp(-σφ²).
func OPDForScatter(S float64) float64 {
	if S <= 0 {
		return 0
	}
	if S > 0.999 {
		S = 0.999
	}
	sig := math.Sqrt(-math.Log(1 - S))
	return sig * 555e-6 / (2 * math.Pi)
}
