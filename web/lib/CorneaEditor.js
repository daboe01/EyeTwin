/*
 * CorneaEditor.js – grafischer Editor für Hornhautbefunde.
 *
 * Gezeichnet wird in der Aufsicht (Blick des Untersuchers, x nach rechts, y nach oben) auf Karten,
 * die je zu einer Schicht (Oberfläche, Epithel, Bowman/Stroma, Rückfläche) und einer Größe
 * (Höhe, Dicke, Streuung, Absorption, Δ Weglänge, Punkte) gehören. Alle Striche werden als Vektoren
 * gespeichert und für die Simulation auf ein Raster von 600 × 600 Punkten (±6 mm, 20 µm) gerechnet.
 */
(function () {
    var N = 600, EXT = 6.0, STEP = 2 * EXT / N, PX = N / (2 * EXT); // 50 px/mm

    var LAYERS = [
        ["surface", "Oberfläche (Luft/Tränenfilm)"],
        ["epi", "Epithel"],
        ["stroma", "Bowman/Stroma"],
        ["back", "Rückfläche (Descemet/Endothel)"]
    ];
    var KINDS = [
        ["height", "Höhe (µm, + = nach vorn)", "µm"],
        ["thickness", "Dicke (µm, + = dicker)", "µm"],
        ["scatter", "Streuung (Anteil 0–1)", ""],
        ["absorption", "Absorption (Anteil 0–1)", ""],
        ["opd", "Δ optischer Weg (µm)", "µm"],
        ["points", "Punkte (Guttae, Bullae, Zysten)", "µm"]
    ];
    var TOOLS = [
        ["brush", "Pinsel"],
        ["line", "Linie (Falte, Stria)"],
        ["circle", "Kreis/Scheibe"],
        ["gauss", "Gauß-Hügel"],
        ["spray", "Streuer (Punkte)"],
        ["erase", "Radierer"]
    ];
    var ADDITIVE = { height: 1, thickness: 1, opd: 1 };

    // Vorlagen: typische Befunde als voreingestellte Werkzeuge (Startwerte, nicht kalibriert)
    var PRESETS = [
        ["Descemetfalte", { layer: "back", kind: "height", tool: "line", value: 4, width: 60, soft: true }],
        ["LASIK-Flap-Stria", { layer: "surface", kind: "height", tool: "line", value: 2, width: 80, soft: true }],
        ["Narbe (z. B. nach Ulkus)", { layer: "stroma", kind: "scatter", tool: "circle", value: 0.7, width: 300, soft: true, corrUm: 15 }],
        ["Leukom (dichte Narbe)", { layer: "stroma", kind: "scatter", tool: "circle", value: 0.997, width: 300, soft: true, corrUm: 15,
            also: [{ layer: "stroma", kind: "absorption", value: 0.6 }, { layer: "surface", kind: "height", value: -10 }] }],
        ["Narbe: Abflachung der Oberfläche", { layer: "surface", kind: "height", tool: "gauss", value: -15, width: 0, soft: true }],
        ["Haze nach PRK", { layer: "stroma", kind: "scatter", tool: "gauss", value: 0.3, width: 0, soft: true, corrUm: 15 }],
        ["Infiltrat (dicht)", { layer: "stroma", kind: "scatter", tool: "circle", value: 0.99, width: 300, soft: true, corrUm: 15,
            also: [{ layer: "stroma", kind: "absorption", value: 0.5 }, { layer: "stroma", kind: "thickness", value: 60 }] }],
        ["Stromaödem (Dicke)", { layer: "stroma", kind: "thickness", tool: "gauss", value: 80, width: 0, soft: true }],
        ["Stromaödem (Trübung)", { layer: "stroma", kind: "scatter", tool: "gauss", value: 0.25, width: 0, soft: true, corrUm: 20 }],
        ["Epitheliale Bullae", { layer: "surface", kind: "points", tool: "spray", value: 0, width: 1500, density: 25, pdiam: 100, pheight: 10 }],
        ["Epitheliale Mikrozysten", { layer: "epi", kind: "points", tool: "spray", value: 0, width: 1500, density: 150, pdiam: 20, pheight: 5 }],
        ["Guttae (Fuchs)", { layer: "back", kind: "points", tool: "spray", value: 0, width: 2000, density: 600, pdiam: 20, pheight: -5 }],
        ["Bandkeratopathie", { layer: "stroma", kind: "scatter", tool: "brush", value: 0.9, width: 1500, soft: true, corrUm: 20,
            also: [{ layer: "stroma", kind: "absorption", value: 0.5 }] }],
        ["Salzmann-Knötchen", { layer: "surface", kind: "height", tool: "gauss", value: 40, width: 0, soft: true }],
        ["Ektasie (Oberfläche)", { layer: "surface", kind: "height", tool: "gauss", value: 40, width: 0, soft: true }],
        ["Ektasie (Rückfläche)", { layer: "back", kind: "height", tool: "gauss", value: 60, width: 0, soft: true }],
        ["Epithelverdickung", { layer: "epi", kind: "thickness", tool: "gauss", value: 20, width: 0, soft: true }],
        ["CXL-Demarkationslinie", { layer: "stroma", kind: "scatter", tool: "circle", value: 0.15, width: 500, soft: true, corrUm: 25 }],
        ["Tränenfilm-Aufriss (Fleck)", { layer: "surface", kind: "thickness", tool: "gauss", value: -2, width: 0, soft: true }]
    ];

    function rng(seed) { var s = seed >>> 0 || 1; return function () { s ^= s << 13; s ^= s >>> 17; s ^= s << 5; return (s >>> 0) / 4294967296; }; }

    function distSeg(px, py, ax, ay, bx, by) {
        var dx = bx - ax, dy = by - ay, l2 = dx * dx + dy * dy, t = 0;
        if (l2 > 0) t = Math.max(0, Math.min(1, ((px - ax) * dx + (py - ay) * dy) / l2));
        var qx = ax + t * dx - px, qy = ay + t * dy - py;
        return Math.sqrt(qx * qx + qy * qy);
    }

    function smoothstep(e0, e1, x) { if (x <= e0) return 0; if (x >= e1) return 1; var t = (x - e0) / (e1 - e0); return t * t * (3 - 2 * t); }

    function Editor(canvas) {
        this.canvas = canvas;
        this.ctx = canvas.getContext("2d");
        this.strokes = [];
        this.nextId = 1;
        this.tool = { layer: "back", kind: "height", tool: "line", value: 4, width: 60, soft: true, density: 400, pdiam: 20, pheight: -5, corrUm: 20 };
        this.rasters = {};
        this.points = {};
        this.corr = {};
        this.cur = null;
        this.bg = null;            // {img, dataUrl, a (mm/px), pcx, pcy, opacity}
        this.calib = null;         // {mode, pts}
        this.pupilMm = 4;
        this.wtw = 11.8;
        this.showAll = false;
        this.onStatus = null;
        this.onChange = null;
        this.overlay = document.createElement("canvas");
        this.overlay.width = N; this.overlay.height = N;
        this.render();
    }

    Editor.LAYERS = LAYERS; Editor.KINDS = KINDS; Editor.TOOLS = TOOLS; Editor.PRESETS = PRESETS;
    Editor.N = N; Editor.EXT = EXT; Editor.STEP = STEP;

    Editor.prototype.toMM = function (cx, cy) { return [(cx - N / 2) / PX, (N / 2 - cy) / PX]; };
    Editor.prototype.toPX = function (x, y) { return [N / 2 + x * PX, N / 2 - y * PX]; };

    Editor.prototype.key = function (layer, kind) { return layer + "|" + kind; };
    Editor.prototype.raster = function (k) {
        if (!this.rasters[k]) this.rasters[k] = new Float32Array(N * N);
        return this.rasters[k];
    };

    Editor.prototype.setTool = function (t) { for (var k in t) this.tool[k] = t[k]; this.render(); };

    // --- Rasterisierung -----------------------------------------------------------
    Editor.prototype.applyStroke = function (s) {
        var k = this.key(s.layer, s.kind);
        if (s.tool === "grid") {
            var r = this.raster(k), g = s.grid;
            for (var i = 0; i < N * N; i++) {
                if (ADDITIVE[s.kind]) r[i] += g[i];
                else r[i] = 1 - (1 - r[i]) * (1 - Math.max(0, Math.min(1, g[i])));
            }
            return;
        }
        if (s.kind === "points" || s.tool === "spray") {
            var list = this.points[s.layer] || (this.points[s.layer] = []);
            if (s.tool === "erase") {
                var w = s.width / 2000;
                this.points[s.layer] = list.filter(function (p) {
                    for (var i = 0; i < s.pts.length; i++) {
                        var a = s.pts[i], b = s.pts[Math.min(i + 1, s.pts.length - 1)];
                        if (distSeg(p.x, p.y, a[0], a[1], b[0], b[1]) < w) return false;
                    }
                    return true;
                });
                return;
            }
            if (s.gen) for (var j = 0; j < s.gen.length; j++) list.push(s.gen[j]);
            return;
        }
        var fp = this.footprint(s), r = this.raster(k), v = s.value, add = ADDITIVE[s.kind];
        if (s.kind === "scatter") this.corr[s.layer] = Math.max(this.corr[s.layer] || 0, s.corrUm || 20);
        for (var idx in fp.map) {
            var f = fp.map[idx];
            if (s.tool === "erase") r[idx] *= (1 - f);
            else if (add) r[idx] += v * f;
            else r[idx] = 1 - (1 - r[idx]) * (1 - Math.max(0, Math.min(1, v)) * f);
        }
    };

    // Fußabdruck eines Strichs: {Index → Gewicht 0..1}
    Editor.prototype.footprint = function (s) {
        var map = {}, pts = s.pts, w = Math.max(s.width, 1) / 1000; // mm
        var x0, x1, y0, y1, f;
        var self = this;
        function box(ax0, ax1, ay0, ay1, fn) {
            var i0 = Math.max(0, Math.floor((ax0 + EXT) / STEP)), i1 = Math.min(N - 1, Math.ceil((ax1 + EXT) / STEP));
            var j0 = Math.max(0, Math.floor((ay0 + EXT) / STEP)), j1 = Math.min(N - 1, Math.ceil((ay1 + EXT) / STEP));
            for (var j = j0; j <= j1; j++) {
                var y = -EXT + (j + 0.5) * STEP;
                for (var i = i0; i <= i1; i++) {
                    var x = -EXT + (i + 0.5) * STEP;
                    var val = fn(x, y);
                    if (val > 1e-4) map[j * N + i] = val;
                }
            }
        }
        if (s.tool === "circle" || s.tool === "gauss") {
            var c = pts[0], e = pts[pts.length - 1], R = Math.hypot(e[0] - c[0], e[1] - c[1]);
            if (R < STEP) R = STEP;
            if (s.tool === "gauss") {
                var sig = R / 2;
                box(c[0] - 3 * sig, c[0] + 3 * sig, c[1] - 3 * sig, c[1] + 3 * sig, function (x, y) {
                    var r2 = (x - c[0]) * (x - c[0]) + (y - c[1]) * (y - c[1]);
                    return Math.exp(-r2 / (2 * sig * sig));
                });
            } else {
                var ew = s.soft ? w : STEP;
                box(c[0] - R - ew, c[0] + R + ew, c[1] - R - ew, c[1] + R + ew, function (x, y) {
                    var r = Math.hypot(x - c[0], y - c[1]);
                    return 1 - smoothstep(R - ew / 2, R + ew / 2, r);
                });
            }
            return { map: map };
        }
        // Pinsel, Linie, Radierer: Abstand zum Polygonzug
        x0 = 1e9; x1 = -1e9; y0 = 1e9; y1 = -1e9;
        for (var i = 0; i < pts.length; i++) {
            x0 = Math.min(x0, pts[i][0]); x1 = Math.max(x1, pts[i][0]);
            y0 = Math.min(y0, pts[i][1]); y1 = Math.max(y1, pts[i][1]);
        }
        var soft = s.soft && s.tool !== "erase", reach = soft ? 1.5 * w : w / 2 + STEP;
        var segs = pts.length > 1 ? pts.length - 1 : 1;
        box(x0 - reach, x1 + reach, y0 - reach, y1 + reach, function (x, y) {
            var d = 1e9;
            for (var k = 0; k < segs; k++) {
                var a = pts[k], b = pts[Math.min(k + 1, pts.length - 1)];
                d = Math.min(d, distSeg(x, y, a[0], a[1], b[0], b[1]));
            }
            if (soft) return Math.exp(-4 * Math.LN2 * d * d / (w * w));   // Halbwertsbreite = Breite
            return 1 - smoothstep(w / 2 - STEP / 2, w / 2 + STEP / 2, d);
        });
        return { map: map };
    };

    // Punkte für den Streuer erzeugen (beim Abschluss des Strichs, damit reproduzierbar)
    Editor.prototype.genPoints = function (s) {
        var R = s.width / 2000, pts = s.pts, rnd = rng(s.seed);
        var x0 = 1e9, x1 = -1e9, y0 = 1e9, y1 = -1e9;
        pts.forEach(function (p) { x0 = Math.min(x0, p[0]); x1 = Math.max(x1, p[0]); y0 = Math.min(y0, p[1]); y1 = Math.max(y1, p[1]); });
        x0 -= R; x1 += R; y0 -= R; y1 += R;
        var inside = function (x, y) {
            if (pts.length === 1) return Math.hypot(x - pts[0][0], y - pts[0][1]) <= R;
            for (var k = 0; k < pts.length - 1; k++) if (distSeg(x, y, pts[k][0], pts[k][1], pts[k + 1][0], pts[k + 1][1]) <= R) return true;
            return false;
        };
        // Fläche durch Stichprobe schätzen
        var hit = 0, M = 2000;
        for (var m = 0; m < M; m++) if (inside(x0 + rnd() * (x1 - x0), y0 + rnd() * (y1 - y0))) hit++;
        var area = (x1 - x0) * (y1 - y0) * hit / M, n = Math.round(s.density * area), out = [];
        for (var tries = 0; out.length < n && tries < n * 50; tries++) {
            var x = x0 + rnd() * (x1 - x0), y = y0 + rnd() * (y1 - y0);
            if (!inside(x, y)) continue;
            var f = 0.6 + 0.8 * rnd();
            out.push({ x: +x.toFixed(4), y: +y.toFixed(4), d: +(s.pdiam * f).toFixed(1), h: +(s.pheight * (0.6 + 0.8 * rnd())).toFixed(2) });
        }
        s.gen = out;
    };

    Editor.prototype.rebuild = function () {
        this.rasters = {}; this.points = {}; this.corr = {};
        for (var i = 0; i < this.strokes.length; i++) this.applyStroke(this.strokes[i]);
        this.render();
        if (this.onChange) this.onChange();
    };

    Editor.prototype.commit = function (s) {
        s.id = this.nextId++;
        s.seed = s.seed || (Date.now() % 100000 + s.id * 7919);
        if (s.tool === "spray") this.genPoints(s);
        this.strokes.push(s);
        this.applyStroke(s);
        this.render();
        if (this.onChange) this.onChange();
    };

    Editor.prototype.undo = function () {
        var last = this.strokes.pop();
        if (last && last.group) {
            var g = last.group;
            this.strokes = this.strokes.filter(function (s) { return s.group !== g; });
        }
        this.rebuild();
    };
    Editor.prototype.clearLayer = function () {
        var t = this.tool;
        this.strokes = this.strokes.filter(function (s) {
            var kind = s.tool === "spray" ? "points" : s.kind;
            return !(s.layer === t.layer && kind === t.kind);
        });
        this.rebuild();
    };
    Editor.prototype.clearAll = function () { this.strokes = []; this.rebuild(); };

    // --- Maus ------------------------------------------------------------------------
    Editor.prototype.pointer = function (type, cx, cy) {
        var p = this.toMM(cx, cy), t = this.tool;
        if (this.calib) {
            if (type !== "down" || !this.bg) return;
            var ph = this.photoPx(p[0], p[1]);
            this.calib.pts.push(ph);
            if (this.calib.mode === "pupil") this.finishPupil(ph);
            this.render();
            if (this.onStatus && this.calib) this.onStatus(this.calibText());
            return;
        }
        if (type === "down") {
            var kind = t.tool === "spray" ? "points" : t.kind;
            if (kind === "points" && t.tool !== "spray" && t.tool !== "erase") {
                if (this.onStatus) this.onStatus("Für Punkte bitte das Werkzeug „Streuer“ verwenden.");
                return;
            }
            this.cur = { layer: t.layer, kind: kind, tool: t.tool, value: +t.value, width: +t.width, soft: !!t.soft,
                         density: +t.density, pdiam: +t.pdiam, pheight: +t.pheight, corrUm: +t.corrUm, pts: [p] };
        } else if (type === "move") {
            if (this.onStatus) this.onStatus(this.readout(p));
            if (!this.cur) return;
            var c = this.cur;
            if (c.tool === "brush" || c.tool === "erase" || c.tool === "spray") {
                var last = c.pts[c.pts.length - 1], minD = Math.max(c.width / 4000, STEP);
                if (Math.hypot(p[0] - last[0], p[1] - last[1]) >= minD) c.pts.push(p);
            } else {
                c.pts = [c.pts[0], p];
            }
            this.render();
        } else if (type === "up") {
            if (!this.cur) return;
            var s = this.cur;
            this.cur = null;
            if ((s.tool === "circle" || s.tool === "gauss" || s.tool === "line") && s.pts.length < 2) s.pts.push(p);
            if (s.tool === "line" && Math.hypot(s.pts[1][0] - s.pts[0][0], s.pts[1][1] - s.pts[0][1]) < STEP) { this.render(); return; }
            this.commit(s);
            // zusammengesetzte Befund-Vorlage: weitere Karten mit derselben Geometrie
            var pa = this.presetAlso;
            if (pa && pa.layer === s.layer && pa.kind === s.kind && pa.tool === s.tool) {
                var g = s.id;
                s.group = g;
                for (var i = 0; i < pa.also.length; i++) {
                    var a = pa.also[i], c2 = {};
                    for (var k in s) if (k !== "id" && k !== "seed" && k !== "gen") c2[k] = s[k];
                    c2.layer = a.layer; c2.kind = a.kind; c2.value = a.value;
                    if (a.corrUm) c2.corrUm = a.corrUm;
                    c2.group = g;
                    this.commit(c2);
                }
            }
        }
    };

    Editor.prototype.hover = function (cx, cy) {
        if (this.onStatus && !this.calib && !this.cur) this.onStatus(this.readout(this.toMM(cx, cy)));
    };

    Editor.prototype.readout = function (p) {
        var t = this.tool, i = Math.floor((p[0] + EXT) / STEP), j = Math.floor((p[1] + EXT) / STEP), v = 0;
        var r = this.rasters[this.key(t.layer, t.kind)];
        if (r && i >= 0 && j >= 0 && i < N && j < N) v = r[j * N + i];
        var unit = KINDS.filter(function (k) { return k[0] === t.kind; })[0];
        return "x " + p[0].toFixed(2) + " mm, y " + p[1].toFixed(2) + " mm (r " + Math.hypot(p[0], p[1]).toFixed(2) + " mm)" +
            (t.kind !== "points" ? " · Wert " + v.toFixed(ADDITIVE[t.kind] ? 1 : 2) + (unit ? " " + unit[2] : "") : "");
    };

    // --- Hintergrund & Kalibrierung ---------------------------------------------------
    // Abbildung Foto-Pixel → mm: x = (px − pcx)·a, y = −(py − pcy)·a
    Editor.prototype.photoPx = function (x, y) { var b = this.bg; return [b.pcx + x / b.a, b.pcy - y / b.a]; };

    Editor.prototype.setBackground = function (dataUrl, cal, callback) {
        var self = this, img = new Image();
        img.onload = function () {
            var a = 2 * EXT / Math.max(img.width, img.height);
            self.bg = { img: img, dataUrl: dataUrl, a: a, pcx: img.width / 2, pcy: img.height / 2, opacity: self.bg ? self.bg.opacity : 0.8, calibrated: false };
            if (cal) { self.bg.a = cal.a; self.bg.pcx = cal.pcx; self.bg.pcy = cal.pcy; self.bg.calibrated = true; if (cal.wtw) self.wtw = cal.wtw; }
            self.render();
            if (callback) callback();
        };
        img.src = dataUrl;
    };
    Editor.prototype.removeBackground = function () { this.bg = null; this.calib = null; this.render(); };
    Editor.prototype.setOpacity = function (o) { if (this.bg) { this.bg.opacity = o; this.render(); } };

    Editor.prototype.startCalib = function (mode) {
        if (!this.bg) return "Zuerst ein Foto laden.";
        this.calib = { mode: mode, pts: [] };
        this.render();
        return this.calibText();
    };
    Editor.prototype.calibText = function () {
        if (!this.calib) return "";
        if (this.calib.mode === "limbus") return "Limbus: " + this.calib.pts.length + " Punkt(e) gesetzt – mindestens 3 rund um den Limbus anklicken, dann „Limbus übernehmen“.";
        return "Pupillenmitte anklicken.";
    };
    // Kreisanpassung (Kåsa) an die Limbuspunkte
    Editor.prototype.finishLimbus = function (wtw) {
        var c = this.calib;
        if (!c || c.mode !== "limbus" || c.pts.length < 3) return "Mindestens 3 Limbuspunkte nötig.";
        var n = c.pts.length, sx = 0, sy = 0, sxx = 0, syy = 0, sxy = 0, sxz = 0, syz = 0, sz = 0;
        c.pts.forEach(function (p) {
            var x = p[0], y = p[1], z = x * x + y * y;
            sx += x; sy += y; sxx += x * x; syy += y * y; sxy += x * y; sxz += x * z; syz += y * z; sz += z;
        });
        // löse [sxx sxy sx; sxy syy sy; sx sy n]·[A B C] = [sxz syz sz], Kreis: x²+y² = A x + B y + C
        var M = [[sxx, sxy, sx, sxz], [sxy, syy, sy, syz], [sx, sy, n, sz]];
        for (var i = 0; i < 3; i++) {
            var p = i; for (var r = i + 1; r < 3; r++) if (Math.abs(M[r][i]) > Math.abs(M[p][i])) p = r;
            var tmp = M[i]; M[i] = M[p]; M[p] = tmp;
            for (r = 0; r < 3; r++) if (r !== i) { var f = M[r][i] / M[i][i]; for (var k = i; k < 4; k++) M[r][k] -= f * M[i][k]; }
        }
        var A = M[0][3] / M[0][0], B = M[1][3] / M[1][1], C = M[2][3] / M[2][2];
        var cx = A / 2, cy = B / 2, R = Math.sqrt(C + cx * cx + cy * cy);
        if (!(R > 0)) return "Kreisanpassung fehlgeschlagen.";
        this.wtw = wtw || this.wtw;
        this.bg.a = this.wtw / (2 * R);
        // vorläufig Limbusmitte als Ursprung; Pupillenmitte kann folgen
        this.bg.pcx = cx; this.bg.pcy = cy; this.bg.calibrated = true;
        this.bg.limbus = { cx: cx, cy: cy, r: R };
        this.calib = null;
        this.render();
        return "Limbus Ø " + (2 * R).toFixed(0) + " px = " + this.wtw.toFixed(1) + " mm → " + (1000 * this.bg.a).toFixed(1) + " µm/px. Jetzt optional die Pupillenmitte setzen.";
    };
    Editor.prototype.finishPupil = function (ph) {
        this.bg.pcx = ph[0]; this.bg.pcy = ph[1];
        this.calib = null;
        if (this.onStatus) this.onStatus("Pupillenmitte gesetzt – sie ist jetzt der Ursprung (optische Achse).");
    };
    Editor.prototype.calibration = function () { return this.bg ? { a: this.bg.a, pcx: this.bg.pcx, pcy: this.bg.pcy, wtw: this.wtw } : null; };

    // --- Darstellung -------------------------------------------------------------------
    Editor.prototype.render = function () {
        var ctx = this.ctx, t = this.tool;
        ctx.save();
        ctx.fillStyle = "#1e2630"; ctx.fillRect(0, 0, N, N);
        if (this.bg) {
            var b = this.bg, p0 = this.toPX(-b.pcx * b.a, b.pcy * b.a);
            ctx.globalAlpha = b.opacity;
            ctx.drawImage(b.img, p0[0], p0[1], b.img.width * b.a * PX, b.img.height * b.a * PX);
            ctx.globalAlpha = 1;
        }
        // Karte der aktuellen Ebene/Größe
        var keys = this.showAll ? Object.keys(this.rasters) : [this.key(t.layer, t.kind)];
        var octx = this.overlay.getContext("2d"), img = octx.createImageData(N, N), d = img.data;
        keys.forEach(function (k) {
            var r = this.rasters[k];
            if (!r) return;
            var kind = k.split("|")[1], mx = 0;
            for (var i = 0; i < r.length; i++) mx = Math.max(mx, Math.abs(r[i]));
            if (mx === 0) return;
            for (var j = 0; j < N; j++) {
                var row = (N - 1 - j) * N;
                for (var i2 = 0; i2 < N; i2++) {
                    var v = r[j * N + i2];
                    if (v === 0) continue;
                    var o = 4 * (row + i2), a, rr, gg, bb;
                    if (ADDITIVE[kind]) {
                        var u = v / mx; a = Math.min(1, Math.abs(u)) * 0.85;
                        if (u > 0) { rr = 236; gg = 70; bb = 71; } else { rr = 37; gg = 125; bb = 224; }
                    } else {
                        a = Math.min(1, v) * 0.9;
                        if (kind === "scatter") { rr = 245; gg = 245; bb = 240; } else { rr = 160; gg = 110; bb = 40; }
                    }
                    d[o] = rr; d[o + 1] = gg; d[o + 2] = bb; d[o + 3] = Math.max(d[o + 3], Math.round(255 * a));
                }
            }
        }, this);
        octx.putImageData(img, 0, 0);
        ctx.drawImage(this.overlay, 0, 0);
        // Punkte
        var layers = this.showAll ? Object.keys(this.points) : [t.layer];
        ctx.fillStyle = "rgba(255,220,80,0.85)";
        layers.forEach(function (L) {
            (this.points[L] || []).forEach(function (p) {
                var q = this.toPX(p.x, p.y);
                ctx.beginPath(); ctx.arc(q[0], q[1], Math.max(0.8, p.d / 2000 * PX), 0, 2 * Math.PI); ctx.fill();
            }, this);
        }, this);
        // Raster, Achsen, Pupille, Limbus
        ctx.strokeStyle = "rgba(255,255,255,0.13)"; ctx.lineWidth = 1;
        for (var m = -6; m <= 6; m++) {
            var q = this.toPX(m, m);
            ctx.beginPath(); ctx.moveTo(q[0] + 0.5, 0); ctx.lineTo(q[0] + 0.5, N); ctx.stroke();
            ctx.beginPath(); ctx.moveTo(0, q[1] + 0.5); ctx.lineTo(N, q[1] + 0.5); ctx.stroke();
        }
        ctx.strokeStyle = "rgba(255,255,255,0.35)";
        ctx.beginPath(); ctx.moveTo(N / 2, 0); ctx.lineTo(N / 2, N); ctx.moveTo(0, N / 2); ctx.lineTo(N, N / 2); ctx.stroke();
        var circ = function (rmm, col, dash) {
            ctx.strokeStyle = col; ctx.setLineDash(dash || []); ctx.lineWidth = 1.5;
            ctx.beginPath(); ctx.arc(N / 2, N / 2, rmm * PX, 0, 2 * Math.PI); ctx.stroke(); ctx.setLineDash([]);
        };
        circ(this.pupilMm / 2, "rgba(0,184,148,0.95)", [6, 4]);
        circ(3, "rgba(255,255,255,0.35)", [2, 4]);
        if (this.bg && this.bg.limbus) {
            var L = this.bg.limbus, c0 = this.toPX((L.cx - this.bg.pcx) * this.bg.a, -(L.cy - this.bg.pcy) * this.bg.a);
            ctx.strokeStyle = "rgba(242,166,0,0.9)"; ctx.lineWidth = 1.5;
            ctx.beginPath(); ctx.arc(c0[0], c0[1], L.r * this.bg.a * PX, 0, 2 * Math.PI); ctx.stroke();
        } else circ(this.wtw / 2, "rgba(242,166,0,0.5)", [2, 6]);
        // Vorschau des laufenden Strichs
        if (this.cur) {
            var c = this.cur;
            ctx.strokeStyle = "rgba(255,255,255,0.9)"; ctx.lineWidth = 1;
            ctx.beginPath();
            if (c.tool === "circle" || c.tool === "gauss") {
                var c1 = this.toPX(c.pts[0][0], c.pts[0][1]), e = c.pts[c.pts.length - 1];
                ctx.arc(c1[0], c1[1], Math.hypot(e[0] - c.pts[0][0], e[1] - c.pts[0][1]) * PX, 0, 2 * Math.PI);
            } else {
                c.pts.forEach(function (pp, i) { var q2 = this.toPX(pp[0], pp[1]); if (i) ctx.lineTo(q2[0], q2[1]); else ctx.moveTo(q2[0], q2[1]); }, this);
            }
            ctx.stroke();
        }
        if (this.calib) {
            ctx.fillStyle = "#f47230";
            this.calib.pts.forEach(function (ph) {
                var q3 = this.toPX((ph[0] - this.bg.pcx) * this.bg.a, -(ph[1] - this.bg.pcy) * this.bg.a);
                ctx.beginPath(); ctx.arc(q3[0], q3[1], 4, 0, 2 * Math.PI); ctx.fill();
            }, this);
        }
        ctx.fillStyle = "rgba(255,255,255,0.7)"; ctx.font = "11px Helvetica, Arial";
        ctx.fillText("1 Kästchen = 1 mm · grün: Pupille · weiß: 6-mm-Zone · orange: Limbus", 8, N - 8);
        ctx.restore();
    };

    // --- Austausch mit Simulation / Dateien -------------------------------------------
    function b64(f32) {
        var u8 = new Uint8Array(f32.buffer), s = "", CH = 0x8000;
        for (var i = 0; i < u8.length; i += CH) s += String.fromCharCode.apply(null, u8.subarray(i, i + CH));
        return btoa(s);
    }
    function unb64(str) {
        var bin = atob(str), u8 = new Uint8Array(bin.length);
        for (var i = 0; i < bin.length; i++) u8[i] = bin.charCodeAt(i);
        return new Float32Array(u8.buffer);
    }
    Editor.b64 = b64; Editor.unb64 = unb64;

    Editor.prototype.toLayerMaps = function () {
        var out = [], x0 = -EXT + STEP / 2;
        for (var k in this.rasters) {
            var r = this.rasters[k], any = false;
            for (var i = 0; i < r.length; i++) if (r[i] !== 0) { any = true; break; }
            if (!any) continue;
            var lk = k.split("|");
            out.push({ layer: lk[0], kind: lk[1], x0: x0, y0: x0, step: STEP, nx: N, ny: N, data: b64(r),
                       corrUm: this.corr[lk[0]] || 20, seed: 1000 + out.length });
        }
        for (var L in this.points) if (this.points[L].length) out.push({ layer: L, kind: "points", points: this.points[L] });
        return out;
    };

    Editor.prototype.isEmpty = function () { return this.strokes.length === 0; };

    Editor.prototype.summary = function () {
        var names = {}; LAYERS.forEach(function (l) { names[l[0]] = l[1]; });
        var kn = {}; KINDS.forEach(function (k) { kn[k[0]] = k[1].replace(/ \(.*\)/, ""); });
        var cnt = {};
        this.strokes.forEach(function (s) { var key = names[s.layer] + ": " + kn[s.tool === "spray" ? "points" : s.kind]; cnt[key] = (cnt[key] || 0) + 1; });
        var lines = Object.keys(cnt).map(function (k) { return "• " + k + " (" + cnt[k] + " Strich" + (cnt[k] > 1 ? "e" : "") + ")"; });
        var np = 0; for (var L in this.points) np += this.points[L].length;
        if (np) lines.push("• insgesamt " + np + " Punkte");
        return lines.length ? lines.join("\n") : "noch nichts gezeichnet";
    };

    Editor.prototype.exportProject = function (withBackground) {
        var strokes = this.strokes.map(function (s) {
            var c = {}; for (var k in s) if (k !== "grid") c[k] = s[k];
            if (s.grid) c.gridData = b64(s.grid);
            return c;
        });
        var p = { version: 1, strokes: strokes, wtw: this.wtw };
        if (withBackground && this.bg) p.background = { dataUrl: this.bg.dataUrl, calibration: this.calibration() };
        return p;
    };

    Editor.prototype.importProject = function (p, callback) {
        if (!p || !p.strokes) { this.strokes = []; this.rebuild(); if (callback) callback(); return; }
        this.strokes = p.strokes.map(function (s) { var c = {}; for (var k in s) c[k] = s[k]; if (s.gridData) { c.grid = unb64(s.gridData); delete c.gridData; } return c; });
        this.nextId = 1 + this.strokes.reduce(function (m, s) { return Math.max(m, s.id || 0); }, 0);
        if (p.wtw) this.wtw = p.wtw;
        this.rebuild();
        if (p.background && p.background.dataUrl) this.setBackground(p.background.dataUrl, p.background.calibration, callback);
        else if (callback) callback();
    };

    // Rasterdaten (z. B. aus einer CSV über /api/maptogrid) als Strich hinzufügen
    Editor.prototype.addGrid = function (layer, kind, base64, src) {
        if (src) this.strokes = this.strokes.filter(function (s) { return s.src !== src; });
        this.commit({ layer: layer, kind: kind, tool: "grid", grid: unb64(base64), value: 1, width: 0, pts: [[0, 0]], src: src || "" });
        if (src) this.rebuild();
    };

    Editor.prototype.exportCSV = function () {
        var t = this.tool, r = this.rasters[this.key(t.layer, t.kind)];
        if (!r) return null;
        var sub = 2, lines = [], hdr = [""];
        for (var i = 0; i < N; i += sub) hdr.push((-EXT + (i + 0.5) * STEP).toFixed(3));
        lines.push(hdr.join(";"));
        for (var j = N - 1; j >= 0; j -= sub) {
            var row = [(-EXT + (j + 0.5) * STEP).toFixed(3)];
            for (var i2 = 0; i2 < N; i2 += sub) row.push(r[j * N + i2].toFixed(4));
            lines.push(row.join(";"));
        }
        return lines.join("\n");
    };

    window.AZCorneaEditor = Editor;
})();
