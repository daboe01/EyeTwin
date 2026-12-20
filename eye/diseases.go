package eye

import (
	"fmt"
	"math"
)

// bumpLayer: aus einem Krankheitsbild abgeleitete Punktbefunde auf einer Grenzfläche.
type bumpLayer struct {
	At   string // "tear" (Oberfläche) | "epi" (Epithel unter dem Tränenfilm)
	G    GuttaeCfg
	Name string
}

// Startwerte der Stadien (nicht an Patientendaten kalibriert).
// Fuchs, modifiziertes Krachmer-Stadium: Fläche (konfluenter) Guttae, Dichte, Dickenzunahme, Stroma-Streuung.
var fuchsTable = []struct {
	radiusMm, density, central, dCCT, hazeS float64
	bullae                                  bool
	text                                    string
}{
	{0, 0, 0, 0, 0, false, "keine Guttae"},
	{1.0, 4, 0.8, 5, 0, false, "1–12 zentrale Guttae"},
	{1.5, 40, 0.7, 10, 0, false, "> 12 nicht konfluente Guttae"},
	{1.0, 300, 0.8, 20, 0, false, "konfluent, Ø 1–2 mm"},
	{1.75, 400, 0.7, 35, 0.05, false, "konfluent, Ø 2–5 mm"},
	{3.0, 500, 0.6, 60, 0.10, false, "konfluent, Ø > 5 mm"},
	{3.0, 600, 0.6, 120, 0.30, true, "konfluent, Ø > 5 mm, Stroma-/Epithelödem"},
}

// Keratokonus: Kmax und Ausdünnung am Apex (relativ zur gesunden Pachymetrie), angelehnt an Amsler-Krumeich
// (Stadium 2: dünnste Stelle ≥ 400 µm, Stadium 3: 300–400 µm, Stadium 4: ≈ 200–300 µm).
var kcStageK = []float64{0, 48, 52, 54.5, 57}
var kcThin = [][2]float64{{0, 0}, {48, 60}, {52, 110}, {54.5, 190}, {57, 290}, {62, 380}}

// Oxford-Färbegrad 0–5: punktförmige Epitheldefekte (je Stufe etwa ½ log-Einheit mehr) und
// Unregelmäßigkeit des Tränenfilms.
var oxfordPEE = []float64{0, 0.25, 0.8, 2.5, 8, 25} // pro mm²
var oxfordTearRMS = []float64{0, 0.06, 0.12, 0.2, 0.3, 0.4}

func interpK(k float64, base float64) float64 {
	t := append([][2]float64(nil), kcThin...)
	t[0] = [2]float64{base, 0}
	if k <= t[0][0] {
		return 0
	}
	for i := 1; i < len(t); i++ {
		if k <= t[i][0] {
			f := (k - t[i-1][0]) / (t[i][0] - t[i-1][0])
			return t[i-1][1] + f*(t[i][1]-t[i-1][1])
		}
	}
	return t[len(t)-1][1]
}

// deriveDiseases setzt die gekoppelten Parameter der Krankheitsbilder in die Detailparameter um.
func deriveDiseases(c *Config) []string {
	cc := &c.Cornea
	var notes []string
	// --- Keratokonus: Krümmung ↔ Dicke ---
	kc := &cc.Keratoconus
	if kc.Enable && (kc.Stage > 0 || kc.KmaxD > 0 || kc.MinPachyUm > 0) {
		comp := math.Max(0, math.Min(0.9, kc.EpiCompPct/100))
		K0 := 337.5 / (0.5 * (cc.AntRFlat + cc.AntRSteep))
		kmax := kc.KmaxD
		if kmax <= 0 && kc.Stage > 0 && kc.Stage < len(kcStageK) {
			kmax = kcStageK[kc.Stage]
		}
		sig := math.Max(kc.SigmaMm, 0.3)
		aSurf := kc.AntUm * (1 - comp) * 1e-3 // mm
		if kmax > 0 {
			aSurf = math.Max(0, kmax-K0) * sig * sig / 337.5
			kc.AntUm = 1000 * aSurf / (1 - comp)
		} else {
			kmax = K0 + 337.5*aSurf/(sig*sig)
		}
		thin := interpK(kmax, K0)
		if kc.MinPachyUm > 0 {
			thin = math.Max(0, cc.CCTUm+cc.EpiUm-kc.MinPachyUm)
		}
		// Die Ausdünnung verteilt sich breiter als die vordere Vorwölbung (Rückfläche σ = 2·σ vorn),
		// sonst würde die stark gekrümmte Rückfläche die Brechkraft des Konus fast aufheben.
		if kc.PostSigmaMm <= 0 {
			kc.PostSigmaMm = 2 * sig
		}
		kc.PostUm = 1000*aSurf + thin
		st := ""
		if kc.Stage > 0 {
			st = fmt.Sprintf("Stadium %d, ", kc.Stage)
		}
		notes = append(notes, fmt.Sprintf("Keratokonus gekoppelt: %sKmax %.1f dpt (Basis %.1f dpt), dünnste Stelle ≈ %.0f µm (Ausdünnung %.0f µm) → Vorwölbung Stroma %.0f µm, Rückfläche %.0f µm",
			st, kmax, K0, cc.CCTUm+cc.EpiUm-thin, thin, kc.AntUm, kc.PostUm))
	}
	// --- Fuchs: Guttae ↔ Dicke ---
	if f := cc.Fuchs; f.Enable {
		g := f.Grade
		if g < 0 {
			g = 0
		}
		if g >= len(fuchsTable) {
			g = len(fuchsTable) - 1
		}
		t := fuchsTable[g]
		dCCT, hazeS, bullae := t.dCCT, t.hazeS, t.bullae
		src := "aus dem Stadium"
		if f.MeasuredCCTUm > 0 {
			// gemessene Dicke → Ödem; Trübung und Bullae folgen der Dickenzunahme
			dCCT = f.MeasuredCCTUm - (cc.CCTUm + cc.EpiUm)
			hazeS = math.Max(0, math.Min(0.4, (dCCT-30)/300))
			bullae = dCCT > 90
			src = "gemessen"
		}
		if g > 0 {
			cc.Guttae = GuttaeCfg{Enable: true, Density: t.density, DiamUm: nz(cc.Guttae.DiamUm, 20), HeightUm: nz(cc.Guttae.HeightUm, 5),
				RadiusMm: t.radiusMm, Central: t.central, Seed: f.Seed}
		}
		cc.CCTUm += dCCT
		if hazeS > 0 {
			rms := 0.555 / (2 * math.Pi) * math.Sqrt(-math.Log(1-hazeS))
			if !cc.Haze.Enable || cc.Haze.RMSUm < rms {
				cc.Haze = ScreenCfg{Enable: true, RMSUm: rms, CorrUm: 15, RadiusMm: 4.5, Trans: 1, Seed: f.Seed + 1}
			}
		}
		if bullae {
			cc.extraBumps = append(cc.extraBumps, bumpLayer{At: "tear", Name: "epitheliale Bullae",
				G: GuttaeCfg{Density: 20, DiamUm: 100, HeightUm: 8, RadiusMm: 3.5, Central: 0.5, Seed: f.Seed + 2}})
		}
		n := fmt.Sprintf("Fuchs Stadium %d (%s): Pachymetrie +%.0f µm (%s)", g, t.text, dCCT, src)
		if hazeS > 0 {
			n += fmt.Sprintf(", Stroma-Streuung S=%.2f", hazeS)
		}
		if bullae {
			n += ", epitheliale Bullae"
		}
		notes = append(notes, n)
	}
	// --- Sicca: Oxford-Grad ---
	if s := cc.Sicca; s.Enable {
		g := s.Oxford
		if g < 0 {
			g = 0
		}
		if g > 5 {
			g = 5
		}
		rms := oxfordTearRMS[g]
		if rms > 0 && (!cc.TearBreakup.Enable || cc.TearBreakup.RMSUm < rms) {
			cc.TearBreakup = ScreenCfg{Enable: true, RMSUm: rms, CorrUm: 400, RadiusMm: 5, Trans: 1, Seed: s.Seed}
		}
		if oxfordPEE[g] > 0 {
			cc.extraBumps = append(cc.extraBumps, bumpLayer{At: "epi", Name: "punktförmige Epitheldefekte",
				G: GuttaeCfg{Density: oxfordPEE[g], DiamUm: 60, HeightUm: -3, RadiusMm: 5, Central: 0, Seed: s.Seed + 1}})
		}
		notes = append(notes, fmt.Sprintf("Sicca Oxford-Grad %d: Tränenfilm-Dicken-RMS %.2f µm, %.2g Epitheldefekte/mm²", g, rms, oxfordPEE[g]))
	}
	return notes
}

func nz(v, d float64) float64 {
	if v == 0 {
		return d
	}
	return v
}
