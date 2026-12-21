// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"math"
)

// ZernikeNM liefert (n,m) zum OSA/ANSI-Index j.
func ZernikeNM(j int) (int, int) {
	n := int(math.Ceil((-3 + math.Sqrt(9+8*float64(j))) / 2))
	m := 2*j - n*(n+2)
	return n, m
}

func fact(k int) float64 {
	f := 1.0
	for i := 2; i <= k; i++ {
		f *= float64(i)
	}
	return f
}

// Zernike wertet das normierte OSA-Zernike-Polynom j bei (rho, theta) aus.
func Zernike(j int, rho, theta float64) float64 {
	n, m := ZernikeNM(j)
	am := m
	if am < 0 {
		am = -am
	}
	R := 0.0
	for s := 0; s <= (n-am)/2; s++ {
		c := math.Pow(-1, float64(s)) * fact(n-s) / (fact(s) * fact((n+am)/2-s) * fact((n-am)/2-s))
		R += c * math.Pow(rho, float64(n-2*s))
	}
	var N float64
	if m == 0 {
		N = math.Sqrt(float64(n + 1))
	} else {
		N = math.Sqrt(2 * float64(n+1))
	}
	switch {
	case m > 0:
		return N * R * math.Cos(float64(m)*theta)
	case m < 0:
		return N * R * math.Sin(float64(am)*theta)
	}
	return N * R
}

// FitZernike passt Koeffizienten (µm, OSA-Vorzeichen W = -OPD) bis Ordnung nmax an.
// opd in mm auf dem Raster (NaN = außerhalb), Normierungsradius rn (mm).
func FitZernike(opd []float64, N int, dp, rn float64, nmax int) []float64 {
	J := (nmax + 1) * (nmax + 2) / 2
	ata := make([]float64, J*J)
	atb := make([]float64, J)
	row := make([]float64, J)
	step := 1
	if N > 256 {
		step = N / 256
	}
	for j := 0; j < N; j += step {
		y := (float64(j) - float64(N/2)) * dp
		for i := 0; i < N; i += step {
			x := (float64(i) - float64(N/2)) * dp
			v := opd[j*N+i]
			if math.IsNaN(v) {
				continue
			}
			rho := math.Hypot(x, y) / rn
			if rho > 1 {
				continue
			}
			th := math.Atan2(y, x)
			w := -v * 1000 // µm, OSA: W = -OPD
			for a := 0; a < J; a++ {
				row[a] = Zernike(a, rho, th)
			}
			for a := 0; a < J; a++ {
				atb[a] += row[a] * w
				for b := a; b < J; b++ {
					ata[a*J+b] += row[a] * row[b]
				}
			}
		}
	}
	for a := 0; a < J; a++ {
		for b := 0; b < a; b++ {
			ata[a*J+b] = ata[b*J+a]
		}
	}
	return solve(ata, atb, J)
}

func solve(A, b []float64, n int) []float64 {
	a := append([]float64(nil), A...)
	x := append([]float64(nil), b...)
	for c := 0; c < n; c++ {
		p := c
		for r := c + 1; r < n; r++ {
			if math.Abs(a[r*n+c]) > math.Abs(a[p*n+c]) {
				p = r
			}
		}
		if math.Abs(a[p*n+c]) < 1e-14 {
			continue
		}
		if p != c {
			for k := 0; k < n; k++ {
				a[c*n+k], a[p*n+k] = a[p*n+k], a[c*n+k]
			}
			x[c], x[p] = x[p], x[c]
		}
		for r := 0; r < n; r++ {
			if r == c {
				continue
			}
			f := a[r*n+c] / a[c*n+c]
			if f == 0 {
				continue
			}
			for k := c; k < n; k++ {
				a[r*n+k] -= f * a[c*n+k]
			}
			x[r] -= f * x[c]
		}
	}
	for c := 0; c < n; c++ {
		if a[c*n+c] != 0 {
			x[c] /= a[c*n+c]
		}
	}
	return x
}

// Refraction aus Zernike-Koeffizienten (µm) und Pupillenradius r (mm), nach Thibos et al. 2004.
type Refraction struct {
	M, J0, J45     float64 // dpt (Ebene der Eintrittspupille)
	Sph, Cyl, Axis float64 // Minuszylinder-Schreibweise
	MParax         float64 // paraxiales sphärisches Äquivalent (inkl. Z(4,0), Z(6,0))
}

func RefractionFromZernike(c []float64, r float64) Refraction {
	get := func(j int) float64 {
		if j < len(c) {
			return c[j]
		}
		return 0
	}
	r2 := r * r
	M := -4 * math.Sqrt(3) * get(4) / r2
	J0 := -2 * math.Sqrt(6) * get(5) / r2
	J45 := -2 * math.Sqrt(6) * get(3) / r2
	Mp := (-4*math.Sqrt(3)*get(4) + 12*math.Sqrt(5)*get(12) - 24*math.Sqrt(7)*get(24)) / r2
	C := -2 * math.Hypot(J0, J45)
	S := M - C/2
	ax := 0.5 * math.Atan2(J45, J0) * 180 / math.Pi
	// Thibos 1997: J0 = (-C/2)cos2α, J45 = (-C/2)sin2α, α = Minuszylinderachse
	for ax <= 0 {
		ax += 180
	}
	for ax > 180 {
		ax -= 180
	}
	return Refraction{M: M, J0: J0, J45: J45, Sph: S, Cyl: C, Axis: ax, MParax: Mp}
}

// Vertex rechnet eine Brechkraft F (dpt) in eine um d (m) weiter vorne liegende Ebene um.
func Vertex(F, d float64) float64 {
	return F / (1 + d*F)
}

// ZernikeNames liefert deutsche Bezeichnungen der ersten Terme.
func ZernikeName(j int) string {
	names := map[int]string{
		0: "Piston", 1: "Tilt y", 2: "Tilt x", 3: "Astigmatismus 45°", 4: "Defokus", 5: "Astigmatismus 0/90°",
		6: "Trefoil y", 7: "Koma vertikal", 8: "Koma horizontal", 9: "Trefoil x",
		10: "Quadrafoil", 11: "Sek. Astig. 45°", 12: "Sphär. Aberration", 13: "Sek. Astig. 0°", 14: "Quadrafoil",
		24: "Sek. sphär. Aberration",
	}
	if s, ok := names[j]; ok {
		return s
	}
	n, m := ZernikeNM(j)
	return "Z(" + itoa(n) + "," + itoa(m) + ")"
}

func itoa(i int) string {
	neg := i < 0
	if neg {
		i = -i
	}
	s := ""
	if i == 0 {
		s = "0"
	}
	for i > 0 {
		s = string(rune('0'+i%10)) + s
		i /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}
