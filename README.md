# Digitaler Augenzwilling – physikalisches Augenmodell („digitaler Zwilling“)

**Klinik für Augenheilkunde, Universitätsklinikum Freiburg**  
Autor und Rechteinhaber: **Prof. Dr. Daniel Böhringer** · © 2026 Prof. Dr. Daniel Böhringer. Alle Rechte vorbehalten.
<img width="1316" height="726" alt="Bildschirmfoto 2026-12-21 um 07 29 48" src="https://github.com/user-attachments/assets/67108092-5a72-4a6d-9737-fb48f1004521" />
<img width="1389" height="636" alt="Bildschirmfoto 2026-12-21 um 08 23 19" src="https://github.com/user-attachments/assets/3855cbab-c0f1-4ea0-982f-1a89768601bb" />
<img width="1407" height="638" alt="Bildschirmfoto 2026-12-21 um 10 05 48" src="https://github.com/user-attachments/assets/2ecf7930-ef9a-48aa-8ee4-b80bd3d66d1d" />
<img width="2728" height="2477" alt="iol_asphaerik_vergleich" src="https://github.com/user-attachments/assets/5202862d-eb24-49e7-8096-e51ba8ac9c75" />

> [!WARNING]
> **Nur für Forschung sowie Aus- und Weiterbildung.** Der Digitale Augenzwilling ist kein Medizinprodukt und nicht
> für Diagnose, Therapieentscheidungen oder die Berechnung von Behandlungen bestimmt – insbesondere **nicht für die
> Berechnung von IOL-Stärken, Kontaktlinsen oder refraktiven Eingriffen am Patienten**. Ergebnisse (IOL-Stärken,
> Formelvergleiche, Refraktion, Visus, Streulicht, Prognosen) sind Modellrechnungen mit teils nicht kalibrierten
> Annahmen und nicht klinisch validiert. Für Behandlungen ausschließlich zugelassene Geräte und Software verwenden.

Ein Vorlagebild (Standard: Landolt-Ringe in Dezimalvisus-Stufen) wird durch ein
schichtweise aufgebautes, "raygetracetes" Augenmodell abgebildet. Das Ergebnis ist das
Bild auf der Fovea, mit Beugung, monochromatischen und chromatischen Aberrationen,
Streuung und Absorption.

- **Backend:** Go (keine externen Abhängigkeiten), Raytracing + FFT-Beugungsrechnung
- **Hornhaut-OCT-Import:** Schnittbilder (z. B. Tomey CASIA) segmentieren → Dickenkarte (Lentikelform nach DSAEK)
- **Frontend:** Cappuccino-SPA (Objective-J, Frameworks liegen bei), pdf.js für den PDF-Import

## Highlights

- **Krankheitsbilder mit gekoppelten Befunden** (Reiter „Erkrankungen“, aufklappbar):
  - **Fuchs-Dystrophie:** Das Krachmer-Stadium oder die gemessene Pachymetrie steuert Guttae, Stromatrübung,
    Mikrozysten und Bullae. Das Ödem quillt nach hinten: Die Rückfläche wölbt sich zentral in die Vorderkammer
    (fokale hintere Depression wie in der Pentacam), mit Myopisierung.
  - **DMEK bei Fuchs:** Die Ödemrückbildung folgt dem Freiburger Vorhersagemodell von
    [Zander et al., JAMA Ophthalmol 2021](https://doi.org/10.1001/jamaophthalmol.2020.6994). Eingaben sind der
    präoperative Scheimpflug-Befund (Isopachen, hintere Depression, Rückstreuung), die ohne Messung aus dem
    Stadium plausibel belegt werden. Simuliert wird der Zustand nach DMEK, samt der bekannten hyperopen
    Verschiebung.
  - **Keratokonus:** Amsler-Krumeich-Stadium; Kmax und Ausdünnung sind gekoppelt, mit Vorwölbung von
    Vorder- und Rückfläche.
  - **Trockenes Auge:** Oxford-Grad (Epitheldefekte, bei Grad V zentral) unabhängig von der
    Tränenfilmstabilität. Nach der Aufrisszeit wachsen trockene Areale mit freiliegendem rauem Epithel.
    Jeder Lidschlag würfelt ein neues Muster; mehrmals „Simulieren“ zeigt die Schwankung.
  - **Map-Dot-Fingerprint:** Maps, Mikrozysten und Fingerprint-Leisten; der Tränenfilm ebnet feine
    Unebenheiten ein. Das Feld „Zustand/Tag“ erzeugt die typisch schwankende Refraktion. Eine formstabile
    Linse stellt die Schärfe wieder her, ein Kontrastverlust bleibt.
  - **Zustand nach LASIK, PRK oder SMILE:** Abtrag aus der korrigierten Refraktion (Munnerlyn,
    wellenfrontoptimiert oder Q-optimiert), Flap und Epithel-Remodelling, induzierte sphärische Aberration,
    Reststromabett/PTA mit Ektasiewarnung. Zubuchbar: Mikro- und Makrostriae, Interface-Trübung/DLK,
    Haze nach PRK, Dezentrierung, kleine optische Zone. Die IOL-Formeln sehen danach das abgeflachte K
    (hypermetrope Überraschung im Vergleich zum Raytracing).
- **Brille oder Kontaktlinse – Bildgröße auf der Netzhaut:** Optional zeigt das Netzhautbild die echte
  Größe (Maßstab des emmetropen Standardauges). Bei −10 dpt ist das Bild mit Brille 11,6 % kleiner als mit
  Kontaktlinse; unter Kennzahlen steht die Vergrößerung durch die Korrektur.
- **Keratoplastik kombinierbar:** PKP, DSAEK (Lentikel, Interface-Streuung und -Welligkeit) und DMEK lassen
  sich verbinden, z. B. DSAEK nach PKP.
- **CAIRS bei Keratokonus:** allogenes Ringsegment mit Dicke, Bogenlänge, Durchmesser und Lage, auch auf importierten
  Pentacam-Karten (der Konus wird darin gesucht). Unter Kennzahlen stehen K1, K2 und Kmax vorher und nachher. Gezeigt wird die
  mittlere Wirkung nach 6 Monaten, eingestellt an 47 Augen von
  [Veselý et al. 2026 (Preprint)](https://doi.org/10.21203/rs.3.rs-12095553/v1); Einzelfälle weichen stark ab, nicht zur
  Planung von Eingriffen.
- **Messdaten importieren:** Topographie-, Pachymetrie- und Epithelkarten (CSV) sowie **Hornhaut-OCT-Schnitte**
  (z. B. Tomey CASIA). Diese werden automatisch segmentiert und als Dickenkarte in den Hornhaut-Editor
  übernommen, etwa die Lentikelform nach DSAEK.
- **Pentacam-Ausdruck einlesen:** Der Ausdruck „4 Maps Refractive“ als Bild oder PDF genügt. Die Farbkarten werden über
  die mitgedruckte Skala in µm zurückgerechnet, an den aufgedruckten Zahlen geprüft und als Vorderfläche und Dicke
  übernommen. Karten, die über die Skala hinauslaufen oder nicht stimmig sind, werden mit Begründung abgelehnt.
- **Hornhaut-Editor:** Narben, Infiltrate, Leukome, Falten, Ektasien und andere Befunde lassen sich je Schicht
  einzeichnen. Vorlagen kombinieren Streuung, Absorption und Dicke; ein Foto der Hornhaut kann als
  Hintergrund dienen.
- **Kontaktlinsen physikalisch:** Eine formstabile Linse ersetzt die Vorderfläche durch die Tränenlinse und
  gleicht damit Irregularitäten aus, eine weiche Linse nicht. Die Überrefraktion lässt sich per Knopfdruck in
  die Linse übernehmen.
- **Schnittbild live:** Der Meridionalschnitt mit Strahlengang wird beim Editieren sofort neu gezeichnet.
  Dazu kommen ein Schichtausschnitt und Pentacam-ähnliche Profile (Pachymetrie, Rückflächen-Elevation gegen
  die Bestfit-Sphäre über 8 mm).
- **IOL aus der Datenbank IOLCon** (Forschung und Lehre, nicht zur IOL-Berechnung am Patienten): Katalog online von iolcon.org laden (Schnittstelle v2.3) oder als XML-Datei;
  Linse suchen und übernehmen: Index, Abbe-Zahl, Optik-Ø, Design, Addition, Asphärik und die Formelkonstanten.
  Die IOL-Position folgt der Haigis-ELP. Unter Kennzahlen stehen SRK/T, Haigis, Hoffer Q und Holladay 1 neben der
  raygetracten Stärke – lehrreich nach Keratoplastik, bei Keratokonus oder nach refraktiver Chirurgie.
- **Halos und Blendung:** Vorlage „Nachtszene“ (Scheinwerfer, Laternen, Fußgänger im Blendbereich) und
  Weitwinkel-Streulicht nach der allgemeinen CIE-Blendungsgleichung (Alter, Irispigmentierung), dazu das
  Streulicht der Befunde (Katarakt, Nachstar, Fuchs …). Multifokale IOL zeigen ihre Halo-Scheiben; als Kennzahl
  gibt es den Streulichtparameter log(s) bei 7° wie beim C-Quant.
- **Eigene Fotos** als Vorlage, mit EXIF-Ausrichtung und einstellbarer Bildbreite in Grad. So sieht man den
  eigenen Alltag „durch“ das simulierte Auge.
- **Bild, wie der Patient es sieht:** Netzhautbild und PSF sind so gedreht, wie das Auge sie wahrnimmt – Streifen
  und Doppelkonturen bei Koma, Falten oder Dezentrierung liegen auf der richtigen Seite.
- **Biometrie von der tatsächlichen Vorderfläche:** Die IOL-Formeln bekommen das K, das ein Keratometer an der
  simulierten Hornhaut messen würde (Ring Ø 2,5 mm), also auch nach PKP, bei Keratokonus oder mit importierter Karte.
- **Rechenraster passt sich an:** Bei weiter Pupille oder starker Unschärfe wird die Abtastung verfeinert bzw. das
  Raster vergrößert; reicht das nicht, erscheint eine Warnung.
- **39 Beispielfälle**, darunter Vergleichspaare (Fuchs vor/nach DMEK, Keratokonus vor/nach CAIRS, LASIK ohne/mit Makrostriae, Keratokonus mit
  Brille, formstabiler und weicher Linse, torische IOL ausgerichtet/verdreht).
- **Handbuch** mit Bildschirmfotos und vollständiger Parameterreferenz, die aus der laufenden Anwendung erzeugt wird.
- **IOLMaster 700 und 500:** Beide Ausdrucke werden erkannt, auch mit Radien statt Dioptrien und getrennten Seiten je Auge.
  Der IOLMaster 500 liefert nur Biometrie, kein OCT der Linse.
- **IOLMaster-Ausdruck segmentieren:** Hornhaut, Linse (Rinde, Kern, hintere Zone) und Fovea werden im invertierten
  Druckbild erkannt, bevorzugt über die Messlinien des Geräts, und gegen die gedruckten Messwerte geprüft.
- **Fixation:** Prismatische Ablenkung durch dezentrierte Befunde wird wie beim echten Auge durch die
  Fixation ausgeglichen.

---

## Starten

**Fertige Programme** (Ordner `bin/`; nur im Zip-Paket enthalten – in der Git-Kopie bauen die Startskripte das Programm mit Go selbst):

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

GitHub führt Formatprüfung, `go vet` und die schnellen Tests bei jedem Push auf `main` und bei jedem Pull Request aus
(`.github/workflows/tests.yml`, Ergebnis unter „Actions“).

Eine eigene Cappuccino-Version (z. B. mit Aristo3) lässt sich einsetzen, indem man
`web/Frameworks` durch die eigenen Frameworks ersetzt. Der Code nutzt nur
Standard-AppKit-Klassen.

---

## Modellaufbau (vorne → hinten)

| Bereich | Umsetzung |
|---|---|
| Brille | dicke sphärozylindrische Meniskuslinse (Rückfläche −6 dpt), HSA, Index/Abbe, Dezentrierung (Prisma) |
| Kontaktlinse | **weich**: schmiegt sich der Hornhaut an (Irregularität bleibt). **Formstabil/Sklerallinse**: sphärische Rückfläche + Tränenlinse (maskiert Irregularität) |
| Tränenfilm | eigene Schicht (n 1,337); glättet das raue Epithel (unter 2 µm liegt es frei); Aufriss mit wachsenden trockenen Arealen, Muster je Lidschlag |
| Epithel | eigene Schicht (n 1,401); Dicke aus Karte oder Remodelling-Kompensation beim Keratokonus |
| Stroma | n 1,376; Trübung/Haze als Streuschirm |
| Descemet + Endothel | eigene Schichten; **Guttae** (zufällige Erhebungen, Dichte/Größe/Höhe), **Falten** |
| Erkrankungen | Fuchs (Stadium ↔ Guttae, Ödem, Rückflächen-Vorwölbung), Keratokonus (Stadium ↔ Kmax, Ausdünnung), Sicca (Oxford, Tränenfilmaufriss), Map-Dot-Fingerprint, Descemetfalten, Stromatrübung |
| Hornhautform | Bikonik (torisch, Q-Wert), synthetischer Keratokonus, **Import von Höhen-/Pachymetrie-/Epithelkarten** (CSV, z. B. Pentacam-Export) |
| Keratoplastik | kombinierbar: **PKP** (Transplantatform, Dezentrierung, Stufe, Narbe), **DSAEK** (Lentikel zentral/Rand → negative Meniskuswirkung, Interface-Streuung/-Welligkeit, Wirtstrübung), **DMEK** (Guttae im Transplantat entfernt, Transplantatfalten, Ödemrückbildung nach Zander et al. 2021) |
| CAIRS | Ringsegment bei Keratokonus: Abflachung und Teilrückbildung des Konus, empirisch an klinischen Mittelwerten eingestellt, keine Biomechanik |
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
- Orientierung: Pupille nur oben offen, myopes Auge → Bild verschiebt sich wie nach dem Scheiner-Prinzip
- Torische IOL: angegebene Stärke = sphärisches Äquivalent; 2,5-dpt-Zylinder um 10°/30° verdreht → Restzylinder 0,67/1,90 dpt
- Asphärische IOL: Asphärik ändert die paraxiale Stärke nicht; aberrationsneutral lässt die Hornhaut-SA stehen, korrigierend hebt sie auf
- K nach PKP, bei Keratokonus: von der tatsächlichen Fläche gemessen (44,9 bzw. 46,7 statt 43,7 dpt)
- Zander-Modell reproduziert beide Rechenbeispiele der Arbeit (44 µm und 122 µm Ödemrückbildung)
- Map-Dot-Fingerprint: Visus fällt mit der Pupille; formstabile Linse verbessert MDF und Sicca deutlich
- Keratokonus (5 mm): HOA 1,5 µm, vertikale Koma −1,3 µm; mit formstabiler KL 0,4 µm; mit weicher KL unverändert
- CAIRS am Durchschnittsauge der Kohorte: K1 −3,2, K2 −2,9, Kmax −4,6 dpt (Kohorte: −3,1, −3,3, −4,9; daran kalibriert)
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

Der Import nutzt den IOLMaster-700-Ausdruck (eingeschränkt auch IOLMaster 500) **physikalisch**, also anders als der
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
- **Kein Medizinprodukt.** Nur für Forschung sowie Aus- und Weiterbildung, nicht zur Berechnung von Behandlungen
  (siehe Warnung oben).

## Dateien

```
cmd/server/   HTTP-Server (API + statische Oberfläche)
optics/       Raytracer: Flächen (Bikonik, Karten, Override), Medien (Cauchy, GRIN), Zufallsfelder, Guttae
eye/          Konfiguration, Modellaufbau, IOL-Designs, Katarakt, Kartenimport, Krankheitsbilder, Zander-Modell
sim/          Pupillen, Wellenfront, PSF/FFT, Faltung, Zernike, Refraktion, MTF, Defokuskurve, SVG-Grafiken
iolm/         IOLMaster: Textparser, OCT-Linsendichte, Pupillen-/Limbuserkennung, Übernahme
iolcon/       IOLCon-Schnittstelle: XML-Parser, Abbildung auf das IOL-Modell
penta/        Pentacam-Ausdruck: Farbkarten, Ziffern, Glättung, Kontrollen
cornoct/      Hornhaut-OCT: Segmentierung von Vorder-/Rückfläche, Dickenprofil, Stufenerkennung
fft/          Radix-2-FFT (parallel)
web/          Cappuccino-Oberfläche (AppController.j, FormSpec.j, Presets.j, lib/IOLMasterPDF.js, lib/CorneaEditor.js, pdf.js)
testdata/     synthetischer Testausdruck + Generator
docs/         ausführliches Handbuch (LaTeX + PDF)
docs/werkzeuge/  Skripte, die Bildschirmfotos und Parametertabellen des Handbuchs neu erzeugen
```

## API (für eigene Skripte, z. B. Kohortenrechnung)

- `GET  /api/defaults`: Standardkonfiguration + Beispielkarte
- `POST /api/simulate`: Konfiguration (JSON, fehlende Felder = Standard) → Bilder, Kennzahlen, Zernike
- `POST /api/schematic`: Konfiguration → nur Schnittbild (Modell + Strahlengang, ohne Beugungsrechnung, schnell)
- `POST /api/throughfocus`: `{config, from, to, step}` → Defokuskurve
- `POST /api/solveiol`: Konfiguration → IOL-Stärke für `lens.iol.targetD`
- `POST /api/maptogrid`: CSV-Karte → Editorraster (base64, float32)
- `POST /api/iolcon/parse`: IOLCon-XML → Linsenliste mit Übernahmewerten
- `GET  /api/iolcon/online?constants=optimized|nominal[&lenses=ID]`: Abruf von iolcon.org (zwischengespeichert)
- `POST /api/corneaoct`: Hornhaut-OCT-Schnitt (Bild) → Segmentierung, Dickenprofil, Karte für den Editor
- `POST /api/iolmaster`: `{config, textLeft, textRight, eye, anterior, frontal, fovea, apply, calibrate, refSE, d0, d1}` → angepasste Konfiguration + Befunde

Konfigurationen lassen sich in der Oberfläche speichern und laden (JSON).

---

Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg. Alle Rechte vorbehalten.  
Kontakt: Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg, Killianstraße 5, 79106 Freiburg.
