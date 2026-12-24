/*
 * IOLMasterPDF.js – liest einen IOLMaster-700-Ausdruck (PDF) im Browser (pdf.js):
 *  - Text je Seite, getrennt in linke/rechte Spalte (rechtes/linkes Auge)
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
        var rows = {};
        items.forEach(function (it) {
            if (!filter(it)) return;
            var y = Math.round(it.transform[5] / 3) * 3;
            (rows[y] = rows[y] || []).push(it);
        });
        return Object.keys(rows).map(Number).sort(function (a, b) { return b - a; }).map(function (y) {
            return rows[y].sort(function (a, b) { return a.transform[4] - b.transform[4]; }).map(function (i) { return i.str; }).join(" ");
        }).join("\n");
    }

    function score(t) {
        var m = t.match(/\b(AL|ACD|LT|CCT|WTW|K1|K2)\b/g);
        return m ? m.length : 0;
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
                    side: (x0 + w / 2) < canvas.width / 2 ? "links" : "rechts", page: n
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
                return { pages: pages, best: best, numPages: doc.numPages };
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
