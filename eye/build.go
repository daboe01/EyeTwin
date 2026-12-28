// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package eye

import (
	"fmt"
	"math"
	"strings"
	"sync"

	"augenzwilling/optics"
)

// Model ist das gebaute optische System mit Metadaten.
type Model struct {
	Sys       *optics.System
	IrisIdx   int
	RetinaIdx int
	ZRetina   float64
	Vitreous  optics.Medium
	IOLPower  float64 // verwendete IOL-Brechkraft (dpt) falls IOL
	// WideScatter: Anteil des Lichts, den Trübungen in große Winkel (bis 30°) streuen – Streuer kleiner als das
	// Pupillenraster auflöst (Proteinaggregate, Fibrose). Wirkt nur auf Bild/Blendung und log(s), nicht auf den Visus.
	WideScatter float64
	Notes       []string
	Warnings    []string
	Cfg         Config
	CAIRS       *CAIRSResult // Zustand nach CAIRS (nil = kein Eingriff)
}

func (m *Model) note(f string, a ...interface{}) { m.Notes = append(m.Notes, fmt.Sprintf(f, a...)) }

// addWide kombiniert einen weiteren Weitwinkel-Streuanteil (unabhängige Streuer: 1 − Π(1 − s)).
func (m *Model) addWide(s float64) {
	if s > 0 {
		m.WideScatter = 1 - (1-m.WideScatter)*(1-math.Min(s, 0.95))
	}
}
func (m *Model) warn(f string, a ...interface{}) {
	m.Warnings = append(m.Warnings, fmt.Sprintf(f, a...))
}

func gauss2(x, y, cx, cy, s float64) float64 {
	return math.Exp(-((x-cx)*(x-cx) + (y-cy)*(y-cy)) / (2 * s * s))
}

// BuildOpts steuert den Aufbau.
type BuildOpts struct {
	BareEye        bool    // ohne Brille/Kontaktlinse (für Pupillenvergrößerung)
	IrisR          float64 // Irisradius (mm); 0 = unbegrenzt
	IOLPower       float64 // Überschreibt IOL-Stärke falls != NaN
	UseIOLOverride bool
}

// Build erzeugt das optische System.
func Build(c Config, o BuildOpts) (*Model, error) {
	orig := c // unverändert, für die Biometrie (sonst gingen abgeleitete Befunde doppelt ein)
	derived := deriveDiseases(&c)
	m := &Model{Cfg: c}
	for _, n := range derived {
		m.note("%s", n)
	}
	cc := c.Cornea
	um := 1e-3
	// Formstabile KL/Sklerallinse: vor dem Tränenfilm liegt die Tränenlinse (gleiche Brechzahl), nicht Luft.
	// Dünne Phasenstörungen der Oberfläche (Δn Luft/Tränenfilm) werden dann ausgeglichen.
	tearLens := c.Contact.Enable && !o.BareEye && (c.Contact.Type == "rgp" || c.Contact.Type == "scleral")
	dnAirTear := cc.NTear - 1
	if tearLens {
		dnAirTear = 0
	}

	// --- Medien ---
	tear := optics.Cauchy{Name: "Tränenfilm", Nd: cc.NTear, Vd: 55}
	epi := optics.Cauchy{Name: "Epithel", Nd: cc.NEpi, Vd: cc.VCornea}
	stroma := optics.Cauchy{Name: "Stroma", Nd: cc.NStroma, Vd: cc.VCornea}
	dm := optics.Cauchy{Name: "Descemet", Nd: cc.NDM, Vd: cc.VCornea}
	endo := optics.Cauchy{Name: "Endothel", Nd: cc.NEndo, Vd: cc.VCornea}
	aq := optics.Cauchy{Name: "Kammerwasser", Nd: c.Eye.NAqueous, Vd: c.Eye.VAqueous}
	vit := optics.Cauchy{Name: "Glaskörper", Nd: c.Eye.NVitreous, Vd: c.Eye.VVitreous}
	m.Vitreous = vit

	var surfs []*optics.Surface
	add := func(s *optics.Surface) *optics.Surface { surfs = append(surfs, s); return s }

	// --- Hornhaut-Vorderfläche (gemeinsame Form) ---
	antBase := optics.ToricBiconic(cc.AntRFlat, cc.AntRSteep, cc.AntAxis, cc.AntQ)
	var antExtra []optics.SagFunc
	kc := cc.Keratoconus
	comp := 0.0
	if kc.Enable {
		comp = math.Max(0, math.Min(1, kc.EpiCompPct/100))
		A := kc.AntUm * um * (1 - comp)
		antExtra = append(antExtra, func(x, y float64) float64 { return -A * gauss2(x, y, kc.X, kc.Y, kc.SigmaMm) })
		m.note("Keratokonus: Vorwölbung Stroma %.0f µm, Oberfläche %.0f µm (Epithel-Kompensation %.0f%%), Rückfläche %.0f µm", kc.AntUm, kc.AntUm*(1-comp), comp*100, kc.PostUm)
	}
	if cc.Maps.Anterior.Enable && cc.Maps.Anterior.CSV != "" {
		base, f, note, err := elevationSurface(cc.Maps.Anterior)
		if err != nil {
			return nil, fmt.Errorf("Vorderflächenkarte: %v", err)
		}
		antBase = base
		antExtra = []optics.SagFunc{f}
		m.note("Vorderflächenkarte: %s", note)
		if kc.Enable {
			m.warn("Keratokonus-Simulation wird bei importierter Vorderflächenkarte ignoriert (Vorderfläche)")
		}
	}
	antSag := func(x, y float64) float64 {
		s := antBase.Sag(x, y)
		for _, f := range antExtra {
			s += f(x, y)
		}
		return s
	}
	// CAIRS: die Form vor dem Eingriff steht in antSag; das Segment verändert Vorder- und Rückfläche
	var csFront, csBack, csMask optics.SagFunc
	var csCone coneShape
	var csAxis, csFrac, csFlat float64
	cairs := cc.CAIRS
	if cairs.Enable && (c.Keratoplasty.PK.Enable || c.Keratoplasty.Type == "pk") {
		cairs.Enable = false
		m.warn("CAIRS wird bei perforierender Keratoplastik ignoriert (das Transplantat ersetzt die Hornhaut)")
	}
	if cairs.Enable {
		if cc.Maps.Anterior.Enable && cc.Maps.Anterior.CSV != "" {
			csCone = fitCone(antSag)
			if csCone.A > 0.002 {
				m.note("CAIRS: Konus in der Karte bei (%.1f, %.1f) mm, Höhe %.0f µm, Breite σ %.1f mm", csCone.X, csCone.Y, csCone.A*1000, csCone.S)
			}
		} else if kc.Enable {
			csCone = coneShape{kc.AntUm * um * (1 - comp), kc.X, kc.Y, kc.SigmaMm}
		}
		csFront, csBack, csMask, csAxis, csFrac, csFlat = cairsEffect(cairs, csCone)
	}
	tearUm := cc.TearUm
	epiUm := cc.EpiUm
	cct := cc.CCTUm

	// Epithelkarte / Kompensation → Stroma-Vorderfläche
	var epiDelta optics.SagFunc // Abweichung der Epitheldicke vom Zentrum (mm)
	if cc.Maps.Epi.Enable && cc.Maps.Epi.CSV != "" {
		g, note, err := ParseMapCSV(cc.Maps.Epi.CSV, cc.Maps.Epi.Step, unitScale(cc.Maps.Epi.Units))
		if err != nil {
			return nil, fmt.Errorf("Epithelkarte: %v", err)
		}
		e0 := g.Eval(0, 0)
		epiUm = e0 / um
		epiDelta = func(x, y float64) float64 { return g.Eval(x, y) - e0 }
		m.note("Epithelkarte: %s (zentral %.0f µm)", note, epiUm)
	} else if kc.Enable && comp > 0 {
		A := kc.AntUm * um * comp
		epiDelta = func(x, y float64) float64 { return -A * gauss2(x, y, kc.X, kc.Y, kc.SigmaMm) }
	}

	zTear := 0.0
	zEpi := tearUm * um
	zStroma := (tearUm + epiUm) * um
	zPost := (tearUm + cct) * um

	// Hornhautrefraktive Chirurgie: Abtrag in der Stroma-Vorderfläche, das Epithel füllt einen Teil auf
	surfExtra := append([]optics.SagFunc{}, antExtra...)
	stromaExtra := append([]optics.SagFunc{}, antExtra...)
	rc := cc.Refractive
	var ablT optics.SagFunc
	if rc.Enable {
		var t0 float64
		ablT, t0, _ = rc.ablation(cc)
		comp := rc.epiComp()
		saF, _ := rc.inducedSA()
		surfExtra = append(surfExtra, func(x, y float64) float64 { return ablT(x, y)*(1-comp) + saF(x, y) })
		stromaExtra = append(stromaExtra, func(x, y float64) float64 { return ablT(x, y) + saF(x, y) })
		_ = t0
		ns, ws := refractiveNotes(cc)
		for _, n := range ns {
			m.note("%s", n)
		}
		for _, w := range ws {
			m.warn("%s", w)
		}
	}
	if cairs.Enable {
		surfExtra = append(surfExtra, csFront)
		stromaExtra = append(stromaExtra, csFront)
	}
	sTear := &optics.Surface{Name: "Tränenfilm", Group: "Hornhaut", Kind: optics.Refracting, Z0: zTear, Base: antBase, Extra: append([]optics.SagFunc{}, surfExtra...), After: tear, Tag: "tear"}
	sEpi := &optics.Surface{Name: "Epithel", Group: "Hornhaut", Kind: optics.Refracting, Z0: zEpi, Base: antBase, Extra: append([]optics.SagFunc{}, surfExtra...), After: epi, Tag: "epi"}
	if epiDelta != nil {
		stromaExtra = append(stromaExtra, epiDelta)
	}
	sStroma := &optics.Surface{Name: "Bowman/Stroma", Group: "Hornhaut", Kind: optics.Refracting, Z0: zStroma, Base: antBase, Extra: stromaExtra, After: stroma, Tag: "stroma"}
	// LASIK-Flap / SMILE-Kappe: Grenzfläche Stroma/Stroma (optisch neutral, Träger für Interface-Befunde)
	var flapIf *optics.Surface
	if rc.Enable && rc.Type != "prk" {
		fu := rc.FlapUm
		if fu <= 0 {
			fu = 110
		}
		name := "LASIK-Flap-Interface"
		if rc.Type == "smile" {
			name = "SMILE-Kappen-Interface"
		}
		flapIf = &optics.Surface{Name: name, Group: "Hornhaut", Kind: optics.Refracting, Z0: zEpi + fu*um, Base: antBase,
			Extra: append([]optics.SagFunc{}, stromaExtra...), After: stroma, Tag: "flapif"}
	}

	// --- Rückfläche ---
	postBase := optics.ToricBiconic(cc.PostRFlat, cc.PostRSteep, cc.PostAxis, cc.PostQ)
	var postExtra []optics.SagFunc
	if kc.Enable {
		P := kc.PostUm * um
		ps := kc.SigmaMm
		if kc.PostSigmaMm > 0 {
			ps = kc.PostSigmaMm
		}
		postExtra = append(postExtra, func(x, y float64) float64 { return -P * gauss2(x, y, kc.X, kc.Y, ps) })
	}
	if pe := cc.postEdema; pe.FocalUm > 0 {
		// zentrale Mehrdicke ist schon in der CCT; peripher fehlt der fokale Anteil
		A, sg := pe.FocalUm*um, pe.SigmaMm
		postExtra = append(postExtra, func(x, y float64) float64 { return -A * (1 - gauss2(x, y, 0, 0, sg)) })
	}
	if cc.Maps.Posterior.Enable && cc.Maps.Posterior.CSV != "" {
		base, f, note, err := elevationSurface(cc.Maps.Posterior)
		if err != nil {
			return nil, fmt.Errorf("Rückflächenkarte: %v", err)
		}
		postBase, postExtra = base, []optics.SagFunc{f}
		m.note("Rückflächenkarte: %s", note)
	} else if cc.Maps.Pachy.Enable && cc.Maps.Pachy.CSV != "" {
		g, note, err := ParseMapCSV(cc.Maps.Pachy.CSV, cc.Maps.Pachy.Step, unitScale(cc.Maps.Pachy.Units))
		if err != nil {
			return nil, fmt.Errorf("Pachymetriekarte: %v", err)
		}
		p0 := g.Eval(0, 0)
		cct = p0 / um
		zPost = (tearUm + cct) * um
		postBase = optics.Biconic{}
		postExtra = []optics.SagFunc{func(x, y float64) float64 { return antSag(x, y) + g.Eval(x, y) - p0 }}
		m.note("Pachymetriekarte: %s; Rückfläche = Vorderfläche + Dicke (zentral %.0f µm)", note, cct)
	}
	if cairs.Enable {
		zPost += cairs.CentralUm * um * cairs.dose()
		postExtra = append(postExtra, csBack)
	}
	zStromaPost := zPost - (cc.DMUm+cc.EndoUm)*um
	zDMPost := zPost - cc.EndoUm*um
	sStromaPost := &optics.Surface{Name: "Stroma/Descemet", Group: "Hornhaut", Kind: optics.Refracting, Z0: zStromaPost, Base: postBase, Extra: append([]optics.SagFunc{}, postExtra...), After: dm, Tag: "stromapost"}
	sDMPost := &optics.Surface{Name: "Descemet/Endothel", Group: "Hornhaut", Kind: optics.Refracting, Z0: zDMPost, Base: postBase, Extra: append([]optics.SagFunc{}, postExtra...), After: endo, Tag: "dm"}
	sEndo := &optics.Surface{Name: "Endothel/Kammerwasser", Group: "Hornhaut", Kind: optics.Refracting, Z0: zPost, Base: postBase, Extra: append([]optics.SagFunc{}, postExtra...), After: aq, Tag: "endo"}

	if cairs.Enable {
		postF := func(x, y float64) float64 {
			z := postBase.Sag(x, y)
			for _, f := range postExtra {
				z += f(x, y)
			}
			return z
		}
		vorn := func(x, y float64) float64 {
			z := antBase.Sag(x, y)
			for _, f := range surfExtra {
				z += f(x, y)
			}
			return z
		}
		vorher := func(x, y float64) float64 { return vorn(x, y) - csFront(x, y) }
		cr := &CAIRSResult{}
		cr.Before[0], cr.Before[1], cr.Before[2] = Keratometry(vorher)
		cr.After[0], cr.After[1], cr.After[2] = Keratometry(vorn)
		cr.Segment = func(y float64) (float64, float64) {
			w := csMask(0, y)
			z := zEpi + vorn(0, y) + cairs.DepthUm*um
			if w < 0.05 {
				return z, z
			}
			// schematisch: volle Segmentdicke, begrenzt durch die Rückfläche (das Wirtsgewebe wird verdrängt)
			return z, math.Max(z, math.Min(z+cairs.ThickUm*um*math.Sqrt(w), zPost+postF(0, y)-0.08))
		}
		m.CAIRS = cr
		// Hornhautdicke vor dem Eingriff an der dünnsten Stelle des Tunnels
		pachySeg := math.Inf(1)
		for r := cairs.InnerMm / 2; r <= cairs.OuterMm/2+0.01; r += 0.25 {
			for a := -cairs.ArcDeg / 2; a <= cairs.ArcDeg/2; a += 10 {
				x, y := r*math.Cos((csAxis+a)*math.Pi/180), r*math.Sin((csAxis+a)*math.Pi/180)
				t := (zPost - cairs.CentralUm*um*cairs.dose() + postF(x, y) - csBack(x, y)) - (zEpi + vorher(x, y))
				pachySeg = math.Min(pachySeg, t/um)
			}
		}
		ns, ws := cairs.notes(csAxis, csFrac, csFlat, pachySeg, csCone, cr.Before, cr.After)
		m.Notes = append(m.Notes, ns...)
		m.Warnings = append(m.Warnings, ws...)
		if S := hazeScatter(cairs.HazeGrade); S > 0 {
			a := OPDForScatter(S)
			scr := cachedField("cairshaze", 12, 15*um, cairs.Seed)
			sStroma.Phase = append(sStroma.Phase, func(x, y, lam float64) float64 {
				w := csMask(x, y)
				if w <= 0 {
					return 0
				}
				return a * w * scr.EvalBilinear(x, y)
			})
			m.note("CAIRS: Trübung am Segment Grad %.1f, Streuanteil %.0f %% (nur im Ring, wirkt erst bei weiter Pupille)", cairs.HazeGrade, S*100)
		}
	}

	// --- Keratoplastik ---
	guttaeClear := 0.0 // Radius ohne Guttae (Transplantat)
	var dsaekInterface *optics.Surface
	// Verfahren sind kombinierbar (z. B. DSAEK/DMEK nach PKP); "type" aus älteren Konfigurationen wird übernommen
	kp := c.Keratoplasty
	switch kp.Type {
	case "pk":
		kp.PK.Enable = true
	case "dsaek":
		kp.DSAEK.Enable = true
	case "dmek":
		kp.DMEK.Enable = true
	}
	if kp.PK.Enable {
		pk := kp.PK
		Rg := pk.DiamMm / 2
		graftAnt := optics.ToricBiconic(pk.AntRFlat, pk.AntRSteep, pk.AntAxis, pk.AntQ)
		graftAnt.DX, graftAnt.DY = pk.DX, pk.DY
		graftPost := optics.SphereBiconic(pk.PostR, 0)
		graftPost.DX, graftPost.DY = pk.DX, pk.DY
		mk := func(s *optics.Surface, shape optics.Biconic, step float64) {
			off := 0.0
			for k := 0; k < 72; k++ {
				a := 2 * math.Pi * float64(k) / 72
				x := pk.DX + Rg*math.Cos(a)
				y := pk.DY + Rg*math.Sin(a)
				off += s.Sag(x, y) - shape.Sag(x, y)
			}
			off /= 72
			s.Override = &optics.Override{CX: pk.DX, CY: pk.DY, Radius: Rg, Width: math.Max(pk.ScarMm, 0.05), Shape: shape, Offset: off - step}
		}
		st := pk.StepUm * um
		for _, s := range []*optics.Surface{sTear, sEpi, sStroma} {
			mk(s, graftAnt, st)
		}
		for _, s := range []*optics.Surface{sStromaPost, sDMPost, sEndo} {
			mk(s, graftPost, st)
		}
		guttaeClear = Rg
		if pk.ScarHaze > 0 {
			scr := cachedField(fmt.Sprintf("pkscar%v", pk.ScarMm), 12, 0.03, 101)
			amp := pk.ScarHaze * um
			sStroma.Phase = append(sStroma.Phase, func(x, y, lam float64) float64 {
				r := math.Hypot(x-pk.DX, y-pk.DY)
				w := math.Exp(-sq((r - Rg) / math.Max(pk.ScarMm/2, 0.05)))
				if w < 1e-3 {
					return 0
				}
				return amp * w * scr.EvalBilinear(x, y)
			})
		}
		m.note("PKP: Transplantat Ø %.2f mm, K %.2f/%.2f mm @%.0f°, Dezentrierung (%.2f, %.2f) mm, Stufe %.0f µm", pk.DiamMm, pk.AntRFlat, pk.AntRSteep, pk.AntAxis, pk.DX, pk.DY, pk.StepUm)
	}
	if kp.DSAEK.Enable {
		ds := kp.DSAEK
		Rg := ds.DiamMm / 2
		tc := ds.CenterUm * um
		te := ds.EdgeUm * um
		thick := func(x, y float64) float64 {
			r := math.Hypot(x-ds.DX, y-ds.DY)
			if r <= Rg {
				return tc + (te-tc)*(r/Rg)*(r/Rg)
			}
			return te * (1 - smooth(Rg, Rg+0.25, r))
		}
		// Host-Rückfläche wird Interface; Transplantat-Schichten dahinter
		// Interface = bisherige Wirts-Rückfläche (bei vorheriger PKP inkl. Transplantat-Rückfläche)
		ifc := *sStromaPost
		ifc.Name, ifc.Kind, ifc.Tag, ifc.After, ifc.Phase, ifc.Amp = "DSAEK-Interface", optics.Dummy, "dsaekif", nil, nil, nil
		ifc.Extra = append([]optics.SagFunc{}, sStromaPost.Extra...)
		if sStromaPost.Override != nil {
			o := *sStromaPost.Override
			o.Extra = append([]optics.SagFunc{}, o.Extra...)
			ifc.Override = &o
		}
		dsaekInterface = &ifc
		for _, s := range []*optics.Surface{sStromaPost, sDMPost, sEndo} {
			s.Z0 += tc
			addExtra(s, func(x, y float64) float64 { return thick(x, y) - tc })
		}
		zPost += tc
		guttaeClear = math.Max(guttaeClear, Rg)
		if ds.HazeRMSUm > 0 {
			scr := cachedField(fmt.Sprintf("dsaek%v", ds.HazeCorrUm), 12, math.Max(ds.HazeCorrUm, 5)*um, 202)
			amp := ds.HazeRMSUm * um
			dsaekInterface.Phase = append(dsaekInterface.Phase, func(x, y, lam float64) float64 {
				if math.Hypot(x-ds.DX, y-ds.DY) > Rg {
					return 0
				}
				return amp * scr.EvalBilinear(x, y)
			})
		}
		inGraft := func(x, y float64) float64 { return 1 - smooth(Rg-0.1, Rg+0.1, math.Hypot(x-ds.DX, y-ds.DY)) }
		var ifParts []string
		// Interface-Streuung (feinkörnig + grob, wie bei der Katarakt kalibriert über S = 1 − exp(−σφ²))
		for k, sc := range []struct {
			S    float64
			corr float64
			name string
		}{{ds.ScatterFine, 20, "fein"}, {ds.ScatterCoarse, 150, "grob"}} {
			if sc.S <= 0 {
				continue
			}
			f := cachedField(fmt.Sprintf("dsaekS%d", k), 12, sc.corr*um, 300+ds.Seed+int64(k))
			a := OPDForScatter(math.Min(sc.S, 0.98))
			dsaekInterface.Phase = append(dsaekInterface.Phase, func(x, y, lam float64) float64 { return a * inGraft(x, y) * f.EvalBilinear(x, y) })
			ifParts = append(ifParts, fmt.Sprintf("Streuung %s S=%.2f", sc.name, sc.S))
		}
		// Welligkeit des Interface: optisch nur über den Brechzahlsprung wirksam
		if ds.IfIrregUm > 0 && ds.IfDn != 0 {
			corr := math.Max(ds.IfIrregCorrMm, 0.05)
			f := cachedField("dsaekIf", 12, corr, 320+ds.Seed)
			a := ds.IfIrregUm * um * ds.IfDn
			dsaekInterface.Phase = append(dsaekInterface.Phase, func(x, y, lam float64) float64 { return a * inGraft(x, y) * f.EvalBilinear(x, y) })
			ifParts = append(ifParts, fmt.Sprintf("Welligkeit %.1f µm RMS (%.2f mm) × Δn %.3f", ds.IfIrregUm, corr, ds.IfDn))
		}
		// Unregelmäßige Transplantat-Rückfläche (Δn Stroma/Kammerwasser) – geraytract
		if ds.PostIrregUm > 0 {
			corr := math.Max(ds.PostIrregCorrMm, 0.1)
			f := cachedField("dsaekPost", 12, corr, 340+ds.Seed)
			a := ds.PostIrregUm * um
			irr := func(x, y float64) float64 { return a * inGraft(x, y) * f.EvalBilinear(x, y) }
			for _, s := range []*optics.Surface{sStromaPost, sDMPost, sEndo} {
				addExtra(s, irr)
			}
			ifParts = append(ifParts, fmt.Sprintf("Rückfläche unregelmäßig %.1f µm RMS (%.2f mm)", ds.PostIrregUm, corr))
		}
		// Trübung des vorderen Wirtsstromas
		if ds.HostHazeS > 0 {
			f := cachedField("dsaekHost", 12, 30*um, 360+ds.Seed)
			f2 := cachedField("dsaekHost2", 12, 150*um, 361+ds.Seed)
			a1 := OPDForScatter(math.Min(0.6*ds.HostHazeS, 0.98))
			a2 := OPDForScatter(math.Min(0.4*ds.HostHazeS, 0.98))
			sStroma.Phase = append(sStroma.Phase, func(x, y, lam float64) float64 { return a1*f.EvalBilinear(x, y) + a2*f2.EvalBilinear(x, y) })
			ifParts = append(ifParts, fmt.Sprintf("vordere Wirtsstroma-Trübung S=%.2f", ds.HostHazeS))
		}
		if len(ifParts) > 0 {
			m.note("DSAEK-Interface/Wirt: %s", strings.Join(ifParts, "; "))
		}
		m.note("DSAEK: Lentikel Ø %.1f mm, zentral %.0f µm, Rand %.0f µm (negative Meniskuswirkung), Dezentrierung (%.2f, %.2f) mm", ds.DiamMm, ds.CenterUm, ds.EdgeUm, ds.DX, ds.DY)
	}
	if kp.DMEK.Enable {
		dk := kp.DMEK
		guttaeClear = math.Max(guttaeClear, dk.DiamMm/2)
		if dk.Folds.Enable {
			sDMPost.Phase = append(sDMPost.Phase, foldsPhase(dk.Folds, cc.NStroma, c.Eye.NAqueous))
		}
		m.note("DMEK: Transplantat Ø %.1f mm (Wirt-Descemet/Guttae im Transplantatbereich ersetzt)", dk.DiamMm)
	}

	// --- Pathologien als dünne Phasenelemente ---
	if cc.TearBreakup.Enable {
		tb := cc.TearBreakup
		scr := cachedField(fmt.Sprintf("tear%d_%v", tb.Seed, tb.CorrUm), 12, math.Max(tb.CorrUm, 5)*um, tb.Seed)
		amp := tb.RMSUm * um
		sTear.Phase = append(sTear.Phase, func(x, y, lam float64) float64 {
			if math.Hypot(x, y) > tb.RadiusMm {
				return 0
			}
			if tearLens {
				return 0
			}
			nt := tear.N(lam)
			return (nt - 1) * amp * scr.EvalBilinear(x, y)
		})
		m.note("Tränenfilm-Irregularität: Dicken-RMS %.2f µm, Korrelationslänge %.0f µm", tb.RMSUm, tb.CorrUm)
	}
	if cc.Haze.Enable {
		hz := cc.Haze
		scr := cachedField(fmt.Sprintf("haze%d_%v", hz.Seed, hz.CorrUm), 2*hz.RadiusMm+1, math.Max(hz.CorrUm, 4)*um, hz.Seed)
		amp := hz.RMSUm * um
		tr := hz.Trans
		sStroma.Phase = append(sStroma.Phase, func(x, y, lam float64) float64 {
			if math.Hypot(x, y) > hz.RadiusMm {
				return 0
			}
			return amp * scr.EvalBilinear(x, y)
		})
		if tr > 0 && tr < 1 {
			sStroma.Amp = append(sStroma.Amp, func(x, y, lam float64) float64 {
				if math.Hypot(x, y) > hz.RadiusMm {
					return 1
				}
				return tr
			})
		}
		m.note("Stromatrübung (Haze): OPD-RMS %.3f µm (≈ %.0f %% Streuanteil bei 555 nm), Korrelationslänge %.0f µm, Amplitudentransmission %.2f", hz.RMSUm, 100*(1-math.Exp(-sq(2*math.Pi*hz.RMSUm/0.555))), hz.CorrUm, hz.Trans)
	}
	if cc.Guttae.Enable {
		gt := cc.Guttae
		b := cachedBumps(gt)
		dn := cc.NDM - c.Eye.NAqueous
		clear := guttaeClear
		sEndo.Phase = append(sEndo.Phase, func(x, y, lam float64) float64 {
			if clear > 0 && math.Hypot(x, y) < clear {
				return 0
			}
			return dn * b.Height(x, y)
		})
		m.note("Cornea guttata: %d Guttae (Dichte %.0f/mm², Ø %.0f µm, Höhe %.0f µm)%s", b.Count(), gt.Density, gt.DiamUm, gt.HeightUm,
			map[bool]string{true: fmt.Sprintf(", im Transplantat (Ø %.1f mm) entfernt", 2*clear), false: ""}[clear > 0])
	}
	addEBMD(m, cc, sTear, sEpi, dnAirTear)
	for _, rz := range cc.roughZones {
		rz := rz
		f := cachedField(fmt.Sprintf("rough%d", rz.Seed), 12, rz.CorrUm*um, rz.Seed)
		ps, pc := rz.PatchSeed, rz.PatchCorrMm
		if ps == 0 {
			ps = rz.Seed + 1
		}
		if pc == 0 {
			pc = 0.4
		}
		patch := cachedField(fmt.Sprintf("roughP%d", ps), 12, pc, ps)
		thr := -math.Sqrt2 * erfinv(2*rz.Coverage-1) // Anteil der Fläche mit patch > thr ≈ Coverage
		a := rz.RMSUm * um
		a2 := rz.RMS2Um * um
		f2 := f
		if a2 > 0 {
			f2 = cachedField(fmt.Sprintf("rough2_%d", rz.Seed), 12, rz.Corr2Um*um, rz.Seed+2)
		}
		dn := dnAirTear
		sTear.Phase = append(sTear.Phase, func(x, y, lam float64) float64 {
			w := 1 - smooth(rz.RadiusMm-0.3, rz.RadiusMm+0.3, math.Hypot(x, y))
			if w <= 0 {
				return 0
			}
			p := smooth(thr-0.3, thr+0.3, patch.EvalBilinear(x, y))
			return dn * w * p * (a*f.EvalBilinear(x, y) + a2*f2.EvalBilinear(x, y))
		})
		m.note("%s: Ø %.0f mm, etwa %.0f %% bedeckt, Oberflächen-RMS %.2f µm", rz.Name, 2*rz.RadiusMm, 100*rz.Coverage, rz.RMSUm)
	}
	for _, bl := range cc.extraBumps {
		var b *optics.Bumps
		if bl.Pts != nil {
			b = optics.NewBumpsFrom(bl.Pts)
		} else {
			b = cachedBumps(bl.G)
		}
		target, dn := sTear, dnAirTear
		switch bl.At {
		case "epi":
			target, dn = sEpi, cc.NEpi-cc.NTear
		case "cyst": // flüssigkeitsgefüllte Hohlräume im Epithel
			target, dn = sEpi, 1.336-cc.NEpi
		}
		target.Phase = append(target.Phase, func(x, y, lam float64) float64 { return dn * b.Height(x, y) })
		if bl.Pts == nil {
			m.note("%s: %d Stück (Ø %.0f µm, Höhe %+.0f µm)", bl.Name, b.Count(), bl.G.DiamUm, bl.G.HeightUm)
		} else {
			m.note("%s: %d Stück (Ø 40–80 µm, Vertiefung 0,5–1,5 µm)", bl.Name, b.Count())
		}
	}
	if rc.Enable {
		// subepithelialer Haze (PRK) bzw. Interface-Trübung / DLK (LASIK, SMILE)
		rOZ := math.Max(rc.OZMm, 3)/2 + rc.TZMm
		addHaze := func(S float64, at *optics.Surface, radius float64, seed int64, what string, grade float64) {
			if S <= 0 {
				return
			}
			a := OPDForScatter(S)
			scr := cachedField(fmt.Sprintf("rhaze%d", seed), 2*radius+1, 15*um, seed)
			at.Phase = append(at.Phase, func(x, y, lam float64) float64 {
				r := math.Hypot(x-rc.Dx, y-rc.Dy)
				w := 1 - smooth(radius-0.4, radius, r)
				if w <= 0 {
					return 0
				}
				return a * w * scr.EvalBilinear(x, y)
			})
			m.note("%s Grad %.1f: Streuanteil %.0f %% (Ø %.1f mm)", what, grade, S*100, 2*radius)
		}
		if rc.Type == "prk" {
			addHaze(hazeScatter(rc.HazeGrade), sStroma, rOZ, rc.Seed+1, "PRK: subepithelialer Haze", rc.HazeGrade)
		} else if flapIf != nil {
			rf := 4.5
			if rc.Type == "smile" {
				rf = 3.75
			}
			addHaze(hazeScatter(rc.InterfaceHaze), flapIf, rf, rc.Seed+2, rc.kind()+": Interface-Trübung", rc.InterfaceHaze)
		}
		if rc.Type == "lasik" && (rc.Striae == "micro" || rc.Striae == "macro") {
			// Flapfalten: Wellung des Flaps; das Epithel glättet Mikrostriae stärker als Makrostriae
			amp, per, mask, nm := 1.5, 200.0, 0.75, "Mikrostriae"
			if rc.Striae == "macro" {
				amp, per, mask, nm = 3.0, 900.0, 0.75, "Makrostriae"
			}
			f := FoldsCfg{AmpUm: amp, PeriodUm: per, AxisDeg: rc.StriaeAxisDeg, RadiusMm: 3.5, X: rc.Dx, Y: rc.Dy}
			sStroma.Phase = append(sStroma.Phase, foldsPhase(f, cc.NStroma, cc.NEpi))
			fs := f
			fs.AmpUm = amp * (1 - mask)
			sTear.Phase = append(sTear.Phase, foldsPhase(fs, 1+dnAirTear, 1))
			m.note("LASIK: %s im Flap – Bowman %.1f µm, Oberfläche %.1f µm (Epithel glättet %.0f %%), Periode %.0f µm, Verlauf %.0f°",
				nm, amp, fs.AmpUm, mask*100, per, rc.StriaeAxisDeg)
		}
	}
	if cc.Folds.Enable {
		sStromaPost.Phase = append(sStromaPost.Phase, foldsPhase(cc.Folds, cc.NStroma, c.Eye.NAqueous))
		m.note("Descemetfalten: Amplitude %.1f µm, Periode %.0f µm", cc.Folds.AmpUm, cc.Folds.PeriodUm)
	}

	// --- gezeichnete / importierte Ebenen-Karten ---
	if len(cc.Layers) > 0 {
		nA := c.Eye.NAqueous
		behindStroma := []*optics.Surface{}
		if dsaekInterface != nil {
			behindStroma = append(behindStroma, dsaekInterface)
		}
		behindStroma = append(behindStroma, sStromaPost, sDMPost, sEndo)
		ls := map[string]layerSurfaces{
			"surface": {front: []*optics.Surface{sTear, sEpi, sStroma}, phaseAt: sTear, dnFront: dnAirTear,
				behind: []*optics.Surface{sTear}, shift: -1, dnThick: dnAirTear},
			"epi": {front: []*optics.Surface{sEpi, sStroma}, phaseAt: sEpi, dnFront: cc.NEpi - cc.NTear,
				behind: []*optics.Surface{sTear, sEpi}, shift: -1, dnThick: cc.NEpi - 1},
			"stroma": {front: []*optics.Surface{sStroma}, phaseAt: sStroma, dnFront: cc.NStroma - cc.NEpi,
				behind: behindStroma, shift: 1, dnThick: cc.NStroma - nA},
			"back": {front: []*optics.Surface{sStromaPost, sDMPost, sEndo}, phaseAt: sEndo, dnFront: nA - cc.NStroma,
				behind: []*optics.Surface{sDMPost, sEndo}, shift: 1, dnThick: cc.NDM - nA},
		}
		if err := applyLayerMaps(m, cc.Layers, ls); err != nil {
			return nil, err
		}
		// Reihenfolge der Hornhautflächen erzwingen: eine tiefere Fläche darf eine vordere nicht
		// überholen (z. B. tiefe Delle der Oberfläche durch den dünnen Tränenfilm) – sie wird mitgeschoben.
		stack := []*optics.Surface{sTear, sEpi, sStroma}
		if flapIf != nil {
			stack = append(stack, flapIf)
		}
		if dsaekInterface != nil {
			stack = append(stack, dsaekInterface)
		}
		stack = append(stack, sStromaPost, sDMPost, sEndo)
		enforceOrder(stack, 0.5e-3)
	}

	// --- Brille ---
	if c.Spectacles.Enable && !o.BareEye {
		sp := c.Spectacles
		mat := optics.Cauchy{Name: "Brillenglas", Nd: sp.N, Vd: sp.V}
		n := sp.N
		F2 := sp.BaseD / 1000
		t := sp.ThickMm
		R2 := math.Inf(1)
		if F2 != 0 {
			R2 = (1 - n) / F2
		}
		front := func(F float64) float64 { // Vorderflächenbrechwert für Scheitelbrechwert F
			d := F - F2
			F1 := d / (1 + t/n*d)
			if F1 == 0 {
				return math.Inf(1)
			}
			return (n - 1) / F1
		}
		Ra := front(sp.Sph / 1000)
		Rb := front((sp.Sph + sp.Cyl) / 1000)
		fb := optics.ToricBiconic(Ra, Rb, sp.Axis, 0)
		fb.DX, fb.DY = sp.DX, sp.DY
		bb := optics.SphereBiconic(R2, 0)
		bb.DX, bb.DY = sp.DX, sp.DY
		zb := -sp.VertexMm
		add(&optics.Surface{Name: "Brille Vorderfläche", Group: "Brille", Kind: optics.Refracting, Z0: zb - t, Base: fb, After: mat})
		add(&optics.Surface{Name: "Brille Rückfläche", Group: "Brille", Kind: optics.Refracting, Z0: zb, Base: bb, After: optics.Air})
		m.note("Brille: %+.2f / %+.2f × %.0f°, HSA %.1f mm, n=%.3f", sp.Sph, sp.Cyl, sp.Axis, sp.VertexMm, sp.N)
	}

	// --- Kontaktlinse ---
	if c.Contact.Enable && !o.BareEye {
		cl := c.Contact
		mat := optics.Cauchy{Name: "Kontaktlinse", Nd: cl.N, Vd: cl.V}
		n := cl.N
		t := cl.ThickUm * um
		switch cl.Type {
		case "soft":
			z0 := -2 * um
			back := &optics.Surface{Name: "KL Rückfläche (weich)", Group: "Kontaktlinse", Kind: optics.Refracting, Z0: z0,
				Extra: []optics.SagFunc{sTear.Sag}, After: tear}
			// Dicke Meniskuslinse gleicher Radien hat Eigenbrechkraft t(n-1)²/(nR²): kompensieren,
			// damit "Sph" der Scheitelbrechwert der Linse ist
			Rm := (cc.AntRFlat + cc.AntRSteep) / 2
			pm := t * (n - 1) * (n - 1) / (n * Rm * Rm)
			Pu, Pv := cl.Sph/1000-pm, (cl.Sph+cl.Cyl)/1000-pm
			ax := cl.Axis * math.Pi / 180
			frontExtra := func(x, y float64) float64 {
				u := x*math.Cos(ax) + y*math.Sin(ax)
				v := -x*math.Sin(ax) + y*math.Cos(ax)
				return sTear.Sag(x, y) + (Pu*u*u+Pv*v*v)/(2*(n-1))
			}
			front := &optics.Surface{Name: "KL Vorderfläche (weich)", Group: "Kontaktlinse", Kind: optics.Refracting, Z0: z0 - t,
				Extra: []optics.SagFunc{frontExtra}, After: mat}
			add(front)
			add(back)
			m.note("Weiche KL: %+.2f / %+.2f × %.0f° (schmiegt sich der Hornhaut an – Irregularitäten bleiben)", cl.Sph, cl.Cyl, cl.Axis)
		default: // rgp, scleral
			Rbc := cl.BaseCurveMm
			bc := optics.SphereBiconic(Rbc, 0)
			// Scheitel so legen, dass die Linse die Hornhaut in der optischen Zone nicht berührt
			minGap := math.Inf(1)
			lim := math.Min(cl.DiamMm/2-0.3, 4.0)
			for y := -lim; y <= lim; y += 0.1 {
				for x := -lim; x <= lim; x += 0.1 {
					if math.Hypot(x, y) > lim {
						continue
					}
					g := sTear.Z(x, y) - bc.Sag(x, y)
					if g < minGap {
						minGap = g
					}
				}
			}
			zb := minGap - cl.ClearanceUm*um
			F2 := (1 - n) / Rbc
			front := func(F float64) float64 {
				d := F - F2
				F1 := d / (1 + t/n*d)
				if F1 == 0 {
					return math.Inf(1)
				}
				return (n - 1) / F1
			}
			fb := optics.ToricBiconic(front(cl.Sph/1000), front((cl.Sph+cl.Cyl)/1000), cl.Axis, 0)
			semi := cl.DiamMm / 2
			add(&optics.Surface{Name: "KL Vorderfläche", Group: "Kontaktlinse", Kind: optics.Refracting, Z0: zb - t, Base: fb, After: mat, Semi: semi, PassOutside: true})
			add(&optics.Surface{Name: "KL Rückfläche", Group: "Kontaktlinse", Kind: optics.Refracting, Z0: zb, Base: bc, After: tear, Semi: semi, PassOutside: true})
			kind := "Formstabile KL"
			if cl.Type == "scleral" {
				kind = "Sklerallinse"
			}
			m.note("%s: BC %.2f mm, %+.2f / %+.2f × %.0f°, Scheitelabstand %.0f µm – Tränenlinse gleicht Vorderflächen-Irregularität aus", kind, Rbc, cl.Sph, cl.Cyl, cl.Axis, (sTear.Z0-zb)/um)
		}
	}

	add(sTear)
	add(sEpi)
	add(sStroma)
	if flapIf != nil {
		add(flapIf)
	}
	if dsaekInterface != nil {
		add(dsaekInterface)
	}
	add(sStromaPost)
	add(sDMPost)
	add(sEndo)

	// --- Linse / IOL ---
	irisR := o.IrisR
	if irisR <= 0 {
		irisR = 100
	}
	lt := c.Lens.Type
	var zLensAnt float64
	switch lt {
	case "navarro", "grin":
		A := math.Max(0, c.View.AccommodationD)
		la := math.Log(A + 1)
		acd := c.Eye.ACD
		if lt == "navarro" {
			if acd <= 0 {
				acd = 3.05 - 0.05*la
			}
		} else {
			if acd <= 0 {
				acd = 3.16
			}
			if A > 0 {
				m.warn("GRIN-Linse (Liou-Brennan) ist nicht akkommodationsfähig – Akkommodation ignoriert")
			}
		}
		zLensAnt = zPost + acd
		zIris := zLensAnt - 0.0005
		if c.AddOn.Enable && c.AddOn.Kind == "icl" {
			th := c.AddOn.IOL.ThickMm
			if th <= 0 {
				th = 0.3
			}
			zIris = zLensAnt - 0.5 - th - 0.15 // Iris liegt der ICL auf
			if zIris < zPost+1.2 {
				m.warn("Sehr flache Vorderkammer für ICL (Abstand Endothel–Iris %.2f mm)", zIris-zPost)
			}
		}
		iris := add(&optics.Surface{Name: "Iris", Group: "Iris", Kind: optics.Dummy, Z0: zIris, IsStop: true, Semi: irisR, Tag: "iris"})
		m.IrisIdx = len(surfs) - 1
		_ = iris
		if c.AddOn.Enable {
			if err := addAddOn(m, c, &surfs, zLensAnt, aq); err != nil {
				return nil, err
			}
		}
		if lt == "navarro" {
			nl := 1.42 + 0.00009*(10*A+A*A) + c.Lens.NOffset
			lens := optics.Cauchy{Name: "Linse", Nd: nl, Vd: 47}
			th := 4.0 + 0.1*la
			if c.Lens.ThickMm > 0 {
				th = c.Lens.ThickMm + 0.1*la
			}
			ra := 10.2 - 1.75*la
			rp := -6.0 + 0.2294*la
			qa := -3.1316 - 0.34*la
			qp := -1.0 - 0.125*la
			ba := optics.SphereBiconic(ra, qa)
			ba.DX, ba.DY = c.Lens.DX, c.Lens.DY
			bp := optics.SphereBiconic(rp, qp)
			bp.DX, bp.DY = c.Lens.DX, c.Lens.DY
			sa := add(&optics.Surface{Name: "Linse Vorderfläche", Group: "Linse", Kind: optics.Refracting, Z0: zLensAnt, Base: ba, After: lens, Semi: 4.5, PassOutside: true, Tag: "lensant"})
			var nuc *optics.Surface
			if c.Lens.Cataract.Enable {
				nuc = add(&optics.Surface{Name: "Linsenkern", Group: "Linse", Kind: optics.Dummy, Z0: zLensAnt + 0.45*th, Tag: "nucleus"})
			}
			sp := add(&optics.Surface{Name: "Linse Rückfläche", Group: "Linse", Kind: optics.Refracting, Z0: zLensAnt + th, Base: bp, After: vit, Semi: 4.5, PassOutside: true, Tag: "lenspost"})
			if c.Lens.Cataract.Enable {
				addCataract(m, c.Lens.Cataract, sa, nuc, sp, c.Lens.DX, c.Lens.DY)
			}
			m.note("Navarro-Linse: Akkommodation %.2f dpt, R %.2f / %.2f mm, d %.2f mm, n %.4f, VKT %.2f mm", A, ra, rp, th, nl, acd)
		} else {
			disp := optics.Cauchy{Nd: 1.40, Vd: 47}
			ga := optics.GRIN{Name: "GRIN vorn", Z0: zLensAnt, N00: 1.368 + c.Lens.NOffset, N01: 0.049057, N02: -0.015427, N10: -0.001978, Disp: disp}
			gp := optics.GRIN{Name: "GRIN hinten", Z0: zLensAnt + 1.59, N00: 1.407 + c.Lens.NOffset, N01: 0, N02: -0.006605, N10: -0.001978, Disp: disp}
			ba := optics.SphereBiconic(12.40, -0.94)
			bp := optics.SphereBiconic(-8.10, 0.96)
			sa := add(&optics.Surface{Name: "Linse Vorderfläche", Group: "Linse", Kind: optics.Refracting, Z0: zLensAnt, Base: ba, After: ga, Semi: 4.5, Tag: "lensant"})
			nuc := add(&optics.Surface{Name: "Linsenäquator (GRIN)", Group: "Linse", Kind: optics.Dummy, Z0: zLensAnt + 1.59, After: gp, Tag: "nucleus"})
			sp := add(&optics.Surface{Name: "Linse Rückfläche", Group: "Linse", Kind: optics.Refracting, Z0: zLensAnt + 4.02, Base: bp, After: vit, Semi: 4.5, Tag: "lenspost"})
			if c.Lens.Cataract.Enable {
				addCataract(m, c.Lens.Cataract, sa, nuc, sp, 0, 0)
			}
			if c.Lens.ThickMm > 0 {
				m.warn("Linsendicke wird beim GRIN-Modell nicht angepasst (feste Liou-Brennan-Geometrie)")
			}
			m.note("GRIN-Linse nach Liou & Brennan (1997), VKT %.2f mm", acd)
		}
	case "iol", "aphakic":
		zi := c.Eye.IrisPlane
		if zi < zPost+0.5 {
			zi = zPost + 0.5
		}
		add(&optics.Surface{Name: "Iris", Group: "Iris", Kind: optics.Dummy, Z0: zi, IsStop: true, Semi: irisR, Tag: "iris"})
		m.IrisIdx = len(surfs) - 1
		if lt == "iol" {
			ic := c.Lens.IOL
			if o.UseIOLOverride {
				ic.PowerD = o.IOLPower
			}
			if ic.HaigisPos && (ic.Const.A0 != 0 || ic.Const.A1 != 0) {
				// physikalische Lage aus der Haigis-ELP der gewählten Linse (präoperative Biometrie des Modells)
				pos, d, acdB := HaigisPosition(orig, ic.Const)
				ic.PositionMm = pos
				m.note("IOL-Position aus Haigis-Konstanten (%s): d = %.2f mm bei VKT %.2f mm, AL %.2f mm → Vorderscheitel %.2f mm",
					ic.Const.Source, d, acdB, c.Eye.AxialLength, pos)
			}
			if ic.Reversed && ic.ReverseShift != 0 {
				ic.PositionMm -= ic.ReverseShift
				m.note("IOL verkehrt herum implantiert: Flächen vertauscht, Optik %.2f mm nach vorn verlagert (umgekehrte Haptikangulation, Annahme)", ic.ReverseShift)
			} else if ic.Reversed {
				m.note("IOL verkehrt herum implantiert: Vorder- und Rückfläche vertauscht")
			}
			if ic.RotationDeg != 0 && ic.CylD != 0 {
				m.note("Torische IOL um %+.0f° verdreht: wirksame Achse %.0f° statt %.0f°", ic.RotationDeg, math.Mod(ic.CylAxis+ic.RotationDeg+360, 180), ic.CylAxis)
			}
			if ic.PositionMm < zi+0.2 {
				ic.PositionMm = zi + 0.2
			}
			zLensAnt = ic.PositionMm
			if c.AddOn.Enable {
				if err := addAddOn(m, c, &surfs, zLensAnt, aq); err != nil {
					return nil, err
				}
			}
			ant, post, th := iolSurfaces(ic, zLensAnt, aq, vit, "IOL")
			add(ant)
			add(post)
			m.IOLPower = ic.PowerD
			m.note("IOL im Kapselsack: %.2f dpt, Design %s, n=%.3f, Position %.2f mm, Dicke %.2f mm, Optik Ø %.1f mm", ic.PowerD, designName(ic.Design), ic.N, ic.PositionMm, th, ic.OpticMm)
			if ic.CylD != 0 {
				m.note("Torische IOL: Zyl %+.2f dpt (IOL-Ebene), Achse %.0f°", ic.CylD, ic.CylAxis)
			}
			pcoSurf := &optics.Surface{Name: "Hinterkapsel", Group: "Linse", Kind: optics.Dummy, Z0: zLensAnt + th + 0.02, Tag: "capsule"}
			if c.PCO.Enable {
				addPCO(m, c.PCO, ic, pcoSurf)
			}
			add(pcoSurf)
		} else {
			if c.AddOn.Enable {
				if err := addAddOn(m, c, &surfs, zi+0.6, aq); err != nil {
					return nil, err
				}
			}
			// Aphakie: Glaskörper direkt hinter Iris (Kammerwasser ~ Glaskörper)
			add(&optics.Surface{Name: "Glaskörpergrenze", Group: "Linse", Kind: optics.Dummy, Z0: zi + 1.0, After: vit})
			m.note("Aphakie")
		}
	default:
		return nil, fmt.Errorf("unbekannter Linsentyp %q", lt)
	}

	// --- Netzhaut ---
	al := c.Eye.AxialLength
	last := surfs[len(surfs)-1]
	if al < last.Z0+1 {
		return nil, fmt.Errorf("Achslänge %.2f mm zu kurz", al)
	}
	ret := add(&optics.Surface{Name: "Netzhaut (Fovea)", Group: "Netzhaut", Kind: optics.Dummy, Z0: al, Base: optics.SphereBiconic(c.Eye.RetinaR, 0), Tag: "retina"})
	_ = ret
	m.RetinaIdx = len(surfs) - 1
	m.ZRetina = al
	m.Sys = &optics.System{Surfaces: surfs, Start: optics.Air}
	return m, nil
}

func smooth(e0, e1, x float64) float64 {
	if x <= e0 {
		return 0
	}
	if x >= e1 {
		return 1
	}
	t := (x - e0) / (e1 - e0)
	return t * t * (3 - 2*t)
}

func sq(x float64) float64 { return x * x }

func unitScale(u string) float64 {
	if u == "mm" {
		return 1
	}
	return 1e-3
}

// elevationSurface baut aus einer Höhenkarte Grundform + Zusatzfunktion.
func elevationSurface(mc MapCfg) (optics.Biconic, optics.SagFunc, string, error) {
	g, note, err := ParseMapCSV(mc.CSV, mc.Step, unitScale(mc.Units))
	if err != nil {
		return optics.Biconic{}, nil, "", err
	}
	sign := 1.0
	if mc.Invert {
		sign = -1
	}
	switch mc.Kind {
	case "elevation_abs":
		z0 := g.Eval(0, 0)
		return optics.Biconic{}, func(x, y float64) float64 { return sign * (g.Eval(x, y) - z0) }, note + " (absolute Pfeilhöhe)", nil
	default: // elevation_bfs: positiv = vor der BFS (Pentacam-Konvention)
		base := optics.SphereBiconic(mc.BFSR, 0)
		e0 := g.Eval(0, 0)
		return base, func(x, y float64) float64 { return -sign * (g.Eval(x, y) - e0) }, note + fmt.Sprintf(" (relativ zur BFS %.2f mm)", mc.BFSR), nil
	}
}

func foldsPhase(f FoldsCfg, n1, n2 float64) optics.PhaseFunc {
	a := f.AxisDeg * math.Pi / 180
	ca, sa := math.Cos(a), math.Sin(a)
	amp := f.AmpUm * 1e-3 * (n1 - n2)
	k := 2 * math.Pi / (f.PeriodUm * 1e-3)
	return func(x, y, lam float64) float64 {
		xd, yd := x-f.X, y-f.Y
		r := math.Hypot(xd, yd)
		if r > f.RadiusMm*1.5 {
			return 0
		}
		w := math.Exp(-sq(r/f.RadiusMm) * 2)
		u := -xd*sa + yd*ca // senkrecht zur Faltenrichtung
		// Falten sind eher schmale Grate: |sin| erzeugt gratartige Profile
		return amp * w * (math.Abs(math.Sin(k*u/2))*2 - 1.27)
	}
}

// --- Zufallsfelder (gecacht) ---
var (
	cacheMu    sync.Mutex
	fieldCache = map[string]*optics.Grid{}
	bumpCache  = map[string]*optics.Bumps{}
)

func cachedField(key string, size, corr float64, seed int64) *optics.Grid {
	key = fmt.Sprintf("%s|%.3f|%.5f|%d", key, size, corr, seed)
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if g, ok := fieldCache[key]; ok {
		return g
	}
	n := 256
	for float64(n) < 3*size/corr && n < 2048 {
		n *= 2
	}
	g := optics.RandomField(n, size, corr, seed)
	if len(fieldCache) > 24 {
		fieldCache = map[string]*optics.Grid{}
	}
	fieldCache[key] = g
	return g
}

func cachedBumps(gt GuttaeCfg) *optics.Bumps {
	key := fmt.Sprintf("%v", gt)
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if b, ok := bumpCache[key]; ok {
		return b
	}
	b := optics.NewBumps(gt.Density, gt.RadiusMm, gt.DiamUm*1e-3, gt.HeightUm*1e-3, gt.Central, gt.Seed)
	if len(bumpCache) > 8 {
		bumpCache = map[string]*optics.Bumps{}
	}
	bumpCache[key] = b
	return b
}

// enforceOrder schiebt jede Fläche hinter ihre Vorgängerin (Mindestabstand tmin, mm).
// Die Vorgänger-Lage wird über eine eingefrorene Kopie ausgewertet, damit keine Rekursion entsteht.
func enforceOrder(stack []*optics.Surface, tmin float64) {
	snap := func(s *optics.Surface) *optics.Surface {
		c := *s
		c.Extra = append([]optics.SagFunc(nil), s.Extra...)
		if s.Override != nil {
			o := *s.Override
			o.Extra = append([]optics.SagFunc(nil), s.Override.Extra...)
			c.Override = &o
		}
		return &c
	}
	prev := snap(stack[0])
	for _, s := range stack[1:] {
		own := snap(s)
		p := prev
		addExtra(s, func(x, y float64) float64 {
			return math.Max(0, p.Z(x, y)+tmin-own.Z(x, y))
		})
		prev = snap(s)
	}
}

// erfinv: Näherung der inversen Fehlerfunktion (Giles), genügt für Flächenanteile.
func erfinv(x float64) float64 {
	x = math.Max(-0.999999, math.Min(0.999999, x))
	w := -math.Log((1 - x) * (1 + x))
	var p float64
	if w < 5 {
		w -= 2.5
		p = 2.81022636e-08
		for _, c := range []float64{3.43273939e-07, -3.5233877e-06, -4.39150654e-06, 0.00021858087, -0.00125372503, -0.00417768164, 0.246640727, 1.50140941} {
			p = c + p*w
		}
	} else {
		w = math.Sqrt(w) - 3
		p = -0.000200214257
		for _, c := range []float64{0.000100950558, 0.00134934322, -0.00367342844, 0.00573950773, -0.0076224613, 0.00943887047, 1.00167406, 2.83297682} {
			p = c + p*w
		}
	}
	return p * x
}

// HaigisOffsetMm: Abstand Vorderscheitel der IOL – Haigis-ELP d. So kalibriert, dass im Standardauge die
// raygetracte Stärke der Haigis-Stärke entspricht (siehe Test).
const HaigisOffsetMm = -0.23

// PreopBiometry: Biometrie des Modells, wie sie ein Gerät vor der Kataraktoperation misst: AL ab Hornhautscheitel,
// VKT (Epithel bis phake Linse, mm) und mittleres K (dpt, 1,3375). K stammt von der tatsächlichen Vorderfläche in der
// Ringzone Ø 2,5 mm, also samt Transplantat, Konus, Abtrag, Karte oder gezeichnetem Befund. c ist die unveränderte
// Konfiguration (vor deriveDiseases).
func PreopBiometry(c Config) (al, acd, k float64) {
	aq := c.Eye.ACD
	if aq <= 0 {
		aq = 3.05
	}
	cc := c.Cornea
	bare := c
	bare.Lens.Type = "navarro"
	bare.Lens.Cataract.Enable = false
	bare.AddOn.Enable, bare.PCO.Enable = false, false
	bare.View.AccommodationD = 0
	m, err := Build(bare, BuildOpts{BareEye: true, IrisR: 100})
	var front, back *optics.Surface
	if err == nil {
		for _, s := range m.Sys.Surfaces {
			switch s.Tag {
			case "tear":
				front = s
			case "endo":
				back = s
			}
		}
	}
	if front == nil || back == nil {
		k, cct := refractiveK(cc)
		return c.Eye.AxialLength - (cc.CCTUm-cct)/1000, aq + (cc.TearUm+cct)/1000, k
	}
	// Abweichung von der gesunden Grundform auf dem Messring → Krümmungsänderung
	base := optics.ToricBiconic(cc.AntRFlat, cc.AntRSteep, cc.AntAxis, cc.AntQ)
	const rr, n = 1.25, 16
	z0 := front.Z(0, 0)
	dc := 0.0
	for i := 0; i < n; i++ {
		th := 2 * math.Pi * float64(i) / n
		x, y := rr*math.Cos(th), rr*math.Sin(th)
		dc += 2 * (front.Z(x, y) - z0 - base.Sag(x, y)) / (rr * rr) / n
	}
	k = 337.5 * ((1/cc.AntRFlat+1/cc.AntRSteep)/2 + dc)
	return c.Eye.AxialLength - z0, aq + back.Z(0, 0) - z0, k
}

// HaigisPosition: Vorderscheitel der IOL aus der Haigis-ELP.
func HaigisPosition(c Config, k IOLConstants) (pos, d, acd float64) {
	a1, a2 := k.A1, k.A2
	if a1 == 0 && a2 == 0 {
		a1, a2 = 0.4, 0.1
	}
	al, acd, _ := PreopBiometry(c)
	d = HaigisELP(k.A0, a1, a2, acd, al)
	return d + HaigisOffsetMm, d, acd
}
