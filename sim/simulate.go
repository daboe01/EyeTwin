// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package sim

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"strings"
	"time"

	"augenzwilling/eye"
	"augenzwilling/fft"
	"augenzwilling/optics"
)

const arcminRad = math.Pi / 180 / 60

// Spektrale Gewichte: Wellenlängen und Kanalgewichte (R,G,B) sowie V(λ).
var spectralNm = []float64{440, 465, 490, 515, 540, 565, 590, 615, 640, 665}

func vLambda(l float64) float64 { // Näherung der photopischen Hellempfindlichkeit
	return math.Exp(-0.5 * sq((l-557)/46))
}

func channelWeights(mode string, mono float64) ([]float64, [3][]float64, []float64) {
	if mode == "mono" {
		w := []float64{1}
		return []float64{mono}, [3][]float64{w, w, w}, w
	}
	lams := spectralNm
	cent := [3]float64{605, 545, 460}
	sig := [3]float64{35, 35, 28}
	var cw [3][]float64
	for c := 0; c < 3; c++ {
		cw[c] = make([]float64, len(lams))
		s := 0.0
		for i, l := range lams {
			cw[c][i] = math.Exp(-0.5 * sq((l-cent[c])/sig[c]))
			s += cw[c][i]
		}
		for i := range cw[c] {
			cw[c][i] /= s
		}
	}
	lw := make([]float64, len(lams))
	s := 0.0
	for i, l := range lams {
		lw[i] = vLambda(l)
		s += lw[i]
	}
	for i := range lw {
		lw[i] /= s
	}
	if mode == "luminance" {
		return lams, [3][]float64{lw, lw, lw}, lw
	}
	return lams, cw, lw
}

// Prepared enthält Modell und Geometrie für eine Konfiguration.
type Prepared struct {
	Cfg      eye.Config
	Model    *eye.Model
	Geo      Geometry
	Launch   Launch
	Screens  []int
	RefNm    float64
	P        optics.Vec3 // Bildpunkt (Fovea)
	R        float64     // Radius der Bezugskugel
	Notes    []string
	Warnings []string
	TiltX    float64 // Kippung der Wellenfront (Bezugswellenlänge, mm/mm = rad Objektraum), durch Fixation ausgeglichen
	TiltY    float64
	tiltOn   bool
}

// Prepare baut das Modell inkl. IOL-Berechnung, Pupillen und Netzhautmaßstab.
func Prepare(c eye.Config) (*Prepared, error) {
	ref := 555.0
	if c.Sim.Spectral == "mono" && c.Sim.MonoNm > 0 {
		ref = c.Sim.MonoNm
	}
	var preNotes, preWarn []string
	if rc := c.Cornea.Refractive; rc.Enable {
		target := rc.SphD + rc.CylD/2
		if rc.AutoAL {
			al, err := solveAxialLength(c, target)
			if err != nil {
				preWarn = append(preWarn, "Achsenlänge für LASIK/PRK/SMILE: "+err.Error())
			} else {
				preNotes = append(preNotes, fmt.Sprintf("%s: Achsenlänge %.2f → %.2f mm gesetzt, damit das Auge vor dem Eingriff %+.2f dpt (sphärisches Äquivalent der Korrektur) hatte", strings.ToUpper(rc.Type), c.Eye.AxialLength, al, target))
				c.Eye.AxialLength = al
			}
		} else if pre, err := preopRefraction(c); err == nil && math.Abs(pre-target) > 0.75 {
			preWarn = append(preWarn, fmt.Sprintf("Das Auge hatte ohne Eingriff %+.2f dpt, korrigiert wurden %+.2f dpt: erwartete Restrefraktion etwa %+.2f dpt (Achsenlänge anpassen oder „Achslänge passend zur Korrektur“ einschalten)", pre, target, pre-target))
		}
	}
	pr := &Prepared{Cfg: c, RefNm: ref, Notes: preNotes, Warnings: preWarn}
	opts := eye.BuildOpts{}
	if c.Lens.Type == "iol" && c.Lens.IOL.AutoPower {
		p, err := SolveIOL(c)
		if err != nil {
			pr.Warnings = append(pr.Warnings, "IOL-Berechnung: "+err.Error())
		} else {
			opts.UseIOLOverride = true
			opts.IOLPower = p
			bez := "paraxial"
			if c.Cornea.Maps.Active() {
				bez = "zentrale 2 mm, da Karten eingelesen sind"
			}
			if c.Lens.IOL.SolveMode == "zernike" {
				bez = fmt.Sprintf("Wellenfront bei %.1f mm Pupille", math.Max(c.Lens.IOL.SolvePupilMm, 0))
			}
			pr.Notes = append(pr.Notes, fmt.Sprintf("IOL-Stärke automatisch berechnet für Zielrefraktion %+.2f dpt (%s): %.2f dpt (exakt), in 0,5er-Stufe: %.1f dpt", c.Lens.IOL.TargetD, bez, p, math.Round(p*2)/2))
			opts.IOLPower = math.Round(p*2) / 2
		}
	}
	// Irisradius aus klinischer (Eintritts-)Pupille des Auges ohne Brille/KL
	bareOpts := opts
	bareOpts.BareEye = true
	bare, err := eye.Build(c, bareOpts)
	if err != nil {
		return nil, err
	}
	irisR := irisFromEP(bare, c.View.PupilMm/2, ref)
	opts.IrisR = irisR
	m, err := eye.Build(c, opts)
	if err != nil {
		return nil, err
	}
	pr.Model = m
	zEP, mag, zXP, err := findPupils(m, ref)
	_ = mag
	if err != nil {
		return nil, err
	}
	rEP := epFromIris(m, irisR, ref)
	if math.IsNaN(rEP) {
		rEP = irisR * mag
	}
	pr.Geo = Geometry{ZEP: zEP, MagEP: rEP / irisR, ZXP: zXP, IrisR: irisR, REP: rEP}
	pr.Launch = Launch{ThX: c.View.FieldXDeg * math.Pi / 180, ThY: c.View.FieldYDeg * math.Pi / 180, ObjDist: c.View.ObjectDistM * 1000, ZEP: zEP}
	for i, s := range m.Sys.Surfaces {
		if len(s.Phase) > 0 || len(s.Amp) > 0 {
			pr.Screens = append(pr.Screens, i)
		}
	}
	if err := pr.locate(ref); err != nil {
		return nil, err
	}
	// Netzhautmaßstab: Hauptstrahlen ±0.5°
	pr.Geo.RetinaUmPerArcmin = pr.retinaScale(ref)
	pr.Geo.BareUmPerArcmin = pr.Geo.RetinaUmPerArcmin
	if (c.Spectacles.Enable || c.Contact.Enable) && bare != nil {
		pb := *pr
		pb.Model = bare
		if s := pb.retinaScale(ref); s > 0 {
			pr.Geo.BareUmPerArcmin = s
		}
	}
	pr.Notes = append(pr.Notes, m.Notes...)
	pr.Warnings = append(pr.Warnings, m.Warnings...)
	// Prisma: Kippung der Wellenfront bei der Bezugswellenlänge bestimmen. Das Auge fixiert –
	// die Kippung wird für alle Wellenlängen gleich abgezogen (chromatische Querverschiebung bleibt).
	if cd, _, err := traceCoarse(pr.Model, pr.Geo, pr.Launch, pr.RefNm, 48, nil, pr.P, pr.R); err == nil {
		pr.TiltX, pr.TiltY = fitTilt(cd, pr.Geo.REP)
		ang := 3437.75 * math.Hypot(pr.TiltX, pr.TiltY)
		if ang > 0.5 {
			if c.Sim.KeepTilt {
				pr.Notes = append(pr.Notes, fmt.Sprintf("Prismatische Bildverschiebung %.1f′ (%.2f pdpt) wird gezeigt (keine Fixationskorrektur)", ang, 100*math.Hypot(pr.TiltX, pr.TiltY)))
			} else {
				pr.tiltOn = true
				pr.Notes = append(pr.Notes, fmt.Sprintf("Prismatische Ablenkung %.1f′ (%.2f pdpt) durch Fixation ausgeglichen (Bild zentriert)", ang, 100*math.Hypot(pr.TiltX, pr.TiltY)))
			}
		}
	}
	return pr, nil
}

// locate bestimmt Bildpunkt P (Hauptstrahl ∩ Netzhaut) und Bezugskugelradius.
func (pr *Prepared) locate(lam float64) error {
	m := pr.Model
	p, d, _ := pr.Launch.ray(0, 0)
	r := m.Sys.Trace(p, d, lam, optics.TraceOpts{Until: m.RetinaIdx, IgnoreStop: true})
	if !r.Valid {
		return fmt.Errorf("Hauptstrahl erreicht die Netzhaut nicht")
	}
	pr.P = r.Hits[m.RetinaIdx]
	rl := m.Sys.Trace(p, d, lam, optics.TraceOpts{Until: m.RetinaIdx - 1, IgnoreStop: true})
	t := (pr.Geo.ZXP - rl.P.Z) / rl.D.Z
	E := rl.P.AddScaled(rl.D, t)
	pr.R = E.Sub(pr.P).Norm()
	return nil
}

func (pr *Prepared) retinaScale(lam float64) float64 {
	m := pr.Model
	pts := []optics.Vec3{}
	for _, s := range []float64{-1, 1} {
		l := pr.Launch
		l.ThX += s * 0.5 * math.Pi / 180
		p, d, _ := l.ray(0, 0)
		r := m.Sys.Trace(p, d, lam, optics.TraceOpts{Until: m.RetinaIdx, IgnoreStop: true})
		if !r.Valid {
			return 4.9
		}
		pts = append(pts, r.Hits[m.RetinaIdx])
	}
	mm := pts[0].Sub(pts[1]).Norm()
	return mm * 1000 / 60 // µm pro Bogenminute (1° = 60')
}

// PupilAt berechnet die Pupillenfunktion bei Wellenlänge lam.
func (pr *Prepared) PupilAt(lam float64, o PupilOpts) (*Pupil, *coarseData, error) {
	nC := pr.Cfg.Sim.CoarseN
	if nC < 32 {
		nC = 32
	}
	cd, _, err := traceCoarse(pr.Model, pr.Geo, pr.Launch, lam, nC, pr.Screens, pr.P, pr.R)
	if err != nil {
		return nil, nil, err
	}
	pr.untilt(cd)
	pu := buildPupil(pr.Model, pr.Geo, cd, pr.Screens, lam, o)
	return pu, cd, nil
}

// Result ist die Antwort der Simulation.
type Result struct {
	RetinaImage    string             `json:"retinaImage"`
	InputImage     string             `json:"inputImage"`
	PSFImage       string             `json:"psfImage"`
	PSFHalfArcmin  float64            `json:"psfHalfArcmin"` // halbe Kantenlänge des PSF-Bildes
	PSFBarArcmin   float64            `json:"psfBarArcmin"`  // Länge des Skalenstrichs
	WavefrontImage string             `json:"wavefrontImage"`
	SchematicSVG   string             `json:"schematicSvg"`
	MTFSVG         string             `json:"mtfSvg"`
	ZernikeSVG     string             `json:"zernikeSvg"`
	Metrics        []KV               `json:"metrics"`
	Zernike        []ZernikeTerm      `json:"zernike"`
	Refraction     map[string]float64 `json:"refraction"`
	Notes          []string           `json:"notes"`
	Warnings       []string           `json:"warnings"`
	UmPerPixel     float64            `json:"umPerPixel"`
	ArcminPerPixel float64            `json:"arcminPerPixel"`
	ImageWidth     int                `json:"imageWidth"`
	RetinaWidth    int                `json:"retinaWidth"`
	RetinaHeight   int                `json:"retinaHeight"`
	ImageHeight    int                `json:"imageHeight"`
	ElapsedMs      int64              `json:"elapsedMs"`
	IOLPower       float64            `json:"iolPower"`
}

type KV struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type ZernikeTerm struct {
	J    int     `json:"j"`
	N    int     `json:"n"`
	M    int     `json:"m"`
	Name string  `json:"name"`
	Um   float64 `json:"um"`
}

// Simulate führt die vollständige Simulation aus.
func Simulate(c eye.Config) (*Result, error) {
	t0 := time.Now()
	pr, err := Prepare(c)
	if err != nil {
		return nil, err
	}
	c = pr.Cfg // z. B. Achsenlänge nach LASIK-Anpassung
	res := &Result{Notes: pr.Notes, Warnings: pr.Warnings, IOLPower: pr.Model.IOLPower}
	N := c.Sim.GridN
	if N <= 0 || !fft.IsPow2(N) {
		N = 512
	}
	dth := c.Sim.SampleArcmin
	if dth <= 0 {
		dth = 0.15
	}
	lams, cw, lw := channelWeights(c.Sim.Spectral, c.Sim.MonoNm)
	// Raster prüfen: Das Pupillenfeld λ/Δθ hängt nur von der Winkelabtastung ab, nicht von N. Passt die Pupille
	// nicht hinein, muss feiner abgetastet werden.
	minLam := lams[0]
	for _, l := range lams {
		minLam = math.Min(minLam, l)
	}
	if mx := 0.9 * minLam * 1e-6 / (2 * pr.Geo.REP) / arcminRad; dth > mx {
		d2 := math.Floor(mx*100) / 100
		res.Notes = append(res.Notes, fmt.Sprintf("Abtastung von %.2f′ auf %.2f′ verfeinert (Pupille %.1f mm passt sonst nicht ins Abtastfeld)", dth, d2, 2*pr.Geo.REP))
		dth = d2
	}
	DTheta := dth * arcminRad
	// Raster prüfen: die geometrische Unschärfe (Steigung der Wellenfront) muss ins Winkelfeld N·Δθ passen,
	// sonst faltet sich die PSF am Rand zurück (starke Fehlsichtigkeit, Keratokonus, weite Pupille)
	if cd, _, err := traceCoarse(pr.Model, pr.Geo, pr.Launch, pr.RefNm, 48, nil, pr.P, pr.R); err == nil {
		pr.untilt(cd)
		need := blurHalfArcmin(cd, pr.Geo.REP) * 1.15
		n0 := N
		for N < 2048 && float64(N)/2*dth < need {
			N *= 2
		}
		if N != n0 {
			res.Notes = append(res.Notes, fmt.Sprintf("Raster auf N=%d erhöht (Unschärfekreis ±%.0f′ passt sonst nicht ins Winkelfeld)", N, need/1.15))
		}
		if float64(N)/2*dth < need {
			res.Warnings = append(res.Warnings, fmt.Sprintf("Sehr starke Unschärfe (±%.0f′): das Winkelfeld der PSF (±%.0f′) reicht nicht ganz, Randanteile falten sich zurück – größere Abtastung (Bogenminuten/Pixel) wählen", need/1.15, float64(N)/2*dth))
		}
	}
	psfs := make([][]float64, len(lams))
	var refPupil *Pupil
	refIdx := 0
	for i, l := range lams {
		if math.Abs(l-pr.RefNm) < math.Abs(lams[refIdx]-pr.RefNm) {
			refIdx = i
		}
	}
	for i, l := range lams {
		pu, _, err := pr.PupilAt(l, PupilOpts{N: N, DTheta: DTheta, StilesCraw: c.Sim.StilesCrawford})
		if err != nil {
			return nil, err
		}
		if pu.Valid == 0 {
			return nil, fmt.Errorf("kein Strahl erreicht die Netzhaut (λ=%.0f nm)", l)
		}
		psfs[i] = pu.PSF()
		if i == refIdx {
			refPupil = pu
		}
		if pu.Lost > pu.Valid/50 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%.1f %% der Pupillenstrahlen ungültig (λ=%.0f nm)", 100*float64(pu.Lost)/float64(pu.Valid+pu.Lost), l))
		}
	}
	// Referenz-Pupille bei RefNm (für Zernike, falls nicht im Satz)
	if math.Abs(lams[refIdx]-pr.RefNm) > 1 {
		refPupil, _, _ = pr.PupilAt(pr.RefNm, PupilOpts{N: N, DTheta: DTheta, StilesCraw: c.Sim.StilesCrawford})
	}
	// Kanal-PSFs
	var chPSF [3][]float64
	for ch := 0; ch < 3; ch++ {
		p := make([]float64, N*N)
		for i := range lams {
			w := cw[ch][i]
			if w == 0 {
				continue
			}
			for k, v := range psfs[i] {
				p[k] += w * v
			}
		}
		chPSF[ch] = p
	}
	lumPSF := make([]float64, N*N)
	for i := range lams {
		for k, v := range psfs[i] {
			lumPSF[k] += lw[i] * v
		}
	}

	// --- Bild ---
	var img *Img
	// Große Bilder (Fotos über mehrere Grad): Bildraster vergröbern (2er-Potenzen), PSF entsprechend binnen
	kBin := 1
	night := c.Image.Source == "night"
	nightW := c.Image.WidthArcmin
	if night && nightW < 300 {
		nightW = 1200 // Nachtszene: Standard 20° breit
	}
	if (c.Image.Source == "upload" && c.Image.DataURL != "") || night {
		wa := c.Image.WidthArcmin
		if night {
			wa = nightW
		}
		for wa/(dth*float64(kBin)) > 1400 && kBin < 16 && N/(2*kBin) >= 64 {
			kBin *= 2
		}
	}
	idth := dth * float64(kBin)
	iN := N
	if kBin > 1 {
		for ch := 0; ch < 3; ch++ {
			chPSF[ch] = binPSF(chPSF[ch], N, kBin)
		}
		iN = N / kBin
		res.Notes = append(res.Notes, fmt.Sprintf("Großes Bild: Netzhautbild mit %.2f′/Pixel gerechnet (PSF-Raster %.2f′)", idth, dth))
	}
	if c.Image.Source == "upload" && c.Image.DataURL != "" {
		var note string
		img, note, err = DecodeImage(c.Image.DataURL, c.Image.WidthArcmin, idth, 1400)
		if err != nil {
			return nil, err
		}
		if note != "" {
			res.Warnings = append(res.Warnings, note)
		}
	} else if night {
		img = NightScene(nightW, idth)
		res.Notes = append(res.Notes, fmt.Sprintf("Nachtszene %.0f° breit: Scheinwerfer und Laternen etwa 10⁴-fach heller als die Straße; Halos und Schleierblendung hängen von Pupille, Streulicht und IOL-Design ab", nightW/60))
	} else {
		img = LandoltChart(c.Image.Rows, dth, c.Image.Contrast, c.Image.Seed)
	}
	// PSF-Ausschnitt (Energie ≥ 99.5 % bzw. max. Größe)
	cropRef := lumPSF
	if kBin > 1 {
		cropRef = binPSF(lumPSF, N, kBin)
	}
	K := cropSize(cropRef, iN, img.W, img.H)
	out := newImg(img.W, img.H, 0)
	out.Arcmin = idth
	out.Labels = img.Labels
	trans := 0.0
	gl := c.Sim.Glare
	thetaE := float64(K) / 2 * idth / 60 // Rand des PSF-Ausschnitts (Grad)
	useTail := gl.Enable || night
	var lumParts tailParts
	thetaG := float64(iN) / 2 * idth / 60
	for ch := 0; ch < 3; ch++ {
		src := chPSF[ch]
		floorE := 0.0
		if useTail {
			// zurückgefaltetes Weitwinkel-Streulicht aus dem Raster nehmen; es geht als Ausläufer ins Bild
			src, floorE = removeFloor(src, iN)
		}
		crop, inside, _ := cropPSF(src, iN, K)
		_, _, total := cropPSF(chPSF[ch], iN, K)
		veil := total - inside
		if useTail {
			// Weitwinkelanteil der Trübungen (im Pupillenraster nicht auflösbar): dem Kern entziehen
			sw := pr.Model.WideScatter
			for i := range crop {
				crop[i] *= 1 - sw
			}
			tp := tailParts{Crop: (veil - floorE) * (1 - sw), Floor: floorE * (1 - sw), Wide: total * sw, ThetaG: thetaG}
			if tp.Crop < 0 {
				tp.Crop = 0
			}
			lumParts.Crop += tp.Crop / 3
			lumParts.Floor += tp.Floor / 3
			lumParts.Wide += tp.Wide / 3
			core := Convolve(img.C[ch], img.W, img.H, crop, K, 0)
			tail, F := glareTail(img.C[ch], img.W, img.H, idth, thetaE, total, tp, gl)
			f := 1.0
			if total > 0 {
				f = 1 - F/total
			}
			for i := range core {
				core[i] = f*core[i] + tail[i]
			}
			out.C[ch] = core
		} else {
			out.C[ch] = Convolve(img.C[ch], img.W, img.H, crop, K, veil)
		}
		trans += total / 3
	}
	var strayKV []KV
	if gl.Enable {
		tn := math.Max(trans, 1e-9)
		rel := tailParts{Crop: lumParts.Crop / tn, Floor: lumParts.Floor / tn, Wide: lumParts.Wide / tn, ThetaG: thetaG}
		ls := StraylightLogS(gl.AgeY, gl.Pigment, rel, math.Max(thetaE, 0.05))
		strayKV = append(strayKV, KV{"Streulicht log(s) bei 7° (C-Quant-Bereich)", fmt.Sprintf("%.2f (physiologisch %.2f bei %.0f J., p = %.1f)", ls, StraylightLogS(gl.AgeY, gl.Pigment, tailParts{}, 1), gl.AgeY, gl.Pigment)})
	}
	scale := 1.0
	if c.Sim.Normalize && trans > 0.02 {
		scale = 1 / trans
	}
	for ch := 0; ch < 3; ch++ {
		for i := range out.C[ch] {
			out.C[ch][i] *= scale
		}
	}
	// Bildgröße wie auf der Netzhaut: gegenüber dem emmetropen Standardauge skalieren
	if c.Sim.RetinaSize && pr.Geo.RetinaUmPerArcmin > 0 {
		out = rescaleImg(out, pr.Geo.RetinaUmPerArcmin/StdRetinaUmPerArcmin)
	}
	// Beschriftungsstreifen scharf übernehmen
	for y := 0; y < out.H; y++ {
		for x := 0; x < out.LabelW && x < out.W; x++ {
			for ch := 0; ch < 3; ch++ {
				out.C[ch][y*out.W+x] = 1
			}
		}
	}
	drawLabels(img, 0.25)
	drawLabels(out, 0.25)
	umpp := pr.Geo.RetinaUmPerArcmin * idth
	apx := idth
	if c.Sim.RetinaSize && pr.Geo.RetinaUmPerArcmin > 0 {
		// Bild steht im Netzhautmaßstab des Standardauges: ein Pixel = feste Netzhautstrecke
		umpp = StdRetinaUmPerArcmin * idth
		apx = idth * StdRetinaUmPerArcmin / pr.Geo.RetinaUmPerArcmin
	}
	if c.Sim.ShowFovea {
		drawFovea(out, umpp)
	}
	drawScaleBar(out, umpp, c.Sim.Retinal)
	res.InputImage = EncodePNG(img, false, 1)
	res.RetinaImage = EncodePNG(out, c.Sim.Retinal, 1)
	res.UmPerPixel = umpp
	res.ArcminPerPixel = apx
	res.ImageWidth, res.ImageHeight = img.W, img.H
	res.RetinaWidth, res.RetinaHeight = out.W, out.H

	// --- PSF-Bild (Luminanz, log) ---
	res.PSFImage, res.PSFHalfArcmin, res.PSFBarArcmin = psfImage(lumPSF, N, dth, pr.Geo.RetinaUmPerArcmin)

	// --- Wellenfront / Zernike ---
	rn := pr.Geo.REP
	zc := FitZernike(refPupil.BaseOPD, refPupil.N, refPupil.DP, rn, 6)
	for j, v := range zc {
		n, m := ZernikeNM(j)
		res.Zernike = append(res.Zernike, ZernikeTerm{J: j, N: n, M: m, Name: ZernikeName(j), Um: v})
	}
	res.WavefrontImage = wavefrontImage(refPupil, zc, rn)
	rf := RefractionFromZernike(zc, rn)
	dSpec := (pr.Geo.ZEP + 12) / 1000
	toSpec := func(F float64) float64 { return Vertex(F, dSpec) }
	sS := toSpec(rf.Sph)
	cS := toSpec(rf.Sph+rf.Cyl) - sS
	res.Refraction = map[string]float64{
		"M": rf.M, "J0": rf.J0, "J45": rf.J45, "sph": rf.Sph, "cyl": rf.Cyl, "axis": rf.Axis,
		"sphSpec": sS, "cylSpec": cS, "mParax": rf.MParax, "mParaxSpec": toSpec(rf.MParax),
	}
	// --- MTF ---
	mtfF, mtfR, mtfH, mtfV, mtfS := radialOTF(lumPSF, N, dth)
	dl := func(f float64) float64 { return mtfDL(f, 2*pr.Geo.REP, pr.RefNm) }
	va := estimateVA(mtfF, mtfS)
	res.MTFSVG = mtfSVG(mtfF, mtfR, mtfH, mtfV, dl)
	res.ZernikeSVG = zernikeSVG(res.Zernike)
	res.SchematicSVG = SchematicSVG(pr)

	// --- Kennzahlen ---
	strehl := strehlRatio(refPupil)
	hoa := 0.0
	tot := 0.0
	for j, v := range zc {
		n, _ := ZernikeNM(j)
		if n >= 3 {
			hoa += v * v
		}
		if n >= 2 {
			tot += v * v
		}
	}
	z := pr.Geo
	kv := func(n, f string, a ...interface{}) { res.Metrics = append(res.Metrics, KV{n, fmt.Sprintf(f, a...)}) }
	kv("Refraktion (Brillenebene 12 mm)", "%+.2f / %+.2f × %.0f°", sS, cS, rf.Axis)
	kv("Sphärisches Äquivalent (Zernike / paraxial)", "%+.2f / %+.2f dpt", toSpec(rf.M), toSpec(rf.MParax))
	kv("J0 / J45", "%+.2f / %+.2f dpt", rf.J0, rf.J45)
	kv("Geschätzter Visus (MTF × neuronale Schwelle)", "%s (logMAR %.2f)", fmtVisus(math.Round(va*100)/100), -math.Log10(math.Max(va, 0.01)))
	kv(fmt.Sprintf("Strehl-Verhältnis (λ=%.0f nm, inkl. Profile)", pr.RefNm), "%.3f", strehl)
	res.Metrics = append(res.Metrics, strayKV...)
	kv("RMS Wellenfront gesamt (n≥2) / HOA (n≥3)", "%.3f / %.3f µm", math.Sqrt(tot), math.Sqrt(hoa))
	kv("Sphärische Aberration Z(4,0)", "%+.3f µm", zc[12])
	kv("Koma (vert./horiz.)", "%+.3f / %+.3f µm", zc[7], zc[8])
	kv("Eintrittspupille Ø / Lage", "%.2f mm / %.2f mm hinter HH-Scheitel", 2*z.REP, z.ZEP)
	kv("Irisöffnung Ø (physisch)", "%.2f mm", 2*z.IrisR)
	if cr := pr.Model.CAIRS; cr != nil {
		kv("CAIRS: Keratometrie vorher → nachher (K1 / K2 / Kmax)", "%.1f / %.1f / %.1f → %.1f / %.1f / %.1f dpt", cr.Before[0], cr.Before[1], cr.Before[2], cr.After[0], cr.After[1], cr.After[2])
	}
	kv("Netzhautmaßstab", "%.2f µm/′ (%.0f µm/°)", z.RetinaUmPerArcmin, z.RetinaUmPerArcmin*60)
	{
		g := fmt.Sprintf("%+.1f %% gegenüber emmetropem Standardauge", (z.RetinaUmPerArcmin/StdRetinaUmPerArcmin-1)*100)
		if c.Spectacles.Enable || c.Contact.Enable {
			what := "Brille"
			if c.Contact.Enable && !c.Spectacles.Enable {
				what = "Kontaktlinse"
			} else if c.Contact.Enable {
				what = "Brille + Kontaktlinse"
			}
			g = fmt.Sprintf("%+.1f %% durch %s (Vergleich ohne Korrektur), %s", (z.RetinaUmPerArcmin/z.BareUmPerArcmin-1)*100, what, g)
		}
		kv("Netzhautbildgröße", "%s", g)
	}
	kv("Transmission (inkl. Trübungen)", "%.1f %%", math.Min(trans, 1)*100)
	kv("Bildausschnitt", "%.0f′ × %.0f′ (%.0f × %.0f µm Netzhaut)", float64(img.W)*idth, float64(img.H)*idth, float64(img.W)*umpp, float64(img.H)*umpp)
	if pr.Model.IOLPower != 0 {
		kv("IOL-Stärke", "%.2f dpt", pr.Model.IOLPower)
	}
	if ic := c.Lens.IOL; c.Lens.Type == "iol" {
		if fp := eye.FormulaPowers(ic.Const, 0, 0, 0, 0); len(fp) > 0 || ic.Const.SRKt > 0 {
			al, acd, kk := eye.PreopBiometry(c)
			var parts []string
			for _, f := range eye.FormulaPowers(ic.Const, al, acd, kk, ic.TargetD) {
				parts = append(parts, fmt.Sprintf("%s %.2f", f[0], f[1]))
			}
			rt := "Raytracing"
			if !ic.AutoPower {
				rt = "eingesetzt"
			}
			name := ic.Model
			if name == "" {
				name = "eigene Konstanten"
			}
			kv(fmt.Sprintf("IOL-Formeln für Ziel %+.2f dpt (%s)", ic.TargetD, name), "%s · %s %.2f dpt (AL %.2f mm, VKT %.2f mm, K %.2f dpt)",
				strings.Join(parts, " · "), rt, pr.Model.IOLPower, al, acd, kk)
		}
	}
	kv("Wellenlängen", "%v nm", lams)
	kv("PSF-Raster", "N=%d, %.3f′/px, Pupille %.0f Abtastpunkte", N, dth, 2*z.REP/refPupil.DP)
	res.ElapsedMs = time.Since(t0).Milliseconds()
	return res, nil
}

// cropSize wählt die PSF-Ausschnittsgröße (Zweierpotenz).
func cropSize(psf []float64, N, W, H int) int {
	total := 0.0
	for _, v := range psf {
		total += v
	}
	c := N / 2
	K := 64
	for K < N {
		in := 0.0
		for y := c - K/2; y < c+K/2; y++ {
			for x := c - K/2; x < c+K/2; x++ {
				in += psf[y*N+x]
			}
		}
		if in >= 0.995*total {
			break
		}
		K *= 2
	}
	if K > 1024 {
		K = 1024
	}
	return K
}

// cropPSF schneidet die PSF aus und dreht die y-Achse in Bildrichtung (Zeilen nach unten).
func cropPSF(psf []float64, N, K int) ([]float64, float64, float64) {
	out := make([]float64, K*K)
	c := N / 2
	in, total := 0.0, 0.0
	for _, v := range psf {
		total += v
	}
	for y := 0; y < K; y++ {
		// Die PSF liegt in Netzhautkoordinaten (Strahlrichtung): +y = Netzhaut oben = im Gesichtsfeld UNTEN,
		// also Bildzeile nach unten. +x = Untersucher-rechts auf der Netzhaut = im Gesichtsfeld des Patienten rechts.
		sy := c + (y - K/2)
		if sy < 0 || sy >= N {
			continue
		}
		for x := 0; x < K; x++ {
			sx := c + x - K/2
			if sx < 0 || sx >= N {
				continue
			}
			v := psf[sy*N+sx]
			out[y*K+x] = v
			in += v
		}
	}
	return out, in, total
}

func drawFovea(im *Img, umpp float64) {
	cx, cy := float64(im.W)/2, float64(im.H)/2
	for _, d := range []float64{350, 1500} { // Foveola, Fovea
		r := d / 2 / umpp
		for k := 0; k < 2000; k++ {
			a := 2 * math.Pi * float64(k) / 2000
			x := int(cx + r*math.Cos(a))
			y := int(cy + r*math.Sin(a))
			if x >= 0 && y >= 0 && x < im.W && y < im.H {
				im.C[0][y*im.W+x] = 0.9
				im.C[1][y*im.W+x] = 0.25
				im.C[2][y*im.W+x] = 0.1
			}
		}
	}
}

func drawScaleBar(im *Img, umpp float64, flipped bool) {
	// 50 oder 100 µm Balken unten rechts (vor eventueller Drehung)
	L := 100.0
	if L/umpp > float64(im.W)/3 {
		L = 50
	}
	px := int(L / umpp)
	h := maxI(2, im.H/150)
	x1 := im.W - 8
	x0 := x1 - px
	y0 := im.H - 8 - h
	if flipped { // nach Drehung soll der Balken unten rechts erscheinen
		x0, x1 = 8, 8+px
		y0 = 8
	}
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x1; x++ {
			if x >= 0 && y >= 0 && x < im.W && y < im.H {
				for c := 0; c < 3; c++ {
					im.C[c][y*im.W+x] = 0
				}
				im.C[0][y*im.W+x] = 0.8
			}
		}
	}
}

func maxI(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func psfImage(psf []float64, N int, dth, umPerArcmin float64) (string, float64, float64) {
	// Ausschnitt ±12′; bei breiten PSFs (starke Unschärfe) verdoppelt, bis ≥ 90 % der Energie im Bild liegen
	// (höchstens das ganze Feld). Logarithmisch über 4 Dekaden.
	halfA := 12.0
	total := 0.0
	for _, v := range psf {
		total += v
	}
	for {
		h := int(math.Min(float64(N/2), halfA/dth))
		in := 0.0
		for y := N/2 - h; y < N/2+h; y++ {
			for x := N/2 - h; x < N/2+h; x++ {
				in += psf[y*N+x]
			}
		}
		if in >= 0.9*total || h >= N/2 {
			break
		}
		halfA *= 2
	}
	half := int(math.Min(float64(N/2), halfA/dth))
	halfA = float64(half) * dth
	bar := 5.0 * halfA / 12
	if halfA > 12.5 {
		bar = math.Round(bar/5) * 5
	}
	S := 2 * half
	mx := 0.0
	for _, v := range psf {
		mx = math.Max(mx, v)
	}
	scale := 1
	if S < 256 {
		scale = int(math.Ceil(256 / float64(S)))
	}
	step := 1 // sehr große Ausschnitte ausdünnen (Maximum je Block)
	for S/step > 640 {
		step *= 2
	}
	if step > 1 {
		Sn := S / step
		small := make([]float64, N*N)
		for y := 0; y < Sn; y++ {
			for x := 0; x < Sn; x++ {
				m := 0.0
				for dy := 0; dy < step; dy++ {
					for dx := 0; dx < step; dx++ {
						m = math.Max(m, psf[(c0(N)-half+y*step+dy)*N+c0(N)-half+x*step+dx])
					}
				}
				small[(c0(N)-Sn/2+y)*N+c0(N)-Sn/2+x] = m
			}
		}
		psf, half, S, dth = small, Sn/2, Sn, dth*float64(step)
	}
	img := image.NewRGBA(image.Rect(0, 0, S*scale, S*scale))
	c := N / 2
	for y := 0; y < S; y++ {
		for x := 0; x < S; x++ {
			v := psf[(c-half+y)*N+c-half+x] / mx // wie wahrgenommen (Netzhaut oben = Gesichtsfeld unten)
			t := 0.0
			if v > 1e-4 {
				t = (math.Log10(v) + 4) / 4
			}
			col := viridis(t)
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					img.SetRGBA(x*scale+dx, y*scale+dy, col)
				}
			}
		}
	}
	// Skalenstrich
	px := int(bar / dth * float64(scale))
	for x := 6; x < 6+px && x < S*scale; x++ {
		for y := S*scale - 10; y < S*scale-7; y++ {
			img.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
		}
	}
	return pngURL(img), halfA, bar
}

func c0(n int) int { return n / 2 }

func wavefrontImage(pu *Pupil, zc []float64, rn float64) string {
	// Wellenfront (ohne Piston/Tilt) in µm, divergierende Skala
	N := pu.N
	half := int(math.Ceil(rn/pu.DP)) + 2
	S := 2 * half
	vals := make([]float64, S*S)
	mx := 0.0
	c := N / 2
	for y := 0; y < S; y++ {
		for x := 0; x < S; x++ {
			sy := c + half - 1 - y
			sx := c - half + x
			v := math.NaN()
			if sy >= 0 && sy < N && sx >= 0 && sx < N {
				o := pu.BaseOPD[sy*N+sx]
				if !math.IsNaN(o) {
					px := (float64(sx) - float64(N/2)) * pu.DP / rn
					py := (float64(sy) - float64(N/2)) * pu.DP / rn
					rho := math.Hypot(px, py)
					th := math.Atan2(py, px)
					w := -o * 1000
					for j := 0; j < 3 && j < len(zc); j++ {
						w -= zc[j] * Zernike(j, math.Min(rho, 1), th)
					}
					v = w
					mx = math.Max(mx, math.Abs(w))
				}
			}
			vals[y*S+x] = v
		}
	}
	sz := 256
	img := image.NewRGBA(image.Rect(0, 0, sz, sz))
	for y := 0; y < sz; y++ {
		for x := 0; x < sz; x++ {
			v := vals[(y*S/sz)*S+x*S/sz]
			if math.IsNaN(v) || mx == 0 {
				img.SetRGBA(x, y, color.RGBA{0, 0, 0, 0})
				continue
			}
			img.SetRGBA(x, y, diverging(v/mx))
		}
	}
	return pngURL(img)
}

func strehlRatio(pu *Pupil) float64 {
	// Maximum der tatsächlichen PSF / Maximum der PSF gleicher Amplitude ohne Phasenfehler
	N := pu.N
	psf := pu.PSF()
	mx := 0.0
	for _, v := range psf {
		mx = math.Max(mx, v)
	}
	ideal := &Pupil{N: N, DP: pu.DP, Re: make([]float64, N*N), Im: make([]float64, N*N), Ideal: pu.Ideal, REP: pu.REP}
	for k := range pu.Re {
		ideal.Re[k] = math.Hypot(pu.Re[k], pu.Im[k])
	}
	ip := ideal.PSF()
	imx := 0.0
	for _, v := range ip {
		imx = math.Max(imx, v)
	}
	if imx == 0 {
		return 0
	}
	return mx / imx
}

// radialMTF: radial gemittelte MTF, horizontale/vertikale Schnitte sowie radial gemittelter
// Realteil der auf die schärfste Bildlage (contrastCentre) zentrierten OTF – Kontrastumkehr wird negativ.
func radialMTF(psf []float64, N int, dth float64) (f, rad, hor, ver []float64) {
	f, rad, hor, ver, _ = radialOTF(psf, N, dth)
	return
}

// contrastCentre: Bezugspunkt der vorzeichenrichtigen MTF. Eine reine Bildverschiebung kostet keinen Visus; bei Koma
// liegt der Schwerpunkt der Punktbildfunktion aber neben der schärfsten Stelle, und die Verschiebung erschiene als
// Kontrastverlust. Gesucht wird deshalb der Punkt mit dem größten, nach der neuronalen Empfindlichkeit gewichteten
// Kontrast; Start am Schwerpunkt und am Maximum. Kontrastumkehr (z. B. bei Defokus) bleibt dabei erhalten.
func contrastCentre(a []complex128, N int, dc, df, sx, sy float64, psf []float64) (float64, float64) {
	type pt struct{ fx, fy, re, im float64 }
	var ps []pt
	for j := 0; j < N; j++ {
		fy := j
		if j > N/2 {
			fy = j - N
		}
		if fy < 0 || float64(fy)*df > 50 { // Halbebene genügt (reelle PSF)
			continue
		}
		for i := 0; i < N; i++ {
			fx := i
			if i > N/2 {
				fx = i - N
			}
			r := math.Hypot(float64(fx), float64(fy)) * df
			if r <= 0 || r > 50 {
				continue
			}
			w := neuralCSF(r) / r / dc
			ps = append(ps, pt{float64(fx) * 2 * math.Pi / float64(N), float64(fy) * 2 * math.Pi / float64(N), w * real(a[j*N+i]), w * imag(a[j*N+i])})
		}
	}
	val := func(x, y float64) float64 {
		s := 0.0
		for _, p := range ps {
			sn, cs := math.Sincos(p.fx*x + p.fy*y)
			s += p.re*cs - p.im*sn
		}
		return s
	}
	climb := func(x, y float64) (float64, float64, float64) {
		b := val(x, y)
		for st := 4.0; st > 0.05; st /= 2 {
			for n, ok := 0, true; ok && n < 40; n++ {
				ok = false
				for _, d := range [][2]float64{{st, 0}, {-st, 0}, {0, st}, {0, -st}} {
					if v := val(x+d[0], y+d[1]); v > b*(1+1e-9) {
						b, x, y, ok = v, x+d[0], y+d[1], true
						break
					}
				}
			}
		}
		return x, y, b
	}
	m := 0
	for i, v := range psf {
		if v > psf[m] {
			m = i
		}
	}
	x1, y1, b1 := climb(sx, sy)
	x2, y2, b2 := climb(float64(m%N-N/2), float64(m/N-N/2))
	if b2 > b1*(1+1e-6) {
		return x2, y2
	}
	return x1, y1
}

func radialOTF(psf []float64, N int, dth float64) (f, rad, hor, ver, signed []float64) {
	a := make([]complex128, N*N)
	sx, sy, st := 0.0, 0.0, 0.0
	for j := 0; j < N; j++ {
		for i := 0; i < N; i++ {
			v := psf[j*N+i]
			sx += v * float64(i-N/2)
			sy += v * float64(j-N/2)
			st += v
		}
	}
	cx, cy := sx/st, sy/st
	// in FFT-Ursprung verschieben (ifftshift)
	for j := 0; j < N; j++ {
		for i := 0; i < N; i++ {
			a[((j+N/2)%N)*N+(i+N/2)%N] = complex(psf[j*N+i], 0)
		}
	}
	fft.FFT2(a, N, N, false)
	dc := real(a[0])
	df := 1 / (float64(N) * dth / 60) // cpd pro Bin
	nb := int(math.Min(float64(N/2), 80/df))
	cx, cy = contrastCentre(a, N, dc, df, cx, cy, psf)
	sum := make([]float64, nb+1)
	ssum := make([]float64, nb+1)
	cnt := make([]float64, nb+1)
	for j := 0; j < N; j++ {
		fy := j
		if j > N/2 {
			fy = j - N
		}
		for i := 0; i < N; i++ {
			fx := i
			if i > N/2 {
				fx = i - N
			}
			r := math.Hypot(float64(fx), float64(fy))
			b := int(math.Round(r))
			if b > nb {
				continue
			}
			v := a[j*N+i] / complex(dc, 0)
			ph := 2 * math.Pi * (float64(fx)*cx + float64(fy)*cy) / float64(N)
			rv := real(v)*math.Cos(ph) - imag(v)*math.Sin(ph)
			sum[b] += math.Hypot(real(v), imag(v))
			ssum[b] += rv
			cnt[b]++
		}
	}
	for b := 0; b <= nb; b++ {
		f = append(f, float64(b)*df)
		rad = append(rad, sum[b]/math.Max(cnt[b], 1))
		signed = append(signed, ssum[b]/math.Max(cnt[b], 1))
		hor = append(hor, math.Hypot(real(a[b]), imag(a[b]))/dc)
		ver = append(ver, math.Hypot(real(a[b*N]), imag(a[b*N]))/dc)
	}
	return
}

// mtfDL: beugungsbegrenzte MTF einer Kreispupille (D mm, λ nm), f in cpd.
func mtfDL(f, D, lam float64) float64 {
	fc := D / (lam * 1e-6) * math.Pi / 180 // cpd
	s := f / fc
	if s >= 1 {
		return 0
	}
	return 2 / math.Pi * (math.Acos(s) - s*math.Sqrt(1-s*s))
}

// neuronale Kontrastempfindlichkeit (Näherung an interferometrische Messungen):
// Schwelle 1 bei ~60 cpd.
func neuralCSF(f float64) float64 { return 250 * math.Exp(-0.092*f) }

// estimateVA: erste Grenzfrequenz, bei der MTF·CSF_neural unter 1 fällt → Dezimalvisus = f/30.
// (Pseudo-Auflösung jenseits eines Kontrastnulldurchgangs wird bewusst ignoriert.)
// recognitionFactor: Erkennen der Landolt-Lücke erfordert einen Kontrast oberhalb der reinen
// Detektionsschwelle (Faktor ~2).
const recognitionFactor = 2.0

func estimateVA(f, mtf []float64) float64 {
	k := recognitionFactor
	for i := 1; i < len(f); i++ {
		p0 := mtf[i-1] * neuralCSF(f[i-1])
		p1 := mtf[i] * neuralCSF(f[i])
		if p0 >= k && p1 < k {
			t := (p0 - k) / (p0 - p1)
			return (f[i-1] + t*(f[i]-f[i-1])) / 30
		}
	}
	if len(f) > 0 && mtf[len(mtf)-1]*neuralCSF(f[len(f)-1]) >= k {
		return f[len(f)-1] / 30
	}
	return 0
}

func csfMS(f float64) float64 { // Mannos-Sakrison
	return 2.6 * (0.0192 + 0.114*f) * math.Exp(-math.Pow(0.114*f, 1.1))
}

// ThroughFocus berechnet Defokuskurve (Vergenz in Brillenebene) mit Visusschätzung.
type TFPoint struct {
	VergenceD float64 `json:"vergenceD"`
	VA        float64 `json:"va"`
	LogMAR    float64 `json:"logMAR"`
	VSMTF     float64 `json:"vsmtf"`
}

type TFResult struct {
	Points []TFPoint `json:"points"`
	SVG    string    `json:"svg"`
	Notes  []string  `json:"notes"`
}

// throughFocusGrid: Raster der Defokuskurve. Die Abtastung ist so fein, dass die ganze Pupille ins Feld λ/Δθ passt und
// die MTF bis 80 Zyklen/Grad frei von Überfaltung bleibt (1/Δθ ≥ D/λ + 80).
func throughFocusGrid(rep, lamNm float64) (N int, dth float64) {
	fc := 2 * rep / (lamNm * 1e-6) * math.Pi / 180 // Grenzfrequenz (Zyklen/Grad)
	dth = math.Min(0.25, 60/(fc+80))
	N = 256
	for float64(N)*dth < 48 {
		N *= 2
	}
	return
}

func ThroughFocus(c eye.Config, from, to, step float64) (*TFResult, error) {
	pr, err := Prepare(c)
	if err != nil {
		return nil, err
	}
	lams := []float64{450, 475, 500, 525, 550, 575, 600, 625, 650}
	if c.Sim.Spectral == "mono" {
		lams = []float64{pr.RefNm}
	}
	N, dth := throughFocusGrid(pr.Geo.REP, lams[0])
	D := dth * arcminRad
	ws := make([]float64, len(lams))
	s := 0.0
	for i, l := range lams {
		ws[i] = vLambda(l)
		s += ws[i]
	}
	type pc struct {
		cd  *coarseData
		lam float64
	}
	var cds []pc
	for _, l := range lams {
		cd, _, err := traceCoarse(pr.Model, pr.Geo, pr.Launch, l, maxI(64, c.Sim.CoarseN), pr.Screens, pr.P, pr.R)
		if err == nil {
			pr.untilt(cd)
		}
		if err != nil {
			return nil, err
		}
		cds = append(cds, pc{cd, l})
	}
	dSpec := (pr.Geo.ZEP + 12) / 1000
	// Referenz beugungsbegrenzt
	dl := func(f float64) float64 { return mtfDL(f, 2*pr.Geo.REP, 555) }
	ref := 0.0
	for f := 0.5; f < 60; f += 0.5 {
		ref += dl(f) * csfMS(f)
	}
	res := &TFResult{}
	var vs []float64
	for v := from; v <= to+1e-9; v += step {
		vs = append(vs, v)
	}
	sort.Float64s(vs)
	for _, v := range vs {
		// Vergenz v in Brillenebene → Vergenz in EP-Ebene
		vEP := v / (1 - dSpec*v)
		psf := make([]float64, N*N)
		for i, p := range cds {
			pu := buildPupil(pr.Model, pr.Geo, p.cd, pr.Screens, p.lam, PupilOpts{N: N, DTheta: D, StilesCraw: c.Sim.StilesCrawford, ExtraDefocus: vEP / 1000})
			ps := pu.PSF()
			for k := range psf {
				psf[k] += ws[i] / s * ps[k]
			}
		}
		f, mtf, _, _, sgn := radialOTF(psf, N, dth)
		va := estimateVA(f, sgn)
		num := 0.0
		for i := range f {
			if f[i] > 0 && f[i] < 60 {
				num += mtf[i] * csfMS(f[i]) * (f[1] - f[0]) / 0.5
			}
		}
		res.Points = append(res.Points, TFPoint{VergenceD: v, VA: va, LogMAR: -math.Log10(math.Max(va, 0.01)), VSMTF: num / ref})
	}
	res.SVG = throughFocusSVG(res.Points)
	res.Notes = pr.Notes
	return res, nil
}

// preopRefraction: paraxiale Refraktion (sphärisches Äquivalent, Brillenebene) des Auges ohne den refraktiven
// Eingriff, mit natürlicher Linse.
func preopRefraction(c eye.Config) (float64, error) {
	cc := c
	cc.Cornea.Refractive.Enable = false
	cc.Spectacles.Enable, cc.Contact.Enable = false, false
	cc.AddOn.Enable = false
	if cc.Lens.Type != "navarro" && cc.Lens.Type != "grin" {
		cc.Lens.Type = "navarro"
	}
	cc.View.AccommodationD = 0
	m, err := eye.Build(cc, eye.BuildOpts{IrisR: 100})
	if err != nil {
		return 0, err
	}
	return paraxialRefraction(m, 555)
}

// solveAxialLength: Achsenlänge, bei der das Auge vor dem Eingriff die Refraktion target hatte.
func solveAxialLength(c eye.Config, target float64) (float64, error) {
	f := func(al float64) (float64, error) {
		cc := c
		cc.Eye.AxialLength = al
		r, err := preopRefraction(cc)
		return r - target, err
	}
	a0, a1 := c.Eye.AxialLength, c.Eye.AxialLength+1
	f0, err := f(a0)
	if err != nil {
		return 0, err
	}
	for i := 0; i < 12 && math.Abs(f0) > 0.002; i++ {
		f1, err := f(a1)
		if err != nil {
			return 0, err
		}
		if f1 == f0 {
			break
		}
		a0, a1, f0 = a1, a1-f1*(a1-a0)/(f1-f0), f1
		if a1 < 15 || a1 > 40 {
			return 0, fmt.Errorf("keine plausible Achsenlänge gefunden")
		}
	}
	return a0, nil
}

// SolveIOL berechnet die IOL-Stärke für die Zielrefraktion (555 nm): paraxial oder auf die Wellenfront-Refraktion
// bei der eingestellten Pupille (SolveMode "zernike").
func SolveIOL(c eye.Config) (float64, error) {
	if rc := c.Cornea.Refractive; rc.Enable && rc.AutoAL {
		// Achsenlänge wie in Prepare an die Korrektur anpassen (direkter Aufruf über die API)
		if al, err := solveAxialLength(c, rc.SphD+rc.CylD/2); err == nil {
			c.Eye.AxialLength = al
		}
		c.Cornea.Refractive.AutoAL = false
	}
	cc := c
	cc.Cornea.Refractive.AutoAL = false
	cc.Lens.IOL.AutoPower = false
	// Stärke für die geplante Lage (Fehllagen sollen sich in der Refraktion zeigen, nicht wegkorrigiert werden)
	cc.Lens.IOL.Reversed, cc.Lens.IOL.RotationDeg = false, 0
	cc.Spectacles.Enable = false
	cc.Contact.Enable = false
	cc.View.PupilMm = 3
	cc.View.FieldXDeg, cc.View.FieldYDeg = 0, 0
	cc.View.ObjectDistM = 0
	target := c.Lens.IOL.TargetD
	f := func(P float64) (float64, error) {
		cc.Lens.IOL.PowerD = P
		m, err := eye.Build(cc, eye.BuildOpts{IrisR: 100})
		if err != nil {
			return 0, err
		}
		return paraxialRefraction(m, 555)
	}
	p0, p1 := 15.0, 25.0
	if c.Lens.IOL.SolveMode == "zernike" {
		// erst paraxial lösen, dann auf die Wellenfront-Refraktion (sphärisches Äquivalent, minimale RMS) bei der
		// gewählten Pupille nachführen: enthält die sphärische Aberration (z. B. nach LASIK)
		pp := c
		pp.Lens.IOL.SolveMode = ""
		px, err := SolveIOL(pp)
		if err != nil {
			return 0, err
		}
		pup := c.Lens.IOL.SolvePupilMm
		if pup <= 0 {
			pup = 3.5
		}
		zc := cc
		zc.View.PupilMm = pup
		f = func(P float64) (float64, error) {
			zc.Lens.IOL.PowerD = P
			pr, err := Prepare(zc)
			if err != nil {
				return 0, err
			}
			pu, _, err := pr.PupilAt(555, PupilOpts{N: 128, DTheta: 0.3 * arcminRad})
			if err != nil {
				return 0, err
			}
			k := FitZernike(pu.BaseOPD, pu.N, pu.DP, pr.Geo.REP, 6)
			rf := RefractionFromZernike(k, pr.Geo.REP)
			return Vertex(rf.M, (pr.Geo.ZEP+12)/1000), nil
		}
		p0, p1 = px, px+0.5
	}
	f0, err := f(p0)
	if err != nil {
		return 0, err
	}
	f1, err := f(p1)
	if err != nil {
		return 0, err
	}
	f0 -= target
	f1 -= target
	for k := 0; k < 30 && math.Abs(f1) > 1e-4; k++ {
		if f1 == f0 {
			break
		}
		p2 := p1 - f1*(p1-p0)/(f1-f0)
		p0, f0 = p1, f1
		p1 = p2
		v, err := f(p1)
		if err != nil {
			return 0, err
		}
		f1 = v - target
	}
	if math.Abs(f1) > 0.01 {
		return p1, fmt.Errorf("keine Konvergenz")
	}
	return p1, nil
}

// paraxialRefraction: sphärisches Äquivalent in der Brillenebene (12 mm) aus dem paraxialen Fokus, gemittelt über
// zwei senkrechte Meridiane (bei Astigmatismus sonst nur ein Hauptschnitt; schräge Achsen mitteln sich ebenso).
//
// Bei eingelesenen Karten würde ein Strahl dicht an der Mitte nur die Körnung der Karte messen (eine Unebenheit von
// 0,1 µm ergibt dort mehrere Dioptrien). Dann mitteln wir über die zentralen 2 mm; gegenüberliegende Strahlen heben
// dabei eine Verkippung der Fläche auf.
func paraxialRefraction(m *eye.Model, lam float64) (float64, error) {
	if m.Cfg.Cornea.Maps.Active() {
		var sum float64
		hs := []float64{0.5, 0.75, 1}
		for _, h := range hs {
			for a := 0.0; a < 360; a += 45 {
				v, err := paraxialMeridian(m, lam, a, h)
				if err != nil {
					return 0, err
				}
				sum += v
			}
		}
		return sum / float64(8*len(hs)), nil
	}
	var sum float64
	for _, ang := range []float64{0, 90} {
		v, err := paraxialMeridian(m, lam, ang, 0.02)
		if err != nil {
			return 0, err
		}
		sum += v
	}
	return sum / 2, nil
}

// paraxialMeridian: Fernpunktvergenz für einen achsnahen Strahl im Meridian ang (Grad, 90 = vertikal), h mm neben der Achse.
func paraxialMeridian(m *eye.Model, lam, ang, h float64) (float64, error) {
	ca, sa := math.Cos(ang*math.Pi/180), math.Sin(ang*math.Pi/180)
	// Objektvergenz suchen, bei der ein paraxialer Strahl auf der Netzhaut die Achse schneidet
	g := func(V float64) float64 { // V in dpt, an der Brillenebene (z=-12)
		var p, d optics.Vec3
		if math.Abs(V) < 1e-9 {
			p = optics.Vec3{X: h * ca, Y: h * sa, Z: zStart}
			d = optics.Vec3{Z: 1}
		} else {
			L := 1000 / V // mm, negativ: reelles Objekt vor der Brillenebene
			zo := -12 + L
			// Strahl von Objektpunkt auf der Achse durch Höhe h an der Brillenebene
			p = optics.Vec3{X: 0, Y: 0, Z: zo}
			d = optics.Vec3{X: h * ca, Y: h * sa, Z: -12 - zo}.Unit()
			if zo > -12 { // virtuelles Objekt hinter der Brillenebene
				p = optics.Vec3{X: h * ca, Y: h * sa, Z: zStart}
				d = optics.Vec3{X: -h * ca, Y: -h * sa, Z: zo - zStart}.Unit()
			}
		}
		r := m.Sys.Trace(p, d, lam, optics.TraceOpts{Until: m.RetinaIdx - 1, IgnoreStop: true})
		if !r.Valid {
			return math.NaN()
		}
		// Schnittpunkt mit der Achse in der Meridianebene (Komponente entlang des Meridians)
		pr := r.P.X*ca + r.P.Y*sa
		dr := r.D.X*ca + r.D.Y*sa
		zc := r.P.Z - pr*r.D.Z/dr
		return zc - m.ZRetina
	}
	v0, v1 := 0.0, -1.0
	g0, g1 := g(v0), g(v1)
	for k := 0; k < 40 && math.Abs(g1) > 1e-7; k++ {
		if math.IsNaN(g0) || math.IsNaN(g1) || g1 == g0 {
			return 0, fmt.Errorf("paraxialer Fokus nicht bestimmbar")
		}
		v2 := v1 - g1*(v1-v0)/(g1-g0)
		v0, g0 = v1, g1
		v1 = v2
		g1 = g(v1)
	}
	// Refraktion = Vergenz des Fernpunkts an der Brillenebene
	return v1, nil
}

// CalibrateLens passt den Linsenindex (phak) so an, dass die paraxiale Refraktion (sphärisches
// Äquivalent, Brillenebene, 555 nm) dem Zielwert entspricht.
func CalibrateLens(c eye.Config, targetSE float64) (float64, error) {
	if c.Lens.Type != "navarro" && c.Lens.Type != "grin" {
		return 0, fmt.Errorf("Kalibrierung nur für phake Augen")
	}
	cc := c
	cc.Spectacles.Enable = false
	cc.Contact.Enable = false
	cc.AddOn.Enable = false
	f := func(dn float64) (float64, error) {
		cc.Lens.NOffset = dn
		m, err := eye.Build(cc, eye.BuildOpts{IrisR: 100})
		if err != nil {
			return 0, err
		}
		v, err := paraxialRefraction(m, 555)
		return v - targetSE, err
	}
	x0, x1 := 0.0, 0.01
	f0, err := f(x0)
	if err != nil {
		return 0, err
	}
	f1, err := f(x1)
	if err != nil {
		return 0, err
	}
	for k := 0; k < 30 && math.Abs(f1) > 1e-4; k++ {
		if f1 == f0 {
			break
		}
		x2 := x1 - f1*(x1-x0)/(f1-f0)
		x0, f0 = x1, f1
		x1 = x2
		if f1, err = f(x1); err != nil {
			return 0, err
		}
	}
	if math.Abs(x1) > 0.08 {
		return x1, fmt.Errorf("unplausible Linsenindex-Korrektur %.3f – Biometrie/Refraktion prüfen", x1)
	}
	return x1, nil
}

// fitTilt passt eine Ebene an die grobe OPD innerhalb der Eintrittspupille an.
func fitTilt(cd *coarseData, rep float64) (float64, float64) {
	var sxx, syy, sxy, sx, sy, sxz, syz, sz, n float64
	for j := 0; j < cd.n; j++ {
		y := cd.x0 + float64(j)*cd.dc
		for i := 0; i < cd.n; i++ {
			x := cd.x0 + float64(i)*cd.dc
			v := cd.opd[j*cd.n+i]
			if math.IsNaN(v) || x*x+y*y > rep*rep {
				continue
			}
			sxx += x * x
			syy += y * y
			sxy += x * y
			sx += x
			sy += y
			sxz += x * v
			syz += y * v
			sz += v
			n++
		}
	}
	if n < 10 {
		return 0, 0
	}
	// zentrierte Normalgleichungen
	mx, my, mz := sx/n, sy/n, sz/n
	cxx, cyy, cxy := sxx/n-mx*mx, syy/n-my*my, sxy/n-mx*my
	cxz, cyz := sxz/n-mx*mz, syz/n-my*mz
	det := cxx*cyy - cxy*cxy
	if math.Abs(det) < 1e-18 {
		return 0, 0
	}
	return (cxz*cyy - cyz*cxy) / det, (cyz*cxx - cxz*cxy) / det
}

// untilt zieht die Fixations-Kippung von der groben OPD ab.
func (pr *Prepared) untilt(cd *coarseData) {
	if !pr.tiltOn {
		return
	}
	for j := 0; j < cd.n; j++ {
		y := cd.x0 + float64(j)*cd.dc
		for i := 0; i < cd.n; i++ {
			x := cd.x0 + float64(i)*cd.dc
			k := j*cd.n + i
			if !math.IsNaN(cd.opd[k]) {
				cd.opd[k] -= pr.TiltX*x + pr.TiltY*y
			}
		}
	}
}

// binPSF fasst k×k Pixel der zentrierten PSF zusammen (Energie bleibt erhalten, Zentrum bleibt bei N/2).
func binPSF(p []float64, N, k int) []float64 {
	M := N / k
	o := make([]float64, M*M)
	for y := 0; y < N; y++ {
		for x := 0; x < N; x++ {
			o[(y/k)*M+x/k] += p[y*N+x]
		}
	}
	return o
}

// blurHalfArcmin: Halbmesser des geometrischen Unschärfekreises (98. Perzentil der Wellenfrontsteigung in der
// Pupille, in Bogenminuten) aus dem groben Strahlraster.
func blurHalfArcmin(cd *coarseData, rep float64) float64 {
	var sl []float64
	n := cd.n
	for j := 1; j < n-1; j++ {
		y := cd.x0 + float64(j)*cd.dc
		for i := 1; i < n-1; i++ {
			x := cd.x0 + float64(i)*cd.dc
			if x*x+y*y > rep*rep {
				continue
			}
			a, b, c, d := cd.opd[j*n+i+1], cd.opd[j*n+i-1], cd.opd[(j+1)*n+i], cd.opd[(j-1)*n+i]
			if math.IsNaN(a) || math.IsNaN(b) || math.IsNaN(c) || math.IsNaN(d) {
				continue
			}
			sl = append(sl, math.Hypot(a-b, c-d)/(2*cd.dc))
		}
	}
	if len(sl) == 0 {
		return 0
	}
	sort.Float64s(sl)
	return sl[int(0.98*float64(len(sl)-1))] / arcminRad
}
