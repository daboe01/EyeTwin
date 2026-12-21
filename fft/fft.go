// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

// Package fft: einfache, parallele Radix-2-FFT (1D/2D) ohne externe Abhängigkeiten.
package fft

import (
	"math"
	"math/cmplx"
	"runtime"
	"sync"
)

type plan struct {
	n   int
	rev []int
	tw  []complex128
}

var (
	plansMu sync.Mutex
	plans   = map[int]*plan{}
)

func getPlan(n int) *plan {
	plansMu.Lock()
	defer plansMu.Unlock()
	if p, ok := plans[n]; ok {
		return p
	}
	bits := 0
	for (1 << bits) < n {
		bits++
	}
	rev := make([]int, n)
	for i := 0; i < n; i++ {
		r := 0
		for b := 0; b < bits; b++ {
			if i&(1<<b) != 0 {
				r |= 1 << (bits - 1 - b)
			}
		}
		rev[i] = r
	}
	tw := make([]complex128, n/2)
	for i := range tw {
		a := -2 * math.Pi * float64(i) / float64(n)
		tw[i] = complex(math.Cos(a), math.Sin(a))
	}
	p := &plan{n, rev, tw}
	plans[n] = p
	return p
}

// IsPow2 prüft auf Zweierpotenz.
func IsPow2(n int) bool { return n > 0 && n&(n-1) == 0 }

// NextPow2 liefert die nächste Zweierpotenz >= n.
func NextPow2(n int) int {
	p := 1
	for p < n {
		p <<= 1
	}
	return p
}

// FFT1 transformiert a in-place. inverse: Vorzeichen +, ohne Normierung.
func FFT1(a []complex128, inverse bool) {
	n := len(a)
	p := getPlan(n)
	for i := 0; i < n; i++ {
		if j := p.rev[i]; j > i {
			a[i], a[j] = a[j], a[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		half := size / 2
		step := n / size
		for start := 0; start < n; start += size {
			for k := 0; k < half; k++ {
				w := p.tw[k*step]
				if inverse {
					w = cmplx.Conj(w)
				}
				u := a[start+k]
				v := a[start+k+half] * w
				a[start+k] = u + v
				a[start+k+half] = u - v
			}
		}
	}
}

func parallelFor(n int, f func(lo, hi int)) {
	w := runtime.GOMAXPROCS(0)
	if w > n {
		w = n
	}
	if w <= 1 {
		f(0, n)
		return
	}
	var wg sync.WaitGroup
	chunk := (n + w - 1) / w
	for lo := 0; lo < n; lo += chunk {
		hi := lo + chunk
		if hi > n {
			hi = n
		}
		wg.Add(1)
		go func(lo, hi int) { defer wg.Done(); f(lo, hi) }(lo, hi)
	}
	wg.Wait()
}

// ParallelFor ist exportiert für andere Pakete.
func ParallelFor(n int, f func(lo, hi int)) { parallelFor(n, f) }

// FFT2 transformiert ein row-major Feld (ny Zeilen, nx Spalten) in-place.
func FFT2(a []complex128, nx, ny int, inverse bool) {
	parallelFor(ny, func(lo, hi int) {
		for y := lo; y < hi; y++ {
			FFT1(a[y*nx:(y+1)*nx], inverse)
		}
	})
	parallelFor(nx, func(lo, hi int) {
		col := make([]complex128, ny)
		for x := lo; x < hi; x++ {
			for y := 0; y < ny; y++ {
				col[y] = a[y*nx+x]
			}
			FFT1(col, inverse)
			for y := 0; y < ny; y++ {
				a[y*nx+x] = col[y]
			}
		}
	})
}

// Shift2 vertauscht Quadranten (fftshift) für gerade Größen.
func Shift2(a []float64, nx, ny int) []float64 {
	out := make([]float64, len(a))
	for y := 0; y < ny; y++ {
		yy := (y + ny/2) % ny
		for x := 0; x < nx; x++ {
			xx := (x + nx/2) % nx
			out[yy*nx+xx] = a[y*nx+x]
		}
	}
	return out
}
