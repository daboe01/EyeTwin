/*
 * FormSpec.j – deklarative Beschreibung der Parameterformulare.
 * Typen: sec (Abschnitt), num (Zahl), chk (Checkbox), pop (Auswahl), list (Zahlenliste),
 *        file (Datei → Konfigurationsfeld), btn (Aktion), note (Hinweistext)
 */

var YESNO = null;

function AZFormTabs()
{
    var kinds = [["elevation_bfs", "Höhe rel. BFS (Pentacam)"], ["elevation_abs", "absolute Pfeilhöhe"], ["thickness", "Dicke"]],
        units = [["um", "µm"], ["mm", "mm"]];

    function mapBlock(key, title, defKind)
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

    var designs = [["monofocal", "monofokal"], ["diff_bifocal", "diffraktiv bifokal"], ["diff_trifocal", "diffraktiv trifokal"],
                   ["edof_diff", "EDOF diffraktiv (Echelette)"], ["edof_sa", "EDOF refraktiv (sphär. Aberration)"],
                   ["refr_zonal", "refraktiv zonal (Ringe)"], ["refr_sector", "refraktiv segmental (Sektor)"]];

    function iolBlock(p, full)
    {
        var rows = [
            ["num", "Brechkraft (dpt)", p + "powerD"],
            ["pop", "Design", p + "design", designs],
            ["num", "Addition IOL-Ebene (dpt)", p + "addD"],
            ["num", "Zylinder IOL-Ebene (dpt)", p + "cylD"],
            ["num", "Zylinderachse / Markierung (°)", p + "cylAxis"],
            ["num", "Brechungsindex n", p + "n"],
            ["num", "Abbe-Zahl", p + "v"],
            ["num", "Vorderscheitel ab HH-Scheitel (mm)", p + "positionMm"],
            ["num", "Mittendicke (mm, 0 = auto)", p + "thickMm"],
            ["num", "Optik-Ø (mm)", p + "opticMm"],
            ["num", "Dezentrierung x (mm)", p + "dx"],
            ["num", "Dezentrierung y (mm)", p + "dy"],
            ["num", "Stufenhöhe / Modulation (λ)", p + "stepFrac"]
        ];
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
        ["sec", "Befunde und Messdaten"],
        ["btn", "Hornhaut-Editor öffnen (Befunde zeichnen) …", "openCorneaEditor:"],
        ["btn", "Hornhaut-OCT-Schnitte importieren …", "openCorneaOCT:"],

        ["sec", "Trockenes Auge (Sicca)"],
        ["chk", "aktiv", "cornea.sicca.enable"],
        ["pop", "Epitheldefekte (Oxford-Schema)", "cornea.sicca.oxford", [[0, "0 – keine"], [1, "I – minimal"], [2, "II – leicht"], [3, "III – mäßig"], [4, "IV – deutlich"], [5, "V – schwer, Zentrum betroffen"]]],
        ["num", "Tränenfilm-Aufrisszeit (s, 0 = stabil)", "cornea.sicca.tbutS"],
        ["num", "Zeit seit Lidschlag (s)", "cornea.sicca.blinkS"],
        ["note", "Oxford-Grad = Epitheldefekte (Grad I–IV mit Aussparung des Zentrums, V zentral konfluent). Unabhängig davon reißt der Tränenfilm nach der Aufrisszeit auf und wird mit jeder Sekunde unregelmäßiger."],

        ["sec", "Keratokonus"],
        ["chk", "aktiv", "cornea.keratoconus.enable"],
        ["pop", "Stadium (Amsler-Krumeich)", "cornea.keratoconus.stage", [[0, "manuell (Detailwerte)"], [1, "1 – Kmax ≈ 48 dpt"], [2, "2 – Kmax ≈ 52 dpt, ≥ 400 µm"], [3, "3 – Kmax ≈ 54,5 dpt, 300–400 µm"], [4, "4 – Kmax ≈ 57 dpt, ≈ 300 µm"]]],
        ["num", "Kmax (dpt, 0 = aus Stadium)", "cornea.keratoconus.kmaxD"],
        ["num", "dünnste Pachymetrie (µm, 0 = aus Kmax)", "cornea.keratoconus.minPachyUm"],
        ["num", "Konus x (mm, + = rechts)", "cornea.keratoconus.x"],
        ["num", "Konus y (mm, + = oben)", "cornea.keratoconus.y"],
        ["num", "Konusbreite σ (mm)", "cornea.keratoconus.sigmaMm"],
        ["num", "Epithel-Kompensation (%)", "cornea.keratoconus.epiCompPct"],
        ["note", "Kopplung: Kmax bestimmt die Vorwölbung, die Ausdünnung am Apex folgt aus Kmax (oder der eingegebenen Pachymetrie) und hebt die Rückfläche an."],

        ["sec", "Fuchs-Endotheldystrophie"],
        ["chk", "aktiv", "cornea.fuchs.enable"],
        ["pop", "Stadium (mod. Krachmer)", "cornea.fuchs.grade", [[0, "0 – keine Guttae"], [1, "1 – 1–12 zentrale Guttae"], [2, "2 – > 12, nicht konfluent"], [3, "3 – konfluent Ø 1–2 mm"], [4, "4 – konfluent Ø 2–5 mm"], [5, "5 – konfluent Ø > 5 mm"], [6, "6 – wie 5 + Ödem"]]],
        ["num", "gemessene Pachymetrie (µm, 0 = aus Stadium)", "cornea.fuchs.measuredCctUm"],
        ["note", "Kopplung: Das Stadium setzt Guttae und Dickenzunahme; eine gemessene Pachymetrie bestimmt stattdessen Ödem, Stromatrübung und Bullae."],

        ["sec", "Map-Dot-Fingerprint-Dystrophie (EBMD)"],
        ["chk", "aktiv", "cornea.ebmd.enable"],
        ["pop", "Ausprägung", "cornea.ebmd.grade", [[1, "1 – leicht"], [2, "2 – mäßig"], [3, "3 – schwer"]]],
        ["chk", "Zentrum betroffen", "cornea.ebmd.central"],
        ["num", "Zustand / Tag (0, 1, 2 …)", "cornea.ebmd.state"],
        ["num", "Zufallssaat (Lage der Areale)", "cornea.ebmd.seed"],
        ["note", "Fleckige Areale mit unregelmäßiger Epitheloberfläche (Maps), intraepithelialen Mikrozysten (Dots) und gekrümmten Leisten (Fingerprints). „Zustand“ ändert die Form der locker haftenden Epitheloberfläche bei gleicher Lage der Areale – so lassen sich schwankende Refraktion und Sehschärfe zeigen."],

        ["sec", "Descemetfalten"],
        ["chk", "aktiv", "cornea.folds.enable"],
        ["num", "Amplitude (µm)", "cornea.folds.ampUm"],
        ["num", "Periode (µm)", "cornea.folds.periodUm"],
        ["num", "Faltenrichtung (°)", "cornea.folds.axisDeg"],
        ["num", "Bereich Radius (mm)", "cornea.folds.radiusMm"],
        ["num", "Zentrum x (mm, 0 = optische Achse)", "cornea.folds.x"],
        ["num", "Zentrum y (mm, 0 = optische Achse)", "cornea.folds.y"],

        ["sec", "Narben, Infiltrate, Ödem"],
        ["note", "Narben, Infiltrate, Leukome und Bandkeratopathie werden im Hornhaut-Editor eingezeichnet (Vorlagen)."],
        ["chk", "diffuse Stromatrübung (Haze/Ödem)", "cornea.haze.enable"],
        ["num", "OPD-RMS (µm)", "cornea.haze.rmsUm"],
        ["num", "Korrelationslänge (µm)", "cornea.haze.corrUm"],
        ["num", "Bereich Radius (mm)", "cornea.haze.radiusMm"],
        ["num", "Amplitudentransmission", "cornea.haze.trans"],

        ["sec", "Grundgeometrie: Vorderfläche (Tränenfilm)"],
        ["num", "Radius flach (mm)", "cornea.antRFlat"],
        ["num", "Radius steil (mm)", "cornea.antRSteep"],
        ["num", "Achse flacher Meridian (°)", "cornea.antAxis"],
        ["num", "Asphärizität Q", "cornea.antQ"],
        ["sec", "Grundgeometrie: Rückfläche"],
        ["num", "Radius flach (mm)", "cornea.postRFlat"],
        ["num", "Radius steil (mm)", "cornea.postRSteep"],
        ["num", "Achse flacher Meridian (°)", "cornea.postAxis"],
        ["num", "Asphärizität Q", "cornea.postQ"],
        ["sec", "Grundgeometrie: Schichtdicken (gesund)"],
        ["num", "Tränenfilm (µm)", "cornea.tearUm"],
        ["num", "Epithel (µm)", "cornea.epiUm"],
        ["num", "Pachymetrie zentral (µm)", "cornea.cctUm"],
        ["num", "Descemet (µm)", "cornea.dmUm"],
        ["num", "Endothel (µm)", "cornea.endoUm"]
    ];
    corneaRows = corneaRows.concat(mapBlock("anterior", "Topographie: Karte Vorderfläche"));
    corneaRows.push(["btn", "Beispielkarte (Keratokonus) laden", "loadSampleMap:"]);
    corneaRows = corneaRows.concat(mapBlock("posterior", "Topographie: Karte Rückfläche"));
    corneaRows = corneaRows.concat(mapBlock("pachy", "Topographie: Pachymetriekarte (statt Rückfläche)"));
    corneaRows = corneaRows.concat(mapBlock("epi", "Topographie: Epitheldickenkarte"));
    corneaRows = corneaRows.concat([
        ["sec", "Detailparameter: Tränenfilm-Unregelmäßigkeit"],
        ["chk", "aktiv (manuell)", "cornea.tearBreakup.enable"],
        ["num", "Dicken-RMS (µm)", "cornea.tearBreakup.rmsUm"],
        ["num", "Korrelationslänge (µm)", "cornea.tearBreakup.corrUm"],
        ["num", "Bereich Radius (mm)", "cornea.tearBreakup.radiusMm"],
        ["sec", "Detailparameter: Keratokonus (bei Stadium „manuell“)"],
        ["num", "Vorwölbung Stroma (µm)", "cornea.keratoconus.antUm"],
        ["num", "Vorwölbung Rückfläche (µm)", "cornea.keratoconus.postUm"],
        ["num", "Breite Rückfläche σ (mm, 0 = wie vorn)", "cornea.keratoconus.postSigmaMm"],
        ["sec", "Detailparameter: Cornea guttata (ohne Fuchs-Stadium)"],
        ["chk", "aktiv (manuell)", "cornea.guttae.enable"],
        ["num", "Dichte (1/mm²)", "cornea.guttae.density"],
        ["num", "Durchmesser (µm)", "cornea.guttae.diamUm"],
        ["num", "Höhe (µm)", "cornea.guttae.heightUm"],
        ["num", "Bereich Radius (mm)", "cornea.guttae.radiusMm"],
        ["num", "Zentrale Häufung (0–1)", "cornea.guttae.central"],
        ["sec", "Detailparameter: Brechungsindizes"],
        ["num", "Tränenfilm", "cornea.nTear"],
        ["num", "Epithel", "cornea.nEpi"],
        ["num", "Stroma", "cornea.nStroma"],
        ["num", "Descemet", "cornea.nDM"],
        ["num", "Endothel", "cornea.nEndo"],
        ["num", "Abbe-Zahl Hornhaut", "cornea.vCornea"]
    ]);
    tabs.push(["Hornhaut", corneaRows]);

    tabs.push(["KPL", [
        ["sec", "Verfahren"],
        ["pop", "Keratoplastik", "keratoplasty.type", [["none", "keine"], ["pk", "perforierend (PKP)"], ["dsaek", "DSAEK"], ["dmek", "DMEK"]]],
        ["sec", "PKP-Transplantat"],
        ["num", "Durchmesser (mm)", "keratoplasty.pk.diamMm"],
        ["num", "Vorderfläche Radius flach (mm)", "keratoplasty.pk.antRFlat"],
        ["num", "Vorderfläche Radius steil (mm)", "keratoplasty.pk.antRSteep"],
        ["num", "Achse flacher Meridian (°)", "keratoplasty.pk.antAxis"],
        ["num", "Asphärizität Q", "keratoplasty.pk.antQ"],
        ["num", "Rückfläche Radius (mm)", "keratoplasty.pk.postR"],
        ["num", "Dezentrierung x (mm)", "keratoplasty.pk.dx"],
        ["num", "Dezentrierung y (mm)", "keratoplasty.pk.dy"],
        ["num", "Stufe am Rand (µm)", "keratoplasty.pk.stepUm"],
        ["num", "Narbenbreite (mm)", "keratoplasty.pk.scarMm"],
        ["num", "Narbentrübung OPD-RMS (µm)", "keratoplasty.pk.scarHaze"],
        ["sec", "DSAEK-Lentikel"],
        ["num", "Durchmesser (mm)", "keratoplasty.dsaek.diamMm"],
        ["num", "Dicke zentral (µm)", "keratoplasty.dsaek.centerUm"],
        ["num", "Dicke am Rand (µm)", "keratoplasty.dsaek.edgeUm"],
        ["num", "Interface-Trübung OPD-RMS (µm)", "keratoplasty.dsaek.hazeRmsUm"],
        ["num", "Interface Korrelationslänge (µm)", "keratoplasty.dsaek.hazeCorrUm"],
        ["num", "Dezentrierung x (mm)", "keratoplasty.dsaek.dx"],
        ["num", "Dezentrierung y (mm)", "keratoplasty.dsaek.dy"],
        ["sec", "DSAEK-Interface und Wirt"],
        ["num", "Interface-Streuung fein (S 0–1)", "keratoplasty.dsaek.scatterFine"],
        ["num", "Interface-Streuung grob (S 0–1)", "keratoplasty.dsaek.scatterCoarse"],
        ["num", "Interface-Welligkeit RMS (µm)", "keratoplasty.dsaek.ifIrregUm"],
        ["num", "Welligkeit Korrelationslänge (mm)", "keratoplasty.dsaek.ifIrregCorrMm"],
        ["num", "Δn Transplantat − Wirt", "keratoplasty.dsaek.ifDn"],
        ["num", "Lentikel-Rückfläche unregelm. RMS (µm)", "keratoplasty.dsaek.postIrregUm"],
        ["num", "Rückfläche Korrelationslänge (mm)", "keratoplasty.dsaek.postIrregCorrMm"],
        ["num", "Trübung vorderes Wirtsstroma (S 0–1)", "keratoplasty.dsaek.hostHazeS"],
        ["num", "Zufallssaat", "keratoplasty.dsaek.seed"],
        ["sec", "DMEK-Transplantat"],
        ["num", "Durchmesser (mm)", "keratoplasty.dmek.diamMm"],
        ["chk", "Transplantatfalten", "keratoplasty.dmek.folds.enable"],
        ["num", "Faltenamplitude (µm)", "keratoplasty.dmek.folds.ampUm"],
        ["num", "Faltenperiode (µm)", "keratoplasty.dmek.folds.periodUm"],
        ["num", "Faltenrichtung (°)", "keratoplasty.dmek.folds.axisDeg"],
        ["num", "Faltenbereich Radius (mm)", "keratoplasty.dmek.folds.radiusMm"],
        ["num", "Faltenzentrum x (mm)", "keratoplasty.dmek.folds.x"],
        ["num", "Faltenzentrum y (mm)", "keratoplasty.dmek.folds.y"],
        ["note", "Guttae werden im Transplantatbereich automatisch entfernt."]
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
        ["sec", "IOL im Kapselsack"],
        ["chk", "Stärke für Zielrefraktion berechnen", "lens.iol.autoPower"],
        ["num", "Zielrefraktion (dpt)", "lens.iol.targetD"],
        ["btn", "IOL-Stärke jetzt berechnen", "solveIOL:"]
    ];
    lensRows = lensRows.concat(iolBlock("lens.iol.", true));
    lensRows = lensRows.concat([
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
        ["pop", "Quelle", "image.source", [["landolt", "Landolt-Ringe (Visusreihe)"], ["upload", "eigenes Bild"]]],
        ["file", "Bilddatei", "image.dataUrl", "image/*", "dataurl"],
        ["num", "Bildbreite (Bogenminuten)", "image.widthArcmin"],
        ["list", "Visusstufen (dezimal, ; getrennt)", "image.rows"],
        ["num", "Kontrast (0–1)", "image.contrast"],
        ["num", "Zufallssaat Orientierung", "image.seed"],
        ["sec", "Darstellung"],
        ["chk", "wie auf der Netzhaut (um 180° gedreht)", "sim.retinal"],
        ["chk", "Foveola/Fovea einzeichnen", "sim.showFovea"],
        ["chk", "Helligkeit normieren", "sim.normalize"],
        ["sec", "Numerik"],
        ["pop", "Spektrum", "sim.spectral", [["luminance", "polychromatisch, Luminanz (Standard)"], ["rgb", "polychromatisch RGB (chromat. Aberration sichtbar)"], ["mono", "monochromatisch"]]],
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
