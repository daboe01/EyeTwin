// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package eye

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"augenzwilling/optics"
)

// ParseMapCSV liest eine Höhen-/Dickenkarte als Matrix.
// Unterstützt: Kopfzeile mit x-Koordinaten + erste Spalte mit y-Koordinaten (z.B. Pentacam-Export),
// oder eine reine Matrix (dann Raster mit Schrittweite step, zentriert).
// Trennzeichen ; , Tab oder Leerzeichen; Dezimalkomma wird erkannt. Leere/ungültige Zellen = fehlend.
// scale: Faktor zur Umrechnung in mm (0.001 für µm).
func ParseMapCSV(text string, step, scale float64) (*optics.Grid, string, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r", ""), "\n")
	delim := detectDelim(lines)
	var rows [][]string
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		var cells []string
		if delim == " " {
			cells = strings.Fields(ln)
		} else {
			cells = strings.Split(ln, delim)
		}
		rows = append(rows, cells)
	}
	parse := func(s string) (float64, bool) {
		s = strings.TrimSpace(strings.Trim(s, "\""))
		if delim != "," {
			s = strings.ReplaceAll(s, ",", ".")
		}
		if s == "" {
			return math.NaN(), false
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return math.NaN(), false
		}
		return v, true
	}
	// numerische Zeilen sammeln (>= 3 Zahlen oder leere Zellen in Matrixbreite)
	type nrow struct {
		vals []float64
		ok   []bool
	}
	var block []nrow
	maxw := 0
	for _, r := range rows {
		vals := make([]float64, len(r))
		ok := make([]bool, len(r))
		cnt := 0
		for i, c := range r {
			vals[i], ok[i] = parse(c)
			if ok[i] {
				cnt++
			}
		}
		if cnt >= 3 {
			block = append(block, nrow{vals, ok})
			if len(r) > maxw {
				maxw = len(r)
			}
		} else if len(block) > 0 && cnt == 0 {
			// Ende eines Blocks
			if len(block) > 5 {
				break
			}
			block = nil
		}
	}
	if len(block) < 3 {
		return nil, "", fmt.Errorf("keine numerische Matrix gefunden")
	}
	// Kopfzeile erkennen: erste Zelle leer/nichtnumerisch und Rest monoton
	hasHeader := false
	first := block[0]
	if len(first.vals) >= 3 && !first.ok[0] && monotone(first.vals[1:], first.ok[1:]) {
		hasHeader = true
	}
	var xs, ys []float64
	var data [][]float64
	note := ""
	if hasHeader {
		xs = first.vals[1:]
		for _, r := range block[1:] {
			if !r.ok[0] {
				continue
			}
			ys = append(ys, r.vals[0])
			row := make([]float64, len(xs))
			for i := range xs {
				if i+1 < len(r.vals) && r.ok[i+1] {
					row[i] = r.vals[i+1]
				} else {
					row[i] = math.NaN()
				}
			}
			data = append(data, row)
		}
		note = fmt.Sprintf("Kopfzeile erkannt: %d×%d Punkte, x %.2f…%.2f mm, y %.2f…%.2f mm", len(xs), len(ys), xs[0], xs[len(xs)-1], ys[0], ys[len(ys)-1])
	} else {
		w := maxw
		for _, r := range block {
			row := make([]float64, w)
			for i := 0; i < w; i++ {
				if i < len(r.vals) && r.ok[i] {
					row[i] = r.vals[i]
				} else {
					row[i] = math.NaN()
				}
			}
			data = append(data, row)
		}
		h := len(data)
		for i := 0; i < w; i++ {
			xs = append(xs, (float64(i)-float64(w-1)/2)*step)
		}
		// Zeilen von oben (superior, +y) nach unten
		for j := 0; j < h; j++ {
			ys = append(ys, (float64(h-1)/2-float64(j))*step)
		}
		note = fmt.Sprintf("Matrix ohne Koordinaten: %d×%d Punkte, Raster %.3f mm angenommen (zentriert, erste Zeile = oben)", w, h, step)
	}
	if len(xs) < 3 || len(ys) < 3 {
		return nil, "", fmt.Errorf("Matrix zu klein")
	}
	// auf aufsteigende Achsen sortieren
	ix := argsort(xs)
	iy := argsort(ys)
	nx, ny := len(xs), len(ys)
	g := &optics.Grid{NX: nx, NY: ny, V: make([]float64, nx*ny)}
	g.X0 = xs[ix[0]]
	g.Y0 = ys[iy[0]]
	g.DX = (xs[ix[nx-1]] - xs[ix[0]]) / float64(nx-1)
	g.DY = (ys[iy[ny-1]] - ys[iy[0]]) / float64(ny-1)
	if g.DX <= 0 || g.DY <= 0 {
		return nil, "", fmt.Errorf("ungültige Koordinatenachsen")
	}
	for j := 0; j < ny; j++ {
		for i := 0; i < nx; i++ {
			g.V[j*nx+i] = data[iy[j]][ix[i]] * scale
		}
	}
	missing := g.FillNaN()
	if missing > 0 {
		note += fmt.Sprintf("; %d fehlende Werte extrapoliert", missing)
	}
	return g, note, nil
}

func detectDelim(lines []string) string {
	counts := map[string]int{";": 0, "\t": 0, ",": 0}
	for i, l := range lines {
		if i > 50 {
			break
		}
		for d := range counts {
			counts[d] += strings.Count(l, d)
		}
	}
	best, bc := " ", 0
	for _, d := range []string{";", "\t", ","} {
		if counts[d] > bc {
			best, bc = d, counts[d]
		}
	}
	return best
}

func monotone(v []float64, ok []bool) bool {
	var prev float64
	dir := 0
	n := 0
	for i, x := range v {
		if !ok[i] {
			return false
		}
		if n > 0 {
			d := 0
			if x > prev {
				d = 1
			} else if x < prev {
				d = -1
			} else {
				return false
			}
			if dir == 0 {
				dir = d
			} else if d != dir {
				return false
			}
		}
		prev = x
		n++
	}
	return n >= 3
}

func argsort(v []float64) []int {
	idx := make([]int, len(v))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return v[idx[a]] < v[idx[b]] })
	return idx
}

// SampleMapCSV erzeugt eine Beispiel-Höhenkarte (Keratokonus, relativ zur BFS) im Pentacam-Stil
// zum Ausprobieren des Imports.
func SampleMapCSV() string {
	var b strings.Builder
	b.WriteString("Beispiel Vorderflaeche Hoehe relativ zur BFS 7.60 mm [um]\n")
	b.WriteString(";")
	n := 81
	for i := 0; i < n; i++ {
		x := -4 + float64(i)*0.1
		b.WriteString(strconv.FormatFloat(x, 'f', 1, 64))
		if i < n-1 {
			b.WriteString(";")
		}
	}
	b.WriteString("\n")
	R := 7.6
	for j := 0; j < n; j++ {
		y := 4 - float64(j)*0.1
		b.WriteString(strconv.FormatFloat(y, 'f', 1, 64))
		for i := 0; i < n; i++ {
			x := -4 + float64(i)*0.1
			r2 := x*x + y*y
			b.WriteString(";")
			if r2 > 16 {
				continue
			}
			// konische Fläche Q=-0.4 mit Konus, als Höhe relativ zur BFS (positiv = vor der BFS)
			Q := -0.4
			c := 1 / 7.45
			sag := c * r2 / (1 + math.Sqrt(1-(1+Q)*c*c*r2))
			bfs := R - math.Sqrt(R*R-r2)
			cone := 0.045 * math.Exp(-((x-0.4)*(x-0.4)+(y+0.9)*(y+0.9))/(2*0.9*0.9))
			e := (bfs - (sag - cone)) * 1000
			b.WriteString(strconv.FormatFloat(e, 'f', 1, 64))
		}
		b.WriteString("\n")
	}
	return b.String()
}
