// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"testing"

	"augenzwilling/eye"
)

// TestKPLCombined: Verfahren sind kombinierbar (DSAEK/DMEK nach PKP), "type" bleibt als Altformat lesbar.
func TestKPLCombined(t *testing.T) {
	type cs struct {
		name string
		f    func(k *eye.KPCfg)
	}
	cases := []cs{
		{"keine", func(k *eye.KPCfg) {}},
		{"PKP", func(k *eye.KPCfg) { k.PK.Enable = true }},
		{"DSAEK", func(k *eye.KPCfg) { k.DSAEK.Enable = true }},
		{"Altformat type=dsaek", func(k *eye.KPCfg) { k.Type = "dsaek" }},
		{"PKP + DSAEK", func(k *eye.KPCfg) { k.PK.Enable = true; k.DSAEK.Enable = true }},
		{"PKP + DMEK", func(k *eye.KPCfg) { k.PK.Enable = true; k.DMEK.Enable = true }},
	}
	thick := map[string]float64{}
	for _, c0 := range cases {
		c := eye.Default()
		c.View.PupilMm = 4
		c0.f(&c.Keratoplasty)
		pr, err := Prepare(c)
		if err != nil {
			t.Fatalf("%s: %v", c0.name, err)
		}
		var zt, ze float64
		hasIf := false
		for _, s := range pr.Model.Sys.Surfaces {
			switch s.Tag {
			case "tear":
				zt = s.Z(0, 0)
			case "endo":
				ze = s.Z(0, 0)
			case "dsaekif":
				hasIf = true
			}
		}
		thick[c0.name] = (ze - zt) * 1000
		svg := SchematicSVG(pr)
		t.Logf("%-22s zentrale Dicke %.0f µm, Interface %v, Lentikel im Schnittbild %v", c0.name, thick[c0.name], hasIf, contains(svg, "DSAEK-Lentikel"))
	}
	if d := thick["PKP + DSAEK"] - thick["PKP"]; d < 80 || d > 120 {
		t.Errorf("DSAEK nach PKP sollte das Lentikel (100 µm) addieren, Differenz %.0f µm", d)
	}
	if thick["Altformat type=dsaek"] != thick["DSAEK"] {
		t.Errorf("Altformat weicht ab")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
