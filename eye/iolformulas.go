// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package eye

import "math"

// Klassische IOL-Formeln zum Vergleich mit der raygetracten Stärke. Alle liefern die IOL-Stärke (dpt) für eine
// Zielrefraktion ref (dpt, Brillenebene mit 12 mm HSA). al Achsenlänge (mm, optisch), k mittlere Keratometrie (dpt,
// Index 1,3375), acd Vorderkammertiefe Epithel bis Linse (mm, nur Haigis/Hoffer Q).

// IOLConstants: Formelkonstanten einer Linse (z. B. aus IOLCon/ULIB).
type IOLConstants struct {
	Source  string  `json:"source"` // z. B. "IOLCon optimized" / "nominal"
	SRKt    float64 `json:"srkt"`   // A-Konstante SRK/T
	A0      float64 `json:"a0"`     // Haigis
	A1      float64 `json:"a1"`
	A2      float64 `json:"a2"`
	HofferQ float64 `json:"hofferQ"` // pACD
	Holl1   float64 `json:"holladay1"`
}

// SRKT nach Retzlaff, Sanders & Kraff (1990, mit Korrekturen).
func SRKT(A, al, k, ref float64) float64 {
	const na, ncm1, v = 1.336, 0.333, 12.0
	r := 337.5 / k
	lcor := al
	if al > 24.2 {
		lcor = -3.446 + 1.716*al - 0.0237*al*al
	}
	cw := -5.40948 + 0.58412*lcor + 0.098*k
	h := r - math.Sqrt(math.Max(0, r*r-cw*cw/4))
	acdConst := 0.62467*A - 68.747
	c := h + acdConst - 3.336
	lopt := al + 0.65696 - 0.02029*al
	num := 1000 * na * (na*r - ncm1*lopt - 0.001*ref*(v*(na*r-ncm1*lopt)+lopt*r))
	den := (lopt - c) * (na*r - ncm1*c - 0.001*ref*(v*(na*r-ncm1*c)+c*r))
	return num / den
}

// HaigisELP: effektive Linsenposition d = a0 + a1·ACD + a2·AL (mm).
func HaigisELP(a0, a1, a2, acd, al float64) float64 { return a0 + a1*acd + a2*al }

// Haigis (1991): dünne Linsen, Hornhautindex 1,3315, HSA 12 mm.
func Haigis(a0, a1, a2, al, acd, k, ref float64) float64 {
	const n, nc, dx = 1.336, 1.3315, 0.012
	r := 337.5 / k / 1000 // m
	dc := (nc - 1) / r
	z := dc + ref/(1-ref*dx)
	d := HaigisELP(a0, a1, a2, acd, al) / 1000
	L := al / 1000
	return n/(L-d) - n/(n/z-d)
}

// HofferQ nach Hoffer (1993, mit Korrekturen).
func HofferQ(pacd, al, k, ref float64) float64 {
	a := math.Max(18.5, math.Min(31, al))
	m, g := 1.0, 28.0
	if a > 23 {
		m, g = -1, 23.5
	}
	tand := func(deg float64) float64 { return math.Tan(deg * math.Pi / 180) }
	tk := tand(k)
	acd := pacd + 0.3*(a-23.5) + tk*tk + 0.1*m*(23.5-a)*(23.5-a)*tand(0.1*(g-a)*(g-a)) - 0.99166
	r0 := ref / (1 - 0.012*ref)
	return 1336/(al-acd-0.05) - 1.336/(1.336/(k+r0)-(acd+0.05)/1000)
}

// Holladay1 nach Holladay et al. (1988).
func Holladay1(sf, al, k, ref float64) float64 {
	const na, nc1, v = 1.336, 0.3333, 12.0
	r := 337.5 / k
	ag := math.Min(13.5, 12.5*al/23.45)
	rag := math.Max(r, 7)
	acd := 0.56 + rag - math.Sqrt(math.Max(0, rag*rag-ag*ag/4))
	alm := al + 0.2
	c := acd + sf
	num := 1000 * na * (na*r - nc1*alm - 0.001*ref*(v*(na*r-nc1*alm)+alm*r))
	den := (alm - c) * (na*r - nc1*c - 0.001*ref*(v*(na*r-nc1*c)+c*r))
	return num / den
}

// FormulaPowers: alle Formeln mit vorhandenen Konstanten (Name → Stärke).
func FormulaPowers(c IOLConstants, al, acd, k, ref float64) [][2]interface{} {
	var out [][2]interface{}
	if c.SRKt > 0 {
		out = append(out, [2]interface{}{"SRK/T", SRKT(c.SRKt, al, k, ref)})
	}
	if c.A0 != 0 || c.A1 != 0 || c.A2 != 0 {
		a1, a2 := c.A1, c.A2
		if a1 == 0 && a2 == 0 {
			a1, a2 = 0.4, 0.1
		}
		out = append(out, [2]interface{}{"Haigis", Haigis(c.A0, a1, a2, al, acd, k, ref)})
	}
	if c.HofferQ > 0 {
		out = append(out, [2]interface{}{"Hoffer Q", HofferQ(c.HofferQ, al, k, ref)})
	}
	if c.Holl1 != 0 {
		out = append(out, [2]interface{}{"Holladay 1", Holladay1(c.Holl1, al, k, ref)})
	}
	return out
}
