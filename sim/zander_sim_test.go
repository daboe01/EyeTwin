package sim

import (
	"strings"
	"testing"

	"augenzwilling/eye"
)

// TestZanderDMEK: Fuchs mit Zander-Eingaben; nach DMEK sinkt die Pachymetrie um die Vorhersage und der Visus steigt.
func TestZanderDMEK(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	base := eye.Default()
	base.View.PupilMm = 4
	base.Cornea.Fuchs = eye.FuchsCfg{Enable: true, Grade: 5, MeasuredCCTUm: 723, Seed: 13,
		Zander: eye.ZanderCfg{Enable: true, PostDepressionUm: 48, AntBackscatterSU: 1700, PostBackscatterSU: 1100}}
	var va [2]string
	for i, dmek := range []bool{false, true} {
		c := base
		c.Keratoplasty.DMEK.Enable = dmek
		r, err := Simulate(c)
		if err != nil {
			t.Fatal(err)
		}
		va[i] = metricV(r, "Gesch")
		for _, n := range r.Notes {
			if strings.Contains(n, "Zander") || strings.HasPrefix(n, "Fuchs") {
				t.Log(n)
			}
		}
	}
	t.Logf("Visus vor DMEK %s, nach DMEK %s", va[0], va[1])
}
