package sim

import (
	"testing"

	"augenzwilling/eye"
)

// TestPostLASIKFormulaError: Nach myoper LASIK unterschätzen die Formeln mit keratometrischem K die IOL-Stärke
// (hypermetrope Überraschung), SRK/T am stärksten (K steuert auch die ELP), Haigis am wenigsten (ELP ohne K).
// Raytracing kennt Vorder- und Rückfläche. „Wahrheit“ ist hier das Modell selbst: gezeigt wird der Mechanismus.
func TestPostLASIKFormulaError(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	k := eye.IOLConstants{SRKt: 119.0, A0: -0.769, A1: 0.234, A2: 0.217, HofferQ: 5.64, Holl1: 1.84}
	errs := func(lasik float64) map[string]float64 {
		c := eye.Default()
		c.Eye.AxialLength = 26.2
		if lasik != 0 {
			p1 := 0.376 / c.Cornea.AntRFlat * 1000
			r := 0.376 / (p1 - lasik) * 1000
			c.Cornea.AntRFlat, c.Cornea.AntRSteep, c.Cornea.AntQ = r, r, 0.6
			c.Cornea.CCTUm -= 12 * lasik
		}
		c.Lens.Type = "iol"
		c.Lens.IOL.Const = k
		c.Lens.IOL.HaigisPos = true
		p, err := SolveIOL(c)
		if err != nil {
			t.Fatal(err)
		}
		al, acd, kk := eye.PreopBiometry(c)
		out := map[string]float64{}
		for _, f := range eye.FormulaPowers(k, al, acd, kk, 0) {
			out[f[0].(string)] = f[1].(float64) - p
		}
		return out
	}
	pre, post := errs(0), errs(5.6)
	for _, n := range []string{"SRK/T", "Haigis", "Hoffer Q", "Holladay 1"} {
		t.Logf("%-10s Formel − Raytracing: ohne LASIK %+.2f, nach LASIK (5,6 dpt) %+.2f dpt", n, pre[n], post[n])
		if pre[n] < -0.5 || pre[n] > 0.5 || post[n]-pre[n] > -0.7 {
			t.Errorf("%s: post-LASIK-Fehler nicht wie erwartet", n)
		}
	}
	if !(post["SRK/T"] < post["Haigis"]) {
		t.Errorf("SRK/T sollte stärker unterschätzen als Haigis")
	}
}
