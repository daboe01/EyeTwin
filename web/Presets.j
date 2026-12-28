/*
 * Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
 * Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.
 */

/*
 * Presets.j – klinische Beispielfälle (verändern eine frische Standardkonfiguration).
 */

function AZPresets()
{
    return [
        ["Gesundes Auge (Standard)", function(c) { }],
        ["Myopie −3 dpt, unkorrigiert", function(c) { c.eye.axialLength = 25.05; c.sim.retinaSize = true; }],
        ["Myopie −3 dpt mit Brille", function(c) { c.eye.axialLength = 25.05; c.sim.retinaSize = true; c.spectacles.enable = true; c.spectacles.sph = -3.0; }],
        ["Myopie −3 dpt mit weicher KL", function(c) { c.eye.axialLength = 25.05; c.sim.retinaSize = true; c.contact.enable = true; c.contact.type = "soft"; c.contact.sph = -2.9; }],
        ["Hohe Myopie −10 dpt mit Brille", function(c) { c.eye.axialLength = 27.55; c.sim.retinaSize = true; c.spectacles.enable = true; c.spectacles.sph = -10.0; }],
        ["Hohe Myopie −10 dpt mit weicher KL", function(c) { c.eye.axialLength = 27.55; c.sim.retinaSize = true; c.contact.enable = true; c.contact.type = "soft"; c.contact.sph = -9.0; }],
        ["Astigmatismus nach der Regel 2 dpt", function(c) { c.cornea.antRSteep = 7.42; c.cornea.antAxis = 180; }],
        ["Keratokonus, unkorrigiert", function(c) { c.cornea.keratoconus.enable = true; c.view.pupilMm = 5; }],
        ["Keratokonus mit Brille", function(c) { c.cornea.keratoconus.enable = true; c.view.pupilMm = 5; c.spectacles.enable = true; c.spectacles.sph = -1.5; }],
        ["Keratokonus mit formstabiler KL", function(c) { c.cornea.keratoconus.enable = true; c.view.pupilMm = 5; c.contact.enable = true; c.contact.type = "rgp"; c.contact.baseCurveMm = 7.3; c.contact.sph = -3.0; }],
        ["Keratokonus mit weicher KL", function(c) { c.cornea.keratoconus.enable = true; c.view.pupilMm = 5; c.contact.enable = true; c.contact.type = "soft"; c.contact.sph = -2.0; c.contact.thickUm = 100; c.contact.n = 1.43; }],
        ["Keratokonus vor CAIRS (Kmax 57 dpt)", function(c) { c.cornea.cctUm = 482; c.cornea.antRFlat = 7.42; c.cornea.antRSteep = 6.70; c.cornea.keratoconus.enable = true; c.cornea.keratoconus.kmaxD = 59; c.cornea.keratoconus.minPachyUm = 437; c.cornea.keratoconus.x = 0; c.cornea.keratoconus.y = -1.1; c.view.pupilMm = 4; }],
        ["Keratokonus nach CAIRS (Kmax 52 dpt)", function(c) { c.cornea.cctUm = 482; c.cornea.antRFlat = 7.42; c.cornea.antRSteep = 6.70; c.cornea.keratoconus.enable = true; c.cornea.keratoconus.kmaxD = 59; c.cornea.keratoconus.minPachyUm = 437; c.cornea.keratoconus.x = 0; c.cornea.keratoconus.y = -1.1; c.view.pupilMm = 4; c.cornea.cairs.enable = true; }],
        ["Trockenes Auge (Oxford III, 6 s nach Lidschlag)", function(c) { var s = c.cornea.sicca; s.enable = true; s.oxford = 3; s.tbutS = 5; s.blinkS = 6; s.blink = 1; c.view.pupilMm = 5; }],
        ["Fuchs-Dystrophie Stadium 5 (Guttae + Ödem)", function(c) { c.cornea.fuchs.enable = true; c.cornea.fuchs.grade = 5; c.view.pupilMm = 4; c.sim.gridN = 1024; }],
        ["Fuchs Stadium 5 nach DMEK", function(c) { c.cornea.fuchs.enable = true; c.cornea.fuchs.grade = 5; c.keratoplasty.dmek.enable = true; c.view.pupilMm = 4; c.sim.gridN = 1024; }],
        ["Map-Dot-Fingerprint-Dystrophie (mäßig, zentral)", function(c) { c.cornea.ebmd.enable = true; c.cornea.ebmd.grade = 2; c.cornea.ebmd.central = true; c.view.pupilMm = 4; }],
        ["Nach LASIK −6 dpt", function(c) { var r = c.cornea.refractive; r.enable = true; r.type = "lasik"; r.sphD = -6; c.view.pupilMm = 4; }],
        ["Nach LASIK −6 dpt mit Makrostriae", function(c) { var r = c.cornea.refractive; r.enable = true; r.type = "lasik"; r.sphD = -6; r.striae = "macro"; r.striaeAxisDeg = 30; c.view.pupilMm = 4; }],
        ["Nach PRK −6 dpt mit Haze Grad 2", function(c) { var r = c.cornea.refractive; r.enable = true; r.type = "prk"; r.sphD = -6; r.hazeGrade = 2; c.view.pupilMm = 4; }],
        ["DMEK mit Transplantatfalten", function(c) { c.keratoplasty.dmek.enable = true; c.keratoplasty.dmek.folds.enable = true; c.keratoplasty.dmek.folds.ampUm = 6; c.view.pupilMm = 4; }],
        ["DSAEK (Hyperopieshift)", function(c) { c.keratoplasty.dsaek.enable = true; c.view.pupilMm = 4; }],
        ["PKP mit hohem Astigmatismus", function(c) { c.keratoplasty.pk.enable = true; c.view.pupilMm = 4; }],
        ["Kernkatarakt (mittel, RGB)", function(c) { c.lens.cataract.enable = true; c.lens.cataract.nuclear = 0.6; c.lens.cataract.brunescence = 0.6; c.sim.spectral = "rgb"; c.sim.gridN = 1024; }],
        ["Hintere Schalentrübung (PSC), Pupille 3 mm", function(c) { c.lens.cataract.enable = true; c.lens.cataract.nuclear = 0.1; c.lens.cataract.brunescence = 0.1; c.lens.cataract.psc = 0.7; c.view.pupilMm = 3; c.sim.gridN = 1024; }],
        ["Rindenkatarakt (Speichen), Pupille 6 mm", function(c) { c.lens.cataract.enable = true; c.lens.cataract.nuclear = 0.1; c.lens.cataract.brunescence = 0.1; c.lens.cataract.cortical = 0.8; c.view.pupilMm = 6; c.sim.gridN = 1024; }],
        ["Pseudophakie monofokal", function(c) { c.lens.type = "iol"; }],
        ["Pseudophakie torisch, korrekt ausgerichtet", function(c) { c.lens.type = "iol"; c.cornea.antRSteep = 7.42; c.cornea.antAxis = 180; c.lens.iol.cylD = 3.0; c.lens.iol.cylAxis = 90; }],
        ["Pseudophakie torisch, 15° verdreht", function(c) { c.lens.type = "iol"; c.cornea.antRSteep = 7.42; c.cornea.antAxis = 180; c.lens.iol.cylD = 3.0; c.lens.iol.cylAxis = 90; c.lens.iol.rotationDeg = 15; }],
        ["Trifokale IOL – Ferne", function(c) { c.lens.type = "iol"; c.lens.iol.design = "diff_trifocal"; c.lens.iol.addD = 3.5; c.view.pupilMm = 3.5; }],
        ["Trifokale IOL – Lesen 40 cm", function(c) { c.lens.type = "iol"; c.lens.iol.design = "diff_trifocal"; c.lens.iol.addD = 3.5; c.view.pupilMm = 3.0; c.view.objectDistM = 0.4; }],
        ["Bifokale IOL bei großer Pupille (Halos)", function(c) { c.lens.type = "iol"; c.lens.iol.design = "diff_bifocal"; c.lens.iol.addD = 4.0; c.view.pupilMm = 6.0; c.sim.gridN = 1024; }],
        ["EDOF-IOL (sphärische Aberration)", function(c) { c.lens.type = "iol"; c.lens.iol.design = "edof_sa"; c.view.pupilMm = 3.5; }],
        ["Pseudophakie + trifokales Add-on", function(c) { c.lens.type = "iol"; c.addon.enable = true; c.addon.iol.design = "diff_trifocal"; c.addon.iol.addD = 3.5; c.view.pupilMm = 3.5; }],
        ["Phake ICL bei Myopie −8 dpt", function(c) { c.eye.axialLength = 26.75; c.addon.enable = true; c.addon.kind = "icl"; c.addon.iol.powerD = -8.5; c.addon.iol.n = 1.45; }],
        ["Nachstar (Fibrose)", function(c) { c.lens.type = "iol"; c.pco.enable = true; c.pco.severity = 0.6; c.sim.gridN = 1024; }],
        ["Nachstar nach YAG-Kapsulotomie", function(c) { c.lens.type = "iol"; c.pco.enable = true; c.pco.severity = 0.6; c.pco.yagMm = 3.5; c.sim.gridN = 1024; }],
        ["Lesen 40 cm, phak, 45 Jahre (1,5 dpt Akk.)", function(c) { c.view.objectDistM = 0.4; c.view.accommodationD = 1.5; }],
        ["DSAEK mit Interface-Trübung", function(c) { c.keratoplasty.dsaek.enable = true; c.view.pupilMm = 4; var d = c.keratoplasty.dsaek; d.scatterFine = 0.15; d.scatterCoarse = 0.15; d.ifIrregUm = 4; d.postIrregUm = 1.5; d.hostHazeS = 0.15; }]
    ];
}
