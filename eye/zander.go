// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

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
	edemaFocalFrac = 0.58 // Anteil der Mehrdicke, der zentral gebündelt ist (0,58 × 77 µm × 0,40 ≈ 18 µm Median-Depression)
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
// als zentrale Depression übrig bleibt; Rückfläche als Kugel mit Radius 6,5 mm, Anpassung wie ElevationVsBFS.
func depressionFraction(sigma float64) float64 {
	const R0, n = 6.5, 161
	ys := make([]float64, n)
	z := make([]float64, n)
	for k := range ys {
		y := -4 + 8*float64(k)/float64(n-1)
		ys[k] = y
		z[k] = R0 - math.Sqrt(R0*R0-y*y) + math.Exp(-y*y/(2*sigma*sigma)) // Vorwölbung 1 (nach hinten)
	}
	return -ElevationVsBFS(ys, z)[n/2] / 1000
}

// ElevationVsBFS: Abstand einer Meridian-Kurve z(y) von der bestangepassten Kugel (Radius und Scheitel frei),
// Vorzeichen wie Pentacam: positiv = Fläche liegt vor der Kugel (zum Betrachter), negativ = Depression.
func ElevationVsBFS(ys, z []float64) []float64 {
	best, bestA, bestR := math.Inf(1), 0.0, 0.0
	// Gewicht |y| entspricht der Flächengewichtung einer Kugelanpassung über die ganze 8-mm-Zone
	for R := 4.0; R <= 12.0; R += 0.005 {
		var s, sw float64
		for k, y := range ys {
			w := math.Abs(y)
			s += w * (z[k] - (R - math.Sqrt(R*R-y*y)))
			sw += w
		}
		a := s / sw
		var e float64
		for k, y := range ys {
			d := z[k] - (a + R - math.Sqrt(R*R-y*y))
			e += math.Abs(y) * d * d
		}
		if e < best {
			best, bestA, bestR = e, a, R
		}
	}
	out := make([]float64, len(ys))
	for k, y := range ys {
		out[k] = ((bestA + bestR - math.Sqrt(bestR*bestR-y*y)) - z[k]) * 1000
	}
	return out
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
