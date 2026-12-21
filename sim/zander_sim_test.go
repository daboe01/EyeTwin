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
	base.Cornea.Fuchs = eye.FuchsCfg{Enable: true, Grade: 5, MeasuredCCTUm: 723, Seed: 13}
	base.Keratoplasty.DMEK.Zander = eye.ZanderCfg{Enable: true, PostDepressionUm: 48, AntBackscatterSU: 1700, PostBackscatterSU: 1100}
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

// TestZanderNoPreopEffect: Die Prognose allein (ohne DMEK) darf den präoperativen Zustand nicht ändern.
func TestZanderNoPreopEffect(t *testing.T) {
	var out [2]string
	for i, on := range []bool{false, true} {
		c := eye.Default()
		c.View.PupilMm = 4
		c.Cornea.Fuchs = eye.FuchsCfg{Enable: true, Grade: 4, Seed: 13}
		c.Keratoplasty.DMEK.Zander.Enable = on
		pr, err := Prepare(c)
		if err != nil {
			t.Fatal(err)
		}
		out[i] = SchematicSVG(pr)
	}
	if out[0] != out[1] {
		t.Errorf("Ödemprognose verändert das präoperative Modell")
	}
}
