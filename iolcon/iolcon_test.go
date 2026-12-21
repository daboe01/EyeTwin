// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package iolcon

import "testing"

// Beispiel aus der Schnittstellenbeschreibung v2.3 (inkl. ihres Tippfehlers <OpticConcep>).
const sample = `<?xml version="1.0" encoding="UTF-8" ?>
<IOLCon fileVersion="2.3" downloaded="2025-10-19">
<Lens id="123" updated="2024-05-17">
<Manufacturer>XO test</Manufacturer>
<LensName>First Lens</LensName>
<Specifications><OpticMaterial>PMMA</OpticMaterial><Filter>clear</Filter><OpticDiameter>6</OpticDiameter>
<OpticConcept>monofocal</OpticConcept><OpticDesign>asphere</OpticDesign><Aberration>neutral</Aberration><Toric>no</Toric></Specifications>
<Constants type="nominal"><Nominal type="ultrasound">118.9</Nominal><SRKt>118.7</SRKt>
<Haigis><a0>2.8</a0><a1>0.4</a1><a2>0.1</a2></Haigis><HofferQ>5.43</HofferQ><Holladay1>1.23</Holladay1></Constants>
<Constants type="personalized" results="159"><SRKt>118.7</SRKt><Haigis><a0>1.67</a0><a1>0.4</a1><a2>0.1</a2></Haigis>
<HofferQ>5.43</HofferQ><Holladay1>1.23</Holladay1><Castrop></Castrop></Constants>
</Lens>
<Lens id="456" updated="2024-05-28">
<Manufacturer>XO test</Manufacturer><LensName>Second Lens</LensName>
<Specifications><OpticMaterial>Acryl</OpticMaterial><OpticDiameter>5</OpticDiameter>
<OpticConcep>monofocal</OpticConcept><OpticDesign>sphere</OpticDesign><Toric>yes</Toric></Specifications>
<Constants type="ULIB" results="357"><SRKt>118.7</SRKt><Haigis><a0>2.8</a0><a1>0.4</a1><a2>0.1</a2></Haigis></Constants>
<Constants type="optimized" results="753"><SRKt>118.9</SRKt><Haigis><a0>1.67</a0><a1>0.4</a1><a2>0.1</a2></Haigis></Constants>
</Lens>
</IOLCon>`

func TestParseSample(t *testing.T) {
	ls, dl, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if len(ls) != 2 || dl != "2025-10-19" {
		t.Fatalf("%d Linsen, %q", len(ls), dl)
	}
	a, b := ls[0], ls[1]
	t.Logf("%s | %s | %+v | %v", a.Label, a.Summary, a.Constant, a.Patch)
	t.Logf("%s | %s | %+v | %v", b.Label, b.Summary, b.Constant, b.Notes)
	if a.Constant.A0 != 1.67 || a.Patch["saMode"] != "neutral" || a.Patch["opticMm"] != 6.0 {
		t.Errorf("Linse 1 falsch abgebildet")
	}
	if b.Constant.SRKt != 118.9 || b.Patch["saMode"] != "sphere" {
		t.Errorf("Linse 2 falsch abgebildet")
	}
}

func TestBuiltin(t *testing.T) {
	ls, _, err := Parse([]byte(Builtin))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range ls {
		t.Logf("%s | %s | %+v | %v", l.Label, l.Summary, l.Constant, l.Patch["reverseShift"])
	}
	if len(ls) != 3 {
		t.Fatalf("%d Linsen", len(ls))
	}
}
