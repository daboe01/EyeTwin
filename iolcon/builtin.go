// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.

package iolcon

// Builtin: hinterlegte Linsen aus Herstellerdatenblättern, im IOLCon-Format (v2.3) mit zwei Erweiterungen:
// <HapticAngulation> (Grad) und <Comment> mit Quellen und Annahmen. Die eigentliche Linsengeometrie (Radien,
// Mittendicke, Asphärenkoeffizienten je Stärke) steht in keinem der Datenblätter; das Modell leitet sie aus
// Brechkraft, Index und Formfaktor ab.
//
// Haigis a0 aus der ACD-Konstante nach Haigis: a0 = ACD − 0,4·3,37 − 0,1·23,39 (a1 = 0,4, a2 = 0,1).
// ACD-Konstante aus der A-Konstante (SRK/T): ACD = 0,62467·A − 68,747.
const Builtin = `<?xml version="1.0" encoding="UTF-8" ?>
<IOLCon fileVersion="2.3" downloaded="Herstellerdatenblätter">
<Lens id="zeiss-409m">
<Manufacturer>ZEISS</Manufacturer>
<Name>CT ASPHINA 409M / 409MP</Name>
<Comment>Datenblatt Carl Zeiss Meditec DE_32_022_0084III (2020): monofokal, asphärisch aberrationsneutral, hydrophiles Acryl 25 % mit hydrophoben Oberflächeneigenschaften, Optik 6,0 mm, Gesamtdurchmesser 11,0 mm, Haptikangulation 0°, einteilig (Plattenhaptik, MICS 1,8 mm), A-Konstante 118,0, ACD 4,88, 0 bis +32 dpt. Brechungsindex und Abbe-Zahl stehen nicht im Datenblatt: n = 1,46 und Abbe 58 sind typische Werte für hydrophiles Acrylat (Annahme). Haigis a0 = 1,19 aus ACD 4,88.</Comment>
<Specifications>
<SinglePiece>yes</SinglePiece>
<OpticMaterial>hydrophiles Acryl 25 %</OpticMaterial>
<Hydro>hydrophilic</Hydro>
<RefractiveIndex>1.46</RefractiveIndex>
<AbbeNumber>58</AbbeNumber>
<OpticDiameter>6.0</OpticDiameter>
<HapticDiameter>11.0</HapticDiameter>
<HapticAngulation>0</HapticAngulation>
<OpticConcept>monofocal</OpticConcept>
<OpticDesign>asphere</OpticDesign>
<Aberration>neutral</Aberration>
<Toric>no</Toric>
</Specifications>
<Constants type="nominal">
<SRKt>118.0</SRKt>
<Haigis><a0>1.193</a0><a1>0.4</a1><a2>0.1</a2></Haigis>
</Constants>
</Lens>
<Lens id="alcon-sy60wf">
<Manufacturer>Alcon</Manufacturer>
<Name>Clareon SY60WF / CC60WF</Name>
<Comment>Alcon-Broschüre DACH-CLM-240000 (2024): asphärische, asymmetrische bikonvexe Optik (vorne asphärisch, hinten sphärisch), hydrophobes Acrylat/Methacrylat, n = 1,55, Optik 6,0 mm, Gesamtlänge 13,0 mm, Haptikwinkel 0°, SRK/T A optisch 119,1 (Ultraschall 118,8), +6 bis +30 dpt. Clareon und AcrySof IQ sind laut Alcon optisch äquivalent: SA-Korrektur −0,20 µm und Abbe-Zahl 37 wie AcrySof IQ SN60WF (Annahme). Haigis a0 = 1,96 aus A 119,1. Formfaktor der asymmetrischen Optik nicht angegeben (Modell: symmetrisch).</Comment>
<Specifications>
<SinglePiece>yes</SinglePiece>
<OpticMaterial>hydrophobes Acrylat/Methacrylat</OpticMaterial>
<Hydro>hydrophobic</Hydro>
<RefractiveIndex>1.55</RefractiveIndex>
<AbbeNumber>37</AbbeNumber>
<OpticDiameter>6.0</OpticDiameter>
<HapticDiameter>13.0</HapticDiameter>
<HapticAngulation>0</HapticAngulation>
<OpticConcept>monofocal</OpticConcept>
<OpticDesign>asphere</OpticDesign>
<Aberration>correcting</Aberration>
<saCorrection>0.20</saCorrection>
<Toric>no</Toric>
</Specifications>
<Constants type="nominal">
<SRKt>119.1</SRKt>
<Haigis><a0>1.958</a0><a1>0.4</a1><a2>0.1</a2></Haigis>
</Constants>
</Lens>
<Lens id="alcon-cnw0t">
<Manufacturer>Alcon</Manufacturer>
<Name>Clareon Toric CNW0T2–T9 / CCW0T2–T9</Name>
<Comment>Wie Clareon SY60WF; Zylinder in der IOL-Ebene T2–T9: 1,00 / 1,50 / 2,25 / 3,00 / 3,75 / 4,50 / 5,25 / 6,00 dpt, laut Alcon in der Hornhautebene 0,65 / 0,98 / 1,47 / 1,96 / 2,45 / 2,94 / 3,43 / 3,92 dpt. Das Modell ergibt mit der Position aus A 119,1 im Standardauge das Verhältnis 0,68–0,70 statt 0,65.</Comment>
<Specifications>
<SinglePiece>yes</SinglePiece>
<OpticMaterial>hydrophobes Acrylat/Methacrylat</OpticMaterial>
<RefractiveIndex>1.55</RefractiveIndex>
<AbbeNumber>37</AbbeNumber>
<OpticDiameter>6.0</OpticDiameter>
<HapticDiameter>13.0</HapticDiameter>
<HapticAngulation>0</HapticAngulation>
<OpticConcept>monofocal</OpticConcept>
<OpticDesign>asphere</OpticDesign>
<Aberration>correcting</Aberration>
<saCorrection>0.20</saCorrection>
<Toric>yes</Toric>
</Specifications>
<Constants type="nominal">
<SRKt>119.1</SRKt>
<Haigis><a0>1.958</a0><a1>0.4</a1><a2>0.1</a2></Haigis>
</Constants>
</Lens>
</IOLCon>`
