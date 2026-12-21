// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"math"
	"math/rand"
	"strings"

	"augenzwilling/fft"
)

// Img ist ein lineares RGB-Bild (Leuchtdichte 0..1+) mit Winkelabtastung.
type Img struct {
	W, H   int
	C      [3][]float64
	Arcmin float64 // Bogenminuten pro Pixel
	LabelW int     // Breite des Beschriftungsstreifens links (nicht gefaltet)
	Labels []label
}

type label struct {
	Text string
	X, Y int // linke obere Ecke
	Size int // Pixelhöhe eines Fontpixels
}

func newImg(w, h int, bg float64) *Img {
	im := &Img{W: w, H: h}
	for c := 0; c < 3; c++ {
		im.C[c] = make([]float64, w*h)
		for i := range im.C[c] {
			im.C[c][i] = bg
		}
	}
	return im
}

func srgbToLin(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}
func linToSrgb(v float64) float64 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	if v <= 0.0031308 {
		return 12.92 * v
	}
	return 1.055*math.Pow(v, 1/2.4) - 0.055
}

// LandoltChart erzeugt eine Landoltring-Tafel (Dezimalvisus-Zeilen) mit Abtastung arcmin/px.
func LandoltChart(rows []float64, arcmin, contrast float64, seed int64) *Img {
	rng := rand.New(rand.NewSource(seed))
	if len(rows) == 0 {
		rows = []float64{0.2, 0.32, 0.5, 0.63, 0.8, 1.0, 1.25, 1.6, 2.0}
	}
	type rowLay struct {
		v, d    float64 // Visus, Durchmesser (arcmin)
		n       int
		spacing float64
		y       float64
	}
	var lay []rowLay
	y := 4.0
	maxW := 0.0
	for _, v := range rows {
		if v <= 0 {
			continue
		}
		d := 5 / v
		n := 5
		if d > 14 {
			n = 3
		}
		if d > 30 {
			n = 2
		}
		sp := 2 * d
		lay = append(lay, rowLay{v: v, d: d, n: n, spacing: sp, y: y + d/2})
		y += math.Max(d*1.7, 7)
		w := float64(n) * sp
		if w > maxW {
			maxW = w
		}
	}
	labelW := 13.0 // arcmin, Beschriftung
	W := int(math.Ceil((maxW + labelW + 4) / arcmin))
	H := int(math.Ceil((y + 2) / arcmin))
	lum := 1.0
	dark := 1 - math.Max(0, math.Min(1, contrast))
	im := newImg(W, H, lum)
	im.Arcmin = arcmin
	im.LabelW = int(labelW / arcmin)
	ss := 4
	for _, r := range lay {
		g := 1 / r.v
		ro, ri := 2.5*g, 1.5*g
		for k := 0; k < r.n; k++ {
			cx := labelW + 2 + r.spacing*(float64(k)+0.5)
			cy := r.y
			ori := float64(rng.Intn(8)) * math.Pi / 4
			x0 := int((cx - ro - 1) / arcmin)
			x1 := int((cx + ro + 1) / arcmin)
			y0 := int((cy - ro - 1) / arcmin)
			y1 := int((cy + ro + 1) / arcmin)
			for py := y0; py <= y1; py++ {
				for px := x0; px <= x1; px++ {
					if px < 0 || py < 0 || px >= W || py >= H {
						continue
					}
					cov := 0
					for sy := 0; sy < ss; sy++ {
						for sx := 0; sx < ss; sx++ {
							ax := (float64(px)+(float64(sx)+0.5)/float64(ss))*arcmin - cx
							ay := -((float64(py)+(float64(sy)+0.5)/float64(ss))*arcmin - cy) // y nach oben
							rr := math.Hypot(ax, ay)
							if rr > ro || rr < ri {
								continue
							}
							// Lücke: Breite g in Richtung ori
							u := ax*math.Cos(ori) + ay*math.Sin(ori)
							v := -ax*math.Sin(ori) + ay*math.Cos(ori)
							if u > 0 && math.Abs(v) < g/2 {
								continue
							}
							cov++
						}
					}
					if cov > 0 {
						f := float64(cov) / float64(ss*ss)
						val := lum*(1-f) + dark*f
						for c := 0; c < 3; c++ {
							im.C[c][py*W+px] = val
						}
					}
				}
			}
		}
		txt := fmtVisus(r.v)
		fs := int(math.Max(1, math.Round(0.45/arcmin)))
		im.Labels = append(im.Labels, label{Text: txt, X: int(1 / arcmin), Y: int(r.y/arcmin) - 3*fs, Size: fs})
	}
	return im
}

func fmtVisus(v float64) string {
	s := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
	return strings.ReplaceAll(s, ".", ",")
}

// DecodeImage lädt ein hochgeladenes Bild (Data-URL) und tastet es auf arcmin/px ab.
func DecodeImage(dataURL string, widthArcmin, arcmin float64, maxPx int) (*Img, string, error) {
	i := strings.Index(dataURL, ",")
	if i < 0 {
		return nil, "", fmt.Errorf("ungültige Data-URL")
	}
	raw, err := base64.StdEncoding.DecodeString(dataURL[i+1:])
	if err != nil {
		return nil, "", err
	}
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, "", fmt.Errorf("Bild nicht lesbar: %v", err)
	}
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	note := ""
	W := int(math.Round(widthArcmin / arcmin))
	if W > maxPx {
		W = maxPx
		note = fmt.Sprintf("Bildbreite auf %.0f′ begrenzt (Rechenzeit)", float64(W)*arcmin)
	}
	H := int(math.Round(float64(W) * float64(sh) / float64(sw)))
	if H > maxPx {
		H = maxPx
		W = int(math.Round(float64(H) * float64(sw) / float64(sh)))
		note = "Bildhöhe begrenzt (Rechenzeit)"
	}
	if W < 8 || H < 8 {
		return nil, "", fmt.Errorf("Bild zu klein für die gewählte Abtastung")
	}
	im := newImg(W, H, 0)
	im.Arcmin = arcmin
	// Flächenmittelung (Box) für Verkleinerung, bilinear für Vergrößerung
	sx := float64(sw) / float64(W)
	sy := float64(sh) / float64(H)
	lin := make([][3]float64, sw*sh)
	for y := 0; y < sh; y++ {
		for x := 0; x < sw; x++ {
			r, g, bb, _ := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			lin[y*sw+x] = [3]float64{srgbToLin(float64(r) / 65535), srgbToLin(float64(g) / 65535), srgbToLin(float64(bb) / 65535)}
		}
	}
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			var acc [3]float64
			if sx >= 1 && sy >= 1 {
				x0, x1 := int(float64(x)*sx), int(math.Ceil(float64(x+1)*sx))
				y0, y1 := int(float64(y)*sy), int(math.Ceil(float64(y+1)*sy))
				n := 0.0
				for yy := y0; yy < y1 && yy < sh; yy++ {
					for xx := x0; xx < x1 && xx < sw; xx++ {
						p := lin[yy*sw+xx]
						acc[0] += p[0]
						acc[1] += p[1]
						acc[2] += p[2]
						n++
					}
				}
				for c := range acc {
					acc[c] /= n
				}
			} else {
				fx := (float64(x)+0.5)*sx - 0.5
				fy := (float64(y)+0.5)*sy - 0.5
				x0 := int(math.Max(0, math.Floor(fx)))
				y0 := int(math.Max(0, math.Floor(fy)))
				x1 := minI(x0+1, sw-1)
				y1 := minI(y0+1, sh-1)
				tx := math.Max(0, fx-float64(x0))
				ty := math.Max(0, fy-float64(y0))
				for c := 0; c < 3; c++ {
					acc[c] = (1-tx)*(1-ty)*lin[y0*sw+x0][c] + tx*(1-ty)*lin[y0*sw+x1][c] + (1-tx)*ty*lin[y1*sw+x0][c] + tx*ty*lin[y1*sw+x1][c]
				}
			}
			for c := 0; c < 3; c++ {
				im.C[c][y*W+x] = acc[c]
			}
		}
	}
	return im, note, nil
}

func minI(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Convolve faltet einen Kanal mit einer zentrierten PSF (K×K, Summe = Transmission).
// veil: Energieanteil außerhalb des PSF-Ausschnitts, wird als gleichmäßiger Schleier addiert.
func Convolve(ch []float64, W, H int, psf []float64, K int, veil float64) []float64 {
	MX := fft.NextPow2(W + K)
	MY := fft.NextPow2(H + K)
	a := make([]complex128, MX*MY)
	mean := 0.0
	for _, v := range ch {
		mean += v
	}
	mean /= float64(len(ch))
	// Bild mit Randfortsetzung einbetten
	ox, oy := K/2, K/2
	for y := 0; y < MY; y++ {
		sy := y - oy
		if sy < 0 {
			sy = 0
		}
		if sy >= H {
			sy = H - 1
		}
		for x := 0; x < MX; x++ {
			sx := x - ox
			if sx < 0 {
				sx = 0
			}
			if sx >= W {
				sx = W - 1
			}
			a[y*MX+x] = complex(ch[sy*W+sx], 0)
		}
	}
	b := make([]complex128, MX*MY)
	for y := 0; y < K; y++ {
		for x := 0; x < K; x++ {
			yy := (y - K/2 + MY) % MY
			xx := (x - K/2 + MX) % MX
			b[yy*MX+xx] = complex(psf[y*K+x], 0)
		}
	}
	fft.FFT2(a, MX, MY, false)
	fft.FFT2(b, MX, MY, false)
	for i := range a {
		a[i] *= b[i]
	}
	fft.FFT2(a, MX, MY, true)
	out := make([]float64, W*H)
	norm := float64(MX * MY)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			out[y*W+x] = real(a[(y+oy)*MX+x+ox])/norm + veil*mean
		}
	}
	return out
}

// EncodePNG kodiert ein lineares Bild als sRGB-PNG (Data-URL); flip dreht um 180°.
func EncodePNG(im *Img, flip bool, scale float64) string {
	out := image.NewRGBA(image.Rect(0, 0, im.W, im.H))
	for y := 0; y < im.H; y++ {
		for x := 0; x < im.W; x++ {
			sx, sy := x, y
			if flip {
				sx, sy = im.W-1-x, im.H-1-y
			}
			k := sy*im.W + sx
			out.SetRGBA(x, y, color.RGBA{
				uint8(255*linToSrgb(im.C[0][k]*scale) + 0.5),
				uint8(255*linToSrgb(im.C[1][k]*scale) + 0.5),
				uint8(255*linToSrgb(im.C[2][k]*scale) + 0.5), 255})
		}
	}
	return pngURL(out)
}

func pngURL(img image.Image) string {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	enc.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// drawLabels zeichnet Beschriftungen (scharf, ungefaltet) in das Bild.
func drawLabels(im *Img, lum float64) {
	for _, l := range im.Labels {
		drawText(im, l.Text, l.X, l.Y, l.Size, lum)
	}
}

// 5x7-Pixelfont für Ziffern und wenige Zeichen.
var font5x7 = map[rune][7]string{
	'0': {"01110", "10001", "10011", "10101", "11001", "10001", "01110"},
	'1': {"00100", "01100", "00100", "00100", "00100", "00100", "01110"},
	'2': {"01110", "10001", "00001", "00010", "00100", "01000", "11111"},
	'3': {"11110", "00001", "00001", "01110", "00001", "00001", "11110"},
	'4': {"00010", "00110", "01010", "10010", "11111", "00010", "00010"},
	'5': {"11111", "10000", "11110", "00001", "00001", "10001", "01110"},
	'6': {"00110", "01000", "10000", "11110", "10001", "10001", "01110"},
	'7': {"11111", "00001", "00010", "00100", "01000", "01000", "01000"},
	'8': {"01110", "10001", "10001", "01110", "10001", "10001", "01110"},
	'9': {"01110", "10001", "10001", "01111", "00001", "00010", "01100"},
	',': {"00000", "00000", "00000", "00000", "00110", "00100", "01000"},
	'.': {"00000", "00000", "00000", "00000", "00000", "01100", "01100"},
	'µ': {"00000", "10001", "10001", "10001", "10011", "11101", "10000"},
	'm': {"00000", "00000", "11010", "10101", "10101", "10101", "10101"},
	' ': {"00000", "00000", "00000", "00000", "00000", "00000", "00000"},
}

func drawText(im *Img, s string, x0, y0, sz int, lum float64) {
	x := x0
	for _, r := range s {
		g, ok := font5x7[r]
		if !ok {
			x += 6 * sz
			continue
		}
		for gy := 0; gy < 7; gy++ {
			for gx := 0; gx < 5; gx++ {
				if g[gy][gx] != '1' {
					continue
				}
				for dy := 0; dy < sz; dy++ {
					for dx := 0; dx < sz; dx++ {
						px, py := x+gx*sz+dx, y0+gy*sz+dy
						if px >= 0 && py >= 0 && px < im.W && py < im.H {
							for c := 0; c < 3; c++ {
								im.C[c][py*im.W+px] = lum
							}
						}
					}
				}
			}
		}
		x += 6 * sz
	}
}

// colormap: Perzeptuell gleichmäßige Farbskala (viridis-ähnlich) für 0..1.
func viridis(t float64) color.RGBA {
	t = math.Max(0, math.Min(1, t))
	stops := [][3]float64{{68, 1, 84}, {59, 82, 139}, {33, 145, 140}, {94, 201, 98}, {253, 231, 37}}
	f := t * float64(len(stops)-1)
	i := int(f)
	if i >= len(stops)-1 {
		i = len(stops) - 2
	}
	u := f - float64(i)
	c := func(k int) uint8 { return uint8(stops[i][k]*(1-u) + stops[i+1][k]*u) }
	return color.RGBA{c(0), c(1), c(2), 255}
}

// divergierende Farbskala (blau–weiß–rot) für -1..1
func diverging(t float64) color.RGBA {
	t = math.Max(-1, math.Min(1, t))
	if t < 0 {
		u := -t
		return color.RGBA{uint8(255 - 196*u), uint8(255 - 150*u), uint8(255 - 70*u), 255}
	}
	return color.RGBA{uint8(255 - 50*t), uint8(255 - 180*t), uint8(255 - 190*t), 255}
}

// StdRetinaUmPerArcmin: Netzhautmaßstab des emmetropen Standardauges (Default, 555 nm).
const StdRetinaUmPerArcmin = 4.80

// rescaleImg skaliert den Bildinhalt (rechts vom Beschriftungsstreifen) um f; die Leinwand wächst bzw.
// schrumpft mit, damit nichts abgeschnitten wird. Der Streifen behält seine Breite, Beschriftungen wandern
// mit ihren Zeilen.
func rescaleImg(im *Img, f float64) *Img {
	if f <= 0 || math.Abs(f-1) < 1e-4 {
		return im
	}
	lw := im.LabelW
	if lw > im.W {
		lw = im.W
	}
	W := lw + int(math.Round(float64(im.W-lw)*f))
	H := int(math.Round(float64(im.H) * f))
	out := newImg(W, H, 0)
	out.LabelW, out.Arcmin = im.LabelW, im.Arcmin
	for _, l := range im.Labels {
		h := 7 * l.Size
		l.Y = int(math.Round((float64(l.Y)+float64(h)/2)*f - float64(h)/2))
		if l.Y >= 0 && l.Y+h <= H {
			out.Labels = append(out.Labels, l)
		}
	}
	for y := 0; y < H; y++ {
		sy := math.Max(0, math.Min(float64(im.H-1), (float64(y)+0.5)/f-0.5))
		y0 := int(sy)
		y1 := y0 + 1
		if y1 >= im.H {
			y1 = im.H - 1
		}
		fy := sy - float64(y0)
		for x := 0; x < W; x++ {
			var sx float64
			if x < lw {
				sx = float64(x)
			} else {
				sx = float64(lw) + (float64(x-lw)+0.5)/f - 0.5
			}
			sx = math.Max(0, math.Min(float64(im.W-1), sx))
			x0 := int(sx)
			x1 := x0 + 1
			if x1 >= im.W {
				x1 = im.W - 1
			}
			fx := sx - float64(x0)
			for ch := 0; ch < 3; ch++ {
				c := im.C[ch]
				out.C[ch][y*W+x] = (c[y0*im.W+x0]*(1-fx)+c[y0*im.W+x1]*fx)*(1-fy) + (c[y1*im.W+x0]*(1-fx)+c[y1*im.W+x1]*fx)*fy
			}
		}
	}
	return out
}
