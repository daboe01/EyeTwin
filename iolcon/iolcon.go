// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

// Package iolcon liest Linsendaten der Datenbank IOLCon (https://iolcon.org) im XML-Format der
// Schnittstellenbeschreibung „IOL Con – Interface to Optical Biometer“ (Version 2.3) und bildet sie auf das
// Augenmodell ab: Spezifikationen (Index, Abbe-Zahl, Optik-Ø, Optikkonzept, Asphärik, torisch, Addition) und
// Formelkonstanten (SRK/T, Haigis, Hoffer Q, Holladay 1).
package iolcon

import (
	"encoding/xml"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"augenzwilling/eye"
)

type xNum string

func (x xNum) f() float64 {
	v, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(string(x)), ",", ".", 1), 64)
	if err != nil {
		return 0
	}
	return v
}

type xHaigis struct {
	A0 xNum `xml:"a0"`
	A1 xNum `xml:"a1"`
	A2 xNum `xml:"a2"`
}

type xConstants struct {
	Type    string  `xml:"type,attr"`
	Results string  `xml:"results,attr"`
	SRKt    xNum    `xml:"SRKt"`
	Haigis  xHaigis `xml:"Haigis"`
	HofferQ xNum    `xml:"HofferQ"`
	Holl1   xNum    `xml:"Holladay1"`
}

type xAddition struct {
	Distance string `xml:"distance,attr"`
	Value    xNum   `xml:",chardata"`
}

type xLens struct {
	ID           string `xml:"id,attr"`
	Updated      string `xml:"updated,attr"`
	Manufacturer string `xml:"Manufacturer"`
	Name         string `xml:"Name"`
	LensName     string `xml:"LensName"`
	Comment      string `xml:"Comment"`
	Spec         struct {
		OpticMaterial string `xml:"OpticMaterial"`
		Hydro         string `xml:"Hydro"`
		Filter        string `xml:"Filter"`
		N             xNum   `xml:"RefractiveIndex"`
		Abbe          xNum   `xml:"AbbeNumber"`
		OpticDiameter xNum   `xml:"OpticDiameter"`
		OpticConcept  string `xml:"OpticConcept"`
		OpticDesign   string `xml:"OpticDesign"`
		Aberration    string `xml:"Aberration"`
		SACorr        xNum   `xml:"saCorrection"`
		Toric         string `xml:"Toric"`
		Location      string `xml:"IntendedLocation"`
		HapticAngle   string `xml:"HapticAngulation"` // Erweiterung (Datenblätter)
	} `xml:"Specifications"`
	Avail struct {
		Additions []xAddition `xml:"Addition"`
	} `xml:"Availability"`
	Constants []xConstants `xml:"Constants"`
}

type xFile struct {
	Downloaded string  `xml:"downloaded,attr"`
	Lenses     []xLens `xml:"Lens"`
}

// Lens: aufbereitete Linse für Auswahlliste und Übernahme.
type Lens struct {
	ID       string           `json:"id"`
	Label    string           `json:"label"` // Hersteller – Name
	Concept  string           `json:"concept"`
	Summary  string           `json:"summary"`
	IOL      eye.IOLCfg       `json:"-"`
	Patch    map[string]any   `json:"patch"` // zu setzende Konfigurationsfelder (lens.iol.*)
	Constant eye.IOLConstants `json:"constants"`
	Notes    []string         `json:"notes"`
}

var fixTag = regexp.MustCompile(`<(/?)OpticConcep>`) // Tippfehler im Beispiel der Schnittstellenbeschreibung

// Parse liest eine IOLCon-XML-Datei.
func Parse(data []byte) ([]Lens, string, error) {
	data = fixTag.ReplaceAll(data, []byte("<${1}OpticConcept>"))
	var f xFile
	dec := xml.NewDecoder(strings.NewReader(string(data)))
	dec.Strict = false
	if err := dec.Decode(&f); err != nil {
		return nil, "", fmt.Errorf("IOLCon-XML nicht lesbar: %v", err)
	}
	var out []Lens
	for _, xl := range f.Lenses {
		out = append(out, convert(xl))
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Label) < strings.ToLower(out[j].Label) })
	return out, f.Downloaded, nil
}

func yes(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "yes" || s == "true" || s == "1" || s == "ja"
}

func convert(xl xLens) Lens {
	name := strings.TrimSpace(xl.Name)
	if name == "" {
		name = strings.TrimSpace(xl.LensName)
	}
	l := Lens{ID: xl.ID, Label: strings.TrimSpace(xl.Manufacturer) + " – " + name, Patch: map[string]any{}}
	sp := xl.Spec
	p := l.Patch
	p["model"] = l.Label
	if n := sp.N.f(); n > 1.3 && n < 1.8 {
		p["n"] = n
	}
	if v := sp.Abbe.f(); v > 10 {
		p["v"] = v
	}
	if d := sp.OpticDiameter.f(); d > 3 {
		p["opticMm"] = d
	}
	// Optikkonzept → Design
	concept := strings.ToLower(sp.OpticConcept)
	design := strings.ToLower(sp.OpticDesign)
	var near, inter float64
	for _, a := range xl.Avail.Additions {
		switch strings.ToLower(a.Distance) {
		case "intermediate":
			inter = a.Value.f()
		default:
			if a.Value.f() > near {
				near = a.Value.f()
			}
		}
	}
	refr := strings.Contains(design, "refract") || strings.Contains(concept, "refract")
	sector := strings.Contains(design, "sector") || strings.Contains(design, "segment")
	switch {
	case strings.Contains(concept, "tri"):
		p["design"] = "diff_trifocal"
	case strings.Contains(concept, "edof") || strings.Contains(concept, "extended"):
		if refr || strings.Contains(design, "aspher") && !strings.Contains(design, "diffract") {
			p["design"] = "edof_sa"
		} else {
			p["design"] = "edof_diff"
		}
	case strings.Contains(concept, "bi") || strings.Contains(concept, "multi"):
		switch {
		case sector:
			p["design"] = "refr_sector"
		case refr:
			p["design"] = "refr_zonal"
		default:
			p["design"] = "diff_bifocal"
		}
	default:
		p["design"] = "monofocal"
	}
	if near > 0 {
		p["addD"] = near
	}
	if inter > 0 {
		l.Notes = append(l.Notes, fmt.Sprintf("Intermediär-Addition %.2f dpt (das trifokale Modell setzt sie auf die halbe Nahaddition)", inter))
	}
	// Asphärik
	ab := strings.ToLower(sp.Aberration)
	switch {
	case strings.Contains(ab, "correct") || strings.Contains(ab, "negative"):
		p["saMode"] = "correcting"
		p["saCorrUm"] = sp.SACorr.f()
		if sp.SACorr.f() == 0 {
			l.Notes = append(l.Notes, "SA-korrigierend ohne Betrag: −0,27 µm angenommen")
			p["saCorrUm"] = 0.27
		}
	case strings.Contains(ab, "neutral") || strings.Contains(ab, "free"):
		p["saMode"] = "neutral"
	case strings.Contains(ab, "none") || strings.Contains(design, "spher") && !strings.Contains(design, "aspher"):
		p["saMode"] = "sphere"
	}
	if yes(sp.Toric) {
		l.Notes = append(l.Notes, "torische Linse: Zylinder und Achse bitte von Hand eintragen")
	}
	if a := strings.TrimSpace(sp.HapticAngle); a != "" {
		// keine Haptikangulation → verkehrt herum implantiert keine Vorverlagerung
		if v := xNum(a).f(); v == 0 {
			p["reverseShift"] = 0.0
		}
	}
	if c := strings.TrimSpace(xl.Comment); c != "" {
		l.Notes = append(l.Notes, c)
	}
	// Konstanten: optimierte bzw. personalisierte bevorzugt, je Formel Rückfall auf nominal/ULIB
	var opt, nom *xConstants
	for i := range xl.Constants {
		c := &xl.Constants[i]
		switch strings.ToLower(c.Type) {
		case "optimized", "personalized":
			opt = c
		default:
			nom = c
		}
	}
	k := eye.IOLConstants{}
	var src []string
	pick := func(get func(c *xConstants) float64, set func(v float64), name string) {
		if opt != nil && get(opt) != 0 {
			set(get(opt))
			src = append(src, name+" "+opt.Type)
		} else if nom != nil && get(nom) != 0 {
			set(get(nom))
			src = append(src, name+" "+nom.Type)
		}
	}
	pick(func(c *xConstants) float64 { return c.SRKt.f() }, func(v float64) { k.SRKt = v }, "SRK/T")
	pick(func(c *xConstants) float64 { return c.Haigis.A0.f() }, func(v float64) {
		k.A0 = v
	}, "Haigis")
	// a1/a2 aus demselben Satz wie a0
	for _, c := range []*xConstants{opt, nom} {
		if c != nil && c.Haigis.A0.f() == k.A0 && k.A0 != 0 {
			k.A1, k.A2 = c.Haigis.A1.f(), c.Haigis.A2.f()
			if k.A1 == 0 && k.A2 == 0 {
				k.A1, k.A2 = 0.4, 0.1
			}
			break
		}
	}
	pick(func(c *xConstants) float64 { return c.HofferQ.f() }, func(v float64) { k.HofferQ = v }, "Hoffer Q")
	pick(func(c *xConstants) float64 { return c.Holl1.f() }, func(v float64) { k.Holl1 = v }, "Holladay 1")
	k.Source = "IOLCon"
	types := map[string]bool{}
	for _, x := range src {
		types[x[strings.LastIndex(x, " ")+1:]] = true
	}
	if len(types) == 1 {
		for t := range types {
			k.Source = "IOLCon " + t
		}
	} else if len(src) > 0 {
		k.Source = "IOLCon (" + strings.Join(src, ", ") + ")"
	}
	l.Constant = k
	p["const"] = k
	if k.A0 != 0 {
		p["haigisPos"] = true
	}
	l.Concept = sp.OpticConcept
	var parts []string
	if sp.OpticConcept != "" {
		parts = append(parts, sp.OpticConcept)
	}
	if sp.OpticDesign != "" {
		parts = append(parts, sp.OpticDesign)
	}
	if sp.Aberration != "" {
		parts = append(parts, "SA "+sp.Aberration)
	}
	if sp.OpticMaterial != "" {
		parts = append(parts, sp.OpticMaterial)
	}
	if v := sp.N.f(); v > 0 {
		parts = append(parts, fmt.Sprintf("n %.3f", v))
	}
	if v := sp.OpticDiameter.f(); v > 0 {
		parts = append(parts, fmt.Sprintf("Optik %.1f mm", v))
	}
	if yes(sp.Toric) {
		parts = append(parts, "torisch")
	}
	if k.SRKt > 0 {
		parts = append(parts, fmt.Sprintf("A %.1f", k.SRKt))
	}
	l.Summary = strings.Join(parts, " · ")
	if sp.N.f() == 0 {
		l.Notes = append(l.Notes, "kein Brechungsindex angegeben: Modellwert bleibt")
	}
	return l
}
