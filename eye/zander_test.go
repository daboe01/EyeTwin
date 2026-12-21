// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package eye

import (
	"math"
	"testing"
)

// Rechenbeispiele aus Zander et al., JAMA Ophthalmol 2021 (Ergebnisteil).
func TestZanderExamples(t *testing.T) {
	p1, lo1, hi1 := ZanderPrediction(ZanderCfg{ParallelIsopachs: true, AntBackscatterSU: 1480, PostBackscatterSU: 800}, 560)
	p2, _, _ := ZanderPrediction(ZanderCfg{ParallelIsopachs: false, PostDepressionUm: 48, AntBackscatterSU: 1700, PostBackscatterSU: 1100}, 723)
	t.Logf("Beispiel 1: %.1f µm (%.0f–%.0f), Beispiel 2: %.1f µm", p1, lo1, hi1, p2)
	if math.Abs(p1-44) > 1 || math.Abs(p2-122) > 1 {
		t.Errorf("Beispiele nicht reproduziert: %.1f (44), %.1f (122)", p1, p2)
	}
}
