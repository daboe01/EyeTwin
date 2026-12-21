// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package cornoct

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand"
	"testing"
)

// synthetisches, brechungskorrigiertes Schnittbild: Vorderfläche R 7,8 mm, Rückfläche R 6,5 mm,
// zentral 550 µm, 15 µm/px, mit Speckle, Reflexlinie und Lentikelstufe bei x = +2,5 mm.
func synth(step bool) string {
	const W, H, s = 1000, 500, 0.015
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	rng := rand.New(rand.NewSource(1))
	cx, y0 := 500.0, 60.0
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			u := (float64(x) - cx) * s
			za := 7.8 - math.Sqrt(7.8*7.8-u*u)
			zp := 0.55 + 6.5 - math.Sqrt(math.Max(0, 6.5*6.5-u*u))
			if step && u > 2.5 {
				zp -= 0.08
			}
			z := (float64(y) - y0) * s
			v := 0.05 + 0.05*rng.Float64()
			if z >= za && z <= zp {
				v = 0.45 + 0.3*rng.Float64()
			}
			if math.Abs(float64(x)-cx) < 1.5 {
				v = math.Min(1, v+0.5)
			}
			c := uint8(255 * v)
			img.Set(x, y, color.RGBA{c, c, c, 255})
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
}

func TestSyntheticScan(t *testing.T) {
	// Modell = gleiche Geometrie ohne Stufe → Differenzkarte ≈ 0 zentral, −80 µm jenseits der Stufe
	model := func(x, y float64) (float64, float64) {
		r2 := x*x + y*y
		return 7.8 - math.Sqrt(7.8*7.8-r2), 0.55 + 6.5 - math.Sqrt(6.5*6.5-r2)
	}
	for _, calib := range []Opts{{Calib: "radius", RMaxMm: 4}, {Calib: "width", WidthMm: 15, RMaxMm: 4}, {Calib: "radius", PachyUm: 550, RMaxMm: 4}} {
		res, err := Analyze([]ScanReq{{Data: synth(true), Crop: [4]float64{0, 1, 0, 1}}}, calib, model, 301, -6, 0.04)
		if err != nil {
			t.Fatal(err, res.Scans[0].Note)
		}
		sc := res.Scans[0]
		t.Logf("%s: %s; CCT %.0f µm", calib.Calib, sc.Note, sc.CCTUm)
		if math.Abs(sc.CCTUm-550) > 25 || math.Abs(sc.MmPerPx-0.015) > 0.0008 {
			t.Errorf("CCT %.0f µm / Maßstab %.4f mm/px", sc.CCTUm, sc.MmPerPx)
		}
		at := func(x, y float64) float64 {
			i, j := int(math.Round((x+6)/0.04)), int(math.Round((y+6)/0.04))
			return res.Map[j*301+i]
		}
		if c, o := at(0, 0), at(3.2, 0); math.Abs(c) > 25 || math.Abs(o+80) > 30 {
			t.Errorf("Karte zentral %.0f µm (soll 0), bei x=3,2 mm %.0f µm (soll −80)", c, o)
		}
		found := false
		for _, st := range sc.Steps {
			if math.Abs(st.U-2.5) < 0.15 && st.Um < -50 {
				found = true
			}
		}
		if !found {
			t.Errorf("Stufe bei +2,5 mm nicht gefunden: %v", sc.Steps)
		}
	}
}
