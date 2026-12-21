// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package eye

import "fmt"

// CorneaZ baut das Auge ohne Editor-Karten und liefert die axiale Lage der
// Hornhautvorder- (Tränenfilm) und -rückfläche (Endothel/Kammerwasser) in mm.
func CorneaZ(c Config) (func(x, y float64) (float64, float64), error) {
	c.Cornea.Layers = nil
	c.Cornea.Editor = nil
	m, err := Build(c, BuildOpts{BareEye: true})
	if err != nil {
		return nil, err
	}
	var front, back interface{ Z(x, y float64) float64 }
	for _, s := range m.Sys.Surfaces {
		switch s.Tag {
		case "tear":
			if front == nil {
				front = s
			}
		case "endo":
			back = s
		}
	}
	if front == nil || back == nil {
		return nil, fmt.Errorf("Hornhautflächen im Modell nicht gefunden")
	}
	return func(x, y float64) (float64, float64) { return front.Z(x, y), back.Z(x, y) }, nil
}
