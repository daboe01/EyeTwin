/*
 * IOLMasterPDF.js – liest einen Ausdruck von IOLMaster 700 oder 500 (PDF) im Browser (pdf.js):
 *  - Text je Auge: Die großen Beschriftungen „OD" und „OS" bestimmen, welcher Teil welcher Seite zu welchem Auge
 *    gehört (zwei Spalten, eine Seite je Auge oder untereinander). Alles oberhalb (Name, Hinweise) bleibt außen vor.
 *  - eingebettete Bilder mit Lage auf der Seite (aus der Transformationsmatrix)
 *  - gerenderte Seite (zum manuellen Zuschneiden, falls Bilder zusammengesetzt sind)
 * Alles bleibt lokal im Browser bzw. auf dem eigenen Server.
 */
(function () {
    if (window.pdfjsLib)
        pdfjsLib.GlobalWorkerOptions.workerSrc = "lib/pdf.worker.min.js";

    function mul(m, n) {
        return [m[0] * n[0] + m[2] * n[1], m[1] * n[0] + m[3] * n[1],
                m[0] * n[2] + m[2] * n[3], m[1] * n[2] + m[3] * n[3],
                m[0] * n[4] + m[2] * n[5] + m[4], m[1] * n[4] + m[3] * n[5] + m[5]];
    }

    function apply(m, x, y) { return [m[0] * x + m[2] * y + m[4], m[1] * x + m[3] * y + m[5]]; }

    function linesOf(items, filter) {
        var rows = [], cur = null;
        items.filter(filter).sort(function (a, b) { return b.transform[5] - a.transform[5]; }).forEach(function (it) {
            if (!cur || cur.y - it.transform[5] > 3) rows.push(cur = { y: it.transform[5], items: [] });
            cur.items.push(it);
        });
        return rows.map(function (r) {
            return r.items.sort(function (a, b) { return a.transform[4] - b.transform[4]; }).map(function (i) { return i.str; }).join(" ");
        }).join("\n");
    }

    function score(t) {
        var m = t.match(/\b(AL|ACD|VKT|LT|LD|CCT|ZHD|WTW|WzW|WZW|K1|K2|R1|R2)\s*:/g);
        return m ? m.length : 0;
    }

    // Bereiche der Augen auf einer Seite aus den großen Beschriftungen OD/OS. Rückgabe: Funktion (x, y von oben) → "OD" | "OS" | ""
    function eyeRegions(items, W, H) {
        var big = [];
        items.forEach(function (i) {
            var h = Math.abs(i.transform[3]) || i.height || 0, s = i.str.trim();
            if ((s === "OD" || s === "OS") && h >= 14) big.push({ eye: s, x: i.transform[4], top: H - i.transform[5] - 1.2 * h });
        });
        var od = big.filter(function (b) { return b.eye === "OD"; })[0], os = big.filter(function (b) { return b.eye === "OS"; })[0];
        if (!od && !os) return null;
        if (!od || !os) {
            var one = od || os;
            return function (x, y) { return y >= one.top ? one.eye : ""; };
        }
        if (Math.abs(od.top - os.top) > 40) {   // untereinander
            var up = od.top < os.top ? od : os, lo = up === od ? os : od;
            return function (x, y) { return y >= lo.top - 6 ? lo.eye : y >= up.top - 6 ? up.eye : ""; };
        }
        var left = od.x < os.x ? od : os, right = left === od ? os : od;
        return function (x, y) { return y < Math.min(od.top, os.top) ? "" : (x < W / 2 ? left.eye : right.eye); };
    }

    async function readPage(doc, n) {
        var page = await doc.getPage(n);
        var vp1 = page.getViewport({ scale: 1 });
        var tc = await page.getTextContent();
        var half = vp1.width / 2;
        var res = {
            page: n,
            text: linesOf(tc.items, function () { return true; }),
            textLeft: linesOf(tc.items, function (i) { return i.transform[4] < half; }),
            textRight: linesOf(tc.items, function (i) { return i.transform[4] >= half; }),
            images: []
        };
        res.score = score(res.text);
        var eye = eyeRegions(tc.items, vp1.width, vp1.height);
        res.eyes = !!eye;
        if (eye) {
            var part = function (e) { return linesOf(tc.items, function (i) { return eye(i.transform[4], vp1.height - i.transform[5]) === e; }); };
            res.textLeft = part("OD");
            res.textRight = part("OS");
        }
        // rendern
        var scale = 2.5;
        var vp = page.getViewport({ scale: scale });
        var canvas = document.createElement("canvas");
        canvas.width = Math.round(vp.width);
        canvas.height = Math.round(vp.height);
        await page.render({ canvasContext: canvas.getContext("2d"), viewport: vp }).promise;
        res.width = canvas.width;
        res.height = canvas.height;
        res.pageImage = canvas.toDataURL("image/jpeg", 0.9);
        // Bildpositionen über Operatorliste + Transformationsmatrix
        var ops = await page.getOperatorList();
        var O = pdfjsLib.OPS, ctm = [1, 0, 0, 1, 0, 0], stack = [];
        for (var i = 0; i < ops.fnArray.length; i++) {
            var fn = ops.fnArray[i], a = ops.argsArray[i];
            if (fn === O.save) stack.push(ctm.slice());
            else if (fn === O.restore) ctm = stack.pop() || [1, 0, 0, 1, 0, 0];
            else if (fn === O.transform) ctm = mul(ctm, a);
            else if (fn === O.paintImageXObject || fn === O.paintInlineImageXObject || fn === O.paintJpegXObject) {
                var m = mul(vp.transform, ctm), xs = [], ys = [];
                [[0, 0], [1, 0], [0, 1], [1, 1]].forEach(function (p) { var q = apply(m, p[0], p[1]); xs.push(q[0]); ys.push(q[1]); });
                var x0 = Math.max(0, Math.floor(Math.min.apply(null, xs))), x1 = Math.min(canvas.width, Math.ceil(Math.max.apply(null, xs)));
                var y0 = Math.max(0, Math.floor(Math.min.apply(null, ys))), y1 = Math.min(canvas.height, Math.ceil(Math.max.apply(null, ys)));
                var w = x1 - x0, h = y1 - y0;
                if (w < 40 || h < 40) continue;
                var c2 = document.createElement("canvas");
                c2.width = w; c2.height = h;
                c2.getContext("2d").drawImage(canvas, x0, y0, w, h, 0, 0, w, h);
                // Median-Helligkeit: das Keratometriebild ist fast weiß mit dunklen Punkten
                var c3 = document.createElement("canvas");
                c3.width = c3.height = 40;
                c3.getContext("2d").drawImage(c2, 0, 0, 40, 40);
                var px = c3.getContext("2d").getImageData(0, 0, 40, 40).data, g = [];
                for (var q = 0; q < px.length; q += 4) g.push(px[q]);
                g.sort(function (u, v) { return u - v; });
                res.images.push({
                    median: g[g.length >> 1],
                    dataUrl: c2.toDataURL("image/png"), w: w, h: h,
                    x: x0 / canvas.width, y: y0 / canvas.height, rw: w / canvas.width, rh: h / canvas.height,
                    side: ((eye && eye((x0 + w / 2) / scale, (y0 + h / 2) / scale)) || ((x0 + w / 2) < canvas.width / 2 ? "OD" : "OS")) === "OD" ? "links" : "rechts", page: n
                });
            }
        }
        return res;
    }

    // Grobe Rollenzuordnung nach Seitenverhältnis/Helligkeit (vom Nutzer korrigierbar)
    function guessRole(img) {
        var a = img.w / img.h;
        if (a > 2.0) return "anterior";
        if (a < 0.85) return "fovea";
        return img.median > 215 ? "keratometrie" : "frontal";
    }

    window.AZPdf = {
        load: function (arrayBuffer, callback) {
            if (!window.pdfjsLib) { callback("pdf.js nicht geladen", null); return; }
            (async function () {
                var doc = await pdfjsLib.getDocument({ data: arrayBuffer }).promise;
                var pages = [];
                for (var n = 1; n <= Math.min(doc.numPages, 8); n++)
                    pages.push(await readPage(doc, n));
                var best = 0;
                pages.forEach(function (p, i) { if (p.score > pages[best].score) best = i; });
                pages.forEach(function (p) { p.images.forEach(function (im) { im.role = guessRole(im); }); });
                // Augen auf getrennten Seiten (Analyse-Seiten des IOLMaster 700): Text beider Augen zusammenführen, Bildseiten zuerst
                var withEyes = pages.filter(function (p) { return p.eyes; });
                var order = withEyes.slice().sort(function (a, b) {
                    var f = function (p) { return p.images.some(function (i) { return i.role === "anterior"; }) ? 0 : 1; };
                    return f(a) - f(b) || a.page - b.page;
                });
                var join = function (k) { return order.map(function (p) { return p[k]; }).filter(function (t) { return score(t) > 0; }).join("\n"); };
                return { pages: pages, best: best, numPages: doc.numPages,
                         textLeft: order.length ? join("textLeft") : pages[best].textLeft, textRight: order.length ? join("textRight") : pages[best].textRight };
            })().then(function (r) { callback(null, r); }, function (e) { callback(String(e), null); });
        },
        // Seiten als Bilder mit etwa 2600 Punkten Breite (Pentacam-Ausdruck)
        pageImages: function (arrayBuffer, callback) {
            if (!window.pdfjsLib) { callback("pdf.js nicht geladen", null); return; }
            (async function () {
                var doc = await pdfjsLib.getDocument({ data: arrayBuffer }).promise, out = [];
                for (var n = 1; n <= Math.min(doc.numPages, 6); n++) {
                    var page = await doc.getPage(n);
                    var vp = page.getViewport({ scale: 2600 / page.getViewport({ scale: 1 }).width });
                    var c = document.createElement("canvas");
                    c.width = Math.round(vp.width); c.height = Math.round(vp.height);
                    await page.render({ canvasContext: c.getContext("2d"), viewport: vp }).promise;
                    out.push(c.toDataURL("image/png"));
                }
                return out;
            })().then(function (r) { callback(null, r); }, function (e) { callback(String(e), null); });
        },
        // Ausschnitt (Anteile 0..1) eines Bildes erzeugen
        crop: function (dataUrl, x0, x1, y0, y1, callback) {
            var img = new Image();
            img.onload = function () {
                var sx = Math.round(img.width * x0), sy = Math.round(img.height * y0);
                var w = Math.max(8, Math.round(img.width * (x1 - x0))), h = Math.max(8, Math.round(img.height * (y1 - y0)));
                var c = document.createElement("canvas");
                c.width = w; c.height = h;
                c.getContext("2d").drawImage(img, sx, sy, w, h, 0, 0, w, h);
                callback(c.toDataURL("image/png"), w, h);
            };
            img.onerror = function () { callback(null, 0, 0); };
            img.src = dataUrl;
        }
    };
})();
