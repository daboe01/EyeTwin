// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package eye

import (
	"fmt"
	"math"

	"augenzwilling/optics"
)

func designName(d string) string {
	switch d {
	case "diff_bifocal":
		return "diffraktiv bifokal"
	case "diff_trifocal":
		return "diffraktiv trifokal"
	case "edof_diff":
		return "EDOF (diffraktiv, Echelette)"
	case "edof_sa":
		return "EDOF (sphärische Aberration)"
	case "refr_zonal":
		return "refraktiv-zonal (Ringe)"
	case "refr_sector":
		return "refraktiv-segmental (Sektor)"
	}
	return "monofokal"
}

// iolRadii berechnet Radien aus Brechkraft (dicke Linse in Kammerwasser).
func iolRadii(P, n, naq, t, s float64) (R1, R2 float64) {
	a := s * (1 - s) * t / n
	X := P
	if a != 0 && P != 0 {
		disc := 1 - 4*a*P
		if disc < 0 {
			disc = 0
		}
		X = (1 - math.Sqrt(disc)) / (2 * a)
	}
	P1, P2 := s*X, (1-s)*X
	R1, R2 = math.Inf(1), math.Inf(1)
	if P1 != 0 {
		R1 = (n - naq) / P1
	}
	if P2 != 0 {
		R2 = (naq - n) / P2
	}
	return
}

func sagSphere(R, r float64) float64 {
	if math.IsInf(R, 0) {
		return 0
	}
	c := 1 / R
	d := 1 - c*c*r*r
	if d < 0 {
		d = 0
	}
	return c * r * r / (1 + math.Sqrt(d))
}

// iolSurfaces erzeugt Vorder- und Rückfläche einer IOL inkl. Phasenprofil (Design).
func iolSurfaces(ic IOLCfg, z float64, before, after optics.Medium, label string) (*optics.Surface, *optics.Surface, float64) {
	mat := optics.Cauchy{Name: label, Nd: ic.N, Vd: ic.V}
	naq := before.N(587.56)
	n := ic.N
	P := ic.PowerD / 1000
	s := ic.ShapeFront
	if s <= 0 || s >= 1 {
		s = 0.5
	}
	ro := ic.OpticMm / 2
	t := ic.ThickMm
	auto := t <= 0
	if auto {
		t = 0.8
		for it := 0; it < 4; it++ {
			R1, R2 := iolRadii(P, n, naq, t, s)
			e := sagSphere(R1, ro) - sagSphere(R2, ro) // Rand dicker bei Minuslinse
			if e >= 0 {
				t = 0.2 + e
			} else {
				t = 0.25
			}
		}
	}
	R1, R2 := iolRadii(P, n, naq, t, s)
	// Zylinder auf der Vorderfläche. Die Brechkraft der Linse ist wie auf der Packung das sphärische Äquivalent:
	// der Meridian der Achsmarkierung hat SE − Zyl/2, der Meridian senkrecht dazu SE + Zyl/2.
	R1a, R1b := R1, R1
	if ic.CylD != 0 {
		P1 := 0.0
		if !math.IsInf(R1, 0) {
			P1 = (n - naq) / R1
		}
		rad := func(p float64) float64 {
			if p == 0 {
				return math.Inf(1)
			}
			return (n - naq) / p
		}
		R1a, R1b = rad(P1-ic.CylD/2000), rad(P1+ic.CylD/2000)
	}
	ba := optics.ToricBiconic(R1a, R1b, ic.CylAxis+ic.RotationDeg, 0)
	ba.DX, ba.DY = ic.DX, ic.DY
	bp := optics.SphereBiconic(R2, 0)
	bp.DX, bp.DY = ic.DX, ic.DY
	var extra []optics.SagFunc
	z40 := ic.Z40Um
	switch ic.SAMode {
	case "sphere":
		z40 = 0
	case "neutral", "correcting":
		// Eigen-SA einer sphärischen, symmetrisch bikonvexen IOL im Modell (Hornhautebene, 6 mm, fokussiertes Auge):
		// ≈ 0,0020·P + 0,000175·P² µm (8 dpt: 0,03; 19 dpt: 0,10; 30 dpt: 0,22). Z40Um wirkt in der IOL-Ebene und
		// schlägt in der Hornhautebene zu etwa 56 % durch (Test TestIOLAsphericity).
		tot := 0.0020*ic.PowerD + 0.000175*ic.PowerD*ic.PowerD
		if ic.SAMode == "correcting" {
			tot += math.Abs(ic.SACorrUm)
		}
		z40 = -tot / 0.56
	}
	if z40 != 0 {
		c := z40 * 1e-3 / (n - naq)
		dx, dy := ic.DX, ic.DY
		extra = append(extra, func(x, y float64) float64 {
			r := math.Hypot(x-dx, y-dy) / 3.0
			if r > 1.2 {
				r = 1.2
			}
			// nur der ρ⁴-Anteil von Z(4,0): die paraxiale (deklarierte) Brechkraft bleibt unverändert
			return c * math.Sqrt(5) * 6 * r * r * r * r
		})
	}
	ant := &optics.Surface{Name: label + " Vorderfläche", Group: label, Kind: optics.Refracting, Z0: z, Base: ba, Extra: extra,
		After: mat, Semi: ro, SemiCX: ic.DX, SemiCY: ic.DY, PassOutside: true, Tag: "iolant"}
	post := &optics.Surface{Name: label + " Rückfläche", Group: label, Kind: optics.Refracting, Z0: z + t, Base: bp,
		After: after, Semi: ro, SemiCX: ic.DX, SemiCY: ic.DY, PassOutside: true, Tag: "iolpost"}
	if ph := designPhase(ic, mat, before); ph != nil {
		ant.Phase = append(ant.Phase, ph)
	}
	if ic.Reversed {
		// verkehrt herum: die Linse ist um eine Achse in der Irisebene gewendet. Jede Fläche liegt gespiegelt auf
		// der anderen Seite (Krümmungen mit umgekehrtem Vorzeichen); Asphärik, Torus (Markierungen weiter auf der
		// geplanten Achse) und diffraktives Profil sitzen jetzt hinten.
		mir := func(b optics.Biconic) optics.Biconic { b.C1, b.C2 = -b.C1, -b.C2; return b }
		negs := func(fs []optics.SagFunc) []optics.SagFunc {
			var out []optics.SagFunc
			for _, f := range fs {
				f := f
				out = append(out, func(x, y float64) float64 { return -f(x, y) })
			}
			return out
		}
		antBase, postBase := mir(bp), mir(ba)
		ant.Base, post.Base = antBase, postBase
		post.Extra, ant.Extra = negs(ant.Extra), nil
		post.Phase, ant.Phase = ant.Phase, nil
	}
	return ant, post, t
}

// designPhase liefert das (dünne) Phasenprofil eines Multifokal-/EDOF-Designs als zusätzlichen
// optischen Weg (mm) in Abhängigkeit vom Durchstoßpunkt auf der IOL-Vorderfläche.
func designPhase(ic IOLCfg, mat, aq optics.Medium) optics.PhaseFunc {
	if ic.Design == "" || ic.Design == "monofocal" {
		return nil
	}
	lam0 := ic.DesignNm
	if lam0 <= 0 {
		lam0 = 550
	}
	dn0 := mat.N(lam0) - aq.N(lam0)
	dnd := mat.N(587.56) - aq.N(587.56)
	ro := ic.OpticMm / 2
	A := ic.AddD / 1000
	h0 := ic.StepFrac
	apod := func(r float64) float64 {
		if !ic.Apodize {
			return 1
		}
		ra := ic.ApodMm / 2
		if r >= ra {
			return 0
		}
		return 1 - math.Pow(r/ra, 3)
	}
	kinoform := func(r, add, h, lam float64) float64 {
		if add == 0 {
			return 0
		}
		q := r * r * add / (2 * lam0 * 1e-6)
		fr := q - math.Floor(q)
		// Stufenhöhe: h Wellen bei λ0; bei λ skaliert mit Δn(λ)/Δn(λ0)
		dn := mat.N(lam) - aq.N(lam)
		return h * lam0 * 1e-6 * (dn / dn0) * (1 - fr)
	}
	switch ic.Design {
	case "diff_bifocal", "edof_diff":
		return func(x, y, lam float64) float64 {
			r := math.Hypot(x-ic.DX, y-ic.DY)
			if r > ro {
				return 0
			}
			return kinoform(r, A, h0*apod(r), lam)
		}
	case "diff_trifocal":
		// Trifokales Phasenprofil: sinusförmige Modulation (Ordnungen -1/0/+1) auf einem
		// geblazeten Kinoform der halben Addition → Foki Ferne / Intermediär (Add/2) / Nähe (Add).
		// Koeffizienten so gewählt, dass bei λ0 ca. 41 % / 16 % / 26 % der Energie in die drei Foki gehen.
		ms := h0 / 0.5
		return func(x, y, lam float64) float64 {
			r := math.Hypot(x-ic.DX, y-ic.DY)
			if r > ro || A == 0 {
				return 0
			}
			a := apod(r) * ms
			u := r * r * A / (2 * lam0 * 1e-6)
			ph := a*(1.7*math.Sin(math.Pi*u)-0.2*math.Sin(2*math.Pi*u)) + 2*math.Pi*(1-(u/2-math.Floor(u/2)))
			dn := mat.N(lam) - aq.N(lam)
			return ph / (2 * math.Pi) * lam0 * 1e-6 * (dn / dn0)
		}
	case "edof_sa":
		c4 := ic.EdofZ40Um * 1e-3
		c6 := ic.EdofZ60Um * 1e-3
		return func(x, y, lam float64) float64 {
			r := math.Hypot(x-ic.DX, y-ic.DY)
			if r > ro {
				return 0
			}
			p := r / 3.0
			p2 := p * p
			// Zernike-Formen ohne ρ²-Anteil (paraxiale Brechkraft = Fernfokus bleibt erhalten)
			z4 := math.Sqrt(5) * (6 * p2 * p2)
			z6 := math.Sqrt(7) * (20*p2*p2*p2 - 30*p2*p2)
			sc := (mat.N(lam) - aq.N(lam)) / dnd
			return -(c4*z4 + c6*z6) * sc // OPD = -W
		}
	case "refr_zonal":
		w := ic.ZoneMm / 2
		if w <= 0 {
			w = 1
		}
		return func(x, y, lam float64) float64 {
			r := math.Hypot(x-ic.DX, y-ic.DY)
			if r > ro {
				return 0
			}
			sc := (mat.N(lam) - aq.N(lam)) / dnd
			// Integration der Zusatzbrechkraft über die Nahzonen (stetiges Profil)
			opd := 0.0
			for k := 0; float64(k)*w < r; k++ {
				near := (k%2 == 0) == ic.CenterNear
				a := float64(k) * w
				b := math.Min(r, float64(k+1)*w)
				if near {
					opd += -A * (b*b - a*a) / 2
				}
			}
			return opd * sc
		}
	case "refr_sector":
		half := ic.SectorDeg / 2 * math.Pi / 180
		return func(x, y, lam float64) float64 {
			xd, yd := x-ic.DX, y-ic.DY
			r := math.Hypot(xd, yd)
			if r > ro {
				return 0
			}
			phi := math.Atan2(yd, xd) // unten = -90°
			d := math.Abs(math.Remainder(phi+math.Pi/2, 2*math.Pi))
			if d > half {
				return 0
			}
			sc := (mat.N(lam) - aq.N(lam)) / dnd
			return -A * r * r / 2 * sc
		}
	}
	return nil
}

func addAddOn(m *Model, c Config, surfs *[]*optics.Surface, zNext float64, aq optics.Medium) error {
	ac := c.AddOn
	ic := ac.IOL
	if ic.ThickMm <= 0 {
		ic.ThickMm = 0.3
	}
	var z float64
	if ac.Kind == "icl" {
		z = zNext - 0.5 - ic.ThickMm // Vault 0.5 mm vor der Linse (Iris wird davor gelegt)
	} else {
		z = math.Min(ic.PositionMm, zNext-0.4-ic.ThickMm)
	}
	ant, post, th := iolSurfaces(ic, z, aq, aq, "Add-on")
	ant.Tag = "addonant"
	post.Tag = "addonpost"
	ant.Group, post.Group = "Add-on-IOL", "Add-on-IOL"
	if ac.Kind == "icl" {
		ant.Group, post.Group = "ICL", "ICL"
	}
	*surfs = append(*surfs, ant, post)
	kind := "Sulcus-Add-on-IOL"
	if ac.Kind == "icl" {
		kind = "Phake Hinterkammerlinse (ICL)"
	}
	m.note("%s: %+.2f dpt, Zyl %+.2f @%.0f°, Design %s, Position %.2f mm, Dicke %.2f mm", kind, ic.PowerD, ic.CylD, ic.CylAxis, designName(ic.Design), z, th)
	return nil
}

func addPCO(m *Model, p PCOCfg, ic IOLCfg, s *optics.Surface) {
	sev := math.Max(0, math.Min(1, p.Severity))
	// Weitwinkel-Streulicht des Nachstars (Startwert), durch eine YAG-Öffnung im Pupillenbereich vermindert
	open := math.Min(1, sq(p.YAGMm/4))
	if p.Kind == "pearls" {
		m.addWide(0.2 * sev * (1 - open))
	} else {
		m.addWide(0.3 * sev * (1 - open))
	}
	ro := ic.OpticMm/2 + 0.5
	ry := p.YAGMm / 2
	inRegion := func(x, y float64) bool {
		r := math.Hypot(x-ic.DX, y-ic.DY)
		return r <= ro && r >= ry
	}
	switch p.Kind {
	case "pearls":
		gc := GuttaeCfg{Density: 20 + 150*sev, DiamUm: 70, HeightUm: 1, RadiusMm: ro, Central: 0, Seed: p.Seed + 500}
		b := cachedBumps(gc)
		h := sev * 0.5e-3 // OPD-Höhe einer Perle (mm)
		s.Phase = append(s.Phase, func(x, y, lam float64) float64 {
			if !inRegion(x, y) {
				return 0
			}
			return h * b.Height(x, y) / 1e-3
		})
		s.Amp = append(s.Amp, func(x, y, lam float64) float64 {
			if !inRegion(x, y) {
				return 1
			}
			return math.Max(0.05, 1-0.6*sev*math.Min(1, b.Height(x, y)/1e-3))
		})
		m.note("Nachstar (Elschnig-Perlen): Schweregrad %.2f%s", sev, yagNote(p.YAGMm))
	default:
		corr := math.Max(p.CorrUm, 10) * 1e-3
		f1 := cachedField(fmt.Sprintf("pco%d", p.Seed), 9, corr, p.Seed)
		f2 := cachedField(fmt.Sprintf("pcoA%d", p.Seed), 9, 0.15, p.Seed+1)
		fc := cachedField(fmt.Sprintf("pcoC%d", p.Seed), 9, 0.12, p.Seed+5)
		rms := OPDForScatter(0.5 * sev)
		rmsC := OPDForScatter(1 - math.Exp(-3*sev)) // Fältelung/Kleinwinkelstreuung
		s.Phase = append(s.Phase, func(x, y, lam float64) float64 {
			if !inRegion(x, y) {
				return 0
			}
			return rms*f1.EvalBilinear(x, y) + rmsC*fc.EvalBilinear(x, y)
		})
		s.Amp = append(s.Amp, func(x, y, lam float64) float64 {
			if !inRegion(x, y) {
				return 1
			}
			return math.Max(0.05, math.Min(1, 1-0.35*sev*(1+0.6*f2.EvalBilinear(x, y))))
		})
		m.note("Nachstar (Fibrose): Schweregrad %.2f → Streuanteil fein %.0f %% / grob %.0f %%, OPD-RMS %.3f µm%s", sev, 50*sev, 100*(1-math.Exp(-3*sev)), math.Hypot(rms, rmsC)*1e3, yagNote(p.YAGMm))
	}
}

func yagNote(d float64) string {
	if d > 0 {
		return fmt.Sprintf(", YAG-Kapsulotomie Ø %.1f mm", d)
	}
	return ""
}
