/*
 * Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
 * Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.
 */

/*
 * FormSpec.j – deklarative Beschreibung der Parameterformulare.
 * Typen: sec (aufklappbarer Abschnitt), sub (Trenner vor den Detailwerten), num (Zahl), chk (Checkbox), pop (Auswahl), list (Zahlenliste),
 *        file (Datei → Konfigurationsfeld), btn (Aktion), note (Hinweistext)
 */

var YESNO = null;

// Topographie-/Tomographiekarten (CSV) – erscheinen im Werkzeug „Hornhaut-Messdaten importieren“
function AZTopoRows()
{
    var kinds = [["elevation_bfs", "Höhe rel. BFS (Pentacam)"], ["elevation_abs", "absolute Pfeilhöhe"], ["thickness", "Dicke"]],
        units = [["um", "µm"], ["mm", "mm"]];
    function mapBlock(key, title)
    {
        var p = "cornea.maps." + key + ".";
        return [
            ["sec", title],
            ["chk", "Karte verwenden", p + "enable"],
            ["file", "CSV-Datei", p + "csv", ".csv,.txt,.tsv", "text"],
            ["pop", "Art der Werte", p + "kind", kinds],
            ["pop", "Einheit der Werte", p + "units", units],
            ["num", "BFS-Radius (mm)", p + "bfsR"],
            ["chk", "Vorzeichen umkehren", p + "invert"],
            ["num", "Raster ohne Kopfzeile (mm)", p + "step"]
        ];
    }
    var rows = [["note", "Höhen- oder Dickenkarten als CSV (z. B. Pentacam-Export). Eine Vorderflächenkarte ersetzt die Vorderfläche des Modells, eine Rückflächen- oder Pachymetriekarte die Rückfläche."]];
    rows = rows.concat(mapBlock("anterior", "Karte Vorderfläche"));
    rows.push(["btn", "Beispielkarte (Keratokonus) laden", "loadSampleMap:"]);
    rows = rows.concat(mapBlock("posterior", "Karte Rückfläche"));
    rows = rows.concat(mapBlock("pachy", "Pachymetriekarte (statt Rückfläche)"));
    rows = rows.concat(mapBlock("epi", "Epitheldickenkarte"));
    return rows;
}

function AZFormTabs()
{
    var designs = [["monofocal", "monofokal"], ["diff_bifocal", "diffraktiv bifokal"], ["diff_trifocal", "diffraktiv trifokal"],
                   ["edof_diff", "EDOF diffraktiv (Echelette)"], ["edof_sa", "EDOF refraktiv (sphär. Aberr.)"],
                   ["refr_zonal", "refraktiv zonal (Ringe)"], ["refr_sector", "refraktiv segmental (Sektor)"]];

    function iolBlock(p, full)
    {
        var rows = full ? [] : [["num", "Brechkraft (dpt)", p + "powerD"]];
        rows = rows.concat([
            ["pop", "Design", p + "design", designs],
            ["num", "Addition IOL-Ebene (dpt)", p + "addD"],
            ["num", "Zylinder IOL-Ebene (dpt)", p + "cylD"],
            ["num", "IOL-Achse (°, auf steilen Meridian)", p + "cylAxis"],
            ["num", "Verdrehung gegenüber Planung (°)", p + "rotationDeg", [-90, 90]],
            ["chk", "verkehrt herum implantiert", p + "reversed"],
            ["num", "Vorverlagerung dabei (mm)", p + "reverseShift", [0, 1.5]],
            ["num", "Brechungsindex n", p + "n"],
            ["num", "Abbe-Zahl", p + "v"],
            ["num", "Vorderscheitel ab HH-Scheitel (mm)", p + "positionMm"],
            ["num", "Mittendicke (mm, 0 = auto)", p + "thickMm"],
            ["num", "Optik-Ø (mm)", p + "opticMm"],
            ["num", "Dezentrierung x (mm)", p + "dx"],
            ["num", "Dezentrierung y (mm)", p + "dy"],
            ["num", "Stufenhöhe / Modulation (λ)", p + "stepFrac"]
        ]);
        if (full)
            rows = rows.concat([
                ["num", "Formfaktor (Anteil Vorderfläche)", p + "shapeFront"],
                ["num", "Asphärik Z(4,0) über 6 mm (µm)", p + "z40Um"],
                ["chk", "Apodisierung (diffraktiv)", p + "apodize"],
                ["num", "Apodisierter Bereich Ø (mm)", p + "apodMm"],
                ["num", "Designwellenlänge (nm)", p + "designNm"],
                ["num", "Zonenbreite / zentrale Zone (mm)", p + "zoneMm"],
                ["chk", "Zentrum = Nahzone (zonal)", p + "centerNear"],
                ["num", "Sektorwinkel Nahsegment (°)", p + "sectorDeg"],
                ["num", "EDOF Z(4,0) (µm)", p + "edofZ40Um"],
                ["num", "EDOF Z(6,0) (µm)", p + "edofZ60Um"]
            ]);
        return rows;
    }

    var tabs = [];

    tabs.push(["Auge", [
        ["sec", "Vorlage"],
        ["preset", "Beispielfall laden"],
        ["sec", "Messdaten"],
        ["btn", "IOLMaster-Ausdruck importieren …", "openIOLMaster:"],
        ["sec", "Sehbedingungen"],
        ["num", "Pupille (Eintrittspupille, mm)", "view.pupilMm"],
        ["num", "Objektabstand (m, 0 = Ferne)", "view.objectDistM"],
        ["num", "Akkommodation (dpt, nur phak)", "view.accommodationD"],
        ["num", "Feldwinkel horizontal (°)", "view.fieldXDeg"],
        ["num", "Feldwinkel vertikal (°)", "view.fieldYDeg"],
        ["sec", "Geometrie"],
        ["num", "Achslänge (mm)", "eye.axialLength"],
        ["num", "Vorderkammertiefe (mm, 0 = Modell)", "eye.acd"],
        ["num", "Netzhautradius (mm)", "eye.retinaR"],
        ["num", "Irisebene pseudophak (mm)", "eye.irisPlane"],
        ["num", "n Kammerwasser", "eye.nAqueous"],
        ["num", "n Glaskörper", "eye.nVitreous"]
    ]]);

    var corneaRows = [
        ["sec", "Messdaten"],
        ["btn", "Messdaten importieren (Pentacam, Karten, OCT) …", "openCorneaOCT:"],
        ["sec", "Keratometrie und Pachymetrie (gesunde Grundform)"],
        ["num", "Vorderfläche Radius flach (mm)", "cornea.antRFlat"],
        ["num", "Vorderfläche Radius steil (mm)", "cornea.antRSteep"],
        ["num", "Vorderfläche Achse flach (°)", "cornea.antAxis"],
        ["num", "Vorderfläche Asphärizität Q", "cornea.antQ"],
        ["num", "Rückfläche Radius flach (mm)", "cornea.postRFlat"],
        ["num", "Rückfläche Radius steil (mm)", "cornea.postRSteep"],
        ["num", "Rückfläche Achse flach (°)", "cornea.postAxis"],
        ["num", "Rückfläche Asphärizität Q", "cornea.postQ"],
        ["num", "Pachymetrie zentral (µm)", "cornea.cctUm"],
        ["sec", "Schichtdicken und Brechzahlen"],
        ["num", "Tränenfilm (µm)", "cornea.tearUm"],
        ["num", "Epithel (µm)", "cornea.epiUm"],
        ["num", "Descemet (µm)", "cornea.dmUm"],
        ["num", "Endothel (µm)", "cornea.endoUm"],
        ["num", "n Tränenfilm", "cornea.nTear"],
        ["num", "n Epithel", "cornea.nEpi"],
        ["num", "n Stroma", "cornea.nStroma"],
        ["num", "n Descemet", "cornea.nDM"],
        ["num", "n Endothel", "cornea.nEndo"],
        ["num", "Abbe-Zahl Hornhaut", "cornea.vCornea"]
    ];

    var diseaseRows = [
        ["sec", "Umschriebene Befunde (Hornhaut-Editor)"],
        ["btn", "Hornhaut-Editor öffnen (Narben, Infiltrate, Leukome …) …", "openCorneaEditor:"],
        ["sec", "Trockenes Auge (Sicca)"],
        ["chk", "aktiv", "cornea.sicca.enable"],
        ["pop", "Epitheldefekte (Oxford)", "cornea.sicca.oxford", [[0, "0 – keine"], [1, "I – minimal"], [2, "II – leicht"], [3, "III – mäßig"], [4, "IV – deutlich"], [5, "V – schwer, Zentrum betroffen"]]],
        ["num", "Tränenfilm-Aufrisszeit (s, 0 = stabil)", "cornea.sicca.tbutS"],
        ["num", "Zeit seit Lidschlag (s)", "cornea.sicca.blinkS"],
        ["num", "Lidschlag Nr. (0 = jedes Mal neu)", "cornea.sicca.blink", [0, 999999]],
        ["sub", "Details: Tränenfilm manuell"],
        ["chk", "Tränenfilm-Unregelmäßigkeit manuell", "cornea.tearBreakup.enable"],
        ["num", "Dicken-RMS (µm)", "cornea.tearBreakup.rmsUm"],
        ["num", "Korrelationslänge (µm)", "cornea.tearBreakup.corrUm"],
        ["num", "Bereich Radius (mm)", "cornea.tearBreakup.radiusMm"],

        ["sec", "Keratokonus"],
        ["chk", "aktiv", "cornea.keratoconus.enable"],
        ["pop", "Stadium (Amsler-Krumeich)", "cornea.keratoconus.stage", [[0, "manuell (Details)"], [1, "1 – Kmax ≈ 48 dpt"], [2, "2 – Kmax ≈ 52 dpt, ≥ 400 µm"], [3, "3 – Kmax ≈ 54,5 dpt, 300–400 µm"], [4, "4 – Kmax ≈ 57 dpt, ≈ 260 µm"]]],
        ["num", "Kmax (dpt, 0 = aus Stadium)", "cornea.keratoconus.kmaxD"],
        ["num", "dünnste Pachymetrie (µm, 0 = aus Kmax)", "cornea.keratoconus.minPachyUm"],
        ["num", "Konus x (mm, + = rechts)", "cornea.keratoconus.x"],
        ["num", "Konus y (mm, + = oben)", "cornea.keratoconus.y"],
        ["sub", "Details: Konusform"],
        ["num", "Konusbreite σ (mm)", "cornea.keratoconus.sigmaMm"],
        ["num", "Epithel-Kompensation (%)", "cornea.keratoconus.epiCompPct"],
        ["num", "Vorwölbung Stroma (µm, bei manuell)", "cornea.keratoconus.antUm"],
        ["num", "Vorwölbung Rückfläche (µm, bei manuell)", "cornea.keratoconus.postUm"],
        ["num", "Breite Rückfläche σ (mm, 0 = wie vorn)", "cornea.keratoconus.postSigmaMm"],

        ["sec", "Fuchs-Endotheldystrophie"],
        ["chk", "aktiv", "cornea.fuchs.enable"],
        ["pop", "Stadium (mod. Krachmer)", "cornea.fuchs.grade", [[0, "0 – keine Guttae"], [1, "1 – 1–12 zentrale Guttae"], [2, "2 – > 12, nicht konfluent"], [3, "3 – konfluent Ø 1–2 mm"], [4, "4 – konfluent Ø 2–5 mm"], [5, "5 – konfluent Ø > 5 mm"], [6, "6 – wie 5 + Ödem"]]],
        ["num", "Pachymetrie gemessen (µm)", "cornea.fuchs.measuredCctUm", [0, 1200]],
        ["sub", "Details: Scheimpflug-Befund präop."],
        ["num", "fokale hintere Depression (µm)", "cornea.fuchs.postDepressionUm", [0, 200]],
        ["pop", "Isopachen", "cornea.fuchs.isopachs", [["", "aus dem Modell"], ["parallel", "parallel"], ["nonparallel", "nicht parallel"]]],
        ["num", "Rückstreuung vorn 120 µm (SU)", "cornea.fuchs.antBackscatterSu", [0, 6000]],
        ["num", "Rückstreuung hinten 60 µm (SU)", "cornea.fuchs.postBackscatterSu", [0, 6000]],
        ["note", "Pentacam präop., Rückstreuung standardisiert (2 mm Ø am Apex). 0 = aus dem Modell: Pachymetrie aus dem Stadium, Depression aus der modellierten Rückflächen-Vorwölbung, Isopachen ab 5 µm Depression nicht parallel, Rückstreuung aus der Pachymetrie (Gruppenmediane Zander et al. 2021). Eine gemessene Depression legt die Vorwölbung fest; die Rückstreuung wirkt nur auf die DMEK-Prognose. Wirksame Werte unter Kennzahlen."],
        ["sub", "Details: Guttae manuell (ohne Fuchs-Stadium)"],
        ["chk", "Cornea guttata manuell", "cornea.guttae.enable"],
        ["num", "Dichte (1/mm²)", "cornea.guttae.density"],
        ["num", "Durchmesser (µm)", "cornea.guttae.diamUm"],
        ["num", "Höhe (µm)", "cornea.guttae.heightUm"],
        ["num", "Bereich Radius (mm)", "cornea.guttae.radiusMm"],
        ["num", "Zentrale Häufung (0–1)", "cornea.guttae.central"],

        ["sec", "Map-Dot-Fingerprint-Dystrophie"],
        ["chk", "aktiv", "cornea.ebmd.enable"],
        ["pop", "Ausprägung", "cornea.ebmd.grade", [[1, "1 – leicht"], [2, "2 – mäßig"], [3, "3 – schwer"]]],
        ["chk", "Zentrum betroffen", "cornea.ebmd.central"],
        ["num", "Zustand / Tag (0, 1, 2 …)", "cornea.ebmd.state"],
        ["sub", "Details"],
        ["num", "Zufallssaat (Lage der Areale)", "cornea.ebmd.seed"],

        ["sec", "Zustand nach LASIK / PRK / SMILE"],
        ["chk", "aktiv", "cornea.refractive.enable"],
        ["pop", "Verfahren", "cornea.refractive.type", [["lasik", "LASIK (Flap)"], ["prk", "PRK / LASEK / TransPRK"], ["smile", "SMILE (Lentikelextraktion)"]]],
        ["num", "Korrigierte Sphäre (dpt, Brillenebene)", "cornea.refractive.sphD", [-15, 8]],
        ["num", "Korrigierter Zylinder (dpt, Minus)", "cornea.refractive.cylD", [-6, 0]],
        ["num", "Achse (°)", "cornea.refractive.axisDeg", [0, 180]],
        ["chk", "Achslänge passend zur Korrektur (Auge war so fehlsichtig)", "cornea.refractive.autoAL"],
        ["num", "Optische Zone Ø (mm)", "cornea.refractive.ozMm", [3, 8]],
        ["pop", "Ablationsprofil", "cornea.refractive.profile", [["", "konventionell (Munnerlyn)"], ["wfo", "wellenfrontoptimiert"], ["q", "Q-/asphärisch optimiert"]]],
        ["note", "Die Hornhaut-Grundgeometrie (Reiter Hornhaut) ist der Zustand vor der Operation. Der Abtrag wird aus der korrigierten Refraktion berechnet; IOL-Formeln sehen danach nur noch das gemessene, abgeflachte K."],
        ["sub", "Komplikationen"],
        ["pop", "Flapfalten (LASIK)", "cornea.refractive.striae", [["", "keine"], ["micro", "Mikrostriae"], ["macro", "Makrostriae"]]],
        ["num", "Verlauf der Falten (°)", "cornea.refractive.striaeAxisDeg", [0, 180]],
        ["num", "Interface-Trübung / DLK, Grad 0–4", "cornea.refractive.interfaceHaze", [0, 4]],
        ["num", "Haze nach PRK (Fantes 0–4)", "cornea.refractive.hazeGrade", [0, 4]],
        ["num", "Dezentrierung x (mm)", "cornea.refractive.dx", [-2, 2]],
        ["num", "Dezentrierung y (mm)", "cornea.refractive.dy", [-2, 2]],
        ["num", "Epithel-Remodelling / Regression (%)", "cornea.refractive.epiCompPct", [0, 90]],
        ["sub", "Details"],
        ["num", "Übergangszone (mm, Ringbreite)", "cornea.refractive.tzMm", [0, 3]],
        ["num", "Flap-/Kappendicke inkl. Epithel (µm)", "cornea.refractive.flapUm", [80, 200]],
        ["num", "Zufallssaat (Trübungsmuster)", "cornea.refractive.seed"],

        ["sec", "Descemetfalten"],
        ["chk", "aktiv", "cornea.folds.enable"],
        ["num", "Amplitude (µm)", "cornea.folds.ampUm"],
        ["num", "Faltenrichtung (°)", "cornea.folds.axisDeg"],
        ["num", "Zentrum x (mm, 0 = optische Achse)", "cornea.folds.x"],
        ["num", "Zentrum y (mm, 0 = optische Achse)", "cornea.folds.y"],
        ["sub", "Details"],
        ["num", "Periode (µm)", "cornea.folds.periodUm"],
        ["num", "Bereich Radius (mm)", "cornea.folds.radiusMm"],

        ["sec", "Diffuse Stromatrübung (Haze/Ödem)"],
        ["chk", "aktiv", "cornea.haze.enable"],
        ["num", "OPD-RMS (µm)", "cornea.haze.rmsUm"],
        ["sub", "Details"],
        ["num", "Korrelationslänge (µm)", "cornea.haze.corrUm"],
        ["num", "Bereich Radius (mm)", "cornea.haze.radiusMm"],
        ["num", "Amplitudentransmission", "cornea.haze.trans"]

    ];
    tabs.push(["Hornhaut", corneaRows]);
    tabs.push(["Erkrankungen", diseaseRows]);

    tabs.push(["KPL", [
        ["note", "Die Verfahren sind kombinierbar, z. B. DSAEK oder DMEK nach perforierender Keratoplastik (das hintere Transplantat liegt dann an der Rückfläche des PKP-Transplantats)."],
        ["sec", "Perforierende Keratoplastik (PKP)"],
        ["chk", "aktiv", "keratoplasty.pk.enable"],
        ["num", "Durchmesser (mm)", "keratoplasty.pk.diamMm", [4, 10]],
        ["num", "Vorderfläche Radius flach (mm)", "keratoplasty.pk.antRFlat"],
        ["num", "Vorderfläche Radius steil (mm)", "keratoplasty.pk.antRSteep"],
        ["num", "Achse flacher Meridian (°)", "keratoplasty.pk.antAxis"],
        ["num", "Asphärizität Q", "keratoplasty.pk.antQ"],
        ["num", "Rückfläche Radius (mm)", "keratoplasty.pk.postR"],
        ["num", "Dezentrierung x (mm)", "keratoplasty.pk.dx", [-3, 3]],
        ["num", "Dezentrierung y (mm)", "keratoplasty.pk.dy", [-3, 3]],
        ["sub", "Details: Transplantatrand"],
        ["num", "Stufe am Rand (µm)", "keratoplasty.pk.stepUm"],
        ["num", "Narbenbreite (mm)", "keratoplasty.pk.scarMm"],
        ["num", "Narbentrübung OPD-RMS (µm)", "keratoplasty.pk.scarHaze"],
        ["sec", "CAIRS (Ringsegment bei Keratokonus)"],
        ["chk", "aktiv", "cornea.cairs.enable"],
        ["note", "Allogenes intrastromales Ringsegment. Keratokonus (Reiter Erkrankungen) oder importierte Karten beschreiben den Zustand vor dem Eingriff. Gerechnet wird die mittlere Wirkung nach 6 Monaten (Veselý et al. 2026, 47 Augen); im Einzelfall streut sie stark. Nicht zur Planung."],
        ["num", "Segmentdicke (µm)", "cornea.cairs.thickUm", [50, 800]],
        ["num", "Bogenlänge (°)", "cornea.cairs.arcDeg", [30, 360]],
        ["num", "Innendurchmesser (mm)", "cornea.cairs.innerMm", [3, 8]],
        ["num", "Außendurchmesser (mm)", "cornea.cairs.outerMm", [4, 9]],
        ["chk", "Segment auf die Konusseite legen", "cornea.cairs.autoAxis"],
        ["num", "sonst Segmentmitte (°, 270 = unten)", "cornea.cairs.axisDeg", [0, 360]],
        ["num", "Wirkung im Einzelfall (% des Mittels)", "cornea.cairs.effectPct", [0, 300]],
        ["sub", "Details: Lage im Stroma und Trübung"],
        ["num", "Tunneltiefe (µm)", "cornea.cairs.depthUm", [100, 450]],
        ["num", "Zunahme der zentralen Dicke (µm)", "cornea.cairs.centralUm", [-50, 100]],
        ["num", "Anteil sichtbar an der Vorderfläche (%)", "cornea.cairs.frontPct", [0, 30]],
        ["num", "Anteil Vorwölbung der Rückfläche (%)", "cornea.cairs.backPct", [0, 60]],
        ["num", "Trübung am Segment (Grad 0–4)", "cornea.cairs.hazeGrade", [0, 4]],
        ["sec", "DSAEK"],
        ["chk", "aktiv", "keratoplasty.dsaek.enable"],
        ["num", "Lentikel-Durchmesser (mm)", "keratoplasty.dsaek.diamMm", [5, 10]],
        ["num", "Dicke zentral (µm)", "keratoplasty.dsaek.centerUm", [20, 400]],
        ["num", "Dicke am Rand (µm)", "keratoplasty.dsaek.edgeUm", [20, 500]],
        ["num", "Dezentrierung x (mm)", "keratoplasty.dsaek.dx", [-3, 3]],
        ["num", "Dezentrierung y (mm)", "keratoplasty.dsaek.dy", [-3, 3]],
        ["sub", "Details: Interface und Wirt"],
        ["num", "Interface-Trübung OPD-RMS (µm)", "keratoplasty.dsaek.hazeRmsUm", [0, 2]],
        ["num", "Interface Korrelationslänge (µm)", "keratoplasty.dsaek.hazeCorrUm", [5, 200]],
        ["num", "Interface-Streuung fein (S 0–1)", "keratoplasty.dsaek.scatterFine"],
        ["num", "Interface-Streuung grob (S 0–1)", "keratoplasty.dsaek.scatterCoarse"],
        ["num", "Interface-Welligkeit RMS (µm)", "keratoplasty.dsaek.ifIrregUm", [0, 20]],
        ["num", "Welligkeit Korrelationslänge (mm)", "keratoplasty.dsaek.ifIrregCorrMm", [0.05, 5]],
        ["num", "Δn Transplantat − Wirt", "keratoplasty.dsaek.ifDn", [-0.05, 0.05]],
        ["num", "Lentikel-Rückfläche unregelm. RMS (µm)", "keratoplasty.dsaek.postIrregUm", [0, 30]],
        ["num", "Rückfläche Korrelationslänge (mm)", "keratoplasty.dsaek.postIrregCorrMm", [0.1, 5]],
        ["num", "Trübung vorderes Wirtsstroma (S 0–1)", "keratoplasty.dsaek.hostHazeS"],
        ["num", "Zufallssaat", "keratoplasty.dsaek.seed"],
        ["sec", "DMEK"],
        ["chk", "aktiv", "keratoplasty.dmek.enable"],
        ["num", "Transplantat-Durchmesser (mm)", "keratoplasty.dmek.diamMm", [5, 10]],
        ["note", "Guttae werden im Transplantatbereich entfernt. Bei Fuchs-Dystrophie geht das Ödem um die nach Zander et al. 2021 vorhergesagte Dicke zurück (aus dem Scheimpflug-Befund im Abschnitt Fuchs)."],
        ["sub", "Details: Transplantatfalten"],
        ["chk", "Transplantatfalten", "keratoplasty.dmek.folds.enable"],
        ["num", "Faltenamplitude (µm)", "keratoplasty.dmek.folds.ampUm"],
        ["num", "Faltenperiode (µm)", "keratoplasty.dmek.folds.periodUm"],
        ["num", "Faltenrichtung (°)", "keratoplasty.dmek.folds.axisDeg"],
        ["num", "Faltenbereich Radius (mm)", "keratoplasty.dmek.folds.radiusMm"],
        ["num", "Faltenzentrum x (mm)", "keratoplasty.dmek.folds.x"],
        ["num", "Faltenzentrum y (mm)", "keratoplasty.dmek.folds.y"]
    ]]);

    var lensRows = [
        ["sec", "Linse"],
        ["pop", "Linsenstatus", "lens.type", [["navarro", "phak – Navarro (akkommodierend)"], ["grin", "phak – GRIN (Liou-Brennan)"], ["iol", "pseudophak – IOL im Kapselsack"], ["aphakic", "aphak"]]],
        ["num", "Linsendezentrierung x (mm)", "lens.dx"],
        ["num", "Linsendezentrierung y (mm)", "lens.dy"],
        ["num", "Linsendicke phak (mm, 0 = Modell)", "lens.thickMm"],
        ["num", "Linsenindex-Korrektur Δn (Kalibrierung)", "lens.nOffset"],
        ["sec", "Katarakt (phake Linse)"],
        ["chk", "Linsentrübung simulieren", "lens.cataract.enable"],
        ["num", "Kernstreuung (0–1)", "lens.cataract.nuclear"],
        ["num", "Kernfärbung / Brunescence (0–1)", "lens.cataract.brunescence"],
        ["num", "Rindenspeichen (0–1)", "lens.cataract.cortical"],
        ["num", "hintere subkapsulär (0–1)", "lens.cataract.psc"],
        ["num", "Zufallssaat", "lens.cataract.seed"],
        ["sec", "IOL im Kapselsack", "lens.type=iol"],
        ["note", "Wirkt nur bei Linsenstatus „pseudophak – IOL im Kapselsack“ (Abschnitt Linse oben); dann steht „● aktiv“ hinter diesem Titel."],
        ["btn", "IOL einsetzen (Linsenstatus pseudophak)", "useIOL:"],
        ["btn", "IOL aus IOLCon-Datenbank wählen …", "openIOLCon:"],
        ["chk", "Stärke für Zielrefraktion berechnen", "lens.iol.autoPower"],
        ["num", "Zielrefraktion (dpt)", "lens.iol.targetD"],
        ["pop", "Bezug der Stärkenberechnung", "lens.iol.solveMode", [["", "paraxial (achsnahe Strahlen)"], ["zernike", "Wellenfront bei Pupille (unten)"]]],
        ["num", "Pupille für die Berechnung (mm)", "lens.iol.solvePupilMm", [1, 8]],
        ["btn", "IOL-Stärke berechnen →", "solveIOL:", "lens.iol.powerD"]
    ];
    lensRows = lensRows.concat(iolBlock("lens.iol.", true));
    lensRows = lensRows.concat([
        ["sub", "Details: Asphärik und Formelkonstanten (z. B. aus IOLCon)"],
        ["pop", "Asphärik", "lens.iol.saMode", [["", "Z(4,0) von Hand (Feld oben)"], ["sphere", "sphärisch"], ["neutral", "aberrationsneutral"], ["correcting", "SA-korrigierend"]]],
        ["num", "SA-Korrektur (µm, Hornhautebene 6 mm)", "lens.iol.saCorrUm", [0, 1]],
        ["chk", "Position aus Haigis-ELP (a0 + a1·VKT + a2·AL)", "lens.iol.haigisPos"],
        ["num", "SRK/T A-Konstante", "lens.iol.const.srkt"],
        ["num", "Haigis a0", "lens.iol.const.a0"],
        ["num", "Haigis a1", "lens.iol.const.a1"],
        ["num", "Haigis a2", "lens.iol.const.a2"],
        ["num", "Hoffer Q pACD", "lens.iol.const.hofferQ"],
        ["num", "Holladay 1 Surgeon Factor", "lens.iol.const.holladay1"],
        ["note", "Mit Konstanten stehen unter Kennzahlen die Stärken nach SRK/T, Haigis, Hoffer Q und Holladay 1 neben der raygetracten Stärke (präoperative Biometrie des Modells: AL, VKT der phaken Linse, K aus der Hornhautvorderfläche mit 1,3375)."],
        ["sec", "Add-on-IOL (Sulcus) / ICL"],
        ["chk", "Add-on-Linse einsetzen", "addon.enable"],
        ["pop", "Art", "addon.kind", [["sulcus", "Sulcus-Add-on (pseudophak)"], ["icl", "phake Hinterkammerlinse (ICL)"]]]
    ]);
    lensRows = lensRows.concat(iolBlock("addon.iol.", false));
    lensRows = lensRows.concat([
        ["sec", "Nachstar (Hinterkapsel)"],
        ["chk", "Nachstar", "pco.enable"],
        ["pop", "Typ", "pco.kind", [["fibrosis", "Fibrose"], ["pearls", "Elschnig-Perlen"]]],
        ["num", "Schweregrad (0–1)", "pco.severity"],
        ["num", "Korrelationslänge (µm)", "pco.corrUm"],
        ["num", "YAG-Kapsulotomie Ø (mm, 0 = keine)", "pco.yagMm"]
    ]);
    tabs.push(["Linse/IOL", lensRows]);

    tabs.push(["Korrektur", [
        ["sec", "Brille"],
        ["chk", "Brille tragen", "spectacles.enable"],
        ["num", "Sphäre (dpt)", "spectacles.sph"],
        ["num", "Zylinder (dpt)", "spectacles.cyl"],
        ["num", "Achse (°)", "spectacles.axis"],
        ["num", "Hornhautscheitelabstand (mm)", "spectacles.vertexMm"],
        ["num", "Brechungsindex n", "spectacles.n"],
        ["num", "Abbe-Zahl", "spectacles.v"],
        ["num", "Mittendicke (mm)", "spectacles.thickMm"],
        ["num", "Rückflächenbrechwert (dpt)", "spectacles.baseD"],
        ["num", "Dezentrierung x (mm)", "spectacles.dx"],
        ["num", "Dezentrierung y (mm)", "spectacles.dy"],
        ["btn", "Berechnete Refraktion als Brille übernehmen", "adoptRefraction:"],
        ["sec", "Kontaktlinse"],
        ["chk", "Kontaktlinse tragen", "contact.enable"],
        ["pop", "Typ", "contact.type", [["soft", "weich"], ["rgp", "formstabil (RGP)"], ["scleral", "Sklerallinse"]]],
        ["num", "Sphäre (dpt)", "contact.sph"],
        ["num", "Zylinder (dpt)", "contact.cyl"],
        ["num", "Achse (°)", "contact.axis"],
        ["num", "Basiskurve (mm, formstabil)", "contact.baseCurveMm"],
        ["num", "Scheitelabstand / Vault (µm)", "contact.clearanceUm"],
        ["num", "Mittendicke (µm)", "contact.thickUm"],
        ["num", "Brechungsindex n", "contact.n"],
        ["num", "Durchmesser (mm)", "contact.diamMm"],
        ["btn", "Überrefraktion in die Kontaktlinse übernehmen", "adoptRefractionCL:"],
        ["note", "Formstabile Linsen erhalten das sphärische Äquivalent (die Tränenlinse gleicht den Hornhautastigmatismus aus), weiche Linsen Sphäre und Zylinder; Umrechnung von der Brillen- auf die Hornhautebene."]
    ]]);

    tabs.push(["Bild", [
        ["sec", "Sehzeichen / Bild"],
        ["pop", "Quelle", "image.source", [["landolt", "Landolt-Ringe (Visusreihe)"], ["night", "Nachtszene (Scheinwerfer)"], ["upload", "eigenes Bild"]]],
        ["file", "Bilddatei", "image.dataUrl", "image/*", "dataurl"],
        ["num", "Bildbreite (Bogenminuten)", "image.widthArcmin"],
        ["list", "Visusstufen (dezimal, ; getrennt)", "image.rows"],
        ["num", "Kontrast (0–1)", "image.contrast"],
        ["num", "Zufallssaat Orientierung", "image.seed"],
        ["sec", "Streulicht / Blendung"],
        ["chk", "Weitwinkel-Streulicht (Halos, Blendung)", "sim.glare.enable"],
        ["num", "Alter (Jahre)", "sim.glare.ageY", [5, 100]],
        ["pop", "Irispigmentierung", "sim.glare.pigment", [[0, "dunkel (p = 0)"], [0.5, "braun (p = 0,5)"], [1, "blau/grün (p = 1)"]]],
        ["note", "Physiologisches Streulicht nach der allgemeinen CIE-Blendungsgleichung (Alter, Pigmentierung) ab 1°, dazu das Streulicht der Befunde (Katarakt, Nachstar, Ödem, Guttae …). Kennzahl log(s) bei 7° wie beim C-Quant. Am deutlichsten mit der Nachtszene (Standard 20° breit, Bildbreite ≥ 300′ übernimmt die eingegebene) und weiter Pupille, z. B. 6 mm."],
        ["sec", "Darstellung"],
        ["chk", "wie auf der Netzhaut (um 180° gedreht)", "sim.retinal"],
        ["chk", "Bildgröße wie auf der Netzhaut (Brille/KL vergleichen)", "sim.retinaSize"],
        ["chk", "Foveola/Fovea einzeichnen", "sim.showFovea"],
        ["chk", "Helligkeit normieren", "sim.normalize"],
        ["sec", "Numerik"],
        ["pop", "Spektrum", "sim.spectral", [["luminance", "polychromatisch (Luminanz)"], ["rgb", "polychromatisch RGB (Farbsäume)"], ["mono", "monochromatisch"]]],
        ["num", "Wellenlänge mono (nm)", "sim.monoNm"],
        ["num", "Abtastung (Bogenminuten/Pixel)", "sim.sampleArcmin"],
        ["pop", "PSF-Raster N", "sim.gridN", [[256, "256"], [512, "512"], [1024, "1024"], [2048, "2048"]]],
        ["num", "Strahlraster (Strahlen über Pupille)", "sim.coarseN"],
        ["chk", "Stiles-Crawford-Effekt", "sim.stilesCrawford"],
        ["chk", "Prisma zeigen (ohne Fixationsausgleich)", "sim.keepTilt"],
        ["note", "Größere PSF-Raster erlauben stärkere Unschärfe und feinere Streustrukturen (Guttae, Nachstar), rechnen aber länger."]
    ]]);
    return tabs;
}
