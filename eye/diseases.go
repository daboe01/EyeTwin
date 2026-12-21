// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package eye

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"augenzwilling/optics"
)

// bumpLayer: aus einem Krankheitsbild abgeleitete Punktbefunde auf einer Grenzfläche.
type bumpLayer struct {
	At   string // "tear" (Oberfläche) | "epi" (Epithel unter dem Tränenfilm)
	G    GuttaeCfg
	Pts  [][4]float64 // falls gesetzt: Punktliste {x, y, Ø mm, Höhe mm} statt Zufallsverteilung aus G
	Name string
}

// roughZone: rauer Oberflächenbereich (konfluente Epitheldefekte), Höhen-RMS in µm, fleckig bedeckt.
type roughZone struct {
	RadiusMm, RMSUm, CorrUm, Coverage float64
	RMS2Um, Corr2Um                   float64 // zweite, gröbere Komponente (Unregelmäßigkeit → HOA)
	Seed                              int64
	PatchSeed                         int64   // Lage der betroffenen Areale (0 = Seed+1)
	PatchCorrMm                       float64 // Größe der Areale (0 = 0,4 mm)
	Name                              string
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

// Oxford-Färbegrad 0–5: Zahl der punktförmigen Epitheldefekte auf der Hornhaut (je Stufe etwa
// ½ log-Einheit mehr). Grad I–IV vorwiegend unten/peripher mit Aussparung des Zentrums,
// Grad V auch zentral, dort teils konfluent (raue Oberfläche).
var oxfordDots = []int{0, 10, 32, 100, 316, 1000}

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
			thin = math.Max(0, cc.CCTUm-kc.MinPachyUm)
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
			st, kmax, K0, cc.CCTUm-thin, thin, kc.AntUm, kc.PostUm))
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
		dCCT := t.dCCT
		src := "aus dem Stadium"
		if f.MeasuredCCTUm > 0 {
			dCCT = f.MeasuredCCTUm - cc.CCTUm // Pachymetrie inkl. Epithel, wie im Modell
			src = fmt.Sprintf("gemessen %.0f µm", f.MeasuredCCTUm)
		}
		if g > 0 {
			cc.Guttae = GuttaeCfg{Enable: true, Density: t.density, DiamUm: nz(cc.Guttae.DiamUm, 20), HeightUm: nz(cc.Guttae.HeightUm, 5),
				RadiusMm: t.radiusMm, Central: t.central, Seed: f.Seed}
		}
		preCCT := cc.CCTUm + dCCT
		dmek := c.Keratoplasty.DMEK.Enable || c.Keratoplasty.Type == "dmek"

		// Präoperativer Scheimpflug-Befund (Zustand): gemessen oder aus Stadium/Pachymetrie plausibel belegt.
		frac := depressionFraction(edemaSigmaMm)
		focalPre, howFocal := 0.0, "58 % der Mehrdicke zentral gebündelt"
		if dCCT > 0 {
			focalPre = edemaFocalFrac * dCCT
			if f.PostDepressionUm > 0 {
				focalPre = math.Min(dCCT, f.PostDepressionUm/frac)
				howFocal = fmt.Sprintf("aus gemessener Depression %.0f µm", f.PostDepressionUm)
			}
		}
		dep, depSrc := focalPre*frac, "Modell"
		if f.PostDepressionUm > 0 {
			dep, depSrc = f.PostDepressionUm, "gemessen"
		}
		parallel, isoSrc := dep < edemaNonParallelUm, "Modell"
		switch f.Isopachs {
		case "parallel":
			parallel, isoSrc = true, "gemessen"
		case "nonparallel":
			parallel, isoSrc = false, "gemessen"
		}
		antSU, postSU, bsSrc := EstimateBackscatterSU(preCCT)
		if f.AntBackscatterSU > 0 {
			antSU = f.AntBackscatterSU
		}
		if f.PostBackscatterSU > 0 {
			postSU = f.PostBackscatterSU
		}
		if f.AntBackscatterSU > 0 && f.PostBackscatterSU > 0 {
			bsSrc = "gemessen"
		} else if f.AntBackscatterSU > 0 || f.PostBackscatterSU > 0 {
			bsSrc = "teils gemessen, sonst " + bsSrc
		}
		notes = append(notes, fmt.Sprintf("Fuchs präop. Scheimpflug: Pachymetrie %.0f µm, fokale hintere Depression %.0f µm (%s), Isopachen %s (%s), Rückstreuung vorn/hinten %.0f/%.0f SU (%s)",
			preCCT, dep, depSrc, map[bool]string{true: "parallel", false: "nicht parallel"}[parallel], isoSrc, antSU, postSU, bsSrc))

		// Ödemrückbildung nach DMEK: immer nach Zander et al. 2021 aus dem präoperativen Befund. Ohne DMEK nur als
		// Vorhersage ausgegeben; der präoperative Zustand bleibt unverändert.
		z := ZanderCfg{ParallelIsopachs: parallel, PostDepressionUm: dep, AntBackscatterSU: antSU, PostBackscatterSU: postSU}
		pred, lo, hi := ZanderPrediction(z, preCCT)
		zNote := fmt.Sprintf("Ödemrückbildung nach DMEK (Zander 2021): vorhergesagt %.0f µm (90-%%-Vorhersageintervall ≈ %.0f–%.0f µm); erwarteter Visusgewinn ≈ %.0f ETDRS-Buchstaben",
			pred, lo, hi, zanderLetPU*math.Max(0, pred))
		if dmek {
			dCCT -= math.Max(0, pred)
			zNote += fmt.Sprintf(" → simuliert nach DMEK: Pachymetrie %.0f µm", cc.CCTUm+dCCT)
			src = "präop. " + src + ", nach DMEK"
		} else {
			zNote += " (simuliert wird der präoperative Zustand; mit DMEK im Reiter KPL der Zustand danach)"
		}
		if zNote != "" {
			notes = append(notes, zNote)
		}
		cc.CCTUm += dCCT
		// Rückflächenform: zentrale Vorwölbung nach hinten (σ 1,5 mm). Präoperativ wie oben; nach DMEK normalisiert
		// sich die Form (in der Arbeit hatten danach 87–94 % keine tomographischen Ödemzeichen) → Standardanteil.
		focal := focalPre
		if dmek {
			focal, howFocal = edemaFocalFrac*math.Max(0, dCCT), "nach DMEK, Standardanteil"
		}
		if dCCT > 0 && focal > 0 {
			cc.postEdema = postEdema{FocalUm: focal, SigmaMm: edemaSigmaMm}
			notes = append(notes, fmt.Sprintf("Fuchs-Ödem Rückfläche: zentrale Vorwölbung in die Vorderkammer %.0f µm (σ %.1f mm, %s), peripher +%.0f µm; Depression gegen Bestfit-Sphäre 8 mm ≈ %.0f µm",
				focal, edemaSigmaMm, howFocal, dCCT-focal, focal*frac))
		}
		// Ödemfolgen wachsen stetig mit der Dickenzunahme:
		//   Stroma: Streuung S = 0,4·(1 − exp(−Δd/150 µm))
		//   Epithel: Mikrozysten ab ≈ 40 µm, Bullae ab ≈ 100 µm Zunahme (weich einsetzend)
		dd := math.Max(0, dCCT)
		hazeS := 0.4 * (1 - math.Exp(-dd/150))
		cyst := 60 * smooth(40, 160, dd)
		bul := 20 * smooth(100, 220, dd)
		if hazeS > 0.005 {
			rms := 0.555 / (2 * math.Pi) * math.Sqrt(-math.Log(1-hazeS))
			if !cc.Haze.Enable || cc.Haze.RMSUm < rms {
				cc.Haze = ScreenCfg{Enable: true, RMSUm: rms, CorrUm: 15, RadiusMm: 4.5, Trans: 1, Seed: f.Seed + 1}
			}
		}
		if cyst > 0.5 {
			cc.extraBumps = append(cc.extraBumps, bumpLayer{At: "cyst", Name: "epitheliale Mikrozysten (Ödem)",
				G: GuttaeCfg{Density: cyst, DiamUm: 25, HeightUm: 10, RadiusMm: 4, Central: 0.5, Seed: f.Seed + 3}})
		}
		if bul > 0.3 {
			cc.extraBumps = append(cc.extraBumps, bumpLayer{At: "tear", Name: "epitheliale Bullae",
				G: GuttaeCfg{Density: bul, DiamUm: 100, HeightUm: 8, RadiusMm: 3.5, Central: 0.5, Seed: f.Seed + 2}})
		}
		n := fmt.Sprintf("Fuchs Stadium %d (%s): Pachymetrie %+.0f µm (%s) → Stroma-Streuung S=%.2f", g, t.text, dCCT, src, hazeS)
		if cyst > 0.5 {
			n += fmt.Sprintf(", Mikrozysten %.0f/mm²", cyst)
		}
		if bul > 0.3 {
			n += fmt.Sprintf(", Bullae %.0f/mm²", bul)
		}
		notes = append(notes, n)
	}
	// --- Fehlender Tränenfilm: der Tränenfilm glättet die raue Epitheloberfläche (Zellgrenzen, Mikrovilli).
	// Unter ~2 µm Dicke liegt sie zunehmend frei. Startwerte (Annahme, nicht kalibriert): fein 0,5 µm RMS auf
	// Zellgröße (30 µm), grob 0,3 µm auf 0,3 mm. Unter einer formstabilen Linse füllt die Tränenlinse die
	// Unebenheiten aus (Brechzahlsprung 0).
	if f := 1 - cc.TearUm/2; f > 0.01 {
		f = math.Min(1, f)
		cc.roughZones = append(cc.roughZones, roughZone{RadiusMm: 6, RMSUm: 0.5 * f, CorrUm: 30, RMS2Um: 0.3 * f, Corr2Um: 300,
			Coverage: 0.99, Seed: 811, Name: fmt.Sprintf("freiliegendes Epithel (Tränenfilm %.1f µm)", cc.TearUm)})
		notes = append(notes, fmt.Sprintf("Tränenfilm %.1f µm: die raue Epitheloberfläche liegt zu %.0f %% frei (Startwerte: fein 0,5 µm RMS auf 30 µm, grob 0,3 µm auf 0,3 mm)", cc.TearUm, 100*f))
	}
	// --- Sicca: Epitheldefekte (Oxford) und Tränenfilmstabilität getrennt ---
	if sc := cc.Sicca; sc.Enable {
		g := sc.Oxford
		if g < 0 {
			g = 0
		}
		if g > 5 {
			g = 5
		}
		if n := oxfordDots[g]; n > 0 {
			cc.extraBumps = append(cc.extraBumps, bumpLayer{At: "tear", Name: "punktförmige Epitheldefekte (Oxford)",
				Pts: peePoints(n, g == 5, sc.Seed)})
		}
		if g == 5 {
			cc.roughZones = append(cc.roughZones, roughZone{RadiusMm: 2.0, RMSUm: 0.3, CorrUm: 40, RMS2Um: 0.3, Corr2Um: 200, Coverage: 0.7, Seed: sc.Seed + 3,
				Name: "konfluente zentrale Epitheldefekte"})
		}
		// Tränenfilm: glatt bis zur Aufrisszeit, danach dünnt er unregelmäßig aus und reißt in trockenen Arealen auf,
		// die mit der Zeit wachsen (Anteil 0,85·(1 − e^(−Δt/4 s)), Startwert). Dort liegt die raue Epitheloberfläche frei
		// (wie bei fehlendem Tränenfilm). Jeder Lidschlag ergibt ein anderes Muster: Lidschlag-Nr. 0 = bei jeder
		// Simulation neu (zufällig), sonst reproduzierbar.
		rms, dry := 0.0, 0.0
		blink := sc.Blink
		if sc.TBUTs > 0 && sc.BlinkS > sc.TBUTs {
			dt := sc.BlinkS - sc.TBUTs
			rms = math.Min(0.5, 0.06*dt)
			dry = 0.85 * (1 - math.Exp(-dt/4))
			if blink == 0 {
				blink = 1 + time.Now().UnixNano()%999983
			}
		}
		if rms > 0 && (!cc.TearBreakup.Enable || cc.TearBreakup.RMSUm < rms) {
			cc.TearBreakup = ScreenCfg{Enable: true, RMSUm: rms, CorrUm: 400, RadiusMm: 5, Trans: 1, Seed: sc.Seed + 7919*blink}
		}
		if dry > 0.02 {
			cc.roughZones = append(cc.roughZones, roughZone{RadiusMm: 5.5, RMSUm: 0.5, CorrUm: 30, RMS2Um: 0.3, Corr2Um: 300,
				Coverage: dry, Seed: 811, PatchSeed: sc.Seed + 104729*blink, PatchCorrMm: 0.7, Name: "Tränenfilmaufriss (trockene Areale)"})
		}
		t := fmt.Sprintf("Sicca: Oxford-Grad %d (%d Epitheldefekte", g, oxfordDots[g])
		if g == 5 {
			t += ", zentral konfluent"
		} else if g > 0 {
			t += ", Zentrum weitgehend ausgespart"
		}
		t += fmt.Sprintf("); Tränenfilm: Aufrisszeit %.0f s, %.0f s nach Lidschlag → Dicken-RMS %.2f µm, trockene Areale ≈ %.0f %%", sc.TBUTs, sc.BlinkS, rms, 100*dry)
		if dry > 0.02 {
			t += fmt.Sprintf(" (Lidschlag Nr. %d", blink)
			if sc.Blink == 0 {
				t += ", zufällig – zum Festhalten eintragen"
			}
			t += ")"
		}
		notes = append(notes, t)
	}
	return notes
}

func nz(v, d float64) float64 {
	if v == 0 {
		return d
	}
	return v
}

// peePoints verteilt n punktförmige Epitheldefekte (Ø 40–80 µm, Vertiefung der Oberfläche um
// 0,5–1,5 µm) auf der Hornhaut (r ≤ 5,5 mm). Ohne Zentrum: Häufung unten und peripher.
func peePoints(n int, center bool, seed int64) [][4]float64 {
	rng := rand.New(rand.NewSource(seed + 100))
	R := 5.5
	pts := make([][4]float64, 0, n)
	for len(pts) < n {
		x, y := (2*rng.Float64()-1)*R, (2*rng.Float64()-1)*R
		r := math.Hypot(x, y)
		if r > R {
			continue
		}
		w := 1.0
		if !center {
			w = (0.1 + 0.9*smooth(1.5, 3.5, r)) * (0.6 + 0.4*(-y/R+1)/2*2)
		}
		if rng.Float64()*1.4 > w {
			continue
		}
		d := (40 + 40*rng.Float64()) * 1e-3
		h := -(0.5 + rng.Float64()) * 1e-3
		pts = append(pts, [4]float64{x, y, d, h})
	}
	return pts
}

// --- Map-Dot-Fingerprint-Dystrophie ---------------------------------------------------------

type ebmdPatch struct{ x, y, r float64 }

var ebmdTable = []struct {
	patches                       int
	mapRMS, cystDens, fpAmp, fpPd float64
	text                          string
}{
	{0, 0, 0, 0, 0, "keine"},
	{2, 0.3, 20, 0.5, 120, "leicht"},
	{3, 0.6, 60, 1.0, 110, "mäßig"},
	{4, 1.0, 150, 1.5, 100, "schwer"},
}

// addEBMD legt die drei Komponenten der Map-Dot-Fingerprint-Dystrophie in fleckigen Arealen an:
//
//	Maps: unregelmäßige Epitheloberfläche (Höhen-RMS, Korrelationslänge 300 µm) und leichte Trübung,
//	Dots: intraepitheliale Mikrozysten (Flüssigkeit, n ≈ 1,336 im Epithel n ≈ 1,40),
//	Fingerprints: gekrümmte, parallele Leisten der Oberfläche (Periode ≈ 100–120 µm).
func addEBMD(m *Model, cc CorneaCfg, sTear, sEpi *optics.Surface, dnS float64) {
	e := cc.EBMD
	if !e.Enable {
		return
	}
	g := e.Grade
	if g < 1 {
		return
	}
	if g > 3 {
		g = 3
	}
	t := ebmdTable[g]
	rng := rand.New(rand.NewSource(e.Seed + 500))
	var ps []ebmdPatch
	if e.Central {
		ps = append(ps, ebmdPatch{0.2 * (rng.Float64() - 0.5), 0.2 * (rng.Float64() - 0.5), 1.2})
	}
	for len(ps) < t.patches {
		a, r := 2*math.Pi*rng.Float64(), 1.8+1.5*rng.Float64()
		ps = append(ps, ebmdPatch{r * math.Cos(a), r * math.Sin(a), 0.8 + 0.7*rng.Float64()})
	}
	// fleckige Maske mit unregelmäßigem Rand
	edge := cachedField(fmt.Sprintf("ebmdE%d", e.Seed), 12, 0.5, e.Seed+501)
	mask := func(x, y float64) float64 {
		w := 0.0
		for _, p := range ps {
			d := math.Hypot(x-p.x, y-p.y) / p.r
			d += 0.25 * edge.EvalBilinear(x, y)
			w = math.Max(w, 1-smooth(0.8, 1.1, d))
		}
		return w
	}
	um := 1e-3
	// Maps
	st := e.State * 7919
	mapF := cachedField(fmt.Sprintf("ebmdM%d_%d", e.Seed, e.State), 12, 0.3, e.Seed+502+st)
	// mm-Unebenheit (Epithelverdickung über den Arealen, Korrelation 2 mm): über kleiner Pupille v. a.
	// Sphäre/Zylinder (schwankende Refraktion), mit größerer Pupille zunehmend irreguläre HOA
	broadF := cachedField(fmt.Sprintf("ebmdB2_%d_%d", e.Seed, e.State), 12, 2.0, e.Seed+504+st)
	haze := cachedField(fmt.Sprintf("ebmdH%d", e.Seed), 12, 0.015, e.Seed+503)
	aMap := t.mapRMS * um
	aHaze := OPDForScatter(0.05 * float64(g))
	// Fingerprints: konzentrische Leisten um je einen Punkt außerhalb des Areals → gekrümmte Linien
	type fp struct{ cx, cy float64 }
	var fps []fp
	for _, p := range ps {
		a := 2 * math.Pi * rng.Float64()
		fps = append(fps, fp{p.x + 2.5*p.r*math.Cos(a), p.y + 2.5*p.r*math.Sin(a)})
	}
	aFP := t.fpAmp * um
	// Fingerprint-Leisten (Periode ~0,1 mm) werden vom Tränenfilm an der Luftgrenze in Bruchteilen
	// einer Sekunde eingeebnet (τ ≈ 3μL⁴/(σh³) ≈ 0,01 s); optisch wirken sie nur an der Grenze
	// Epithel/Tränenfilm (Δn ≈ 0,04) – auch unter einer formstabilen Kontaktlinse.
	dnFP := cc.NEpi - 1.336
	fpJit := cachedField(fmt.Sprintf("ebmdJ%d", e.Seed), 12, 0.25, e.Seed+505)
	pd := t.fpPd * um
	sTear.Phase = append(sTear.Phase, func(x, y, lam float64) float64 {
		w := mask(x, y)
		if w <= 0 {
			return 0
		}
		// nächstgelegenes Areal bestimmt die Leistenrichtung
		best, bd := 0, math.Inf(1)
		for i, p := range ps {
			if d := math.Hypot(x-p.x, y-p.y) / p.r; d < bd {
				best, bd = i, d
			}
		}
		// schmale Leisten (≈ 15 µm) mit unregelmäßigem Abstand statt eines Sinusgitters:
		// kein kohärentes Beugungsgitter (Geisterbilder), sondern ein schwacher Streuschleier
		rr := math.Hypot(x-fps[best].cx, y-fps[best].cy) + 0.8*pd*fpJit.EvalBilinear(x, y)
		u := (rr/pd - math.Round(rr/pd)) * pd
		h := aFP * math.Exp(-sq(u/(7.5*um)))
		return w * (dnFP*h + aHaze*haze.EvalBilinear(x, y))
	})
	// Maps: unregelmäßige Epitheloberfläche als echte Flächenform (geraytract) → unregelmäßiger
	// Astigmatismus und schwankende Refraktion; Tränenfilm und Epitheloberfläche folgen gemeinsam.
	// Der Tränenfilm (einige µm) ebnet kurzwellige Unebenheiten ein: Kapillarnivellierung mit
	// τ ≈ 3μL⁴/(σh³) ≈ 1 s für L ≈ 0,15 mm, aber > 1 min für L ≈ 0,5 mm. Die feine Komponente
	// (Korrelation 0,3 mm) bleibt daher überwiegend an der Epithelgrenze (Δn Epithel/Tränenfilm ≈ 0,04,
	// optisch schwach), an der Luftgrenze nur zu einem Viertel; die mm-Unebenheit folgt voll.
	aBroad := 2 * aMap
	const tearPass = 0.25
	// Höhenänderung läuft über ~1 mm aus (Epithel glättet), nicht an der scharfen Arealgrenze
	soft := func(x, y float64) float64 {
		w := 0.0
		for _, p := range ps {
			d := math.Hypot(x-p.x, y-p.y) / p.r
			w = math.Max(w, 1-smooth(0.3, 0.3+1.0/p.r+0.4, d))
		}
		return w
	}
	surfEpi := func(x, y float64) float64 {
		w := soft(x, y)
		if w <= 0 {
			return 0
		}
		return -w * (aMap*mapF.EvalBilinear(x, y) + aBroad*broadF.EvalBilinear(x, y))
	}
	surfTear := func(x, y float64) float64 {
		w := soft(x, y)
		if w <= 0 {
			return 0
		}
		return -w * (tearPass*aMap*mapF.EvalBilinear(x, y) + aBroad*broadF.EvalBilinear(x, y))
	}
	addExtra(sTear, surfTear)
	addExtra(sEpi, surfEpi)
	// Dots: Mikrozysten im Epithel
	var pts [][4]float64
	for _, p := range ps {
		n := int(t.cystDens * math.Pi * p.r * p.r)
		for k := 0; k < n; k++ {
			a, r := 2*math.Pi*rng.Float64(), p.r*math.Sqrt(rng.Float64())
			pts = append(pts, [4]float64{p.x + r*math.Cos(a), p.y + r*math.Sin(a), (20 + 30*rng.Float64()) * um, (5 + 10*rng.Float64()) * um})
		}
	}
	if len(pts) > 0 {
		b := optics.NewBumpsFrom(pts)
		dnC := 1.336 - cc.NEpi
		sEpi.Phase = append(sEpi.Phase, func(x, y, lam float64) float64 { return dnC * b.Height(x, y) })
	}
	cen := "Zentrum frei"
	if e.Central {
		cen = "Zentrum betroffen"
	}
	m.note("Map-Dot-Fingerprint-Dystrophie %s (%s, Zustand %d): %d Areale; Maps %.1f µm RMS fein (0,3 mm, vom Tränenfilm zu ¾ eingeebnet) + doppelt grob (2 mm), %d Mikrozysten, Fingerprint-Leisten %.1f µm (Abstand ≈ %.0f µm, an der Grenze Epithel/Tränenfilm)",
		t.text, cen, e.State, len(ps), t.mapRMS, len(pts), t.fpAmp, t.fpPd)
}
