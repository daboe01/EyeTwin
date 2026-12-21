package eye

import "math"

// ZanderCfg: Eingaben des Vorhersagemodells für die Ödemrückbildung nach DMEK bei Fuchs-Dystrophie
// (Zander D, Grewing V, Glatz A, et al. JAMA Ophthalmol. 2021;139(4):423-430, doi:10.1001/jamaophthalmol.2020.6994).
// Alle Werte aus der präoperativen Scheimpflug-Tomographie (Pentacam HR); Rückstreuung standardisiert (SU)
// über 2 mm Durchmesser am Apex, vorne 120 µm, hinten 60 µm.
type ZanderCfg struct {
	Enable            bool    `json:"enable"`
	Measured          bool    `json:"measured"` // Isopachen und Depression gemessen eingeben; sonst aus dem Modell (Fuchs-Ödem)
	ParallelIsopachs  bool    `json:"parallelIsopachs"`
	PostDepressionUm  float64 `json:"postDepressionUm"`  // maximale fokale hintere Depression (Rückflächen-Elevation)
	AntBackscatterSU  float64 `json:"antBackscatterSu"`  // vorne 120 µm
	PostBackscatterSU float64 `json:"postBackscatterSu"` // hinten 60 µm
}

// Koeffizienten aus Table 2. x1 = 1 bei PARALLELEN Isopachen: so ergeben sich die beiden Rechenbeispiele
// der Arbeit (44 µm bzw. 122 µm); die Spalte „Data element“ der Tabelle ist an dieser Stelle missverständlich.
const (
	zanderB0    = -202.45
	zanderPar   = -5.70 // x1: parallele Isopachen (ja = 1)
	zanderDep   = 0.81  // x2: hintere Depression je 10 µm
	zanderCCT   = 3.54  // x3: zentrale Hornhautdicke je 10 µm
	zanderAnt   = 2.58  // x4: Rückstreuung vorn je 100 SU
	zanderPost  = 1.88  // x5: Rückstreuung hinten je 100 SU
	zanderMSE   = 473.0 // mittlerer quadratischer Fehler (Kreuzvalidierung, Ableitungskohorte)
	zanderZ90   = 1.645
	zanderLetPU = 0.066 // ETDRS-Buchstaben Visusgewinn je µm Ödemrückbildung (0,66 je 10 µm)
)

// ZanderPrediction: vorhergesagte Ödemrückbildung (Abnahme der zentralen Dicke, µm) nach DMEK und ein
// genähertes 90-%-Vorhersageintervall. Die Arbeit rechnet das Intervall zusätzlich mit der
// Varianz-Kovarianz-Matrix (eTable 1, Supplement); ohne sie ist es hier etwas zu schmal (±36 µm statt ±37–41 µm
// in den Beispielen der Arbeit).
func ZanderPrediction(z ZanderCfg, cctUm float64) (pred, lo, hi float64) {
	x1 := 0.0
	if z.ParallelIsopachs {
		x1 = 1
	}
	pred = zanderB0 + zanderPar*x1 + zanderDep*z.PostDepressionUm/10 + zanderCCT*cctUm/10 +
		zanderAnt*z.AntBackscatterSU/100 + zanderPost*z.PostBackscatterSU/100
	d := zanderZ90 * math.Sqrt(zanderMSE)
	return pred, pred - d, pred + d
}

// postEdema: Fuchs-Ödem quillt vor allem nach hinten (die Vorderfläche hält Bowman/Epithel). Zentral nimmt die
// Dicke um die volle Ödemdicke zu, peripher nur um einen diffusen Anteil; die Rückfläche wölbt sich zentral in die
// Vorderkammer (fokale hintere Depression in der Rückflächen-Elevation, nicht parallele Isopachen).
type postEdema struct {
	FocalUm float64 // zentrale Mehrdicke gegenüber der Peripherie
	SigmaMm float64
}

// Kalibrierung der Rückflächenform beim Fuchs-Ödem (siehe diseases.go)
const (
	edemaFocalFrac = 0.65 // Anteil der Mehrdicke, der zentral gebündelt ist
	edemaSigmaMm   = 1.5
	// Ab dieser Depression gelten die Isopachen im Modell als nicht parallel (Annahme; in der Arbeit war die
	// Depression bei Augen ohne tomographische Ödemzeichen 0 µm, bei Ödem im Median 18–25 µm)
	edemaNonParallelUm = 5.0
)

// modelDepressionUm: fokale hintere Depression gegen die Bestfit-Sphäre (8 mm), die das Modell für eine
// Ödem-Mehrdicke dCCT erzeugt.
func modelDepressionUm(dCCT float64) float64 {
	if dCCT <= 0 {
		return 0
	}
	return edemaFocalFrac * dCCT * depressionFraction(edemaSigmaMm)
}

// Anteil einer zentralen Gauß-Vorwölbung (σ), der nach Anpassung einer Bestfit-Sphäre über 8 mm Ø (Pentacam)
// als zentrale Depression übrig bleibt.
func depressionFraction(sigma float64) float64 {
	// Kleinste Quadrate g(r) ≈ c0 + c2·r² über die Kreisscheibe r ≤ 4 mm (flächengewichtet)
	var s0, s2, s4, g0, g2 float64
	for i := 0; i < 400; i++ {
		r := 4 * (float64(i) + 0.5) / 400
		w := r
		q := r * r
		g := math.Exp(-q / (2 * sigma * sigma))
		s0 += w
		s2 += w * q
		s4 += w * q * q
		g0 += w * g
		g2 += w * g * q
	}
	det := s0*s4 - s2*s2
	c0 := (g0*s4 - g2*s2) / det
	return 1 - c0
}

// EstimateBackscatterSU schätzt die standardisierte Rückstreuung (vorn 120 µm, hinten 60 µm) aus der zentralen
// Pachymetrie: lineare Anpassung an die Gruppenmediane der Ableitungskohorte bei fortgeschrittener Fuchs-Dystrophie
// (Zander 2021, Table 1: 551/584/622 µm ↔ vorn 1543/1801/2255 SU, hinten 973/1052/1322 SU). Unterhalb von 551 µm
// wird nicht extrapoliert (dort keine Daten).
func EstimateBackscatterSU(cctUm float64) (ant, post float64, src string) {
	x := math.Max(cctUm, 551)
	// Kleinste-Quadrate-Geraden durch die drei Gruppenmediane
	ant = 1517 + 10.08*(x-551)
	post = 943 + 4.97*(x-551)
	if cctUm > 650 {
		src = "aus der Pachymetrie geschätzt, extrapoliert über 622 µm"
	} else {
		src = "aus der Pachymetrie geschätzt (Zander 2021, Tab. 1)"
	}
	return
}
