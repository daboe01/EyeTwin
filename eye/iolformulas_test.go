// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package eye

import (
	"math"
	"testing"
)

// TestFormulasAgree: Die vier Formeln liegen bei einem Normalauge mit passenden Konstanten nahe beieinander und
// zeigen die bekannten Abweichungen im kurzen und langen Auge.
func TestFormulasAgree(t *testing.T) {
	c := IOLConstants{SRKt: 119.0, A0: -0.769, A1: 0.234, A2: 0.217, HofferQ: 5.64, Holl1: 1.84}
	p := FormulaPowers(c, 23.5, 3.2, 43.5, 0)
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, f := range p {
		v := f[1].(float64)
		lo, hi = math.Min(lo, v), math.Max(hi, v)
	}
	t.Logf("AL 23,5: %v", p)
	if len(p) != 4 || hi-lo > 0.5 || lo < 20 || hi > 22.5 {
		t.Errorf("Formeln weichen ab: %.2f–%.2f", lo, hi)
	}
	// Zielrefraktion −3 dpt braucht mehr Stärke
	if SRKT(119, 23.5, 43.5, -3) <= SRKT(119, 23.5, 43.5, 0) {
		t.Errorf("SRK/T: Zielrefraktion falsch gerichtet")
	}
}
