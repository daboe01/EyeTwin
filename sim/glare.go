// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"math"
	"sort"

	"augenzwilling/eye"
	"augenzwilling/fft"
)

// Weitwinkel-Streulicht (Blendung, Halos um helle Lichtquellen).
//
// Physiologischer Anteil: allgemeine CIE-Blendungsgleichung (Vos & van den Berg; hier in der Form nach
// van den Berg, Franssen & Coppens 2010), gültig 0,1°–100°:
//
//	Ψ(θ) = 10/θ³ + (5/θ² + 0,1·p/θ)·[1 + (A/62,5)⁴] + 2,5·10⁻³·p   [sr⁻¹], θ in Grad,
//
// A Alter in Jahren, p Irispigmentierung (0 dunkel, 0,5 braun, 1 blaugrün). Ψ = L_veil/E_glare.
// Unterhalb von 1° bestimmt die gerechnete PSF (Beugung, Aberrationen) das Bild; der CIE-Anteil wird erst ab
// max(1°, Rand des PSF-Ausschnitts) angesetzt, damit nichts doppelt zählt.
//
// Befundabhängiger Anteil: Das Streulicht der Modellbefunde (Katarakt, Ödem, Haze, Nachstar …), das außerhalb
// des PSF-Ausschnitts landet, wird nicht mehr als gleichmäßiger Schleier, sondern ∝ 1/θ² bis 30° verteilt
// (Form des Stiles-Holladay-Bereichs).

const degSr = (math.Pi / 180) * (math.Pi / 180) // sr je Quadratgrad

// CIEPsi: Streulicht-PSF in sr⁻¹ (θ in Grad).
func CIEPsi(theta, age, p float64) float64 {
	a := 1 + math.Pow(age/62.5, 4)
	return 10/(theta*theta*theta) + (5/(theta*theta)+0.1*p/theta)*a + 2.5e-3*p
}

// StraylightLogS: Streulichtparameter log(s) mit s = θ²·PSF(θ) [deg²/sr] bei θ = 7° (Bereich des C-Quant),
// physiologisch nach CIE plus die Befundanteile (Anteile relativ zur Transmission) in ihren Winkelverteilungen.
func StraylightLogS(age, p float64, tp tailParts, thetaE float64) float64 {
	const th = 7.0
	s := th * th * CIEPsi(th, age, p)
	k := 2 * math.Pi * degSr
	if tp.Wide > 0 && thetaE < 30 {
		s += tp.Wide / (k * math.Log(30/thetaE))
	}
	if tg := math.Max(tp.ThetaG, thetaE); tp.Floor > 0 && tg < 30 {
		s += th * th * tp.Floor / (th * th * th) / (k * (1/tg - 1.0/30))
	}
	return math.Log10(s)
}

// glareTail berechnet für einen Kanal das Weitwinkel-Streulicht des Eingangsbildes:
// Rückgabe tail (W×H) und F = Anteil des physiologischen Streulichts, der dem Kern entzogen wird.
// total: Transmission des Kanals (Summe der PSF), veil: Energie außerhalb des PSF-Ausschnitts,
// thetaE: Rand des PSF-Ausschnitts (Grad), arcmin: Bogenminuten je Pixel.
// tailParts: Energieanteile außerhalb des PSF-Kerns mit ihrer Winkelverteilung.
type tailParts struct {
	Crop   float64 // außerhalb des Ausschnitts, innerhalb des Rasters: ∝1/θ² von θe bis θg
	Floor  float64 // ins Raster zurückgefaltet (Winkel > θg): vorwärts gebündelt ∝1/θ³ von θg bis 30°
	Wide   float64 // Weitwinkel der Trübungen: ∝1/θ² von θe bis 30°
	ThetaG float64 // halbe Rasterbreite (Grad)
}

func (t tailParts) sum() float64 { return t.Crop + t.Floor + t.Wide }

func glareTail(ch []float64, W, H int, arcmin, thetaE, total float64, tp tailParts, g eye.GlareCfg) ([]float64, float64) {
	veil := tp.sum()
	thetaC := math.Max(1, thetaE)
	// grobes Raster: Pixel ≤ halbe Startwinkelbreite, höchstens 512 Pixel je Seite
	d := 1
	for float64(d)*arcmin < math.Min(thetaE*60, 30)/2 {
		d++
	}
	for (W+d-1)/d > 512 || (H+d-1)/d > 512 {
		d++
	}
	Wc, Hc := (W+d-1)/d, (H+d-1)/d
	cpx := arcmin * float64(d)
	// Eingang vergröbern (Kastenmittel)
	cimg := make([]float64, Wc*Hc)
	cnt := make([]float64, Wc*Hc)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			k := (y/d)*Wc + x/d
			cimg[k] += ch[y*W+x]
			cnt[k]++
		}
	}
	for i := range cimg {
		if cnt[i] > 0 {
			cimg[i] /= cnt[i]
		}
	}
	// Kern auf (2Wc)×(2Hc) (zyklisch zentriert)
	MX, MY := fft.NextPow2(2*Wc), fft.NextPow2(2*Hc)
	pxSr := (cpx / 60) * (cpx / 60) * degSr
	kc := make([]float64, MX*MY)
	k1 := make([]float64, MX*MY) // Crop
	k2 := make([]float64, MX*MY) // Floor
	k3 := make([]float64, MX*MY) // Wide
	var sumC, s1, s2, s3 float64
	tg := math.Max(tp.ThetaG, thetaE)
	for y := -Hc; y < Hc; y++ {
		for x := -Wc; x < Wc; x++ {
			th := math.Hypot(float64(x), float64(y)) * cpx / 60
			k := ((y+MY)%MY)*MX + (x+MX)%MX
			// stetiger Einsatz: innerhalb des Startwinkels konstant (Plateau), damit keine Ringe/Kanten entstehen
			if g.Enable {
				v := total * CIEPsi(math.Max(th, thetaC), g.AgeY, g.Pigment) * pxSr
				kc[k] = v
				sumC += v
			}
			if veil > 0 && th <= 30 {
				te := math.Max(th, thetaE)
				if th <= tg {
					k1[k] = 1 / (te * te)
					s1 += k1[k]
				}
				tf := math.Max(th, tg)
				k2[k] = 1 / (tf * tf * tf)
				s2 += k2[k]
				k3[k] = 1 / (te * te)
				s3 += k3[k]
			}
		}
	}
	a := make([]complex128, MX*MY)
	for y := 0; y < MY; y++ {
		sy := y
		if sy >= Hc {
			sy = Hc - 1 // Randfortsetzung nach unten/rechts (zyklisch: Rest wirkt wie Fortsetzung)
		}
		for x := 0; x < MX; x++ {
			sx := x
			if sx >= Wc {
				sx = Wc - 1
			}
			a[y*MX+x] = complex(cimg[sy*Wc+sx], 0)
		}
	}
	b := make([]complex128, MX*MY)
	for i := range b {
		v := kc[i]
		// Befundanteile: Summen genau = ihre Energie (energieerhaltend)
		if s1 > 0 {
			v += tp.Crop * k1[i] / s1
		}
		if s2 > 0 {
			v += tp.Floor * k2[i] / s2
		}
		if s3 > 0 {
			v += tp.Wide * k3[i] / s3
		}
		b[i] = complex(v, 0)
	}
	fft.FFT2(a, MX, MY, false)
	fft.FFT2(b, MX, MY, false)
	for i := range a {
		a[i] *= b[i]
	}
	fft.FFT2(a, MX, MY, true)
	norm := float64(MX * MY)
	coarse := make([]float64, Wc*Hc)
	for y := 0; y < Hc; y++ {
		for x := 0; x < Wc; x++ {
			coarse[y*Wc+x] = real(a[y*MX+x]) / norm
		}
	}
	// bilinear auf das feine Raster
	out := make([]float64, W*H)
	for y := 0; y < H; y++ {
		fy := (float64(y)+0.5)/float64(d) - 0.5
		y0 := int(math.Floor(fy))
		ty := fy - float64(y0)
		for x := 0; x < W; x++ {
			fx := (float64(x)+0.5)/float64(d) - 0.5
			x0 := int(math.Floor(fx))
			tx := fx - float64(x0)
			at := func(xx, yy int) float64 {
				if xx < 0 {
					xx = 0
				}
				if yy < 0 {
					yy = 0
				}
				if xx >= Wc {
					xx = Wc - 1
				}
				if yy >= Hc {
					yy = Hc - 1
				}
				return coarse[yy*Wc+xx]
			}
			out[y*W+x] = (1-ty)*((1-tx)*at(x0, y0)+tx*at(x0+1, y0)) + ty*((1-tx)*at(x0, y0+1)+tx*at(x0+1, y0+1))
		}
	}
	return out, sumC
}

// NightScene: Straße bei Nacht (Breite widthArcmin, arcmin je Pixel) mit Scheinwerfern eines entgegenkommenden
// Autos, Straßenlaternen, einem Fußgänger neben den Scheinwerfern und einem Verkehrsschild. Leuchtdichten linear,
// relativ (Hintergrund ≈ 0,005–0,03, Lichtquellen 100–400): Halos und Schleierblendung werden sichtbar.
func NightScene(widthArcmin, arcmin float64) *Img {
	W := int(widthArcmin / arcmin)
	H := int(0.5625 * float64(W))
	im := newImg(W, H, 0)
	im.Arcmin = arcmin
	deg := 60 / arcmin // Pixel je Grad
	cx, cy := float64(W)/2, float64(H)*0.45
	set := func(x, y int, r, gg, b float64) {
		if x < 0 || y < 0 || x >= W || y >= H {
			return
		}
		k := y*W + x
		im.C[0][k], im.C[1][k], im.C[2][k] = r, gg, b
	}
	add := func(x, y int, r, gg, b float64) {
		if x < 0 || y < 0 || x >= W || y >= H {
			return
		}
		k := y*W + x
		im.C[0][k] += r
		im.C[1][k] += gg
		im.C[2][k] += b
	}
	// Himmel / Boden
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			if float64(y) < cy {
				set(x, y, 0.003, 0.004, 0.008)
			} else {
				set(x, y, 0.008, 0.008, 0.007)
			}
		}
	}
	// Straße (Trapez zum Horizont), Randlinien, unterbrochene Mittellinie
	for y := int(cy); y < H; y++ {
		t := (float64(y) - cy) / (float64(H) - cy) // 0 am Horizont, 1 unten
		half := (0.3 + 11*t) * deg
		for x := int(cx - half); x <= int(cx+half); x++ {
			set(x, y, 0.02, 0.02, 0.02)
		}
		lw := math.Max(1, 0.12*t*deg)
		for x := int(cx - half); x < int(cx-half+lw); x++ {
			set(x, y, 0.1, 0.1, 0.1)
		}
		for x := int(cx + half - lw); x <= int(cx+half); x++ {
			set(x, y, 0.1, 0.1, 0.1)
		}
		if math.Mod(math.Log(t+0.02)*6, 2) < 1 {
			for x := int(cx - lw/2); x <= int(cx+lw/2); x++ {
				set(x, y, 0.12, 0.12, 0.1)
			}
		}
	}
	disk := func(xd, yd, rArcmin, r, gg, b float64, additive bool) {
		x0, y0 := cx+xd*deg, cy+yd*deg
		rp := rArcmin / arcmin
		for y := int(y0 - rp - 1); y <= int(y0+rp+1); y++ {
			for x := int(x0 - rp - 1); x <= int(x0+rp+1); x++ {
				// Kantenglättung über Überdeckung
				dd := math.Hypot(float64(x)+0.5-x0, float64(y)+0.5-y0)
				w := math.Max(0, math.Min(1, rp+0.5-dd))
				if w <= 0 {
					continue
				}
				if additive {
					add(x, y, w*r, w*gg, w*b)
				} else {
					k := y*W + x
					if x >= 0 && y >= 0 && x < W && y < H {
						im.C[0][k] = (1-w)*im.C[0][k] + w*r
						im.C[1][k] = (1-w)*im.C[1][k] + w*gg
						im.C[2][k] = (1-w)*im.C[2][k] + w*b
					}
				}
			}
		}
	}
	rect := func(x1, y1, x2, y2, r, gg, b float64) {
		for y := int(cy + y1*deg); y <= int(cy+y2*deg); y++ {
			for x := int(cx + x1*deg); x <= int(cx+x2*deg); x++ {
				set(x, y, r, gg, b)
			}
		}
	}
	// Straßenlaternen (Natriumdampf, orange) links und rechts
	for _, lx := range []float64{-7.5, 7.5, -3.2, 3.2} {
		sc := 1.0
		top := -3.2
		if math.Abs(lx) < 5 {
			sc, top = 0.55, -1.3
		}
		rect(lx-0.04*sc, top, lx+0.04*sc, 2.6*sc, 0.012, 0.012, 0.012)
		disk(lx, top, 7*sc, 120, 70, 18, false)
	}
	// Fußgänger links neben dem entgegenkommenden Auto (dunkle Kleidung, knapp heller als die Straße)
	rect(-3.35, 0.35, -3.0, 1.75, 0.045, 0.045, 0.05)
	disk(-3.175, 0.2, 7, 0.06, 0.05, 0.045, false)
	// Verkehrsschild rechts: weiß mit schwarzer Schrift „30“
	rect(4.5, -0.6, 5.9, 0.6, 0.35, 0.35, 0.33)
	rect(5.17, 0.6, 5.23, 2.0, 0.012, 0.012, 0.012)
	fp := math.Max(1, 0.09*deg) // Fontpixel: „30“ ist 11 Fontpixel breit, 7 hoch
	drawText(im, "30", int(cx+5.2*deg-5.5*fp), int(cy-3.5*fp), int(fp), 0.01)
	// Scheinwerfer des entgegenkommenden Autos (Abblendlicht, leicht bläulich-weiß)
	disk(-2.4, 0.6, 4.5, 400, 400, 430, false)
	disk(-1.3, 0.6, 4.5, 400, 400, 430, false)
	return im
}

// removeFloor entfernt den gleichmäßigen „Boden“ einer PSF: Streulicht in sehr große Winkel (feinkörnige Trübungen,
// Korrelationslänge weniger µm) wird von der FFT ins PSF-Raster zurückgefaltet und liegt dort als Sockel.
// Als Bodenwert dient das untere Quartil im äußersten Ring (r > 0,42 N). Rückgabe: bereinigte PSF und deren Weitwinkelenergie.
func removeFloor(p []float64, N int) ([]float64, float64) {
	var ring []float64
	c := float64(N) / 2
	for y := 0; y < N; y++ {
		for x := 0; x < N; x++ {
			if math.Hypot(float64(x)-c, float64(y)-c) > 0.42*float64(N) {
				ring = append(ring, p[y*N+x])
			}
		}
	}
	if len(ring) == 0 {
		return p, 0
	}
	sort.Float64s(ring)
	floor := ring[len(ring)/4] // unteres Quartil: robust gegen Halo-Ringe, die bis an den Rasterrand reichen
	if floor <= 0 {
		return p, 0
	}
	q := make([]float64, len(p))
	var removed float64
	for i, v := range p {
		w := v - floor
		if w < 0 {
			w = 0
		}
		q[i] = w
		removed += v - w
	}
	return q, removed
}
