// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package eye

import (
	"fmt"
	"math"

	"augenzwilling/optics"
)

// RefractiveCfg: Zustand nach hornhautrefraktiver Chirurgie (LASIK, PRK, SMILE).
// Die Ablation wird aus der korrigierten Refraktion (Brillenebene) nach Munnerlyn oder Q-erhaltend
// berechnet und in die Stroma-Vorderfläche eingeschnitten; das Epithel gleicht einen Teil aus (Remodelling,
// Regression). Komplikationen sind zuschaltbar.
type RefractiveCfg struct {
	Enable     bool    `json:"enable"`
	Type       string  `json:"type"`    // "lasik" | "prk" | "smile"
	SphD       float64 `json:"sphD"`    // korrigierte Sphäre (Brillenebene, dpt)
	CylD       float64 `json:"cylD"`    // korrigierter Zylinder (Minuszylinder, dpt)
	AxisDeg    float64 `json:"axisDeg"` // Achse des Zylinders (°)
	OZMm       float64 `json:"ozMm"`    // optische Zone Ø
	TZMm       float64 `json:"tzMm"`    // Übergangszone (Breite des Rings)
	Profile    string  `json:"profile"` // "" = konventionell (Munnerlyn), "wfo" = wellenfrontoptimiert, "q" = Q-/asphärisch optimiert
	AutoAL     bool    `json:"autoAL"`  // Achsenlänge so, dass das Auge vorher genau so fehlsichtig war, wie korrigiert wurde
	Dx         float64 `json:"dx"`      // Dezentrierung der Ablation (mm)
	Dy         float64 `json:"dy"`
	FlapUm     float64 `json:"flapUm"`     // LASIK: Flapdicke inkl. Epithel; SMILE: Kappendicke
	EpiCompPct float64 `json:"epiCompPct"` // Epithel-Remodelling: Anteil der Ablation, den das Epithel auffüllt
	// Komplikationen
	Striae        string  `json:"striae"` // "" | "micro" | "macro" (Flapfalten, LASIK)
	StriaeAxisDeg float64 `json:"striaeAxisDeg"`
	InterfaceHaze float64 `json:"interfaceHaze"` // Interface-Trübung / DLK Grad 0–4 (LASIK, SMILE)
	HazeGrade     float64 `json:"hazeGrade"`     // subepithelialer Haze nach PRK, Fantes 0–4
	Seed          int64   `json:"seed"`
}

// hazeScatter: Streuanteil S aus einem klinischen Trübungsgrad 0–4 (linear interpoliert).
func hazeScatter(g float64) float64 {
	tab := []float64{0, 0.08, 0.2, 0.45, 0.8}
	if g <= 0 {
		return 0
	}
	if g >= 4 {
		return tab[4]
	}
	i := int(g)
	f := g - float64(i)
	return tab[i]*(1-f) + tab[i+1]*f
}

// conicSag: Pfeilhöhe eines Kegelschnitts mit Scheitelkrümmung c (1/mm) und Asphärizität Q.
func conicSag(r, c, q float64) float64 {
	d := 1 - (1+q)*c*c*r*r
	if d < 0 {
		d = 0
	}
	return c * r * r / (1 + math.Sqrt(d))
}

// ablation liefert die Abtragstiefe t(x,y) in mm (≥ 0) und die zentrale bzw. maximale Tiefe.
func (rc RefractiveCfg) ablation(cc CorneaCfg) (t optics.SagFunc, t0, tmax float64) {
	oz := rc.OZMm
	if oz <= 0 {
		oz = 6.5
	}
	tz := math.Max(0, rc.TZMm)
	rOZ := oz / 2
	c1f, c1s := 1/cc.AntRFlat, 1/cc.AntRSteep
	aAnt := cc.AntAxis * math.Pi / 180
	aCyl := rc.AxisDeg * math.Pi / 180
	q := 0.0 // Munnerlyn: Differenz zweier Sphären
	if rc.Profile == "q" || rc.Profile == "wfo" {
		q = cc.AntQ
	}
	// Krümmungsänderung je Meridian θ (Richtung in der Hornhautebene)
	curv := func(th float64) (c1, c2 float64) {
		ca := math.Cos(th - aAnt)
		c1 = c1f*ca*ca + c1s*(1-ca*ca)
		cs := math.Sin(th - aCyl) // Minuszylinder: volle Wirkung senkrecht zur Achse
		D := rc.SphD + rc.CylD*cs*cs
		Dk := D / (1 - 0.012*D) // Hornhautebene
		c2 = c1 + Dk/376
		return
	}
	g := func(r, th float64) float64 {
		c1, c2 := curv(th)
		return conicSag(r, c2, q) - conicSag(r, c1, q)
	}
	// gemeinsame Konstante: am Rand der OZ ≥ 0 in jedem Meridian, im Zentrum stetig
	C := 0.0
	for k := 0; k < 72; k++ {
		th := float64(k) * math.Pi / 72
		C = math.Max(C, -g(rOZ, th))
	}
	base := 0.0
	if rc.Type == "smile" {
		base = 0.015 // Mindestdicke des Lentikels
	}
	t = func(x, y float64) float64 {
		xd, yd := x-rc.Dx, y-rc.Dy
		r := math.Hypot(xd, yd)
		th := math.Atan2(yd, xd)
		if r <= rOZ {
			return math.Max(0, g(r, th)+C) + base
		}
		if r >= rOZ+tz || tz == 0 {
			return 0
		}
		w := 0.5 * (1 + math.Cos(math.Pi*(r-rOZ)/tz))
		return (math.Max(0, g(rOZ, th)+C) + base) * w
	}
	t0 = t(rc.Dx, rc.Dy)
	for k := 0; k < 72; k++ {
		th := float64(k) * math.Pi / 36
		for _, r := range []float64{0, rOZ * 0.5, rOZ * 0.8, rOZ} {
			tmax = math.Max(tmax, t(rc.Dx+r*math.Cos(th), rc.Dy+r*math.Sin(th)))
		}
	}
	return t, t0, tmax
}

// saKappa: klinisch induzierte sphärische Aberration ΔZ(4,0) bei 6 mm Pupille je dpt sphärischem
// Äquivalent der Korrektur (Modellannahme; Ursache v. a. Biomechanik, Randeffizienzverlust des Lasers,
// Epithel-Remodelling). Myope Korrektur → positive, hyperope → negative SA.
func (rc RefractiveCfg) saKappa() float64 {
	k := 0.09
	switch rc.Profile {
	case "wfo":
		k = 0.045
	case "q":
		k = 0.02
	}
	if rc.Type == "smile" {
		k *= 0.6
	}
	return k
}

// inducedSA: Pfeilhöhenbeitrag (mm) für die induzierte SA: A·ρ⁴,
// ρ = r/r_OZ; außerhalb der OZ über die Übergangszone ausgeblendet.
func (rc RefractiveCfg) inducedSA() (f optics.SagFunc, dz40 float64) {
	oz := rc.OZMm
	if oz <= 0 {
		oz = 6.5
	}
	rOZ := oz / 2
	tz := math.Max(0, rc.TZMm)
	se := rc.SphD + rc.CylD/2
	dz40 = -rc.saKappa() * se // µm bei 6 mm Pupille
	rp := math.Min(3, rOZ)
	// Z40-Koeffizient = (n−1)·A·(rp/rOZ)⁴/(6√5) (A in µm); Vorzeichen: weniger Abtrag peripher → oblat → +SA
	A := dz40 * 6 * math.Sqrt(5) / (0.376 * math.Pow(rp/rOZ, 4)) * 1e-3
	f = func(x, y float64) float64 {
		r := math.Hypot(x-rc.Dx, y-rc.Dy)
		if r <= rOZ {
			rho := r / rOZ
			return A * rho * rho * rho * rho // Zentrum unverändert, Rand der OZ relativ steiler (oblat)
		}
		if tz == 0 || r >= rOZ+tz {
			return 0
		}
		return A * 0.5 * (1 + math.Cos(math.Pi*(r-rOZ)/tz))
	}
	return f, dz40
}

func (rc RefractiveCfg) epiComp() float64 {
	return math.Max(0, math.Min(0.9, rc.EpiCompPct/100))
}

func (rc RefractiveCfg) kind() string {
	switch rc.Type {
	case "prk":
		return "PRK"
	case "smile":
		return "SMILE"
	}
	return "LASIK"
}

// refractiveK: keratometrischer K-Wert nach der Ablation (Ringzone Ø 2,5 mm wie beim IOLMaster),
// Hornhautdicke zentral nach der Ablation (µm).
func refractiveK(cc CorneaCfg) (k, cct float64) {
	rc := cc.Refractive
	r0 := (cc.AntRFlat + cc.AntRSteep) / 2
	if !rc.Enable {
		return 337.5 / r0, cc.CCTUm
	}
	t, _, _ := rc.ablation(cc)
	comp := rc.epiComp()
	sa, _ := rc.inducedSA()
	surf := func(x, y float64) float64 { return t(x, y)*(1-comp) + sa(x, y) }
	const rr = 1.25
	dc := 0.0
	for k := 0; k < 8; k++ {
		th := float64(k) * math.Pi / 4
		dc += 2 * (surf(rr*math.Cos(th), rr*math.Sin(th)) - surf(0, 0)) / (rr * rr)
	}
	dc /= 8
	return 337.5 * (1/r0 + dc), cc.CCTUm - t(0, 0)*(1-comp)*1000
}

// refractiveNotes: Kennzahlen und Warnungen zur Ablation.
func refractiveNotes(cc CorneaCfg) (notes, warns []string) {
	rc := cc.Refractive
	_, t0, tmax := rc.ablation(cc)
	comp := rc.epiComp()
	k0 := 337.5 / ((cc.AntRFlat + cc.AntRSteep) / 2)
	k1, cctPost := refractiveK(cc)
	notes = append(notes, fmt.Sprintf("%s %+.2f / %+.2f × %.0f° (Brillenebene), OZ %.1f mm + ÜZ %.1f mm, %s: Abtrag zentral %.0f µm, maximal %.0f µm; Epithel füllt %.0f%% auf",
		rc.kind(), rc.SphD, rc.CylD, rc.AxisDeg, rc.OZMm, rc.TZMm, map[string]string{"": "konventionell (Munnerlyn)", "wfo": "wellenfrontoptimiert", "q": "Q-optimiert"}[rc.Profile],
		t0*1000, tmax*1000, comp*100))
	notes = append(notes, fmt.Sprintf("%s: K %.2f → %.2f dpt (Ringzone Ø 2,5 mm), Pachymetrie %.0f → %.0f µm", rc.kind(), k0, k1, cc.CCTUm, cctPost))
	var rsb, flap float64
	switch rc.Type {
	case "prk":
		flap = cc.EpiUm
	default:
		flap = rc.FlapUm
	}
	rsb = cc.CCTUm - flap - tmax*1000
	pta := (flap + tmax*1000) / cc.CCTUm * 100
	_, dz := rc.inducedSA()
	notes = append(notes, fmt.Sprintf("%s: induzierte sphärische Aberration ΔZ(4,0) ≈ %+.2f µm bei 6 mm Pupille (Modellannahme %.3f µm/dpt)", rc.kind(), dz, rc.saKappa()))
	notes = append(notes, fmt.Sprintf("%s: Reststromabett %.0f µm, PTA %.0f %%", rc.kind(), rsb, pta))
	if rc.Type != "prk" && (rsb < 250 || pta > 40) {
		warns = append(warns, fmt.Sprintf("%s: Reststromabett %.0f µm / PTA %.0f %% – Ektasierisiko (Grenzen ≈ 250–300 µm bzw. 40 %%)", rc.kind(), rsb, pta))
	}
	return
}
