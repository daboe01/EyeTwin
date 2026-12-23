// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package eye

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"
	"sort"
	"strings"

	"augenzwilling/optics"
)

// LayerMap ist eine frei gemalte (oder importierte) Karte einer Hornhautschicht.
//
// Schichten (Layer):
//
//	"surface" – Oberfläche (Luft/Tränenfilm)
//	"epi"     – Epithel (Vorderfläche Tränenfilm/Epithel, Dicke = Epithel)
//	"stroma"  – Bowman/Stroma (Vorderfläche, Volumen, Dicke = Stroma)
//	"back"    – Rückfläche (Descemet/Endothel/Kammerwasser, bewegt sich als Lamelle)
//
// Größen (Kind):
//
//	"height"     – Verschiebung der Grenzfläche in µm, positiv = nach vorn (zum Betrachter)
//	"thickness"  – Dickenänderung der Schicht in µm; alle dahinterliegenden Flächen verschieben sich
//	"scatter"    – Streuanteil S (0..1) eines feinkörnigen Phasenschirms (Korrelationslänge CorrUm)
//	"absorption" – Lichtverlust A (0..1), Transmission = 1 - A
//	"opd"        – zusätzlicher optischer Weg in µm (z. B. Brechzahländerung × Dicke)
//	"points"     – einzelne Erhebungen (Guttae, Bullae, Mikrozysten) als Punktliste
type LayerMap struct {
	Layer  string      `json:"layer"`
	Kind   string      `json:"kind"`
	X0     float64     `json:"x0"`   // Mitte des ersten Rasterpunkts (mm)
	Y0     float64     `json:"y0"`   // (Zeilen aufsteigend in y, also von unten nach oben)
	Step   float64     `json:"step"` // mm
	NX     int         `json:"nx"`
	NY     int         `json:"ny"`
	Data   string      `json:"data"` // base64, float32 little-endian, row-major
	CorrUm float64     `json:"corrUm"`
	Seed   int64       `json:"seed"`
	Points []PointSpec `json:"points"`
	Label  string      `json:"label"`
}

// PointSpec: eine gaußförmige Erhebung (Durchmesser = Halbwertsbreite).
type PointSpec struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	DiamUm float64 `json:"d"`
	Um     float64 `json:"h"`
}

func decodeGrid(m LayerMap) (*optics.Grid, error) {
	if m.NX < 2 || m.NY < 2 || m.Step <= 0 {
		return nil, fmt.Errorf("ungültiges Raster")
	}
	raw, err := base64.StdEncoding.DecodeString(m.Data)
	if err != nil {
		return nil, err
	}
	if len(raw) != 4*m.NX*m.NY {
		return nil, fmt.Errorf("Rastergröße passt nicht (%d Bytes für %d×%d)", len(raw), m.NX, m.NY)
	}
	g := &optics.Grid{X0: m.X0, Y0: m.Y0, DX: m.Step, DY: m.Step, NX: m.NX, NY: m.NY, V: make([]float64, m.NX*m.NY)}
	for i := range g.V {
		v := float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:])))
		if math.IsNaN(v) || math.IsInf(v, 0) {
			v = 0
		}
		g.V[i] = v
	}
	return g, nil
}

// EncodeGrid kodiert ein Raster für die Oberfläche (float32, base64).
func EncodeGrid(g *optics.Grid) string {
	b := make([]byte, 4*len(g.V))
	for i, v := range g.V {
		binary.LittleEndian.PutUint32(b[4*i:], math.Float32bits(float32(v)))
	}
	return base64.StdEncoding.EncodeToString(b)
}

// gaussBlur glättet ein Raster separabel (σ in mm).
func gaussBlur(g *optics.Grid, sigma float64) *optics.Grid {
	r := int(math.Ceil(3 * sigma / g.DX))
	if r < 1 {
		return &optics.Grid{X0: g.X0, Y0: g.Y0, DX: g.DX, DY: g.DY, NX: g.NX, NY: g.NY, V: append([]float64(nil), g.V...)}
	}
	k := make([]float64, 2*r+1)
	s := 0.0
	for i := -r; i <= r; i++ {
		k[i+r] = math.Exp(-sq(float64(i)*g.DX/sigma) / 2)
		s += k[i+r]
	}
	for i := range k {
		k[i] /= s
	}
	nx, ny := g.NX, g.NY
	tmp := make([]float64, nx*ny)
	out := make([]float64, nx*ny)
	clamp := func(v, n int) int {
		if v < 0 {
			return 0
		}
		if v >= n {
			return n - 1
		}
		return v
	}
	for y := 0; y < ny; y++ {
		for x := 0; x < nx; x++ {
			a := 0.0
			for i := -r; i <= r; i++ {
				a += k[i+r] * g.V[y*nx+clamp(x+i, nx)]
			}
			tmp[y*nx+x] = a
		}
	}
	for y := 0; y < ny; y++ {
		for x := 0; x < nx; x++ {
			a := 0.0
			for i := -r; i <= r; i++ {
				a += k[i+r] * tmp[clamp(y+i, ny)*nx+x]
			}
			out[y*nx+x] = a
		}
	}
	return &optics.Grid{X0: g.X0, Y0: g.Y0, DX: g.DX, DY: g.DY, NX: nx, NY: ny, V: out}
}

// evalZero wertet bilinear aus und liefert außerhalb des Rasters 0.
func evalZero(g *optics.Grid, x, y float64) float64 { return g.EvalBilinear(x, y) }

// layerSurfaces beschreibt, welche Flächen eine Schicht betrifft.
type layerSurfaces struct {
	front   []*optics.Surface // Grenzfläche(n), die sich bei "height" verschieben
	phaseAt *optics.Surface   // Fläche für dünne Elemente
	behind  []*optics.Surface // Flächen, die sich bei "thickness" verschieben
	shift   float64           // +1: nach hinten (Ödem drückt Rückfläche), −1: nach vorn (Epithel/Tränenfilm)
	dnFront float64           // n_hinter − n_vor an der Grenzfläche
	dnThick float64           // n_Schicht − n_Kammerwasser (Dicke, dünner Anteil)
}

// applyLayerMaps wendet alle Ebenen-Karten auf die Hornhautflächen an.
func applyLayerMaps(m *Model, maps []LayerMap, ls map[string]layerSurfaces) error {
	const sigmaLow = 0.06 // mm: Strukturen gröber als ~0,15 mm werden geraytract, feinere als Phase
	um := 1e-3
	counts := map[string]int{}
	ln := map[string]string{"surface": "Oberfläche", "epi": "Epithel", "stroma": "Bowman/Stroma", "back": "Rückfläche"}
	kn := map[string]string{"height": "Höhe", "thickness": "Dicke", "scatter": "Streuung", "absorption": "Absorption", "opd": "Δ Weglänge"}
	for idx, lm := range maps {
		L, ok := ls[lm.Layer]
		if !ok {
			return fmt.Errorf("Ebene %d: unbekannte Schicht %q", idx+1, lm.Layer)
		}
		if lm.Kind == "points" {
			if len(lm.Points) == 0 {
				continue
			}
			pts := make([][4]float64, len(lm.Points))
			for i, p := range lm.Points {
				pts[i] = [4]float64{p.X, p.Y, p.DiamUm * um, p.Um * um}
			}
			b := optics.NewBumpsFrom(pts)
			dn := L.dnFront
			L.phaseAt.Phase = append(L.phaseAt.Phase, func(x, y, lam float64) float64 { return dn * b.Height(x, y) })
			counts[ln[lm.Layer]+": Punkte"] += len(lm.Points)
			continue
		}
		g, err := decodeGrid(lm)
		if err != nil {
			return fmt.Errorf("Ebene %d (%s/%s): %v", idx+1, lm.Layer, lm.Kind, err)
		}
		mx := 0.0
		for _, v := range g.V {
			mx = math.Max(mx, math.Abs(v))
		}
		if mx == 0 {
			continue
		}
		counts[ln[lm.Layer]+": "+kn[lm.Kind]]++
		switch lm.Kind {
		case "height", "thickness":
			low := gaussBlur(g, sigmaLow)
			high := &optics.Grid{X0: g.X0, Y0: g.Y0, DX: g.DX, DY: g.DY, NX: g.NX, NY: g.NY, V: make([]float64, len(g.V))}
			for i := range g.V {
				high.V[i] = g.V[i] - low.V[i]
			}
			if lm.Kind == "height" {
				// nach vorn = kleinere Pfeilhöhe
				for _, s := range L.front {
					addExtra(s, func(x, y float64) float64 { return -um * low.Eval(x, y) })
				}
				dn := L.dnFront
				L.phaseAt.Phase = append(L.phaseAt.Phase, func(x, y, lam float64) float64 { return dn * um * evalZero(high, x, y) })
			} else {
				sh := L.shift
				for _, s := range L.behind {
					addExtra(s, func(x, y float64) float64 { return sh * um * low.Eval(x, y) })
				}
				dn := L.dnThick
				L.phaseAt.Phase = append(L.phaseAt.Phase, func(x, y, lam float64) float64 { return dn * um * evalZero(high, x, y) })
			}
		case "scatter":
			corr := lm.CorrUm
			if corr <= 0 {
				corr = 20
			}
			f := cachedField(fmt.Sprintf("layer%d", lm.Seed), 14, corr*um, lm.Seed+1000)
			L.phaseAt.Phase = append(L.phaseAt.Phase, func(x, y, lam float64) float64 {
				s := evalZero(g, x, y)
				if s <= 0 {
					return 0
				}
				return OPDForScatter(math.Min(s, 0.999)) * f.EvalBilinear(x, y)
			})
		case "absorption":
			L.phaseAt.Amp = append(L.phaseAt.Amp, func(x, y, lam float64) float64 {
				a := math.Max(0, math.Min(1, evalZero(g, x, y)))
				return math.Sqrt(1 - a)
			})
		case "opd":
			L.phaseAt.Phase = append(L.phaseAt.Phase, func(x, y, lam float64) float64 { return um * evalZero(g, x, y) })
		default:
			return fmt.Errorf("Ebene %d: unbekannte Größe %q", idx+1, lm.Kind)
		}
	}
	if len(counts) > 0 {
		var parts []string
		for k, v := range counts {
			parts = append(parts, fmt.Sprintf("%s (%d)", k, v))
		}
		sort.Strings(parts)
		s := strings.Join(parts, ", ")
		m.note("Gezeichnete Hornhautbefunde (Editor/Karten): %s", s)
	}
	return nil
}

// addExtra fügt einen Pfeilhöhenbeitrag hinzu – auch im Transplantatbereich einer PKP.
func addExtra(s *optics.Surface, f optics.SagFunc) {
	s.Extra = append(s.Extra, f)
	if s.Override != nil {
		s.Override.Extra = append(s.Override.Extra, f)
	}
}
