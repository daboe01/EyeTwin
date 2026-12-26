// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package penta

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"augenzwilling/eye"
	"augenzwilling/sim"
)

// Künstlicher Ausdruck mit bekannter Form; echte Ausdrucke gehören nicht ins Repository.
type drawing struct {
	im *image.RGBA
	s  float64
}

func palette(i float64) [3]float64 { // 61 Stufen, angelehnt an eine Regenbogenskala
	k := [][3]float64{{50, 50, 50}, {175, 175, 175}, {240, 190, 245}, {230, 50, 220}, {130, 25, 105}, {200, 35, 35}, {235, 110, 50}, {240, 200, 60}, {250, 250, 90}, {128, 218, 73}, {60, 150, 40}, {30, 90, 40}, {35, 85, 100}, {20, 45, 150}, {5, 5, 230}, {80, 180, 245}, {180, 250, 250}}
	t := math.Max(0, math.Min(60, i)) / 60 * float64(len(k)-1)
	a := min(len(k)-2, int(t))
	var o [3]float64
	for c := range o {
		o[c] = k[a][c] + (t-float64(a))*(k[a+1][c]-k[a][c])
	}
	return o
}

func (d *drawing) rect(x0, y0, x1, y1 float64, c [3]float64) {
	for y := int(y0 * d.s); y < int(y1*d.s); y++ {
		for x := int(x0 * d.s); x < int(x1*d.s); x++ {
			d.im.Set(x, y, color.RGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), 255})
		}
	}
}

// text druckt Ziffern mit den Vorlagen der Bildschirmschrift; x ist die Mitte der ersten Ziffer
func (d *drawing) text(t string, x, y float64) {
	for _, r := range t {
		if r == '.' {
			d.rect(x-3, y+5, x-1, y+7, [3]float64{})
			x += 5.5
			continue
		}
		if r >= '0' && r <= '9' {
			p := newPlane(glW, glH)
			for i := range p.v {
				p.v[i] = float64(glyphs[r-'0'][i]-'0') / 9
			}
			for Y := math.Floor((y - 10) * d.s); Y <= (y+10)*d.s; Y++ {
				for X := math.Floor((x - 4.4) * d.s); X <= (x+4.4)*d.s; X++ {
					if a := p.at(X/d.s-x+glW/2, Y/d.s-y+glH/2); a > .1 {
						c := d.im.RGBAAt(int(X), int(Y))
						f := func(v uint8) uint8 { return uint8(float64(v) * (1 - a)) }
						d.im.SetRGBA(int(X), int(Y), color.RGBA{f(c.R), f(c.G), f(c.B), 255})
					}
				}
			}
		}
		x += glyphAdv
	}
}

func (d *drawing) chart(cx, cy, side, a, b float64, f func(x, y float64) float64, elevation bool) {
	for y := -refR; y <= refR; y += .5 / d.s {
		for x := -refR; x <= refR; x += .5 / d.s {
			if math.Hypot(x, y) <= refR {
				c := palette(math.Round((f(x/refR*mapMm, -y/refR*mapMm) - a) / b))
				d.im.Set(int((cx+x)*d.s), int((cy+y)*d.s), color.RGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), 255})
			}
		}
	}
	const p = .0342 * refR
	top := cy - 1.12*refR
	for i := 0; i < levels; i++ {
		y := top + float64(i)*p
		d.rect(cx+side*1.49*refR-28, y-p/2, cx+side*1.49*refR+28, y+p/2, palette(float64(i)))
		d.rect(cx+side*1.49*refR-28, y-p/2-.8, cx+side*1.49*refR+28, y-p/2+.8, [3]float64{})
	}
	for i := 0; i < levels; i += 4 { // große Felder daneben
		x := cx + 1.222*refR
		if side < 0 {
			x = cx - 1.755*refR
		}
		d.rect(x-24, top+(float64(i)-2)*p, x+24, top+(float64(i)+2)*p, palette(float64(i)))
	}
	d.rect(cx+side*1.49*refR-28, top+60.5*p+1, cx+side*1.49*refR+28, top+64*p, [3]float64{240, 240, 240})
	for _, k := range numberPos {
		v := math.Round(f(k[0]/refR*mapMm, -k[1]/refR*mapMm))
		t, sh := fmt.Sprintf("%.0f", math.Abs(v)), 0.
		if elevation && v != 0 {
			sh = 3.2
			if v > 0 {
				sh = 5.6
			}
			w := float64(len(t)) * glyphAdv / 2
			d.rect(cx+k[0]-w+sh-7, cy+k[1]-.8, cx+k[0]-w+sh-2, cy+k[1]+.8, [3]float64{})
			if v > 0 {
				d.rect(cx+k[0]-w+sh-5.3, cy+k[1]-3, cx+k[0]-w+sh-3.7, cy+k[1]+3, [3]float64{})
			}
		}
		d.text(t, cx+k[0]+sh-float64(len(t)-1)/2*glyphAdv, cy+k[1]-.7)
	}
}

func printout(s float64, front, thickness func(x, y float64) float64, a, b float64) image.Image {
	d := &drawing{im: image.NewRGBA(image.Rect(0, 0, int(2340*s), int(1620*s))), s: s}
	d.rect(0, 0, 2340, 1620, [3]float64{240, 240, 240})
	d.chart(1835.1, 529.7, 1, -75, 2.5, front, true)
	d.chart(1835.1, 1224.3, 1, -75, 2.5, front, true)
	d.chart(1144.2, 1224.3, -1, a, b, thickness, false)
	d.chart(1144.2, 529.7, -1, a, b, thickness, false)
	d.text("7.45", 1835.1-84.5, 529.7-298)
	return d.im
}

func cone(h, sd, x0, y0 float64) func(x, y float64) float64 {
	return func(x, y float64) float64 {
		return h*math.Exp(-((x-x0)*(x-x0)+(y-y0)*(y-y0))/(2*sd*sd)) + .8*(x*x-y*y) - 6
	}
}

func pachy(x, y float64) float64 { return 520 + 7*(x*x+y*y) - 25*math.Exp(-(x*x+(y+.8)*(y+.8))/2) }

// TestSynthetic: bekannte Flächen kommen in zwei Bildgrößen auf wenige µm genau zurück, ein Kegel bleibt erhalten.
func TestSynthetic(t *testing.T) {
	for _, s := range []float64{1, .72} {
		for _, h := range []float64{0, 15, 35, 60} {
			f := cone(h, 1.2, .4, -.9)
			r, err := Read(printout(s, f, pachy, 380, 5), Options{})
			if err != nil {
				t.Fatal(err)
			}
			if !r.Front.OK || !r.Thick.OK {
				t.Fatalf("Größe %.2f Kegel %.0f: vorn %q (%d/%d), Dicke %q (%d/%d)", s, h, r.Front.Reason, r.Front.Numbers, r.Front.Checked, r.Thick.Reason, r.Thick.Numbers, r.Thick.Checked)
			}
			if r.BFSmm != 7.45 {
				t.Errorf("BFS %.2f statt 7,45", r.BFSmm)
			}
			ef, et := rms(r.Front.fit, f, 2.5), rms(r.Thick.fit, pachy, 2.5)
			t.Logf("Größe %.2f, Kegel %2.0f µm: Fehler vorn %.2f µm, Dicke %.2f µm; Stufen %.1f/%.1f; Zahlen %d/%d", s, h, ef, et, r.Front.StepUm, r.Thick.StepUm, r.Front.Numbers, r.Front.Checked)
			if r.Front.StepUm != 2.5 || r.Thick.StepUm != 5 {
				t.Errorf("Farbstufe %.1f/%.1f statt 2,5/5 µm", r.Front.StepUm, r.Thick.StepUm)
			}
			if ef > 1.2 || et > 3 {
				t.Errorf("Fehler zu groß: vorn %.2f µm, Dicke %.2f µm", ef, et)
			}
		}
	}
}

func rms(a, b func(x, y float64) float64, r float64) float64 {
	s, m, n := 0., 0., 0.
	for i := 0; i < gridN*gridN; i++ {
		if x, y := gridXY(i); math.Hypot(x, y) <= r {
			d := a(x, y) - b(x, y)
			s, m, n = s+d*d, m+d, n+1
		}
	}
	return math.Sqrt(s/n - m/n*m/n)
}

// TestRejects: Überlauf der Farbskala und fremde Bilder werden mit Begründung abgelehnt.
func TestRejects(t *testing.T) {
	r, err := Read(printout(1, cone(230, 1.6, 0, 0), pachy, 380, 5), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if r.Front.OK || r.Front.Reason == "" {
		t.Errorf("überlaufende Vorderfläche nicht abgelehnt")
	}
	t.Log(r.Front.Reason)
	if _, err := Read(image.NewRGBA(image.Rect(0, 0, 1600, 1100)), Options{}); !errors.Is(err, ErrLayout) {
		t.Errorf("leeres Bild: %v", err)
	}
}

// TestVision: Das Einlesen selbst darf den Visus kaum verändern – Vergleich der gelesenen mit der exakten Hornhaut.
func TestVision(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	va := func(front, thickness string) float64 {
		c := eye.Default()
		c.View.PupilMm = 3
		c.Cornea.Maps.Anterior = eye.MapCfg{Enable: true, CSV: front, Kind: "elevation_bfs", Units: "um", BFSR: 7.45, Step: .1}
		c.Cornea.Maps.Pachy = eye.MapCfg{Enable: true, CSV: thickness, Kind: "thickness", Units: "um", Step: .1}
		var best float64
		for i := 0; i < 2; i++ { // zweiter Durchgang mit der gefundenen Brille
			r, err := sim.Simulate(c)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range r.Metrics {
				if len(m.Name) > 18 && m.Name[:18] == "Geschätzter Visus" {
					var x float64
					if k := indexOf(m.Value, "logMAR "); k >= 0 {
						fmt.Sscanf(m.Value[k+7:], "%f", &x)
					}
					best = x
				}
			}
			c.Spectacles.Enable = true
			c.Spectacles.Sph, c.Spectacles.Cyl, c.Spectacles.Axis = r.Refraction["sphSpec"], r.Refraction["cylSpec"], r.Refraction["axis"]
		}
		return best
	}
	for _, h := range []float64{0, 15, 35} {
		f := cone(h, 1.2, .4, -.9)
		r, err := Read(printout(1, f, pachy, 380, 5), Options{})
		if err != nil {
			t.Fatal(err)
		}
		a, b := va(csv(f), csv(pachy)), va(r.Front.CSV, r.Thick.CSV)
		t.Logf("Kegel %2.0f µm: Visus exakt %.2f, gelesen %.2f logMAR", h, a, b)
		if math.Abs(a-b) > .06 {
			t.Errorf("Kegel %.0f µm: Einlesen verändert den Visus um %.2f logMAR", h, b-a)
		}
	}
}

func indexOf(s, t string) int {
	for i := 0; i+len(t) <= len(s); i++ {
		if s[i:i+len(t)] == t {
			return i
		}
	}
	return -1
}
