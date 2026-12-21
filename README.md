# Digitaler Augenzwilling – physikalisches Augenmodell („digitaler Zwilling“)
<img width="1316" height="726" alt="Bildschirmfoto 2026-12-21 um 07 29 48" src="https://github.com/user-attachments/assets/67108092-5a72-4a6d-9737-fb48f1004521" />

Ein Vorlagebild (Standard: Landolt-Ringe in Dezimalvisus-Stufen) wird durch ein
schichtweise aufgebautes, "raygetracetes" Augenmodell abgebildet. Das Ergebnis ist das
Bild auf der Fovea, mit Beugung, monochromatischen und chromatischen Aberrationen,
Streuung und Absorption.

- **Backend:** Go (keine externen Abhängigkeiten), Raytracing + FFT-Beugungsrechnung
- **Hornhaut-OCT-Import:** Schnittbilder (z. B. Tomey CASIA) segmentieren → Dickenkarte (Lentikelform nach DSAEK)
- **Frontend:** Cappuccino-SPA (Objective-J, Frameworks 1.3.1 liegen bei), pdf.js für den PDF-Import

---

## Starten

**Fertige Programme** (im Ordner `bin/`):

| System | Datei |
|---|---|
| Windows | `bin\augenzwilling-windows-amd64.exe` bzw. `start-windows.bat` doppelklicken |
| macOS (Apple Silicon) | `bin/augenzwilling-macos-arm64` bzw. `./start-macos-linux.sh` |
| macOS (Intel) | `bin/augenzwilling-macos-amd64` |
| Linux | `bin/augenzwilling-linux-amd64` bzw. `./start-macos-linux.sh` |

Dann im Browser `http://127.0.0.1:8080/` öffnen (`-open` öffnet ihn automatisch).
Optionen: `-addr 0.0.0.0:8080` (im Netz freigeben), `-web <Ordner>` (andere Oberfläche).
Unter macOS muss man beim ersten Start evtl. „Rechtsklick → Öffnen“ wählen, weil das Programm nicht signiert ist.

**Aktualisieren:** `git pull`, dann wie gewohnt `./start-macos-linux.sh` bzw. `start-windows.bat` –
ist Go installiert, bauen die Startskripte das Programm vor jedem Start neu (inkrementell, wenige Sekunden).

**Aus dem Quelltext** (Go ≥ 1.22):

```bash
cd augenzwilling
go run ./cmd/server -open          # startet Server + Browser
go test -short ./...               # schnelle Tests
go test ./sim -run 'TestPhysics|TestMultifocal|TestScenarios' -v   # Physik-Plausibilität
```

Eine eigene Cappuccino-Version (z. B. mit Aristo3) lässt sich einsetzen, indem man
`web/Frameworks` durch die eigenen Frameworks ersetzt. Der Code nutzt nur
Standard-AppKit-Klassen.

---

## Modellaufbau (vorne → hinten)

| Bereich | Umsetzung |
|---|---|
| Brille | dicke sphärozylindrische Meniskuslinse (Rückfläche −6 dpt), HSA, Index/Abbe, Dezentrierung (Prisma) |
| Kontaktlinse | **weich**: schmiegt sich der Hornhaut an (Irregularität bleibt). **Formstabil/Sklerallinse**: sphärische Rückfläche + Tränenlinse (maskiert Irregularität) |
| Tränenfilm | eigene Schicht (n 1,337); optional korrelierter Dicken-Phasenschirm (Aufriss/Sicca) |
| Epithel | eigene Schicht (n 1,401); Dicke aus Karte oder Remodelling-Kompensation beim Keratokonus |
| Stroma | n 1,376; Trübung/Haze als Streuschirm |
| Descemet + Endothel | eigene Schichten; **Guttae** (zufällige Erhebungen, Dichte/Größe/Höhe), **Falten** |
| Hornhautform | Bikonik (torisch, Q-Wert), synthetischer Keratokonus, **Import von Höhen-/Pachymetrie-/Epithelkarten** (CSV, z. B. Pentacam-Export) |
| Keratoplastik | **PKP** (Transplantatform, Dezentrierung, Stufe, Narbe), **DSAEK** (Lentikel zentral/Rand → negative Meniskuswirkung), **DMEK** (Guttae im Transplantat entfernt, Transplantatfalten) |
| Vorderkammer | n 1,3374 |
| Iris | physische Aperturblende; Pupille wird als Eintrittspupille (klinisch gemessen) vorgegeben |
| Linse | **Navarro** (akkommodationsabhängig), **GRIN** nach Liou-Brennan (RK4-Strahlintegration), **Katarakt** (Kern + Brunescence, Rinde, PSC) |
| IOL | Stärke frei oder automatisch für Zielrefraktion, asphärisch, torisch, dezentriert; Designs: monofokal, diffraktiv bi-/trifokal, EDOF (diffraktiv/SA), refraktiv zonal/segmental; Strahlen neben der Optik werden mitgerechnet (Halos/Dysphotopsien) |
| Add-on / ICL | Sulcus-Add-on (alle Designs) oder phake Hinterkammerlinse |
| Nachstar | Fibrose oder Elschnig-Perlen, Schweregrad, YAG-Kapsulotomie-Öffnung |
| Glaskörper / Netzhaut | n 1,336; Netzhaut als Kugelfläche, Bildpunkt = Hauptstrahl ∩ Netzhaut |

Alle Medien haben eine Dispersion (Cauchy aus n_d und Abbe-Zahl). Die longitudinale
chromatische Aberration des Standardauges zwischen 450 und 650 nm beträgt 1,3 dpt.

## Rechenweg

1. **Pupillen**: Eintritts- und Austrittspupille werden numerisch über Hauptstrahlen bestimmt.
   Die Iris wird so skaliert, dass die Eintrittspupille des Auges ohne Korrektur der Vorgabe
   entspricht. Mit Brille/KL ändert sich die Eintrittspupille dann korrekt mit.
2. **Raytracing** eines Strahlrasters (Standard 128 × 128) durch alle Flächen für jede Wellenlänge.
   Optische Weglänge bis zur Bezugskugel um den Bildpunkt auf der Fovea.
3. **Feines Pupillenraster**: Die Weglängen werden bikubisch interpoliert. Dünne Elemente
   (diffraktive Profile, Streu- und Phasenschirme, Absorption) werden am interpolierten
   Durchstoßpunkt ihrer Fläche ausgewertet. Optional kommt der Stiles-Crawford-Effekt hinzu.
4. **PSF** per FFT je Wellenlänge (Standard: 10 Wellenlängen 440–665 nm), gewichtet nach
   V(λ) oder nach RGB-Kanälen.
5. **Faltung** der Vorlage (in Bogenminuten) mit der PSF. Licht außerhalb des PSF-Ausschnitts
   wird als gleichmäßiger Schleier addiert.
6. **Kennzahlen**:
   - Zernike-Koeffizienten bis 6. Ordnung (OSA), aus der glatten Basiswellenfront
   - Refraktion nach Thibos und paraxial, umgerechnet auf die Brillenebene
   - Strehl-Verhältnis, MTF
   - geschätzter Visus: erste Frequenz, bei der der radial gemittelte Realteil der OTF
     × neuronale Kontrastempfindlichkeit unter einen Erkennungsfaktor 2 fällt
   - Defokuskurve

### Geprüfte Plausibilität (`go test ./sim -v`)

- Standardauge emmetrop (paraxial −0,04 dpt); +1 mm Achslänge → −2,8 dpt
- Brille 0/−1 × 30° → Überrefraktion +1,00/−1,00 × 120° (Achse und Vorzeichen korrekt)
- Hornhaut mit der Regel 7,72/7,50 mm → Minuszylinder Achse 180°
- LCA 450–650 nm: 1,31 dpt
- DSAEK 100/180 µm → +0,43 dpt Hyperopieshift; PKP-Beispiel −5 dpt Zylinder
- Keratokonus (5 mm): HOA 1,5 µm, vertikale Koma −1,3 µm; mit formstabiler KL 0,4 µm; mit weicher KL unverändert
- Defokuskurven: monofokal (1 Gipfel), bifokal (0 und −2,5 dpt), trifokal (0 / −1,25 / −2,5 dpt), EDOF verbreitert

## Hornhaut-Editor (Reiter „Hornhaut-Editor“)

Beliebige Hornhautbefunde lassen sich grafisch einzeichnen. Gezeichnet wird in der Aufsicht auf Karten je
**Schicht** und **Größe**:

- **Schichten:** Oberfläche, Epithel, Bowman/Stroma, Rückfläche (Descemet/Endothel)
- **Größen:** Höhe, Dicke, Streuung, Absorption, Δ optischer Weg, Punkte
- **Werkzeuge:** Pinsel, Linie (Falten/Striae), Kreis, Gauß-Hügel, Streuer (Guttae, Bullae, Mikrozysten), Radierer
- **Befund-Vorlagen**, z. B. Descemetfalte, Flap-Stria, Narbe, Haze, Infiltrat, Ödem, Bandkeratopathie,
  Salzmann-Knötchen, Ektasie, CXL-Demarkationslinie
- **Hintergrundfoto** mit Kalibrierung über Limbuspunkte, WTW und Pupillenmitte, oder automatisch aus dem
  IOLMaster-Frontalbild
- **Dateien:** Projekt speichern/laden, CSV in Karte laden, Karte als CSV exportieren

Höhen und Dicken werden in die Flächen eingerechnet (grobe Anteile geraytract, feine als Phasenstörung).
Streuung, Absorption und Punkte wirken als dünne Phasen- bzw. Amplitudenschirme in der jeweiligen Schicht.

## IOLMaster-Import (Reiter „IOLMaster“)

Der Import nutzt den IOLMaster-700-Ausdruck **physikalisch**, also anders als der
ML-Ansatz von Arens et al. (JMIR AI 2026), der die drei Kontrollbilder als Merkmalsvektoren verwendet:

| Quelle | Nutzung im Modell |
|---|---|
| PDF-Text | AL, ACD, LT, CCT, WTW, K1/K2 mit Achsen, Linsenstatus, Refraktion → Geometrie; Linsenstatus „pseudophak“ setzt IOL-Position |
| Vorderabschnitts-OCT | Kern-Rückstreuung relativ zu Hornhaut und Kammerwasser → **Linsendichte-Index → Kernkatarakt** |
| Frontalbild | Pupille (LED-Reflexe werden übersprungen) und Limbus; Maßstab über WTW → **Pupillendurchmesser** |
| Makula-OCT | wird nur angezeigt (retinale Pathologie ist nicht Teil des Optikmodells) |
| optional | **Kalibrierung** des Linsenindex, sodass die Modellrefraktion der gemessenen Refraktion entspricht |

Das PDF wird **im Browser** gelesen (pdf.js) und verlässt den Rechner nicht. Eingebettete
Bilder werden mit ihrer Lage auf der Seite extrahiert und heuristisch zugeordnet
(breit → OCT, hoch → Makula, sonst Frontalbild; Spalte links/rechts → Auge).
Zuordnung und Zuschnitt (in %) lassen sich korrigieren und bleiben im Browser
gespeichert. Ist ein Bild im PDF zusammengesetzt, wählt man „Seite (ganz)“ und schneidet
den gewünschten Bereich zu. Einzelne JPEG/PNG-Exporte lassen sich direkt laden.

> ⚠ Entwickelt und getestet nur mit einem **synthetischen** Testausdruck (`testdata/`).
> Das echte Layout und die Beschriftungen des Ausdrucks Ihrer Geräte-/Softwareversion sollten an
> einem echten (anonymisierten) Bericht geprüft werden. Der Textparser erkennt gängige
> Schreibweisen (`AL: 23,77 mm`, `K1: 42,65 D @ 6°`, `CCT: 553 µm`, `LS: Phak`, `Ref: …`).

## Grenzen / Kalibrierbedarf

- **Streumodelle** (Katarakt, Nachstar, Haze, Guttae, Perlen) sind physikalisch als
  Phasen- und Amplitudenschirme formuliert. Die Zuordnung *Schweregrad → Streuanteil*
  ist aber eine Modellannahme:
  - Kern: fein 0,4·Grad, grob 1−e^(−3·Grad)
  - Nachstar: fein 0,5·Grad, grob 1−e^(−3·Grad)
  - PSC: 1−e^(−4·Grad)
  - Der geschätzte Visus fällt damit bei Grad 1 nur auf etwa 0,3–0,5. Dichte Katarakte werden
    also eher unterschätzt.
  - Der OCT-Linsendichte-Index braucht ebenfalls eine Kalibrierung, z. B. gegen LOCS III oder den
    Visus Ihrer IOLMaster-Kohorte.
- **Visusschätzung**: MTF × neuronale Schwelle (Näherung an interferometrische Daten).
  Zeigt Trends und eignet sich für Vergleiche, ist aber keine Visusprognose.
- **Isoplanatisch**: eine PSF für den ganzen Bildausschnitt (Fovea ±1–2°). Feldwinkel
  (z. B. Winkel α) sind einstellbar.
- **Navarro-Linse** ohne Kalibrierung: Die individuelle Linsenbrechkraft ist unbekannt. Mit gemessener
  Refraktion lässt sie sich über die Kalibrierung angleichen.
- Retina/Neuro (Zapfenmosaik, Makulapathologie) werden nicht modelliert.
- Keine Medizinprodukt-Software. Nur für Forschung und Lehre.

## Dateien

```
cmd/server/   HTTP-Server (API + statische Oberfläche)
optics/       Raytracer: Flächen (Bikonik, Karten, Override), Medien (Cauchy, GRIN), Zufallsfelder, Guttae
eye/          Konfiguration, Modellaufbau, IOL-Designs, Katarakt, Kartenimport
sim/          Pupillen, Wellenfront, PSF/FFT, Faltung, Zernike, Refraktion, MTF, Defokuskurve, SVG-Grafiken
iolm/         IOLMaster: Textparser, OCT-Linsendichte, Pupillen-/Limbuserkennung, Übernahme
fft/          Radix-2-FFT (parallel)
web/          Cappuccino-Oberfläche (AppController.j, FormSpec.j, Presets.j, lib/IOLMasterPDF.js, lib/CorneaEditor.js, pdf.js)
testdata/     synthetischer Testausdruck + Generator
docs/         ausführliches Handbuch (LaTeX + PDF)
```

## API (für eigene Skripte, z. B. Kohortenrechnung)

- `GET  /api/defaults`: Standardkonfiguration + Beispielkarte
- `POST /api/simulate`: Konfiguration (JSON, fehlende Felder = Standard) → Bilder, Kennzahlen, Zernike
- `POST /api/throughfocus`: `{config, from, to, step}` → Defokuskurve
- `POST /api/solveiol`: Konfiguration → IOL-Stärke für `lens.iol.targetD`
- `POST /api/maptogrid`: CSV-Karte → Editorraster (base64, float32)
- `POST /api/iolmaster`: `{config, textLeft, textRight, eye, anterior, frontal, fovea, apply, calibrate, refSE, d0, d1}` → angepasste Konfiguration + Befunde

Konfigurationen lassen sich in der Oberfläche speichern und laden (JSON).
