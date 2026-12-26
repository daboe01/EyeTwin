/*
 * AppController.j
 * Digitaler Augenzwilling – physikalisches Augenmodell ("digitaler Zwilling")
 * Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg. Alle Rechte vorbehalten.
 *
 * Oberfläche: links Parameter (Tabs), rechts Ergebnisse (Netzhautbild, PSF, Wellenfront,
 * MTF, Defokuskurve, Schnittbild, Kennzahlen, IOLMaster-Import).
 * Backend: Go-Server (/api/...), siehe README.
 */

@import <Foundation/Foundation.j>
@import <AppKit/AppKit.j>

@import "FormSpec.j"
@import "Presets.j"

// --------------------------------------------------------------------------------
// JS-Hilfsfunktionen
// --------------------------------------------------------------------------------

var AZTrees = [];
var AZTreeMode = false;
var AZQuietPush = false;
var iolconConst, iolconInfo, iolconSearch, iolconScroll, iolconDetail, iolconApply, iolconLenses = [], iolconSel = null;   // Formular → Konfiguration ohne Rückschreiben in die Felder (Live-Vorschau)
var AZSchemSeq = 0, AZSchemKey = null, AZSchemTimer = null;

// "pfad" → Wahrheitswert, "pfad=wert" → Vergleich (z. B. "lens.type=iol")
function AZIsOn(cfg, spec)
{
    var k = spec.indexOf("=");
    if (k < 0) return !!AZGet(cfg, spec);
    return String(AZGet(cfg, spec.slice(0, k))) === spec.slice(k + 1);
}

function AZGet(obj, path)
{
    var p = path.split("."), o = obj;
    for (var i = 0; i < p.length; i++)
    {
        if (o === undefined || o === null)
            return undefined;
        o = o[p[i]];
    }
    return o;
}

function AZSet(obj, path, value)
{
    var p = path.split("."), o = obj;
    for (var i = 0; i < p.length - 1; i++)
    {
        if (o[p[i]] === undefined || o[p[i]] === null)
            o[p[i]] = {};
        o = o[p[i]];
    }
    o[p[p.length - 1]] = value;
}

function AZCopy(o) { return JSON.parse(JSON.stringify(o)); }

function AZFlush() { [[CPRunLoop currentRunLoop] limitDateForMode:CPDefaultRunLoopMode]; }

function AZPost(url, body, ok, fail)
{
    fetch(url, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) })
        .then(function(r) { return r.json().then(function(j) { return { status: r.status, json: j }; }); })
        .then(function(r) {
            if (r.status >= 400 || r.json.error)
                fail(r.json.error || ("HTTP " + r.status));
            else
                ok(r.json);
            AZFlush();
        }, function(e) { fail(String(e)); AZFlush(); });
}

function AZSvgURL(svg)
{
    return "data:image/svg+xml;base64," + btoa(unescape(encodeURIComponent(svg)));
}

function AZSvgSize(svg)
{
    var w = /width="([0-9.]+)"/.exec(svg), h = /height="([0-9.]+)"/.exec(svg);
    return CGSizeMake(w ? parseFloat(w[1]) : 600, h ? parseFloat(h[1]) : 400);
}

// Schrittweite für die Stepper-Knöpfe aus Einheit/Bezeichnung und Größenordnung des Werts
var AZSimTimer = null;

function AZNice(x)
{
    if (!(x > 0)) return 0.1;
    var e = Math.pow(10, Math.floor(Math.log(x) / Math.LN10)), m = x / e;
    return (m < 1.5 ? 1 : m < 3.5 ? 2 : m < 7.5 ? 5 : 10) * e;
}
function AZStepFor(label, range, v)
{
    var L = label || "", a = Math.abs(v || 0);
    if (/Brechungsindex|Brechzahl|^n /.test(L)) return 0.001;
    if (/Grad 0–4|Fantes/.test(L)) return 0.5;
    if (/Zufallssaat|Nr\.|Stadium|Anzahl/.test(L)) return 1;
    if (/Brechkraft \(dpt\)/.test(L)) return 0.5;
    if (/dpt/.test(L)) return 0.25;
    if (/°/.test(L)) return 5;
    if (/%/.test(L)) return 5;
    if (/\(mm|mm\)|mm,/.test(L) && a < 40) return 0.1;
    if (a === 0) return range ? AZNice((range[1] - range[0]) / 40) : 0.1;
    var st = AZNice(a / 15);
    if (/µm/.test(L)) st = Math.max(1, st);
    return st;
}

function AZFmt(v, d)
{
    return (v === undefined || v === null || isNaN(v)) ? "–" : Number(v).toFixed(d).replace(".", ",");
}

// Dezimalpunkt → Dezimalkomma in Texten vom Server
function AZComma(t)
{
    return String(t).replace(/(\d)\.(?=\d)/g, "$1,");
}

function AZPickFile(accept, mode, callback)
{
    var input = document.createElement("input");
    input.type = "file";
    input.accept = accept;
    input.style.display = "none";
    document.body.appendChild(input);
    input.onchange = function()
    {
        var f = input.files[0];
        if (!f) return;
        var reader = new FileReader();
        reader.onload = function(e) { callback(e.target.result, f.name, f.size); AZFlush(); document.body.removeChild(input); };
        if (mode === "text") reader.readAsText(f);
        else if (mode === "buffer") reader.readAsArrayBuffer(f);
        else reader.readAsDataURL(f);
    };
    input.click();
}

// beliebiges Bild (auch BMP) im Browser nach PNG umwandeln
function AZToPNG(dataURL, callback)
{
    var img = new Image();
    img.onload = function()
    {
        var c = document.createElement("canvas");
        c.width = img.naturalWidth;
        c.height = img.naturalHeight;
        c.getContext("2d").drawImage(img, 0, 0);
        callback(c.toDataURL("image/png"), c.width, c.height);
    };
    img.onerror = function() { callback(null, 0, 0); };
    img.src = dataURL;
}

// Foto über ein <img> laden (der Browser wendet die EXIF-Ausrichtung an) und als JPEG neu kodieren
function AZPrepPhoto(dataURL, maxPx, callback)
{
    var img = new Image();
    img.onload = function()
    {
        var w = img.naturalWidth, h = img.naturalHeight, f = Math.min(1, maxPx / Math.max(w, h));
        var c = document.createElement("canvas");
        c.width = Math.round(w * f);
        c.height = Math.round(h * f);
        c.getContext("2d").drawImage(img, 0, 0, c.width, c.height);
        callback(c.toDataURL("image/jpeg", 0.92), c.width, c.height);
    };
    img.onerror = function() { callback(null, 0, 0); };
    img.src = dataURL;
}

function AZDownload(name, text)
{
    var blob = new Blob([text], { type: "application/json" });
    var a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = name;
    document.body.appendChild(a);
    a.click();
    setTimeout(function() { document.body.removeChild(a); }, 100);
}

function AZStore(key, value)
{
    try { window.localStorage.setItem("augenzwilling." + key, JSON.stringify(value)); } catch (e) {}
}

function AZLoad(key, def)
{
    try { var v = window.localStorage.getItem("augenzwilling." + key); return v ? JSON.parse(v) : def; } catch (e) { return def; }
}

var AZLabelFont = nil;

// --------------------------------------------------------------------------------
// AZTableSource – einfache 2-Spalten-Tabelle
// --------------------------------------------------------------------------------

@implementation AZTableSource : CPObject
{
    CPArray rows @accessors;
}

- (id)init
{
    if (self = [super init])
        rows = [];
    return self;
}

- (int)numberOfRowsInTableView:(CPTableView)aTable
{
    return rows.length;
}

- (id)tableView:(CPTableView)aTable objectValueForTableColumn:(CPTableColumn)aColumn row:(int)aRow
{
    var r = rows[aRow];
    return [aColumn identifier] === "name" ? r[0] : r[1];
}

@end


// --------------------------------------------------------------------------------
// AZCanvasView – Zeichenfläche des Hornhaut-Editors (HTML-Canvas in einer CPView)
// --------------------------------------------------------------------------------

// Aufklapp-Dreieck wie bei CPOutlineView: zeigt nach rechts (zu) bzw. unten (offen), dreht animiert
@implementation AZDisclosure : CPView
{
    BOOL    open;
    float   angle;      // 0 = nach rechts, 90 = nach unten
    id      target;
    SEL     action;
    id      tag2;
    int     animId;
}

- (void)setTarget:(id)t action:(SEL)a sender:(id)s { target = t; action = a; tag2 = s; }

- (void)setOpen:(BOOL)o animate:(BOOL)anim
{
    if (o === open && angle === (o ? 90 : 0)) return;
    open = o;
    var to = o ? 90 : 0;
    animId++;
    if (!anim)
    {
        angle = to;
        [self setNeedsDisplay:YES];
        return;
    }
    var from = angle, t0 = Date.now(), id = animId, me = self;
    var step = function()
    {
        if (me.animId !== id) return;
        var p = Math.min(1, (Date.now() - t0) / 220), e = p < 0.5 ? 2 * p * p : 1 - Math.pow(-2 * p + 2, 2) / 2;
        me.angle = from + (to - from) * e;
        [me setNeedsDisplay:YES];
        AZFlush();
        if (p < 1) window.requestAnimationFrame(step);
    };
    window.requestAnimationFrame(step);
}

- (void)drawRect:(CGRect)r
{
    var ctx = [[CPGraphicsContext currentContext] graphicsPort], b = [self bounds],
        w = CGRectGetWidth(b), h = CGRectGetHeight(b);
    var t = Math.max(0, Math.min(1, self.angle / 90));
    // spitzes Dreieck, Schwerpunkt in der Mitte; starre Drehung um den Schwerpunkt wie bei CPOutlineView
    var R = [[0.3 * w, 0.24 * h], [0.9 * w, 0.5 * h], [0.3 * w, 0.76 * h]];
    var gx = (R[0][0] + R[1][0] + R[2][0]) / 3;
    for (var j = 0; j < 3; j++) R[j][0] += 0.5 * w - gx;
    CGContextSetFillColor(ctx, [CPColor colorWithHexString:@"1b3a5c"]);
    CGContextBeginPath(ctx);
    for (var i = 0; i < 3; i++)
    {
        // um die Mitte drehen
        var ax = R[i][0] - w / 2, ay = R[i][1] - h / 2, rr = Math.sqrt(ax * ax + ay * ay),
            p0 = Math.atan2(ay, ax), ph = p0 + t * Math.PI / 2,
            x = w / 2 + rr * Math.cos(ph), y = h / 2 + rr * Math.sin(ph);
        if (i === 0) CGContextMoveToPoint(ctx, x, y);
        else CGContextAddLineToPoint(ctx, x, y);
    }
    CGContextClosePath(ctx);
    CGContextFillPath(ctx);
}

- (void)mouseDown:(CPEvent)e
{
    if (target && action) [target performSelector:action withObject:tag2];
}

@end

@implementation AZCanvasView : CPView
{
    JSObject    editor @accessors;
    id          controller @accessors;
}

- (id)initWithFrame:(CGRect)aFrame
{
    self = [super initWithFrame:aFrame];
    if (self)
    {
        var c = document.createElement("canvas");
        c.width = 600;
        c.height = 600;
        c.style.position = "absolute";
        c.style.left = "0px";
        c.style.top = "0px";
        c.style.cursor = "crosshair";
        _DOMElement.appendChild(c);
        editor = new AZCorneaEditor(c);
        c.addEventListener("mousemove", function(e)
        {
            var r = c.getBoundingClientRect();
            editor.hover(e.clientX - r.left, e.clientY - r.top);
            AZFlush();
        });
    }
    return self;
}

- (CGPoint)_p:(CPEvent)e
{
    return [self convertPoint:[e locationInWindow] fromView:nil];
}

- (void)mouseDown:(CPEvent)e
{
    [controller _edSync];
    var p = [self _p:e];
    editor.pointer("down", p.x, p.y);
}

- (void)mouseDragged:(CPEvent)e
{
    var p = [self _p:e];
    editor.pointer("move", p.x, p.y);
}

- (void)mouseUp:(CPEvent)e
{
    var p = [self _p:e];
    editor.pointer("up", p.x, p.y);
}

@end

// --------------------------------------------------------------------------------
// AppController
// --------------------------------------------------------------------------------

@implementation AppController : CPObject
{
    CPWindow        theWindow;
    JSObject        config;
    JSObject        defaults;
    CPString        sampleMap;
    CPArray         fields;

    CPTabView       leftTabs;
    CPTabView       rightTabs;
    CPTextField     psfCaption;
    CPTextField     wfCaption;
    CPView          toolView;
    CPTextField     toolTitle;
    JSObject        tools;
    CPButton        simButton;
    CPTextField     statusField;
    CPProgressIndicator spinner;
    BOOL            busy;

    JSObject        views;       // Bildansichten nach Name
    JSObject        lastResult;
    float           zoom;
    CPTextField     scaleLabel;

    AZTableSource   metricsSource;
    CPTableView     metricsTable;
    CPTextView      notesView;

    CPTextField     tfFrom;
    CPTextField     tfTo;
    CPTextField     tfStep;

    // IOLMaster-Import
    JSObject        iolm;
    CPPopUpButton   iolmEye;
    CPTextField     iolmFile;
    CPTextField     iolmRefSE;
    CPTextField     iolmD0;
    CPTextField     iolmD1;
    JSObject        iolmChecks;
    JSObject        iolmRoles;
    CPTextView      iolmReport;
    JSObject        penta;          // Pentacam-Ausdruck: Bedienelemente und letztes Ergebnis

    // Hornhaut-Editor
    JSObject        ed;
    JSObject        edc;        // Bedienelemente
    CPTextField     edStatus;
    CPTextField     edSummary;

    // Hornhaut-OCT
    JSObject        oct;
}

- (void)applicationDidFinishLaunching:(CPNotification)aNotification
{
    fields = [];
    views = {};
    zoom = 1.0;
    iolm = { pdf: null, sources: [], roles: {} };
    AZLabelFont = [CPFont systemFontOfSize:12.0];

    theWindow = [[CPWindow alloc] initWithContentRect:CGRectMakeZero() styleMask:CPBorderlessBridgeWindowMask];
    var contentView = [theWindow contentView],
        bounds = [contentView bounds],
        W = CGRectGetWidth(bounds),
        H = CGRectGetHeight(bounds),
        leftW = 520.0,
        barH = 48.0;

    [contentView setBackgroundColor:[CPColor colorWithHexString:@"f4f4f4"]];

    [self _buildTopBar:contentView width:W height:barH];

    leftTabs = [[CPTabView alloc] initWithFrame:CGRectMake(4, barH, leftW - 8, H - barH - 4)];
    [leftTabs setAutoresizingMask:CPViewHeightSizable];
    [contentView addSubview:leftTabs];

    rightTabs = [[CPTabView alloc] initWithFrame:CGRectMake(leftW, barH, W - leftW - 4, H - barH - 4)];
    [rightTabs setDelegate:self];
    [rightTabs setAutoresizingMask:CPViewWidthSizable | CPViewHeightSizable];
    [contentView addSubview:rightTabs];

    [self _buildResultTabs];

    // Eingabewerkzeuge (Hornhaut-Editor, Hornhaut-OCT, IOLMaster) über die ganze Fensterbreite
    toolView = [[CPView alloc] initWithFrame:CGRectMake(4, barH, W - 8, H - barH - 4)];
    [toolView setAutoresizingMask:CPViewWidthSizable | CPViewHeightSizable];
    [toolView setBackgroundColor:[CPColor colorWithHexString:@"f4f4f4"]];
    [toolView setHidden:YES];
    [contentView addSubview:toolView];
    [self _buildToolView];

    [theWindow orderFront:self];

    [self setStatus:@"Lade Standardmodell …"];
    var me = self;
    fetch("api/defaults").then(function(r) { return r.json(); }).then(function(j)
    {
        defaults = j.config;
        sampleMap = j.sampleMap;
        config = AZCopy(defaults);
        [me _buildForms];
        [me _pullConfigIntoForms];
        [me setStatus:@"Bereit – Parameter wählen und „Simulieren“ drücken."];
        AZFlush();
        [me simulate:nil];
    }, function(e)
    {
        [me setStatus:@"Server nicht erreichbar: " + e];
        AZFlush();
    });
}

// --------------------------------------------------------------------------------
// Kopfleiste
// --------------------------------------------------------------------------------

- (void)_buildTopBar:(CPView)contentView width:(float)W height:(float)barH
{
    var bar = [[CPView alloc] initWithFrame:CGRectMake(0, 0, W, barH)];
    [bar setAutoresizingMask:CPViewWidthSizable];
    // helle Leiste: gut lesbar mit jedem Theme (Aristo2/Aristo3), dunkle Akzentlinie unten
    [bar setBackgroundColor:[CPColor colorWithHexString:@"e8eef5"]];
    [contentView addSubview:bar];
    var accent = [[CPView alloc] initWithFrame:CGRectMake(0, barH - 3, W, 3)];
    [accent setAutoresizingMask:CPViewWidthSizable];
    [accent setBackgroundColor:[CPColor colorWithHexString:@"1b3a5c"]];
    [bar addSubview:accent];

    var title = [CPTextField labelWithTitle:@"Digitaler Augenzwilling"];
    [title setFont:[CPFont boldSystemFontOfSize:18.0]];
    [title setTextColor:[CPColor colorWithHexString:@"1b3a5c"]];
    [title sizeToFit];
    [title setFrameOrigin:CGPointMake(14, 13)];
    [bar addSubview:title];

    var sub = [CPTextField labelWithTitle:@"physikalisches Augenmodell"];
    [sub setFont:[CPFont systemFontOfSize:11.0]];
    [sub setTextColor:[CPColor colorWithHexString:@"4a6785"]];
    [sub sizeToFit];
    [sub setFrameOrigin:CGPointMake(CGRectGetMaxX([title frame]) + 10, 19)];
    [bar addSubview:sub];

    var x = CGRectGetMaxX([sub frame]) + 24;
    simButton = [self _barButton:@"Simulieren" x:x action:@selector(simulate:) bar:bar width:110];
    [simButton setKeyEquivalent:CPCarriageReturnCharacter];
    x += 118;
    [self _barButton:@"Zurücksetzen" x:x action:@selector(resetDefaults:) bar:bar width:100];
    x += 108;
    [self _barButton:@"Speichern" x:x action:@selector(saveConfig:) bar:bar width:86];
    x += 94;
    [self _barButton:@"Laden" x:x action:@selector(loadConfig:) bar:bar width:70];
    x += 84;

    spinner = [[CPProgressIndicator alloc] initWithFrame:CGRectMake(x, 13, 22, 22)];
    [spinner setStyle:CPProgressIndicatorSpinningStyle];
    [spinner setDisplayedWhenStopped:NO];
    [bar addSubview:spinner];

    // Herkunft (rechts oben)
    var org = [CPTextField labelWithTitle:@"Klinik für Augenheilkunde · Universitätsklinikum Freiburg"];
    [org setFont:[CPFont boldSystemFontOfSize:11.0]];
    [org setTextColor:[CPColor colorWithHexString:@"1b3a5c"]];
    [org setAlignment:CPRightTextAlignment];
    [org setFrame:CGRectMake(W - 370, 6, 360, 16)];
    [org setAutoresizingMask:CPViewMinXMargin];
    [bar addSubview:org];
    var cr = [CPTextField labelWithTitle:@"© 2026 Prof. Dr. Daniel Böhringer · nur Forschung und Lehre"];
    [cr setFont:[CPFont systemFontOfSize:10.0]];
    [cr setTextColor:[CPColor colorWithHexString:@"4a6785"]];
    [cr setAlignment:CPRightTextAlignment];
    [cr setFrame:CGRectMake(W - 370, 22, 360, 16)];
    [cr setAutoresizingMask:CPViewMinXMargin];
    [bar addSubview:cr];

    statusField = [CPTextField labelWithTitle:@""];
    [statusField setFrame:CGRectMake(x + 30, 15, W - x - 40 - 370, 20)];
    [statusField setAutoresizingMask:CPViewWidthSizable];
    [statusField setTextColor:[CPColor colorWithHexString:@"191919"]];
    [statusField setFont:[CPFont systemFontOfSize:12.0]];
    [bar addSubview:statusField];
}

- (CPButton)_barButton:(CPString)t x:(float)x action:(SEL)a bar:(CPView)bar width:(float)w
{
    var b = [[CPButton alloc] initWithFrame:CGRectMake(x, 11, w, 24)];
    [b setTitle:t];
    [b setTarget:self];
    [b setAction:a];
    [bar addSubview:b];
    return b;
}

- (void)setStatus:(CPString)s
{
    var err = s.indexOf("Fehler") === 0;
    [statusField setStringValue:err ? s + @"  – angezeigte Ergebnisse sind veraltet!" : s];
    [statusField setTextColor:[CPColor colorWithHexString:err ? @"c0392b" : @"191919"]];
    [statusField setFont:err ? [CPFont boldSystemFontOfSize:12.0] : [CPFont systemFontOfSize:12.0]];
}

- (void)setBusy:(BOOL)b
{
    busy = b;
    if (b)
        [spinner startAnimation:self];
    else
        [spinner stopAnimation:self];
    [simButton setEnabled:!b];
}

// --------------------------------------------------------------------------------
// Parameterformulare
// --------------------------------------------------------------------------------

- (void)_buildForms
{
    var tabs = AZFormTabs();
    for (var t = 0; t < tabs.length; t++)
    {
        var item = [[CPTabViewItem alloc] initWithIdentifier:tabs[t][0]];
        [item setLabel:tabs[t][0]];
        var frame = [leftTabs bounds],
            scroll = [[CPScrollView alloc] initWithFrame:CGRectMake(0, 0, CGRectGetWidth(frame), CGRectGetHeight(frame) - 30)];
        [scroll setAutohidesScrollers:YES];
        [scroll setHasHorizontalScroller:NO];
        [scroll setAutoresizingMask:CPViewWidthSizable | CPViewHeightSizable];
        var doc = [[CPView alloc] initWithFrame:CGRectMake(0, 0, CGRectGetWidth(frame) - 18, 100)];
        // aufklappbare Abschnitte nur bei den Erkrankungen, sonst feste Überschriften
        AZTreeMode = tabs[t][0] === "Erkrankungen" || tabs[t][0] === "Linse/IOL" || tabs[t][0] === "KPL";
        var y = [self _buildRows:tabs[t][1] into:doc];
        AZTreeMode = false;
        [doc setFrameSize:CGSizeMake(CGRectGetWidth(frame) - 18, y + 20)];
        [scroll setDocumentView:doc];
        [item setView:scroll];
        [leftTabs addTabViewItem:item];
    }
}

- (float)_buildRows:(CPArray)rows into:(CPView)doc
{
    var y = 8, lx = 10, cx = 238, cw = 160;
    // Baumstruktur: "sec" = aufklappbarer Abschnitt, "sub" = aufklappbarer Unterabschnitt (z. B. Details)
    var tree = { doc: doc, items: [] }, sec = -1, sub = -1;
    for (var i = 0; i < rows.length; i++)
    {
        var r = rows[i], type = r[0], n0 = [[doc subviews] count], y0 = y;
        if (type === "sub")
        {
            // Unterabschnitt (z. B. Details): nur ein feiner Trenner, immer sichtbar
            y += 4;
            var dl = [[CPBox alloc] initWithFrame:CGRectMake(lx + 6, y + 2, 378, 1)];
            [dl setBoxType:CPBoxSeparator];
            [dl setAlphaValue:0.5];
            [doc addSubview:dl];
            y += 8;
            if (r[1])
            {
                // kleine Zwischenüberschrift (z. B. „Komplikationen“, „Details: Konusform“)
                var cap = [CPTextField labelWithTitle:r[1]];
                [cap setFont:[CPFont boldSystemFontOfSize:10.5]];
                [cap setTextColor:[CPColor colorWithHexString:@"5b7089"]];
                [cap setFrame:CGRectMake(lx + 6, y, 380, 15)];
                [doc addSubview:cap];
                y += 18;
            }
            else
                y += 2;
            var srow = { kind: "row", sec: sec, sub: -1, h: y - y0 };
            srow.views = [doc subviews].slice(n0);
            tree.items.push(srow);
            continue;
        }
        if (type === "sec")
        {
            y += 8;
            var key = "open." + r[1];
            // Schalter des Abschnitts: explizit (["sec", Titel, "pfad" oder "pfad=wert"]),
            // sonst die Checkbox „aktiv“ bzw. eine Checkbox direkt unter der Überschrift
            var enablePath = r[2] || null;
            for (var q = i + 1; !enablePath && q < rows.length && rows[q][0] !== "sec"; q++)
                if (rows[q][0] === "chk" && (rows[q][1] === "aktiv" || q === i + 1)) { enablePath = rows[q][2]; break; }
            // aufklappbar nur Abschnitte mit Schalter in den Baum-Reitern (Erkrankungen, Linse/IOL)
            var collapsible = AZTreeMode && !!enablePath;
            var open = collapsible ? AZLoad(key, false) : true;
            var b = null;
            if (collapsible)
            {
                var tri = [[AZDisclosure alloc] initWithFrame:CGRectMake(lx - 2, y + 4, 14, 14)];
                [doc addSubview:tri];
                b = [[CPButton alloc] initWithFrame:CGRectMake(lx + 14, y, 376, 22)];
                [b setBordered:NO];
                [b setAlignment:CPLeftTextAlignment];
                [b setFont:[CPFont boldSystemFontOfSize:13.0]];
                [b setTextColor:[CPColor colorWithHexString:@"1b3a5c"]];
                [b setTarget:self];
                [b setAction:@selector(_toggleTreeItem:)];
                [doc addSubview:b];
            }
            else
            {
                var hl = [CPTextField labelWithTitle:r[1]];
                [hl setFont:[CPFont boldSystemFontOfSize:13.0]];
                [hl setTextColor:[CPColor colorWithHexString:@"1b3a5c"]];
                [hl setFrame:CGRectMake(lx, y + 2, 380, 20)];
                [doc addSubview:hl];
            }
            var line = [[CPBox alloc] initWithFrame:CGRectMake(lx, y + 23, 390, 1)];
            [line setBoxType:CPBoxSeparator];
            [doc addSubview:line];
            y += 30;
            var it = { kind: "sec", title: r[1], open: open, key: key, button: b, enablePath: enablePath };
            if (b)
            {
                b._azTree = tree;
                b._azItem = it;
                it.tri = tri;
                [tri setTarget:self action:@selector(_toggleTreeItem:) sender:b];
                [tri setOpen:open animate:NO];
                    }
            sec = tree.items.length;
            tree.items.push(it);
            it.views = [doc subviews].slice(n0);
            it.h = y - y0;
            it.sec = sec;
            it.sub = -1;
            continue;
        }
        else if (type === "num" || type === "list")
        {
            [self _label:r[1] at:CGPointMake(lx, y + 4) into:doc];
            var f = [[CPTextField alloc] initWithFrame:CGRectMake(cx, y, type === "num" ? cw - 20 : cw, 26)];
            [f setEditable:YES];
            [f setBezeled:YES];
            [f setAlignment:CPRightTextAlignment];
            [f setDelegate:self];
            [doc addSubview:f];
            var rng = (type === "num" && r[3] && r[3].length === 2) ? r[3] : (/\(S 0–1\)/.test(r[1]) ? [0, 1] : null);
            var entry = { type: type, path: r[2], control: f, range: rng, label: r[1] };
            fields.push(entry);
            if (type === "num")
                [self _addStepperFor:entry at:CGPointMake(cx + cw - 19, y + 1) into:doc];
            y += 30;
        }
        else if (type === "chk")
        {
            var cb = [CPCheckBox checkBoxWithTitle:r[1]];
            [cb setFrameOrigin:CGPointMake(lx, y + 3)];
            [cb sizeToFit];
            cb._azPath = r[2];
            [cb setTarget:self];
            [cb setAction:@selector(_chkChanged:)];
            [doc addSubview:cb];
            fields.push({ type: type, path: r[2], control: cb });
            y += 26;
        }
        else if (type === "pop")
        {
            [self _label:r[1] at:CGPointMake(lx, y + 4) into:doc width:150];
            var p = [[CPPopUpButton alloc] initWithFrame:CGRectMake(cx - 78, y, cw + 78, 26) pullsDown:NO];
            for (var k = 0; k < r[3].length; k++)
            {
                [p addItemWithTitle:r[3][k][1]];
                [[p lastItem] setRepresentedObject:r[3][k][0]];
            }
            p._azPath = r[2];
            [p setTarget:self];
            [p setAction:@selector(_popChanged:)];
            [doc addSubview:p];
            fields.push({ type: type, path: r[2], control: p, options: r[3] });
            y += 30;
        }
        else if (type === "file")
        {
            [self _label:r[1] at:CGPointMake(lx, y + 4) into:doc];
            var b = [[CPButton alloc] initWithFrame:CGRectMake(cx, y, 96, 24)];
            [b setTitle:@"Datei …"];
            var x = [[CPButton alloc] initWithFrame:CGRectMake(cx + 102, y, 58, 24)];
            [x setTitle:@"leeren"];
            var info = [CPTextField labelWithTitle:@""];
            [info setFrame:CGRectMake(lx + 10, y + 26, 380, 16)];
            [info setFont:[CPFont systemFontOfSize:10.0]];
            [info setTextColor:[CPColor grayColor]];
            var entry = { type: type, path: r[2], control: info, accept: r[3], mode: r[4] };
            [b setTarget:self];
            [b setAction:@selector(pickFile:)];
            [b setTag:fields.length];
            [x setTarget:self];
            [x setAction:@selector(clearFile:)];
            [x setTag:fields.length];
            fields.push(entry);
            [doc addSubview:b];
            [doc addSubview:x];
            [doc addSubview:info];
            y += 46;
        }
        else if (type === "btn")
        {
            // optional: Zahlenfeld rechts neben dem Knopf (z. B. berechnete IOL-Stärke)
            var bw = r[3] ? (cx - lx - 8) : 388;
            var bb = [[CPButton alloc] initWithFrame:CGRectMake(lx, y + 1, bw, 24)];
            [bb setTitle:r[1]];
            [bb setTarget:self];
            [bb setAction:CPSelectorFromString(r[2])];
            [doc addSubview:bb];
            if (r[3])
            {
                var bf = [[CPTextField alloc] initWithFrame:CGRectMake(cx, y, cw - 20, 26)];
                [bf setEditable:YES];
                [bf setBezeled:YES];
                [bf setAlignment:CPRightTextAlignment];
                [bf setDelegate:self];
                [doc addSubview:bf];
                var be = { type: "num", path: r[3], control: bf, range: null, label: "Brechkraft (dpt)" };
                fields.push(be);
                [self _addStepperFor:be at:CGPointMake(cx + cw - 19, y + 1) into:doc];
                var unit = [CPTextField labelWithTitle:@"dpt"];
                [unit setFont:[CPFont systemFontOfSize:11.0]];
                [unit setTextColor:[CPColor grayColor]];
                [unit setFrameOrigin:CGPointMake(cx + cw + 3, y + 6)];
                [unit sizeToFit];
                [doc addSubview:unit];
            }
            y += 32;
        }
        else if (type === "note")
        {
            var n = [CPTextField labelWithTitle:r[1]];
            [n setLineBreakMode:CPLineBreakByWordWrapping];
            [n setFont:[CPFont systemFontOfSize:11.0]];
            [n setTextColor:[CPColor grayColor]];
            var nh = Math.max(1, Math.ceil(r[1].length / 66)) * 14 + 4;
            [n setFrame:CGRectMake(lx, y, 388, nh)];
            [doc addSubview:n];
            y += nh + 4;
        }
        else if (type === "preset")
        {
            var pp = [[CPPopUpButton alloc] initWithFrame:CGRectMake(lx, y, 300, 26) pullsDown:NO];
            var presets = AZPresets();
            for (var k = 0; k < presets.length; k++)
                [pp addItemWithTitle:presets[k][0]];
            [doc addSubview:pp];
            var lb = [[CPButton alloc] initWithFrame:CGRectMake(lx + 306, y, 82, 26)];
            [lb setTitle:@"Laden"];
            [lb setTarget:self];
            [lb setAction:@selector(loadPreset:)];
            [doc addSubview:lb];
            fields.push({ type: "presetpop", control: pp });
            y += 32;
        }
        var row = { kind: "row", sec: sec, sub: sub, h: y - y0 };
        row.views = [doc subviews].slice(n0);
        tree.items.push(row);
    }
    // Ausgangslagen merken
    for (var k = 0; k < tree.items.length; k++)
    {
        var t = tree.items[k];
        t.origins = t.views.map(function(v) { var o = [v frame].origin; return { x: o.x, y: o.y }; });
    }
    var yy = 8;
    for (var k = 0; k < tree.items.length; k++)
    {
        tree.items[k].y0 = yy;
        yy += tree.items[k].h;
    }
    AZTrees.push(tree);
    return [self _layoutTree:tree];
}

// Stepper hinter Zahlenfeldern: ein Klick ändert den Wert um eine sinnvolle Schrittweite und
// rechnet kurz danach neu (Bild und Schnittbild); gedrückt halten wiederholt.
- (void)_addStepperFor:(Object)entry at:(CGPoint)p into:(CPView)doc
{
    var st = [[CPStepper alloc] initWithFrame:CGRectMake(p.x, p.y, 19, 25)];
    // Richtung aus der Änderung gegenüber dem letzten Stand (Mitte eines großen Bereichs, nie am Anschlag)
    [st setMinValue:0];
    [st setMaxValue:2000000];
    [st setIncrement:1];
    [st setValueWraps:NO];
    [st setAutorepeat:YES];
    [st setDoubleValue:1000000];
    st._azLast = 1000000;
    st._azEntry = entry;
    [st setTarget:self];
    [st setAction:@selector(_stepped:)];
    [doc addSubview:st];
    entry.stepper = st;
}

- (void)_stepped:(id)sender
{
    var cur = [sender doubleValue], f = sender._azEntry;
    if (cur === sender._azLast || !f) return;
    var dir = cur > sender._azLast ? 1 : -1;
    if (cur < 1000 || cur > 1999000)
    {
        cur = 1000000;
        [sender setDoubleValue:cur];
    }
    sender._azLast = cur;
    var v = parseFloat([f.control stringValue].replace(",", ".").trim());
    if (isNaN(v)) v = 0;
    var step = AZStepFor(f.label, f.range, v);
    // auf das Raster der Schrittweite legen (aus 0,33 wird mit 0,1 → 0,4 bzw. 0,3)
    var n = dir > 0 ? Math.floor(v / step + 1e-9) + 1 : Math.ceil(v / step - 1e-9) - 1;
    var nv = n * step;
    if (f.range)
        nv = Math.min(f.range[1], Math.max(f.range[0], nv));
    var dec = Math.max(0, Math.ceil(-Math.log(step) / Math.LN10 - 1e-9));
    [f.control setStringValue:String(parseFloat(nv.toFixed(dec))).replace(".", ",")];
    [self _schematicSoon];
    [self _simulateSoon];
}

- (void)_simulateSoon
{
    if (AZSimTimer) clearTimeout(AZSimTimer);
    var me = self;
    var go = function()
    {
        AZSimTimer = null;
        if (busy) { AZSimTimer = setTimeout(go, 300); return; }
        [me simulate:nil];
        [[CPRunLoop currentRunLoop] limitDateForMode:CPDefaultRunLoopMode];
    };
    AZSimTimer = setTimeout(go, 600);
}

- (void)_chkChanged:(id)sender
{
    if (config && sender._azPath)
        AZSet(config, sender._azPath, [sender state] === CPOnState);
    [self _refreshTrees];
    [self _schematicSoon];
}

- (void)_popChanged:(id)sender
{
    if (config && sender._azPath)
        AZSet(config, sender._azPath, [[sender selectedItem] representedObject]);
    [self _refreshTrees];
    [self _schematicSoon];
}

// --------------------------------------------------------------------------------
// Schnittbild live: beim Wählen des Reiters und nach Eingaben, solange er sichtbar ist
// --------------------------------------------------------------------------------

- (void)controlTextDidEndEditing:(CPNotification)n
{
    [self _schematicSoon];
}

- (BOOL)_schematicVisible
{
    return rightTabs && [[rightTabs selectedTabViewItem] label] === "Schnittbild" && (!toolView || [toolView isHidden]);
}

- (void)_schematicSoon
{
    if (![self _schematicVisible]) return;
    if (AZSchemTimer) clearTimeout(AZSchemTimer);
    var me = self;
    AZSchemTimer = setTimeout(function() { AZSchemTimer = null; [me refreshSchematic]; [[CPRunLoop currentRunLoop] limitDateForMode:CPDefaultRunLoopMode]; }, 450);
}

- (void)refreshSchematic
{
    if (!config) return;
    AZQuietPush = true;
    [self _pushFormsIntoConfig];
    AZQuietPush = false;
    var payload = AZCopy(config);
    if (payload.cornea) payload.cornea.editor = null;
    var key = JSON.stringify(payload);
    if (key === AZSchemKey) return;
    var seq = ++AZSchemSeq, me = self;
    AZPost("api/schematic", payload, function(r)
    {
        if (seq !== AZSchemSeq) return;   // veraltete Antwort
        AZSchemKey = key;
        [me _showImage:"schematic" url:AZSvgURL(r.schematicSvg) size:AZSvgSize(r.schematicSvg) zoom:[me _fitZoom:AZSvgSize(r.schematicSvg).width]];
    }, function(e)
    {
        if (seq !== AZSchemSeq) return;
        [me setStatus:@"Schnittbild: " + e];
    });
}

- (void)_refreshTrees
{
    for (var i = 0; i < AZTrees.length; i++)
        [self _layoutTree:AZTrees[i]];
}

- (float)_layoutTree:(JSObject)tree
{
    return [self _layoutTree:tree animate:NO];
}

- (float)_layoutTree:(JSObject)tree animate:(BOOL)animate
{
    var y = 8, items = tree.items, moves = [];
    for (var k = 0; k < items.length; k++)
    {
        var t = items[k], vis = true;
        if (t.kind !== "sec" && t.sec >= 0 && !items[t.sec].open) vis = false;
        if (t.kind === "sec") t.bottomY = y + t.h;
        if (t.button)
        {
            var on = t.enablePath && config && AZIsOn(config, t.enablePath);
            [t.button setTitle:t.title + (on ? "   ● aktiv" : "")];
            if (t.tri) [t.tri setOpen:t.open animate:animate];
        }
        for (var j = 0; j < t.views.length; j++)
        {
            var v = t.views[j], to = { x: t.origins[j].x, y: t.origins[j].y - t.y0 + y };
            if (!animate)
            {
                [v setHidden:!vis];
                [v setAlphaValue:1];
                if (vis) [v setFrameOrigin:CGPointMake(to.x, to.y)];
                continue;
            }
            var was = ![v isHidden], from = [v frame].origin;
            if (vis && !was)
                moves.push({ v: v, x: to.x, y1: to.y, kind: "in", top: t.sec >= 0 ? items[t.sec].bottomY : 0 });
            else if (!vis && was)
                moves.push({ v: v, x: from.x, y0: from.y, kind: "out" });
            else if (vis)
                moves.push({ v: v, x: to.x, y0: from.y, y1: to.y, kind: "move" });
        }
        if (vis) y += t.h;
    }
    var f = [tree.doc frame], H = y + 20;
    if (!animate || !moves.length)
    {
        tree.lastY = y;
        [tree.doc setFrameSize:CGSizeMake(CGRectGetWidth(f), H)];
        return y;
    }
    // Auf- und Zuklappen wie eine Schublade: neue Zeilen gleiten mit den nachfolgenden Abschnitten mit
    // und werden erst in der zweiten Hälfte eingeblendet; wegfallende verblassen schnell.
    var dH = Math.abs(y - (tree.lastY || y));
    for (var m = 0; m < moves.length; m++)
    {
        var mv = moves[m];
        if (mv.kind === "in")
        {
            mv.y0 = Math.max(mv.top - 6, mv.y1 - dH); // nicht über die eigene Abschnittsüberschrift hinaus
            [mv.v setFrameOrigin:CGPointMake(mv.x, mv.y0)];
            [mv.v setAlphaValue:0];
            [mv.v setHidden:NO];
        }
        else if (mv.kind === "out")
            mv.y1 = mv.y0 - dH;
    }
    tree.lastY = y;
    [tree.doc setFrameSize:CGSizeMake(CGRectGetWidth(f), MAX(H, CGRectGetHeight(f)))];
    var t0 = Date.now(), dur = 260, me = self;
    tree.anim = (tree.anim || 0) + 1;
    var id = tree.anim;
    var step = function()
    {
        if (tree.anim !== id) return;
        var p = Math.min(1, (Date.now() - t0) / dur), e = p < 0.5 ? 2 * p * p : 1 - Math.pow(-2 * p + 2, 2) / 2;
        for (var m = 0; m < moves.length; m++)
        {
            var mv = moves[m];
            [mv.v setFrameOrigin:CGPointMake(mv.x, mv.y0 + (mv.y1 - mv.y0) * e)];
            if (mv.kind === "in") [mv.v setAlphaValue:Math.max(0, Math.min(1, (e - 0.45) / 0.55))];
            else if (mv.kind === "out") [mv.v setAlphaValue:Math.max(0, 1 - e / 0.35)];
        }
        if (p < 1)
            window.requestAnimationFrame(step);
        else
        {
            for (var m = 0; m < moves.length; m++)
                if (moves[m].kind === "out") { [moves[m].v setHidden:YES]; [moves[m].v setAlphaValue:1]; }
                else [moves[m].v setAlphaValue:1];
            [tree.doc setFrameSize:CGSizeMake(CGRectGetWidth([tree.doc frame]), H)];
        }
        AZFlush();
    };
    window.requestAnimationFrame(step);
    return y;
}

- (void)_toggleTreeItem:(id)sender
{
    var it = sender._azItem;
    it.open = !it.open;
    AZStore(it.key, it.open);
    [self _layoutTree:sender._azTree animate:YES];
}

- (void)_label:(CPString)t at:(CGPoint)p into:(CPView)doc
{
    [self _label:t at:p into:doc width:226];
}

- (void)_label:(CPString)t at:(CGPoint)p into:(CPView)doc width:(float)lw
{
    var l = [CPTextField labelWithTitle:t];
    [l setFont:AZLabelFont];
    // lange Bezeichnungen: Schrift schrittweise verkleinern statt abschneiden; voller Text als Tooltip
    var fs = [AZLabelFont size];
    while (fs > 9.5 && [t sizeWithFont:[CPFont systemFontOfSize:fs]].width > lw - 6)
        fs -= 0.5;
    if (fs < [AZLabelFont size])
        [l setFont:[CPFont systemFontOfSize:fs]];
    [l setFrame:CGRectMake(p.x, p.y + ([AZLabelFont size] - fs) * 0.6, lw, 20)];
    [l setLineBreakMode:CPLineBreakByTruncatingTail];
    [l setToolTip:t];
    [doc addSubview:l];
}

- (void)_pullConfigIntoForms
{
    // Altformat: keratoplasty.type → Schalter je Verfahren (kombinierbar)
    var kp = config && config.keratoplasty;
    if (kp && kp.type && kp.type !== "none" && kp[kp.type])
        kp[kp.type].enable = true;
    if (kp) delete kp.type;
    // Ödemprognose (Zander): Schalter bei DMEK, Befunde im Abschnitt Fuchs (frühere Ablagen übernehmen)
    var fu = config && config.cornea && config.cornea.fuchs;
    if (fu && kp && kp.dmek)
    {
        var oz = (fu.zander && fu.zander.enable) ? fu.zander : (kp.dmek.zander && kp.dmek.zander.measured ? kp.dmek.zander : null);
        if (fu.zander && fu.zander.enable) kp.dmek.zander = { enable: true };
        if (oz && oz.measured)
        {
            fu.postDepressionUm = oz.postDepressionUm || 0;
            fu.isopachs = oz.parallelIsopachs ? "parallel" : "nonparallel";
        }
        if (oz && oz.antBackscatterSu && oz.antBackscatterSu !== 1800 && !fu.antBackscatterSu) fu.antBackscatterSu = oz.antBackscatterSu;
        if (oz && oz.postBackscatterSu && oz.postBackscatterSu !== 1050 && !fu.postBackscatterSu) fu.postBackscatterSu = oz.postBackscatterSu;
        delete fu.zander;
    }
    for (var i = 0; i < fields.length; i++)
    {
        var f = fields[i];
        if (!f.path) continue;
        var v = AZGet(config, f.path);
        if (f.type === "num")
            [f.control setStringValue:(v === undefined || v === null) ? @"" : String(v).replace(".", ",")];
        else if (f.type === "list")
            [f.control setStringValue:(v || []).map(function(x) { return String(x).replace(".", ","); }).join("; ")];
        else if (f.type === "chk")
            [f.control setState:v ? CPOnState : CPOffState];
        else if (f.type === "pop")
        {
            var idx = 0;
            for (var k = 0; k < f.options.length; k++)
                if (f.options[k][0] == v) idx = k;
            [f.control selectItemAtIndex:idx];
        }
        else if (f.type === "file")
            [f.control setStringValue:v ? ("geladen: " + Math.round(v.length / 1024) + " kB") : @"keine Datei"];
    }
    if (ed)
        [self _edSync];
    [self _refreshTrees];
}

- (void)_pushFormsIntoConfig
{
    var clamped = [];
    if (ed)
    {
        var use = [edc.use state] === CPOnState;
        config.cornea.layers = use ? ed.toLayerMaps() : [];
        config.cornea.editor = ed.isEmpty() && !ed.bg ? null : ed.exportProject(true);
    }
    for (var i = 0; i < fields.length; i++)
    {
        var f = fields[i];
        if (!f.path) continue;
        if (f.type === "num")
        {
            var s = [f.control stringValue].replace(",", ".").trim(),
                v = parseFloat(s);
            if (!isNaN(v))
            {
                if (f.range && (v < f.range[0] || v > f.range[1]))
                {
                    v = Math.min(f.range[1], Math.max(f.range[0], v));
                    if (!AZQuietPush)
                        [f.control setStringValue:String(v).replace(".", ",")];
                    clamped.push((f.label || f.path).replace(/ \(.*$/, "") + " → " + String(v).replace(".", ","));
                }
                AZSet(config, f.path, v);
            }
        }
        else if (f.type === "list")
        {
            var parts = [f.control stringValue].split(/[;\s]+/).map(function(x) { return parseFloat(x.replace(",", ".")); }).filter(function(x) { return !isNaN(x) && x > 0; });
            AZSet(config, f.path, parts);
        }
        else if (f.type === "chk")
            AZSet(config, f.path, [f.control state] === CPOnState);
        else if (f.type === "pop")
            AZSet(config, f.path, [[f.control selectedItem] representedObject]);
    }
    window.AZClamped = clamped;
    [self _refreshTrees];
}

- (void)pickFile:(id)sender
{
    var f = fields[[sender tag]], me = self;
    AZPickFile(f.accept, f.mode, function(data, name, size)
    {
        if (f.path === "image.dataUrl")
        {
            // Fotos: Ausrichtung (EXIF) wie im Browser übernehmen und auf höchstens 2400 px verkleinern
            AZPrepPhoto(data, 2400, function(d2, w, h)
            {
                AZSet(config, f.path, d2 || data);
                [f.control setStringValue:name + (w ? " (" + w + " × " + h + " px)" : "")];
                [me _pushFormsIntoConfig];
                AZSet(config, f.path, d2 || data);
                AZSet(config, "image.source", "upload");
                if (config.image.widthArcmin <= 60)
                    AZSet(config, "image.widthArcmin", 600);
                [me _pullConfigIntoForms];
                [me setStatus:@"Bild geladen – Bildbreite " + config.image.widthArcmin + "′ (" + AZFmt(config.image.widthArcmin / 60, 1) + "° Sehwinkel)."];
                AZFlush();
                [me _simulateSoon];
            });
            return;
        }
        AZSet(config, f.path, data);
        [f.control setStringValue:name + " (" + Math.round(size / 1024) + " kB)"];
        if (f.path === "image.dataUrl")
        {
            AZSet(config, "image.source", "upload");
            [me _pushFormsIntoConfig];
            AZSet(config, "image.source", "upload");
            [me _pullConfigIntoForms];
        }
        if (f.path.indexOf("cornea.maps.") === 0)
        {
            var key = f.path.replace(".csv", ".enable");
            AZSet(config, key, true);
            [me _pushFormsIntoConfig];
            AZSet(config, key, true);
            [me _pullConfigIntoForms];
        }
    });
}

- (void)clearFile:(id)sender
{
    var f = fields[[sender tag]];
    AZSet(config, f.path, "");
    [f.control setStringValue:@"keine Datei"];
}

- (void)loadSampleMap:(id)sender
{
    [self _pushFormsIntoConfig];
    config.cornea.maps.anterior.csv = sampleMap;
    config.cornea.maps.anterior.enable = true;
    config.cornea.maps.anterior.kind = "elevation_bfs";
    config.cornea.maps.anterior.units = "um";
    config.cornea.maps.anterior.bfsR = 7.6;
    config.view.pupilMm = Math.max(config.view.pupilMm, 5);
    [self _pullConfigIntoForms];
    [self setStatus:@"Beispiel-Höhenkarte (Keratokonus, rel. BFS 7,60 mm) geladen."];
}

- (void)loadPreset:(id)sender
{
    var pop = nil;
    for (var i = 0; i < fields.length; i++)
        if (fields[i].type === "presetpop") pop = fields[i].control;
    var idx = [pop indexOfSelectedItem],
        presets = AZPresets();
    // Vorlage betrifft das Auge, nicht das Testbild: ein geladenes Foto bzw. die gewählte Vorlage bleibt
    [self _pushFormsIntoConfig];
    var keepImage = config && config.image ? AZCopy(config.image) : null;
    config = AZCopy(defaults);
    if (keepImage)
        config.image = keepImage;
    presets[idx][1](config);
    [self _pullConfigIntoForms];
    [self setStatus:@"Beispielfall „" + presets[idx][0] + "“ geladen."];
    [self simulate:nil];
}

- (void)resetDefaults:(id)sender
{
    config = AZCopy(defaults);
    [self _pullConfigIntoForms];
    [self setStatus:@"Standardwerte wiederhergestellt."];
}

- (void)saveConfig:(id)sender
{
    [self _pushFormsIntoConfig];
    AZDownload("augenzwilling-konfiguration.json", JSON.stringify(config, null, 2));
}

- (void)loadConfig:(id)sender
{
    var me = self;
    AZPickFile(".json,application/json", "text", function(text, name)
    {
        try
        {
            var c = JSON.parse(text), base = AZCopy(defaults);
            // rekursiv über Standardwerte legen (fehlende Felder bleiben erhalten)
            (function merge(dst, src) {
                for (var k in src)
                    if (src[k] !== null && typeof src[k] === "object" && !Array.isArray(src[k]) && typeof dst[k] === "object")
                        merge(dst[k], src[k]);
                    else
                        dst[k] = src[k];
            })(base, c);
            config = base;
            [me _pullConfigIntoForms];
            if (ed)
            {
                ed.importProject(config.cornea && config.cornea.editor ? config.cornea.editor : null, function() { [me _edChanged]; AZFlush(); });
            }
            [me setStatus:@"Konfiguration „" + name + "“ geladen."];
        }
        catch (e)
        {
            [me setStatus:@"Datei ist keine gültige Konfiguration: " + e];
        }
    });
}

- (void)useIOL:(id)sender
{
    [self _pushFormsIntoConfig];
    AZSet(config, "lens.type", "iol");
    [self _pullConfigIntoForms];
    [self _refreshTrees];
    [self setStatus:@"Linsenstatus: pseudophak – IOL im Kapselsack"];
    [self _schematicSoon];
}

- (void)solveIOL:(id)sender
{
    [self _pushFormsIntoConfig];
    var me = self;
    [self setBusy:YES];
    [self setStatus:@"Berechne IOL-Stärke …"];
    AZPost("api/solveiol", config, function(j)
    {
        [me setBusy:NO];
        config.lens.iol.powerD = Math.round(j.power * 2) / 2;
        config.lens.iol.autoPower = false;
        [me _pullConfigIntoForms];
        [me setStatus:@"IOL-Stärke für Zielrefraktion: " + AZFmt(j.power, 2) + " dpt (eingetragen: " + AZFmt(config.lens.iol.powerD, 1) + " dpt)."];
    }, function(e) { [me setBusy:NO]; [me setStatus:@"Fehler: " + e]; });
}

- (void)adoptRefractionCL:(id)sender
{
    if (!lastResult || !lastResult.refraction)
    {
        [self setStatus:@"Bitte zuerst simulieren."];
        return;
    }
    [self _pushFormsIntoConfig];
    var r = lastResult.refraction, k = config.contact, d = 0.012;
    if (!k.enable)
    {
        [self setStatus:@"Zuerst „Kontaktlinse tragen“ aktivieren und simulieren (Überrefraktion über der Linse)."];
        return;
    }
    var toC = function(F) { return F / (1 - d * F); };
    var s1 = toC(r.sphSpec), s2 = toC(r.sphSpec + r.cylSpec);
    if (k.type === "soft")
    {
        // Powervektor-Addition zur vorhandenen Linse
        var a1 = (k.axis || 0) * Math.PI / 90, a2 = r.axis * Math.PI / 90, c2 = s2 - s1;
        var M = k.sph + k.cyl / 2 + s1 + c2 / 2;
        var j0 = -k.cyl / 2 * Math.cos(a1) - c2 / 2 * Math.cos(a2), j45 = -k.cyl / 2 * Math.sin(a1) - c2 / 2 * Math.sin(a2);
        var cyl = -2 * Math.sqrt(j0 * j0 + j45 * j45), ax = Math.atan2(j45, j0) * 90 / Math.PI;
        if (ax <= 0) ax += 180;
        k.sph = Math.round((M - cyl / 2) * 4) / 4;
        k.cyl = Math.round(cyl * 4) / 4;
        k.axis = Math.round(ax);
    }
    else
        k.sph = Math.round((k.sph + (s1 + s2) / 2) * 4) / 4;
    [self _pullConfigIntoForms];
    [self setStatus:@"Kontaktlinse: " + AZFmt(k.sph, 2) + (k.type === "soft" ? " / " + AZFmt(k.cyl, 2) + " × " + k.axis + "°" : "") + " dpt – simuliere …"];
    [self simulate:nil];
}

- (void)adoptRefraction:(id)sender
{
    if (!lastResult || !lastResult.refraction)
    {
        [self setStatus:@"Bitte zuerst simulieren."];
        return;
    }
    [self _pushFormsIntoConfig];
    var r = lastResult.refraction, s = config.spectacles;
    // gemessene Überrefraktion zur vorhandenen Brille addieren (Näherung für kleine Werte)
    var sph = (s.enable ? s.sph : 0) + r.sphSpec, cyl = r.cylSpec, ax = r.axis;
    if (s.enable && s.cyl)
    {
        // Zylinderaddition über Powervektoren
        var a1 = s.axis * Math.PI / 90, a2 = ax * Math.PI / 90;
        var j0 = -s.cyl / 2 * Math.cos(a1) - cyl / 2 * Math.cos(a2), j45 = -s.cyl / 2 * Math.sin(a1) - cyl / 2 * Math.sin(a2);
        var M = s.sph + s.cyl / 2 + r.sphSpec + r.cylSpec / 2;
        cyl = -2 * Math.sqrt(j0 * j0 + j45 * j45);
        ax = Math.atan2(j45, j0) * 90 / Math.PI;
        if (ax <= 0) ax += 180;
        sph = M - cyl / 2;
    }
    s.enable = true;
    s.sph = Math.round(sph * 4) / 4;
    s.cyl = Math.round(cyl * 4) / 4;
    s.axis = Math.round(ax);
    [self _pullConfigIntoForms];
    [self setStatus:@"Brille gesetzt: " + AZFmt(s.sph, 2) + " / " + AZFmt(s.cyl, 2) + " × " + s.axis + "° – bitte erneut simulieren."];
}

// --------------------------------------------------------------------------------
// Ergebnis-Tabs
// --------------------------------------------------------------------------------

- (CPScrollView)_imageScroll:(CPString)name frame:(CGRect)f
{
    var sv = [[CPScrollView alloc] initWithFrame:f];
    [sv setAutoresizingMask:CPViewWidthSizable | CPViewHeightSizable];
    [sv setAutohidesScrollers:YES];
    [[sv contentView] setBackgroundColor:[CPColor whiteColor]];
    var iv = [[CPImageView alloc] initWithFrame:CGRectMake(0, 0, 10, 10)];
    [iv setImageScaling:CPImageScaleAxesIndependently];
    [sv setDocumentView:iv];
    views[name] = iv;
    return sv;
}

- (void)_tab:(CPString)label view:(CPView)v
{
    var item = [[CPTabViewItem alloc] initWithIdentifier:label];
    [item setLabel:label];
    // Inhalt unter die Reiterleiste schieben
    var f = [v frame], wrap = [[CPView alloc] initWithFrame:CGRectMake(0, 0, CGRectGetWidth(f), CGRectGetHeight(f))];
    [v setFrame:CGRectMake(0, 16, CGRectGetWidth(f), CGRectGetHeight(f) - 16)];
    [v setAutoresizingMask:CPViewWidthSizable | CPViewHeightSizable];
    [wrap addSubview:v];
    v = wrap;
    [item setView:v];
    [rightTabs addTabViewItem:item];
}

- (void)_buildResultTabs
{
    var b = [rightTabs bounds],
        W = CGRectGetWidth(b), H = CGRectGetHeight(b) - 30;

    // Netzhautbild
    var c1 = [[CPView alloc] initWithFrame:CGRectMake(0, 0, W, H)];
    var zl = [CPTextField labelWithTitle:@"Zoom:"];
    [zl setFrameOrigin:CGPointMake(10, 10)];
    [c1 addSubview:zl];
    var zp = [[CPPopUpButton alloc] initWithFrame:CGRectMake(58, 5, 90, 26) pullsDown:NO];
    [zp addItemsWithTitles:["50 %", "75 %", "100 %", "150 %", "200 %", "300 %"]];
    [zp selectItemAtIndex:2];
    [zp setTarget:self];
    [zp setAction:@selector(changeZoom:)];
    [c1 addSubview:zp];
    scaleLabel = [CPTextField labelWithTitle:@""];
    [scaleLabel setFrame:CGRectMake(160, 10, W - 170, 20)];
    [scaleLabel setAutoresizingMask:CPViewWidthSizable];
    [scaleLabel setTextColor:[CPColor colorWithHexString:@"666666"]];
    [c1 addSubview:scaleLabel];
    [c1 addSubview:[self _imageScroll:"retina" frame:CGRectMake(0, 36, W, H - 36)]];
    [self _tab:@"Netzhautbild" view:c1];

    [self _tab:@"Vorlage" view:[self _imageScroll:"input" frame:CGRectMake(0, 0, W, H)]];

    // PSF & Wellenfront nebeneinander
    var c3 = [[CPView alloc] initWithFrame:CGRectMake(0, 0, W, H)];
    var t1 = [CPTextField labelWithTitle:@"Punktbildfunktion wie wahrgenommen (log., ±12′, Strich = 5′)"];
    psfCaption = t1;
    [t1 setFrame:CGRectMake(10, 8, 420, 20)];
    [c3 addSubview:t1];
    var t2 = [CPTextField labelWithTitle:@"Wellenfront ohne Piston/Tilt (blau –, rot +)"];
    wfCaption = t2;
    [t2 setFrame:CGRectMake(470, 8, 400, 20)];
    [c3 addSubview:t2];
    var psf = [[CPImageView alloc] initWithFrame:CGRectMake(10, 32, 440, 440)];
    [psf setImageScaling:CPImageScaleProportionallyUpOrDown];
    [c3 addSubview:psf];
    views.psf = psf;
    var wf = [[CPImageView alloc] initWithFrame:CGRectMake(470, 32, 440, 440)];
    [wf setImageScaling:CPImageScaleProportionallyUpOrDown];
    [c3 addSubview:wf];
    views.wavefront = wf;
    [self _tab:@"PSF/Wellenfront" view:c3];

    // MTF & Zernike
    var sv4 = [[CPScrollView alloc] initWithFrame:CGRectMake(0, 0, W, H)];
    [sv4 setAutoresizingMask:CPViewWidthSizable | CPViewHeightSizable];
    [sv4 setAutohidesScrollers:YES];
    var d4 = [[CPView alloc] initWithFrame:CGRectMake(0, 0, 640, 700)];
    var mtf = [[CPImageView alloc] initWithFrame:CGRectMake(10, 10, 620, 340)];
    var zer = [[CPImageView alloc] initWithFrame:CGRectMake(10, 360, 620, 320)];
    [d4 addSubview:mtf];
    [d4 addSubview:zer];
    views.mtf = mtf;
    views.zernike = zer;
    [sv4 setDocumentView:d4];
    [self _tab:@"MTF/Zernike" view:sv4];

    // Defokuskurve
    var c5 = [[CPView alloc] initWithFrame:CGRectMake(0, 0, W, H)];
    var x = 10;
    var mk = function(label, val, w) {
        var l = [CPTextField labelWithTitle:label];
        [l setFrameOrigin:CGPointMake(x, 10)];
        [l sizeToFit];
        [c5 addSubview:l];
        x += CGRectGetWidth([l frame]) + 4;
        var f = [[CPTextField alloc] initWithFrame:CGRectMake(x, 4, w, 26)];
        [f setEditable:YES];
        [f setBezeled:YES];
        [f setStringValue:val];
        [c5 addSubview:f];
        x += w + 12;
        return f;
    };
    tfFrom = mk("von (dpt)", "-4", 60);
    tfTo = mk("bis (dpt)", "1", 60);
    tfStep = mk("Schritt", "0,25", 60);
    var tb = [[CPButton alloc] initWithFrame:CGRectMake(x, 5, 120, 24)];
    [tb setTitle:@"Berechnen"];
    [tb setTarget:self];
    [tb setAction:@selector(throughFocus:)];
    [c5 addSubview:tb];
    var sv5 = [self _imageScroll:"tf" frame:CGRectMake(0, 38, W, H - 38)];
    [c5 addSubview:sv5];
    [self _tab:@"Defokuskurve" view:c5];

    [self _tab:@"Schnittbild" view:[self _imageScroll:"schematic" frame:CGRectMake(0, 0, W, H)]];

    // Kennzahlen
    var c7 = [[CPView alloc] initWithFrame:CGRectMake(0, 0, W, H)];
    var ts = [[CPScrollView alloc] initWithFrame:CGRectMake(0, 0, W, H * 0.55)];
    [ts setAutoresizingMask:CPViewWidthSizable | CPViewHeightSizable | CPViewMaxYMargin];
    [ts setAutohidesScrollers:YES];
    metricsTable = [[CPTableView alloc] initWithFrame:[ts bounds]];
    [metricsTable setUsesAlternatingRowBackgroundColors:YES];
    var cn = [[CPTableColumn alloc] initWithIdentifier:@"name"];
    [[cn headerView] setStringValue:@"Kennzahl"];
    [cn setWidth:380];
    [metricsTable addTableColumn:cn];
    var cv = [[CPTableColumn alloc] initWithIdentifier:@"value"];
    [[cv headerView] setStringValue:@"Wert"];
    [cv setWidth:420];
    [metricsTable addTableColumn:cv];
    metricsSource = [[AZTableSource alloc] init];
    [metricsTable setDataSource:metricsSource];
    [ts setDocumentView:metricsTable];
    [c7 addSubview:ts];
    var ns = [[CPScrollView alloc] initWithFrame:CGRectMake(0, H * 0.55 + 6, W, H * 0.45 - 6)];
    [ns setAutoresizingMask:CPViewWidthSizable | CPViewHeightSizable | CPViewMinYMargin];
    [ns setAutohidesScrollers:YES];
    notesView = [[CPTextView alloc] initWithFrame:[ns bounds]];
    [notesView setEditable:NO];
    [notesView setAutoresizingMask:CPViewWidthSizable];
    [notesView setFont:[CPFont systemFontOfSize:12.0]];
    [ns setDocumentView:notesView];
    [c7 addSubview:ns];
    [self _tab:@"Kennzahlen" view:c7];

}

- (void)changeZoom:(id)sender
{
    zoom = [0.5, 0.75, 1, 1.5, 2, 3][[sender indexOfSelectedItem]];
    if (lastResult)
        [self _showImage:"retina" url:lastResult.retinaImage size:CGSizeMake(lastResult.retinaWidth || lastResult.imageWidth, lastResult.retinaHeight || lastResult.imageHeight) zoom:zoom];
}

- (void)_showImage:(CPString)name url:(CPString)url size:(CGSize)size zoom:(float)z
{
    var iv = views[name];
    if (!iv || !url) return;
    var s = CGSizeMake(Math.round(size.width * z), Math.round(size.height * z));
    [iv setFrameSize:s];
    [iv setImage:[[CPImage alloc] initWithContentsOfFile:url size:size]];
}

// Zoom, mit dem eine Grafik der Breite w ohne Querrollen in die rechte Spalte passt (höchstens 1)
- (float)_fitZoom:(float)w
{
    var avail = [rightTabs frame].size.width - 30;
    return (w > avail && avail > 300) ? avail / w : 1;
}

- (void)_showImageAuto:(CPString)name url:(CPString)url maxWidth:(float)maxW
{
    var me = self, img = new Image();
    img.onload = function()
    {
        var z = (maxW && img.width > maxW) ? maxW / img.width : 1;
        [me _showImage:name url:url size:CGSizeMake(img.width, img.height) zoom:z];
        AZFlush();
    };
    img.src = url;
}

// --------------------------------------------------------------------------------
// Simulation
// --------------------------------------------------------------------------------

- (void)simulate:(id)sender
{
    if (busy || !config) return;
    if (sender && toolView && ![toolView isHidden])
    {
        // aus einem Werkzeug heraus: Ergebnisse zeigen (Editor-Befunde gemäß Häkchen)
        [self closeTool:nil];
        [rightTabs selectTabViewItemAtIndex:0];
    }
    [self _pushFormsIntoConfig];
    [self setBusy:YES];
    [self setStatus:@"Raytracing und Beugungsrechnung laufen …"];
    var me = self, t0 = Date.now(), payload = AZCopy(config);
    if (payload.cornea) payload.cornea.editor = null;
    var skey = JSON.stringify(payload);
    AZPost("api/simulate", payload, function(r)
    {
        AZSchemKey = skey;
        AZSchemSeq++;
        [me setBusy:NO];
        [me _showResult:r];
        [me setStatus:@"Fertig in " + AZFmt((Date.now() - t0) / 1000, 1) + " s (Server " + r.elapsedMs + " ms)." + (r.warnings && r.warnings.length ? "  ⚠ " + r.warnings.length + " Hinweis(e) – siehe Kennzahlen." : "") + (window.AZClamped && window.AZClamped.length ? "  Auf zulässigen Bereich begrenzt: " + window.AZClamped.join(", ") + "." : "")];
        // Defokuskurve gehört zu den alten Parametern: neu rechnen, sobald sie sichtbar ist
        views.tfStale = true;
        if ([rightTabs indexOfTabViewItem:[rightTabs selectedTabViewItem]] === 4)
            [me throughFocus:nil];
    }, function(e)
    {
        [me setBusy:NO];
        [me setStatus:@"Fehler: " + e];
    });
}

- (void)_showResult:(JSObject)r
{
    lastResult = r;
    if (r.iolPower && config.lens.iol.autoPower)
        ; // Stärke wird im Hinweis angezeigt
    [self _showImage:"retina" url:r.retinaImage size:CGSizeMake(r.retinaWidth || r.imageWidth, r.retinaHeight || r.imageHeight) zoom:zoom];
    [self _showImage:"input" url:r.inputImage size:CGSizeMake(r.imageWidth, r.imageHeight) zoom:1];
    // PSF und Wellenfront nebeneinander in die rechte Spalte einpassen
    var side = Math.max(260, Math.min(440, ([rightTabs frame].size.width - 46) / 2));
    [views.psf setFrame:CGRectMake(10, 32, side, side)];
    [views.wavefront setFrame:CGRectMake(20 + side, 32, side, side)];
    [wfCaption setFrameOrigin:CGPointMake(20 + side, 8)];
    [views.psf setImage:[[CPImage alloc] initWithContentsOfFile:r.psfImage size:CGSizeMake(440, 440)]];
    if (psfCaption && r.psfHalfArcmin)
        [psfCaption setStringValue:@"Punktbildfunktion, wie wahrgenommen (log., ±" + AZFmt(r.psfHalfArcmin, 0) + "′, Strich = " + AZFmt(r.psfBarArcmin, 0) + "′)"];
    [views.wavefront setImage:[[CPImage alloc] initWithContentsOfFile:r.wavefrontImage size:CGSizeMake(256, 256)]];
    [views.mtf setImage:[[CPImage alloc] initWithContentsOfFile:AZSvgURL(r.mtfSvg) size:AZSvgSize(r.mtfSvg)]];
    [views.zernike setImage:[[CPImage alloc] initWithContentsOfFile:AZSvgURL(r.zernikeSvg) size:AZSvgSize(r.zernikeSvg)]];
    var ss = AZSvgSize(r.schematicSvg);
    [self _showImage:"schematic" url:AZSvgURL(r.schematicSvg) size:ss zoom:[self _fitZoom:ss.width]];
    var barUm = 100 / r.umPerPixel > (r.retinaWidth || r.imageWidth) / 3 ? 50 : 100; // wie drawScaleBar im Server
    [scaleLabel setStringValue:@"1 Pixel = " + AZFmt(r.arcminPerPixel, 3) + "′ = " + AZFmt(r.umPerPixel, 2) + " µm Netzhaut · roter Balken = " + barUm + " µm · " + (config.sim.retinal ? "Netzhautbild (180° gedreht)" : "wie der Patient es sieht")];
    var rows = r.metrics.map(function(m) { return [AZComma(m.name), AZComma(m.value)]; });
    [metricsSource setRows:rows];
    [metricsTable reloadData];
    var txt = "";
    if (r.warnings && r.warnings.length)
        txt += "Warnungen:\n" + r.warnings.map(function(w) { return "  ⚠ " + AZComma(w); }).join("\n") + "\n\n";
    txt += "Modell:\n" + (r.notes || []).map(function(n) { return "  • " + AZComma(n); }).join("\n");
    txt += "\n\nZernike-Koeffizienten (OSA/ANSI, µm, Basiswellenfront ohne Phasenprofile/Streuschirme):\n";
    txt += r.zernike.filter(function(z) { return z.j >= 3; }).map(function(z) { return "  Z(" + z.n + "," + z.m + ") " + z.name + ": " + AZFmt(z.um, 3); }).join("\n");
    [notesView setString:txt];
}

- (void)tabView:(CPTabView)tv didSelectTabViewItem:(CPTabViewItem)item
{
    if (tv === rightTabs && [tv indexOfTabViewItem:item] === 4 && views.tfStale && !busy)
        [self throughFocus:nil];
    if (tv === rightTabs && [item label] === "Schnittbild")
        [self refreshSchematic];
}

- (void)throughFocus:(id)sender
{
    if (busy || !config) return;
    [self _pushFormsIntoConfig];
    var p = function(f) { return parseFloat([f stringValue].replace(",", ".")); };
    var req = { config: config, from: p(tfFrom), to: p(tfTo), step: p(tfStep) };
    [self setBusy:YES];
    [self setStatus:@"Berechne Defokuskurve …"];
    var me = self;
    AZPost("api/throughfocus", req, function(r)
    {
        [me setBusy:NO];
        views.tfStale = false;
        [me _showImage:"tf" url:AZSvgURL(r.svg) size:AZSvgSize(r.svg) zoom:1];
        if ([rightTabs indexOfTabViewItem:[rightTabs selectedTabViewItem]] !== 4)
            [rightTabs selectTabViewItemAtIndex:4];
        var best = r.points.reduce(function(a, b) { return b.logMAR < a.logMAR ? b : a; });
        [me setStatus:@"Defokuskurve fertig – bestes logMAR " + AZFmt(best.logMAR, 2) + " bei " + AZFmt(best.vergenceD, 2) + " dpt (Schätzung)."];
    }, function(e) { [me setBusy:NO]; [me setStatus:@"Fehler: " + e]; });
}

// --------------------------------------------------------------------------------
// IOLMaster-Import
// --------------------------------------------------------------------------------

- (CPView)_buildIOLMasterTab:(CGRect)f
{
    var sv = [[CPScrollView alloc] initWithFrame:f];
    [sv setAutoresizingMask:CPViewWidthSizable | CPViewHeightSizable];
    [sv setAutohidesScrollers:YES];
    var doc = [[CPView alloc] initWithFrame:CGRectMake(0, 0, 1040, 1120)];
    var y = 10;

    var intro = [CPTextField labelWithTitle:@"Ausdruck von IOLMaster 700 oder 500 (PDF) oder einzelne Kontrollbilder laden. Biometrie wird aus dem Text gelesen; das Vorderabschnitts-OCT liefert einen Linsendichte-Index (→ Kernkatarakt), das Frontalbild den Pupillendurchmesser (Maßstab über WTW). Das Makula-OCT liefert nur Hinweise (Foveamulde, signalarme Areale). Bildzuordnung und Zuschnitt werden im Browser gespeichert."];
    [intro setLineBreakMode:CPLineBreakByWordWrapping];
    [intro setFrame:CGRectMake(10, y, 1010, 54)];
    [intro setTextColor:[CPColor colorWithHexString:@"444444"]];
    [doc addSubview:intro];
    y += 60;

    var pb = [[CPButton alloc] initWithFrame:CGRectMake(10, y, 172, 26)];
    [pb setTitle:@"PDF-Ausdruck laden …"];
    [pb setTarget:self];
    [pb setAction:@selector(iolmLoadPDF:)];
    [doc addSubview:pb];
    iolmFile = [CPTextField labelWithTitle:@"kein PDF geladen"];
    [iolmFile setFrame:CGRectMake(192, y + 4, 308, 20)];
    [doc addSubview:iolmFile];
    var el = [CPTextField labelWithTitle:@"Auge:"];
    [el setFrameOrigin:CGPointMake(510, y + 4)];
    [doc addSubview:el];
    iolmEye = [[CPPopUpButton alloc] initWithFrame:CGRectMake(555, y, 150, 26) pullsDown:NO];
    [iolmEye addItemsWithTitles:["automatisch", "OD (rechts)", "OS (links)"]];
    [doc addSubview:iolmEye];
    y += 36;

    iolmChecks = {};
    var cx = 10;
    var checks = [["biometry", "Biometrie übernehmen", true], ["pupil", "Pupille aus Frontalbild", true], ["cataract", "Katarakt aus OCT", true], ["calibrate", "Linse an Refraktion kalibrieren", false]];
    for (var i = 0; i < checks.length; i++)
    {
        var cb = [CPCheckBox checkBoxWithTitle:checks[i][1]];
        [cb setState:AZLoad("chk." + checks[i][0], checks[i][2]) ? CPOnState : CPOffState];
        [cb sizeToFit];
        [cb setFrameOrigin:CGPointMake(cx, y + 3)];
        [doc addSubview:cb];
        iolmChecks[checks[i][0]] = cb;
        cx += CGRectGetWidth([cb frame]) + 18;
    }
    y += 30;
    var mkf = function(label, val, x, w) {
        var l = [CPTextField labelWithTitle:label];
        [l setFrameOrigin:CGPointMake(x, y + 4)];
        [l sizeToFit];
        [doc addSubview:l];
        var tf = [[CPTextField alloc] initWithFrame:CGRectMake(x + CGRectGetWidth([l frame]) + 4, y, w, 26)];
        [tf setEditable:YES];
        [tf setBezeled:YES];
        [tf setStringValue:val];
        [doc addSubview:tf];
        return tf;
    };
    iolmRefSE = mkf("gemessenes SÄ (dpt, leer = aus PDF):", "", 10, 70);
    iolmD0 = mkf("OCT-Index für Grad 0:", String(AZLoad("d0", 0.05)).replace(".", ","), 340, 60);
    iolmD1 = mkf("für Grad 1:", String(AZLoad("d1", 0.5)).replace(".", ","), 560, 60);
    var ab = [[CPButton alloc] initWithFrame:CGRectMake(700, y, 230, 26)];
    [ab setTitle:@"Analysieren & übernehmen"];
    [ab setTarget:self];
    [ab setAction:@selector(iolmAnalyze:)];
    [doc addSubview:ab];
    y += 40;

    iolmRoles = {};
    var roles = [["anterior", "Vorderabschnitts-OCT"], ["frontal", "Frontalbild (Pupille)"], ["fovea", "Makula-OCT"]];
    for (var r = 0; r < roles.length; r++)
    {
        var x0 = 10 + r * 345, ry = y;
        var t = [CPTextField labelWithTitle:roles[r][1]];
        [t setFont:[CPFont boldSystemFontOfSize:13.0]];
        [t setFrameOrigin:CGPointMake(x0, ry)];
        [t sizeToFit];
        [doc addSubview:t];
        ry += 24;
        var src = [[CPPopUpButton alloc] initWithFrame:CGRectMake(x0, ry, 230, 26) pullsDown:NO];
        [src addItemWithTitle:@"– keines –"];
        [src setTarget:self];
        [src setAction:@selector(iolmSourceChanged:)];
        [src setTag:r];
        [doc addSubview:src];
        var fb = [[CPButton alloc] initWithFrame:CGRectMake(x0 + 236, ry, 90, 26)];
        [fb setTitle:@"Bilddatei …"];
        [fb setTarget:self];
        [fb setAction:@selector(iolmPickImage:)];
        [fb setTag:r];
        [doc addSubview:fb];
        ry += 32;
        var crop = AZLoad("crop." + roles[r][0], [0, 100, 0, 100]), cfs = [];
        var names = ["x von %", "bis", "y von %", "bis"];
        for (var k = 0; k < 4; k++)
        {
            var cl = [CPTextField labelWithTitle:names[k]];
            [cl setFont:[CPFont systemFontOfSize:10.0]];
            [cl setFrameOrigin:CGPointMake(x0 + k * 82, ry + 6)];
            [cl sizeToFit];
            [doc addSubview:cl];
            var cf = [[CPTextField alloc] initWithFrame:CGRectMake(x0 + k * 82 + CGRectGetWidth([cl frame]) + 2, ry, 40, 24)];
            [cf setEditable:YES];
            [cf setBezeled:YES];
            [cf setStringValue:String(crop[k])];
            [cf setTarget:self];
            [cf setAction:@selector(iolmCropChanged:)];
            [cf setTag:r];
            [doc addSubview:cf];
            cfs.push(cf);
        }
        ry += 32;
        var prev = [[CPImageView alloc] initWithFrame:CGRectMake(x0, ry, 330, 220)];
        [prev setImageScaling:CPImageScaleProportionallyUpOrDown];
        [prev setBackgroundColor:[CPColor colorWithHexString:@"e8e8e8"]];
        [doc addSubview:prev];
        ry += 228;
        var ov = [[CPImageView alloc] initWithFrame:CGRectMake(x0, ry, 330, 220)];
        [ov setImageScaling:CPImageScaleProportionallyUpOrDown];
        [ov setBackgroundColor:[CPColor colorWithHexString:@"f4f4f4"]];
        [doc addSubview:ov];
        ry += 226;
        var res = [CPTextField labelWithTitle:@""];
        [res setLineBreakMode:CPLineBreakByWordWrapping];
        [res setFont:[CPFont systemFontOfSize:11.0]];
        [res setFrame:CGRectMake(x0, ry, 330, 64)];
        [doc addSubview:res];
        iolmRoles[roles[r][0]] = { popup: src, crop: cfs, preview: prev, overlay: ov, result: res, data: null, srcData: null, idx: r };
    }
    y += 24 + 32 + 32 + 228 + 226 + 70;

    var rs = [[CPScrollView alloc] initWithFrame:CGRectMake(10, y, 1010, 260)];
    [rs setAutohidesScrollers:YES];
    iolmReport = [[CPTextView alloc] initWithFrame:CGRectMake(0, 0, 1000, 260)];
    [iolmReport setEditable:NO];
    [iolmReport setFont:[CPFont fontWithName:@"Menlo, Courier" size:12.0]];
    [rs setDocumentView:iolmReport];
    [doc addSubview:rs];
    [doc setFrameSize:CGSizeMake(1040, y + 280)];
    [sv setDocumentView:doc];
    return sv;
}

- (JSObject)_roleByIndex:(int)i
{
    return iolmRoles[["anterior", "frontal", "fovea"][i]];
}

- (void)iolmLoadPDF:(id)sender
{
    var me = self;
    AZPickFile("application/pdf,.pdf", "buffer", function(buf, name, size)
    {
        [me setBusy:YES];
        [me setStatus:@"Lese PDF …"];
        [iolmFile setStringValue:name];
        AZPdf.load(buf, function(err, pdf)
        {
            [me setBusy:NO];
            if (err)
            {
                [me setStatus:@"PDF konnte nicht gelesen werden: " + err];
                AZFlush();
                return;
            }
            iolm.pdf = pdf;
            [me _iolmFillSources];
            var p = pdf.pages[pdf.best];
            [me setStatus:@"PDF gelesen: " + pdf.numPages + " Seite(n); Biometrie auf Seite " + p.page + ", " + p.images.length + " Bild(er) gefunden."];
            [iolmReport setString:"Gelesener Text (OD | OS):\n\n" + pdf.textLeft + "\n\n────────\n\n" + pdf.textRight];
            AZFlush();
        });
    });
}

- (void)_iolmFillSources
{
    var pdf = iolm.pdf, src = [];
    for (var i = 0; i < pdf.pages.length; i++)
    {
        var p = pdf.pages[i];
        src.push({ title: "Seite " + p.page + " (ganz)", dataUrl: p.pageImage, role: "" });
        for (var k = 0; k < p.images.length; k++)
        {
            var im = p.images[k];
            src.push({ title: "S." + p.page + " Bild " + (k + 1) + " (" + im.side + ", " + im.w + "×" + im.h + ")", dataUrl: im.dataUrl, role: im.role, side: im.side, page: p.page });
        }
    }
    iolm.sources = src;
    var saved = AZLoad("roles", {});
    var eyeIdx = [iolmEye indexOfSelectedItem], side = eyeIdx === 2 ? "rechts" : "links";
    for (var key in iolmRoles)
    {
        var R = iolmRoles[key], pop = R.popup;
        [pop removeAllItems];
        [pop addItemWithTitle:@"– keines –"];
        for (var i = 0; i < src.length; i++)
            [pop addItemWithTitle:src[i].title];
        // gespeicherte Zuordnung (gleicher Titel) bevorzugen, sonst Heuristik
        var sel = 0;
        for (var i = 0; i < src.length; i++)
            if (saved[key] && saved[key] === src[i].title) sel = i + 1;
        if (!sel)
            for (var i = 0; i < src.length; i++)
                if (src[i].role === key && src[i].side === side) { sel = i + 1; break; }
        [pop selectItemAtIndex:sel];
        R.srcData = sel ? src[sel - 1].dataUrl : null;
        [self _iolmUpdateCrop:R];
    }
}

- (void)iolmSourceChanged:(id)sender
{
    var R = [self _roleByIndex:[sender tag]], i = [sender indexOfSelectedItem];
    R.srcData = i ? iolm.sources[i - 1].dataUrl : null;
    var saved = AZLoad("roles", {});
    saved[["anterior", "frontal", "fovea"][[sender tag]]] = i ? iolm.sources[i - 1].title : "";
    AZStore("roles", saved);
    [self _iolmUpdateCrop:R];
}

- (void)iolmPickImage:(id)sender
{
    var R = [self _roleByIndex:[sender tag]], me = self;
    AZPickFile("image/*", "dataurl", function(data, name)
    {
        R.srcData = data;
        [R.popup addItemWithTitle:name];
        [R.popup selectItemAtIndex:[R.popup numberOfItems] - 1];
        for (var k = 0; k < 4; k++)
            [R.crop[k] setStringValue:k % 2 ? "100" : "0"];
        [me _iolmUpdateCrop:R];
    });
}

- (void)iolmCropChanged:(id)sender
{
    var R = [self _roleByIndex:[sender tag]];
    [self _iolmUpdateCrop:R];
}

- (void)_iolmUpdateCrop:(JSObject)R
{
    var v = R.crop.map(function(f) { return parseFloat([f stringValue].replace(",", ".")); });
    AZStore("crop." + ["anterior", "frontal", "fovea"][R.idx], v);
    if (!R.srcData)
    {
        R.data = null;
        [R.preview setImage:nil];
        return;
    }
    AZPdf.crop(R.srcData, v[0] / 100, v[1] / 100, v[2] / 100, v[3] / 100, function(url, w, h)
    {
        R.data = url;
        [R.preview setImage:url ? [[CPImage alloc] initWithContentsOfFile:url size:CGSizeMake(w, h)] : nil];
        AZFlush();
    });
}

- (void)iolmAnalyze:(id)sender
{
    if (busy || !config) return;
    [self _pushFormsIntoConfig];
    var p = iolm.pdf || null;
    var num = function(f) { var v = parseFloat([f stringValue].replace(",", ".")); return isNaN(v) ? null : v; };
    var chk = function(k) { var on = [iolmChecks[k] state] === CPOnState; AZStore("chk." + k, on); return on; };
    var d0 = num(iolmD0), d1 = num(iolmD1);
    AZStore("d0", d0);
    AZStore("d1", d1);
    var req = {
        config: config,
        textLeft: p ? p.textLeft : "",
        textRight: p ? p.textRight : "",
        eye: ["", "OD", "OS"][[iolmEye indexOfSelectedItem]],
        anterior: iolmRoles.anterior.data || "",
        frontal: iolmRoles.frontal.data || "",
        fovea: iolmRoles.fovea.data || "",
        apply: { biometry: chk("biometry"), pupil: chk("pupil"), cataract: chk("cataract") },
        calibrate: chk("calibrate"),
        d0: d0 === null ? 0.05 : d0,
        d1: d1 === null ? 0.5 : d1
    };
    var se = num(iolmRefSE);
    if (se !== null) req.refSE = se;
    [self setBusy:YES];
    [self setStatus:@"Werte IOLMaster-Daten aus …"];
    var me = self;
    AZPost("api/iolmaster", req, function(r)
    {
        [me setBusy:NO];
        [me _iolmShow:r];
        config = r.config;
        [me _pullConfigIntoForms];
        [me setStatus:@"IOLMaster-Daten übernommen (" + (r.changes || []).length + " Änderungen, Auge " + r.eye + ") – simuliere …"];
        [me simulate:nil];
    }, function(e) { [me setBusy:NO]; [me setStatus:@"Fehler: " + e]; });
}

- (void)_iolmShow:(JSObject)r
{
    var R = iolmRoles;
    var setOv = function(role, url, text) {
        [R[role].overlay setImage:url ? [[CPImage alloc] initWithContentsOfFile:url size:CGSizeMake(330, 220)] : nil];
        [R[role].result setStringValue:text || ""];
        if (url)
        {
            var img = new Image();
            img.onload = function() { [R[role].overlay setImage:[[CPImage alloc] initWithContentsOfFile:url size:CGSizeMake(img.width, img.height)]]; AZFlush(); };
            img.src = url;
        }
    };
    if (r.lens)
        setOv("anterior", r.lens.overlay, r.lens.ok ? ("Linsendichte-Index " + AZFmt(r.lens.index, 3) + " → Kerngrad " + AZFmt(r.lens.nuclear, 2) + "\n" + r.lens.note) : r.lens.note);
    iolm.lastPupil = r.pupil || null;
    iolm.lastFrontal = iolmRoles.frontal.data || null;
    if (r.pupil)
        setOv("frontal", r.pupil.overlay, r.pupil.ok ? ("Pupille " + AZFmt(r.pupil.pupilMm, 2) + " mm\n" + r.pupil.note) : r.pupil.note);
    if (r.foveaNote)
        setOv("fovea", (r.foveaScan && r.foveaScan.ok) ? r.foveaScan.overlay : iolmRoles.fovea.data, r.foveaNote);
    var t = "Biometrie (aus PDF-Text):\n";
    var keys = [["al", "AL (mm)", 2], ["acd", "ACD (mm)", 2], ["lt", "LT (mm)", 2], ["cct", "CCT (µm)", 0], ["wtw", "WTW (mm)", 1], ["k1", "K1 (dpt)", 2], ["k1Axis", "K1 Achse", 0], ["k2", "K2 (dpt)", 2], ["k2Axis", "K2 Achse", 0], ["tk1", "TK1 (dpt)", 2], ["tk2", "TK2 (dpt)", 2]];
    var od = r.biometry && r.biometry.OD, os = r.biometry && r.biometry.OS;
    t += "                      OD        OS\n";
    for (var i = 0; i < keys.length; i++)
    {
        var k = keys[i], a = od ? od[k[0]] : 0, b = os ? os[k[0]] : 0;
        var pad = (k[1] + "                    ").substr(0, 20);
        t += "  " + pad + ("        " + (a ? AZFmt(a, k[2]) : "–")).slice(-8) + "  " + ("        " + (b ? AZFmt(b, k[2]) : "–")).slice(-8) + "\n";
    }
    t += "\nÜbernommen für " + r.eye + ":\n" + (r.changes || []).map(function(c) { return "  • " + c; }).join("\n");
    if (r.warnings && r.warnings.length)
        t += "\n\nHinweise:\n" + r.warnings.map(function(w) { return "  ⚠ " + w; }).join("\n");
    t += "\n\nGrenzen: Der OCT-Linsendichte-Index ist ein heuristisches Maß aus dem komprimierten PDF-Bild und muss an eigenen Daten (z. B. LOCS III, Visus) kalibriert werden (Felder „OCT-Index für Grad 0/1“). Ohne gemessene Refraktion beruht die Linsenbrechkraft auf dem Navarro-Modell.";
    [iolmReport setString:t];
}

// --------------------------------------------------------------------------------
// Hornhaut-OCT (Schnittbilder, z. B. Tomey CASIA) → Dickenkarte
// --------------------------------------------------------------------------------

- (CPView)_buildOCTTab:(CGRect)f
{
    oct = { scans: [], cur: -1, last: null, c: {} };
    var sv = [[CPScrollView alloc] initWithFrame:f];
    [sv setAutoresizingMask:CPViewWidthSizable | CPViewHeightSizable];
    [sv setAutohidesScrollers:YES];
    var doc = [[CPView alloc] initWithFrame:CGRectMake(0, 0, 1040, 1180)];
    var y = 10, me = self, c = oct.c;

    var intro = [CPTextField labelWithTitle:@"Hornhaut-Schnittbilder eines Vorderabschnitts-OCT (z. B. Tomey CASIA, brechungskorrigierte Anzeige) laden. Vorder- und Rückfläche werden segmentiert; die gemessene axiale Dicke wird mit dem Modell verglichen und als Dickenkarte (Schicht Bowman/Stroma) in den Hornhaut-Editor übernommen. Mehrere Bilder mit verschiedenen Meridianen werden über den Winkel interpoliert, ein einzelnes Bild über beide Halbmeridiane."];
    [intro setLineBreakMode:CPLineBreakByWordWrapping];
    [intro setFrame:CGRectMake(10, y, 1010, 50)];
    [intro setTextColor:[CPColor colorWithHexString:@"444444"]];
    [doc addSubview:intro];
    y += 56;

    var btn = function(t, x, w, sel) {
        var b = [[CPButton alloc] initWithFrame:CGRectMake(x, y, w, 26)];
        [b setTitle:t];
        [b setTarget:me];
        [b setAction:sel];
        [doc addSubview:b];
        return b;
    };
    var lab = function(t, x) {
        var l = [CPTextField labelWithTitle:t];
        [l setFrameOrigin:CGPointMake(x, y + 5)];
        [l sizeToFit];
        [doc addSubview:l];
        return x + CGRectGetWidth([l frame]) + 4;
    };
    var fld = function(x, w, v, sel) {
        var tf = [[CPTextField alloc] initWithFrame:CGRectMake(x, y, w, 26)];
        [tf setEditable:YES];
        [tf setBezeled:YES];
        [tf setStringValue:v];
        if (sel) { [tf setTarget:me]; [tf setAction:sel]; }
        [doc addSubview:tf];
        return tf;
    };

    btn("Bild hinzufügen …", 10, 140, @selector(octAdd:));
    c.list = [[CPPopUpButton alloc] initWithFrame:CGRectMake(160, y, 260, 26) pullsDown:NO];
    [c.list addItemWithTitle:@"(kein Bild)"];
    [c.list setTarget:self];
    [c.list setAction:@selector(octSelect:)];
    [doc addSubview:c.list];
    btn("Entfernen", 428, 90, @selector(octRemove:));
    var x = lab("Meridian (°):", 532);
    c.angle = fld(x, 50, "0", @selector(octFieldChanged:));
    c.mirror = [CPCheckBox checkBoxWithTitle:@"spiegeln"];
    [c.mirror sizeToFit];
    [c.mirror setFrameOrigin:CGPointMake(x + 60, y + 4)];
    [c.mirror setTarget:self];
    [c.mirror setAction:@selector(octFieldChanged:)];
    [doc addSubview:c.mirror];
    y += 34;

    x = lab("Zuschnitt x von %", 10);
    c.crop = [];
    c.crop[0] = fld(x, 46, "0", @selector(octFieldChanged:));
    x = lab("bis", x + 52);
    c.crop[1] = fld(x, 46, "100", @selector(octFieldChanged:));
    x = lab("y von %", x + 56);
    c.crop[2] = fld(x, 46, "0", @selector(octFieldChanged:));
    x = lab("bis", x + 52);
    c.crop[3] = fld(x, 46, "100", @selector(octFieldChanged:));
    y += 34;

    x = lab("Maßstab quer:", 10);
    c.calib = [[CPPopUpButton alloc] initWithFrame:CGRectMake(x, y, 250, 26) pullsDown:NO];
    [c.calib addItemsWithTitles:["Vorderflächenradius des Modells", "Bildbreite in mm:"]];
    [c.calib selectItemAtIndex:Math.min(1, AZLoad("oct.calib", 0))];
    [doc addSubview:c.calib];
    c.calibVal = fld(x + 256, 56, String(AZLoad("oct.calibVal", 16)).replace(".", ","));
    x = lab("Tiefe: zentrale Pachymetrie (µm, leer = quadratische Pixel):", x + 324);
    var pv = AZLoad("oct.pachy", "");
    c.pachy = fld(x, 60, pv === "" || pv === null ? "" : String(pv));
    y += 34;
    x = lab("Auswerteradius (mm):", 10);
    c.rmax = fld(x, 50, String(AZLoad("oct.rmax", 4.5)).replace(".", ","));
    btn("Segmentieren", x + 64, 120, @selector(octAnalyze:));
    c.apply = btn("In den Editor übernehmen", x + 192, 190, @selector(octApply:));
    [c.apply setEnabled:NO];
    y += 38;

    c.image = [[CPImageView alloc] initWithFrame:CGRectMake(10, y, 1010, 430)];
    [c.image setImageScaling:CPImageScaleProportionallyDown];
    [c.image setBackgroundColor:[CPColor colorWithHexString:@"f4f4f4"]];
    [doc addSubview:c.image];
    y += 438;
    var leg = [CPTextField labelWithTitle:@"blau: Vorderfläche · grün: Rückfläche · rot: verworfen (Schrift, Reflexlinie, Iris) · grau: außerhalb des Auswerteradius · orange: Scheitel"];
    [leg setFrameOrigin:CGPointMake(10, y)];
    [leg sizeToFit];
    [leg setTextColor:[CPColor colorWithHexString:@"555555"]];
    [doc addSubview:leg];
    y += 24;

    c.plot = [[CPImageView alloc] initWithFrame:CGRectMake(10, y, 640, 300)];
    [doc addSubview:c.plot];
    c.report = [CPTextField labelWithTitle:@""];
    [c.report setLineBreakMode:CPLineBreakByWordWrapping];
    [c.report setFrame:CGRectMake(664, y, 356, 300)];
    [c.report setFont:[CPFont systemFontOfSize:12.0]];
    [doc addSubview:c.report];
    y += 310;

    var hint = [CPTextField labelWithTitle:@"Übernommen wird die Differenz der axialen Dicke OCT − Modell als Karte „Bowman/Stroma: Dicke“; die Vorderfläche bleibt wie im Modell (Keratometrie). Eine erneute Übernahme ersetzt die vorige OCT-Karte. Bei KPL-Modus DSAEK enthält das Modell bereits einen Lentikel – die Karte korrigiert dessen Form auf den gemessenen Verlauf."];
    [hint setLineBreakMode:CPLineBreakByWordWrapping];
    [hint setFrame:CGRectMake(10, y, 1010, 40)];
    [hint setTextColor:[CPColor colorWithHexString:@"555555"]];
    [doc addSubview:hint];

    [sv setDocumentView:doc];
    return sv;
}

- (float)_octNum:(CPTextField)f def:(float)d
{
    var v = parseFloat([f stringValue].replace(",", "."));
    return isNaN(v) ? d : v;
}

- (void)_octShowCurrent
{
    var c = oct.c, S = oct.scans[oct.cur];
    if (!S)
    {
        [c.image setImage:nil];
        return;
    }
    [c.angle setStringValue:String(S.angle).replace(".", ",")];
    [c.mirror setState:S.mirror ? CPOnState : CPOffState];
    for (var k = 0; k < 4; k++)
        [c.crop[k] setStringValue:String(S.crop[k])];
    var url = S.overlay || S.data, w = S.overlay ? S.ow : S.w, h = S.overlay ? S.oh : S.h;
    [c.image setImage:[[CPImage alloc] initWithContentsOfFile:url size:CGSizeMake(w, h)]];
}

- (void)_octFillList
{
    var c = oct.c;
    [c.list removeAllItems];
    if (!oct.scans.length) [c.list addItemWithTitle:@"(kein Bild)"];
    for (var i = 0; i < oct.scans.length; i++)
        [c.list addItemWithTitle:(i + 1) + ": " + oct.scans[i].name];
    if (oct.cur >= 0) [c.list selectItemAtIndex:oct.cur];
}

- (void)octAdd:(id)sender
{
    var me = self;
    AZPickFile("image/*,.bmp", "dataurl", function(data, name)
    {
        AZToPNG(data, function(png, w, h)
        {
            if (!png) { [oct.c.report setStringValue:@"Bild „" + name + "“ ist nicht lesbar."]; AZFlush(); return; }
            var ang = /vert/i.test(name) ? 90 : 0;
            oct.scans.push({ name: name, data: png, w: w, h: h, angle: oct.scans.length ? ang || oct.scans.length * 45 % 180 : ang, mirror: false, crop: AZLoad("oct.crop", [0, 100, 0, 100]) });
            oct.cur = oct.scans.length - 1;
            [me _octFillList];
            [me _octShowCurrent];
            AZFlush();
        });
    });
}

- (void)octSelect:(id)sender
{
    oct.cur = oct.scans.length ? [sender indexOfSelectedItem] : -1;
    [self _octShowCurrent];
}

- (void)octRemove:(id)sender
{
    if (oct.cur < 0) return;
    oct.scans.splice(oct.cur, 1);
    oct.cur = Math.min(oct.cur, oct.scans.length - 1);
    [self _octFillList];
    [self _octShowCurrent];
}

- (void)octFieldChanged:(id)sender
{
    var S = oct.scans[oct.cur], c = oct.c;
    if (!S) return;
    S.angle = [self _octNum:c.angle def:0];
    S.mirror = [c.mirror state] === CPOnState;
    var def = [0, 100, 0, 100];
    for (var k = 0; k < 4; k++)
        S.crop[k] = Math.max(0, Math.min(100, [self _octNum:c.crop[k] def:def[k]]));
    AZStore("oct.crop", S.crop);
    S.overlay = null;
    [self _octShowCurrent];
}

- (void)octAnalyze:(id)sender
{
    if (busy || !config) return;
    var c = oct.c;
    if (!oct.scans.length) { [c.report setStringValue:@"Zuerst ein OCT-Schnittbild hinzufügen."]; return; }
    [self octFieldChanged:nil];
    [self _pushFormsIntoConfig];
    var ci = [c.calib indexOfSelectedItem], val = [self _octNum:c.calibVal def:0], rmax = [self _octNum:c.rmax def:4.5];
    var pachy = [self _octNum:c.pachy def:0];
    AZStore("oct.calib", ci);
    AZStore("oct.calibVal", val);
    AZStore("oct.rmax", rmax);
    AZStore("oct.pachy", pachy > 0 ? pachy : "");
    var payload = JSON.parse(JSON.stringify(config));
    if (payload.cornea) payload.cornea.editor = null;
    var N = AZCorneaEditor.N, st = AZCorneaEditor.STEP;
    var req = {
        config: payload,
        scans: oct.scans.map(function(S) { return { data: S.data, crop: [S.crop[0] / 100, S.crop[1] / 100, S.crop[2] / 100, S.crop[3] / 100], angleDeg: S.angle, mirror: S.mirror, label: S.name }; }),
        opts: { calib: ["radius", "width"][ci], widthMm: ci === 1 ? val : 0, pachyUm: pachy > 0 ? pachy : 0, rMaxMm: rmax },
        nx: N, x0: -AZCorneaEditor.EXT + st / 2, step: st
    };
    var me = self;
    [self setBusy:YES];
    [self setStatus:@"Segmentiere OCT-Schnitte …"];
    AZPost("api/corneaoct", req, function(r)
    {
        [me setBusy:NO];
        oct.last = r;
        for (var i = 0; i < r.scans.length && i < oct.scans.length; i++)
        {
            var S = oct.scans[i];
            S.overlay = r.scans[i].overlay;
            S.ow = Math.round(S.w * (S.crop[1] - S.crop[0]) / 100);
            S.oh = Math.round(S.h * (S.crop[3] - S.crop[2]) / 100);
        }
        [me _octShowCurrent];
        if (r.svg) [c.plot setImage:[[CPImage alloc] initWithContentsOfFile:AZSvgURL(r.svg) size:AZSvgSize(r.svg)]];
        var t = r.scans.map(function(s) {
            var w = "";
            if (s.ok && !(pachy > 0) && (s.cctUm > 900 || s.cctUm < 350))
                w = "\n⚠ zentrale Dicke unplausibel – das Bild ist vermutlich in der Tiefe anders skaliert als quer (z. B. Bildschirmfoto). Zentrale Pachymetrie eintragen.";
            return (s.ok ? "✓ " : "✗ ") + s.label + " (" + s.angleDeg + "°): " + s.note + (s.ok ? "\nzentrale Dicke OCT " + Math.round(s.cctUm) + " µm, Modell " + Math.round(s.modelCctUm) + " µm" : "") + w;
        }).join("\n\n");
        if (r.error) t += "\n\n" + r.error;
        else t += "\n\n" + r.note + "\nKarte OCT − Modell: " + AZFmt(r.min, 0) + " … " + AZFmt(r.max, 0) + " µm.";
        [c.report setStringValue:t];
        [c.apply setEnabled:!!r.data];
        [me setStatus:r.data ? @"OCT segmentiert – Ergebnis prüfen, dann „In den Editor übernehmen“." : @"OCT: keine auswertbare Hornhaut gefunden."];
    }, function(e) { [me setBusy:NO]; [me setStatus:@"Fehler: " + e]; });
}

- (void)octApply:(id)sender
{
    var r = oct.last;
    if (!r || !r.data) return;
    ed.addGrid("stroma", "thickness", r.data, "oct");
    [self _edSelect:edc.layer value:"stroma"];
    [self _edSelect:edc.kind value:"thickness"];
    [self _edSync];
    [edc.use setState:CPOnState];
    [edStatus setStringValue:@"OCT-Dickenkarte übernommen (Bowman/Stroma: Dicke, " + AZFmt(r.min, 0) + " … " + AZFmt(r.max, 0) + " µm) – „Simulieren“ rechnet damit."];
    [self _showTool:"editor"];
}

// --------------------------------------------------------------------------------
// Hornhaut-Editor
// --------------------------------------------------------------------------------

- (CPView)_buildEditorTab:(CGRect)f
{
    var sv = [[CPScrollView alloc] initWithFrame:f];
    [sv setAutoresizingMask:CPViewWidthSizable | CPViewHeightSizable];
    [sv setAutohidesScrollers:YES];
    var doc = [[CPView alloc] initWithFrame:CGRectMake(0, 0, 925, 1010)];
    var cv = [[AZCanvasView alloc] initWithFrame:CGRectMake(10, 10, 600, 600)];
    [cv setController:self];
    [doc addSubview:cv];
    ed = [cv editor];
    var me = self;

    edStatus = [CPTextField labelWithTitle:@"Zeichnen: Maus gedrückt halten und ziehen. Linie, Kreis und Gauß-Hügel: vom Startpunkt aus aufziehen."];
    [edStatus setFrame:CGRectMake(10, 616, 600, 20)];
    [edStatus setFont:[CPFont systemFontOfSize:11.0]];
    [doc addSubview:edStatus];
    ed.onStatus = function(t) { [edStatus setStringValue:t]; };

    var help = [CPTextField labelWithTitle:@"Aufsicht aus Sicht des Untersuchers (x nach rechts, y nach oben, Ursprung = optische Achse). Jede Schicht hat eigene Karten; der Editor zeigt die gewählte Schicht/Größe. Höhen: + = Verschiebung nach vorn. Werte der Vorlagen sind Startwerte, nicht kalibriert."];
    [help setLineBreakMode:CPLineBreakByWordWrapping];
    [help setFrame:CGRectMake(10, 638, 600, 44)];
    [help setFont:[CPFont systemFontOfSize:11.0]];
    [help setTextColor:[CPColor colorWithHexString:@"666666"]];
    [doc addSubview:help];

    edSummary = [CPTextField labelWithTitle:@""];
    [edSummary setLineBreakMode:CPLineBreakByWordWrapping];
    [edSummary setFrame:CGRectMake(10, 690, 600, 140)];
    [edSummary setFont:[CPFont systemFontOfSize:12.0]];
    [doc addSubview:edSummary];
    ed.onChange = function() { [me _edChanged]; };

    edc = {};
    var x = 620, y = 10, lw = 128, cw = 172;
    var lab = function(t, yy) {
        var l = [CPTextField labelWithTitle:t];
        [l setFrame:CGRectMake(x, yy + 4, lw, 20)];
        [l setFont:[CPFont systemFontOfSize:12.0]];
        [doc addSubview:l];
        return l;
    };
    var sec = function(t) {
        y += 6;
        var l = [CPTextField labelWithTitle:t];
        [l setFont:[CPFont boldSystemFontOfSize:13.0]];
        [l setTextColor:[CPColor colorWithHexString:@"1b3a5c"]];
        [l setFrame:CGRectMake(x, y, 350, 20)];
        [doc addSubview:l];
        y += 24;
    };
    var pop = function(label, items, key) {
        lab(label, y);
        var p = [[CPPopUpButton alloc] initWithFrame:CGRectMake(x + lw, y, cw, 26) pullsDown:NO];
        for (var i = 0; i < items.length; i++)
        {
            [p addItemWithTitle:items[i][1]];
            [[p lastItem] setRepresentedObject:items[i][0]];
        }
        [p setTarget:me];
        [p setAction:@selector(_edSync)];
        [doc addSubview:p];
        edc[key] = p;
        y += 30;
        return p;
    };
    var fld = function(label, val, key) {
        lab(label, y);
        var t = [[CPTextField alloc] initWithFrame:CGRectMake(x + lw, y, 80, 26)];
        [t setEditable:YES];
        [t setBezeled:YES];
        [t setAlignment:CPRightTextAlignment];
        [t setStringValue:String(val).replace(".", ",")];
        [t setTarget:me];
        [t setAction:@selector(_edSync)];
        [doc addSubview:t];
        edc[key] = t;
        y += 30;
        return t;
    };
    var btn = function(title, sel, xx, w) {
        var b = [[CPButton alloc] initWithFrame:CGRectMake(xx, y, w, 26)];
        [b setTitle:title];
        [b setTarget:me];
        [b setAction:sel];
        [doc addSubview:b];
        return b;
    };

    sec("Werkzeug");
    var presets = [["", "– Befund-Vorlage wählen –"]].concat(AZCorneaEditor.PRESETS.map(function(p, i) { return [i, p[0]]; }));
    var pp = pop("Vorlage", presets, "preset");
    [pp setAction:@selector(_edPreset:)];
    pop("Schicht", AZCorneaEditor.LAYERS, "layer");
    pop("Größe", AZCorneaEditor.KINDS, "kind");
    pop("Werkzeug", AZCorneaEditor.TOOLS, "tool");
    fld("Wert", 4, "value");
    fld("Breite (µm)", 60, "width");
    var soft = [CPCheckBox checkBoxWithTitle:@"weicher Rand / Profil"];
    [soft setFrameOrigin:CGPointMake(x + lw, y + 3)];
    [soft sizeToFit];
    [soft setState:CPOnState];
    [soft setTarget:me];
    [soft setAction:@selector(_edSync)];
    [doc addSubview:soft];
    edc.soft = soft;
    y += 28;
    fld("Korrelationslänge (µm)", 20, "corrUm");
    fld("Punktdichte (1/mm²)", 400, "density");
    fld("Punkt-Ø (µm)", 20, "pdiam");
    fld("Punkt-Höhe (µm)", -5, "pheight");
    btn("Rückgängig", @selector(_edUndo:), x, 97);
    btn("Karte leeren", @selector(_edClearLayer:), x + 101, 97);
    btn("Alles leeren", @selector(_edClearAll:), x + 202, 98);
    y += 32;
    var all = [CPCheckBox checkBoxWithTitle:@"alle Schichten/Größen anzeigen"];
    [all setFrameOrigin:CGPointMake(x, y + 3)];
    [all sizeToFit];
    [all setTarget:me];
    [all setAction:@selector(_edSync)];
    [doc addSubview:all];
    edc.showAll = all;
    y += 28;

    sec("Hintergrundfoto");
    btn("Foto laden …", @selector(_edPhoto:), x, 148);
    btn("IOLMaster-Bild", @selector(_edIOLM:), x + 152, 148);
    y += 32;
    btn("Limbuspunkte setzen", @selector(_edLimbus:), x, 148);
    btn("Limbus übernehmen", @selector(_edLimbusDone:), x + 152, 148);
    y += 32;
    btn("Pupillenmitte setzen", @selector(_edPupil:), x, 148);
    btn("Foto entfernen", @selector(_edPhotoRemove:), x + 152, 148);
    y += 32;
    fld("Limbus-Ø (WTW, mm)", 11.8, "wtw");
    lab("Foto-Deckkraft", y);
    var sl = [[CPSlider alloc] initWithFrame:CGRectMake(x + lw, y + 2, cw, 24)];
    [sl setMinValue:0.1];
    [sl setMaxValue:1.0];
    [sl setDoubleValue:0.8];
    [sl setTarget:me];
    [sl setAction:@selector(_edOpacity:)];
    [sl setContinuous:YES];
    [doc addSubview:sl];
    y += 32;

    sec("Dateien");
    btn("Projekt speichern", @selector(_edSave:), x, 148);
    btn("Projekt laden …", @selector(_edLoad:), x + 152, 148);
    y += 32;
    btn("CSV in Karte laden …", @selector(_edCSVIn:), x, 148);
    btn("Karte als CSV", @selector(_edCSVOut:), x + 152, 148);
    y += 32;
    var unit = [[CPPopUpButton alloc] initWithFrame:CGRectMake(x, y, 300, 26) pullsDown:NO];
    [unit addItemsWithTitles:["CSV-Werte in µm bzw. Anteil 0–1", "CSV-Werte in mm (Höhe/Dicke)"]];
    [doc addSubview:unit];
    edc.csvUnit = unit;
    y += 34;

    sec("Simulation");
    var use = [CPCheckBox checkBoxWithTitle:@"Befunde in Simulation verwenden"];
    [use setFrameOrigin:CGPointMake(x, y + 3)];
    [use sizeToFit];
    [use setState:CPOnState];
    [doc addSubview:use];
    edc.use = use;
    y += 30;
    var hint = [CPTextField labelWithTitle:@"„Simulieren“ in der Kopfleiste rechnet mit den Befunden (wenn angehakt) und zeigt das Netzhautbild."];
    [hint setLineBreakMode:CPLineBreakByWordWrapping];
    [hint setFont:[CPFont systemFontOfSize:11.0]];
    [hint setTextColor:[CPColor grayColor]];
    [hint setFrame:CGRectMake(x, y, 300, 32)];
    [doc addSubview:hint];
    y += 40;

    [doc setFrameSize:CGSizeMake(925, MAX(y, 840))];
    [sv setDocumentView:doc];
    [self _edSync];
    [self _edChanged];
    return sv;
}

- (JSObject)_edVal:(CPString)key
{
    var c = edc[key];
    if ([c isKindOfClass:[CPPopUpButton class]])
        return [[c selectedItem] representedObject];
    if ([c isKindOfClass:[CPCheckBox class]])
        return [c state] === CPOnState;
    var v = parseFloat([c stringValue].replace(",", "."));
    return isNaN(v) ? 0 : v;
}

- (void)_edSelect:(CPPopUpButton)p value:(id)v
{
    for (var i = 0; i < [p numberOfItems]; i++)
        if ([[p itemAtIndex:i] representedObject] == v)
            [p selectItemAtIndex:i];
}

- (void)_edSync
{
    if (!ed) return;
    ed.setTool({
        layer: [self _edVal:"layer"], kind: [self _edVal:"kind"], tool: [self _edVal:"tool"],
        value: [self _edVal:"value"], width: [self _edVal:"width"], soft: [self _edVal:"soft"],
        corrUm: [self _edVal:"corrUm"], density: [self _edVal:"density"], pdiam: [self _edVal:"pdiam"], pheight: [self _edVal:"pheight"]
    });
    ed.showAll = [self _edVal:"showAll"];
    ed.wtw = [self _edVal:"wtw"] || 11.8;
    if (config && config.view)
    {
        var pf = nil;
        for (var i = 0; i < fields.length; i++)
            if (fields[i].path === "view.pupilMm") pf = fields[i].control;
        var pv = pf ? parseFloat([pf stringValue].replace(",", ".")) : config.view.pupilMm;
        ed.pupilMm = isNaN(pv) ? 4 : pv;
    }
    ed.render();
}

- (void)_edPreset:(id)sender
{
    var idx = [[sender selectedItem] representedObject];
    if (idx === "" || idx === null || idx === undefined) return;
    var p = AZCorneaEditor.PRESETS[idx][1];
    ed.presetAlso = p.also ? { also: p.also, layer: p.layer, kind: p.kind, tool: p.tool } : null;
    [self _edSelect:edc.layer value:p.layer];
    [self _edSelect:edc.kind value:p.kind];
    [self _edSelect:edc.tool value:p.tool];
    var set = function(k, v) { if (v !== undefined) [edc[k] setStringValue:String(v).replace(".", ",")]; };
    set("value", p.value);
    set("width", p.width);
    set("corrUm", p.corrUm);
    set("density", p.density);
    set("pdiam", p.pdiam);
    set("pheight", p.pheight);
    [edc.soft setState:p.soft === false ? CPOffState : CPOnState];
    [self _edSync];
    var hint = { line: "Linie aufziehen", circle: "Kreis vom Mittelpunkt aus aufziehen", gauss: "Hügel vom Mittelpunkt aus aufziehen (Radius ≈ 2σ)", brush: "mit gedrückter Maus malen", spray: "mit gedrückter Maus über den Bereich streichen" }[p.tool] || "";
    var extra = p.also ? " Zusätzlich angelegt: " + p.also.map(function(a) { return a.layer + "/" + a.kind + " " + a.value; }).join(", ") + "." : "";
    [edStatus setStringValue:@"Vorlage „" + AZCorneaEditor.PRESETS[idx][0] + "“: " + hint + "." + extra];
}

- (void)_edChanged
{
    [edSummary setStringValue:@"Gezeichnete Befunde:\n" + ed.summary()];
}

- (void)_edUndo:(id)s { ed.undo(); }
- (void)_edClearLayer:(id)s { [self _edSync]; ed.clearLayer(); }
- (void)_edClearAll:(id)s { ed.clearAll(); }
- (void)_edOpacity:(id)s { ed.setOpacity([s doubleValue]); }
- (void)_edPhotoRemove:(id)s { ed.removeBackground(); }

- (void)_edPhoto:(id)sender
{
    AZPickFile("image/*", "dataurl", function(data, name)
    {
        ed.setBackground(data, null, function() { [edStatus setStringValue:@"Foto „" + name + "“ geladen – jetzt Limbuspunkte setzen, um den Maßstab festzulegen."]; AZFlush(); });
    });
}

- (void)_edIOLM:(id)sender
{
    var p = iolm.lastPupil, me = self;
    if (!p || !p.ok || !iolm.lastFrontal)
    {
        [edStatus setStringValue:@"Kein ausgewertetes IOLMaster-Frontalbild – zuerst unter Auge › „IOLMaster-Ausdruck importieren …“ analysieren."];
        return;
    }
    ed.setBackground(iolm.lastFrontal, { a: p.mmPerPx, pcx: p.cx, pcy: p.cy, wtw: p.limbusPx * p.mmPerPx }, function()
    {
        ed.bg.limbus = { cx: p.cx, cy: p.cy, r: p.limbusPx / 2 };
        [me _edSync];
        [edc.wtw setStringValue:String((p.limbusPx * p.mmPerPx).toFixed(1)).replace(".", ",")];
        [edStatus setStringValue:@"IOLMaster-Frontalbild kalibriert übernommen (" + (1000 * p.mmPerPx).toFixed(1) + " µm/px, Ursprung = Pupillenmitte)."];
        AZFlush();
    });
}

- (void)_edLimbus:(id)s { [self _edSync]; [edStatus setStringValue:ed.startCalib("limbus")]; }
- (void)_edPupil:(id)s { [edStatus setStringValue:ed.startCalib("pupil")]; }
- (void)_edLimbusDone:(id)s { [self _edSync]; [edStatus setStringValue:ed.finishLimbus([self _edVal:"wtw"])]; }

- (void)_edSave:(id)sender
{
    AZDownload("hornhaut-befund.json", JSON.stringify(ed.exportProject(true)));
}

- (void)_edLoad:(id)sender
{
    var me = self;
    AZPickFile(".json,application/json", "text", function(text, name)
    {
        try
        {
            var p = JSON.parse(text);
            if (p.cornea && p.cornea.editor) p = p.cornea.editor;
            ed.importProject(p, function() { [me _edChanged]; [edStatus setStringValue:@"Projekt „" + name + "“ geladen."]; AZFlush(); });
        }
        catch (e) { [edStatus setStringValue:@"Keine gültige Projektdatei: " + e]; }
    });
}

- (void)_edCSVIn:(id)sender
{
    [self _edSync];
    var me = self, t = ed.tool, factor = [edc.csvUnit indexOfSelectedItem] === 1 ? 1000 : 1;
    if (t.kind === "points") { [edStatus setStringValue:@"CSV-Import ist für Punkte nicht möglich – andere Größe wählen."]; return; }
    AZPickFile(".csv,.txt,.tsv", "text", function(text, name)
    {
        var N = AZCorneaEditor.N, st = AZCorneaEditor.STEP, x0 = -AZCorneaEditor.EXT + st / 2;
        AZPost("api/maptogrid", { csv: text, step: 0.1, factor: factor, x0: x0, y0: x0, dstep: st, nx: N, ny: N }, function(r)
        {
            ed.addGrid(t.layer, t.kind, r.data);
            [edStatus setStringValue:@"„" + name + "“ → " + t.layer + "/" + t.kind + ": " + r.note + " (Werte " + AZFmt(r.min, 2) + " … " + AZFmt(r.max, 2) + ")"];
        }, function(e) { [edStatus setStringValue:@"CSV nicht lesbar: " + e]; });
    });
}

- (void)_edCSVOut:(id)sender
{
    [self _edSync];
    var csv = ed.exportCSV();
    if (!csv) { [edStatus setStringValue:@"Die gewählte Karte ist leer."]; return; }
    var blob = new Blob([csv], { type: "text/csv" }), a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = "karte-" + ed.tool.layer + "-" + ed.tool.kind + ".csv";
    document.body.appendChild(a);
    a.click();
    setTimeout(function() { document.body.removeChild(a); }, 100);
}

- (void)_edApply:(id)sender
{
    [edc.use setState:CPOnState];
    [self closeTool:nil];
    [self simulate:nil];
    [rightTabs selectTabViewItemAtIndex:0];
}

// --------------------------------------------------------------------------------
// Werkzeugansicht
// --------------------------------------------------------------------------------

- (void)_buildToolView
{
    var b = [toolView bounds], W = CGRectGetWidth(b), H = CGRectGetHeight(b), hh = 44;
    var back = [[CPButton alloc] initWithFrame:CGRectMake(8, 9, 230, 28)];
    [back setTitle:@"← Zurück zu den Ergebnissen"];
    [back setTarget:self];
    [back setAction:@selector(closeTool:)];
    [toolView addSubview:back];
    toolTitle = [CPTextField labelWithTitle:@""];
    [toolTitle setFont:[CPFont boldSystemFontOfSize:16.0]];
    [toolTitle setTextColor:[CPColor colorWithHexString:@"1b3a5c"]];
    [toolTitle setFrame:CGRectMake(256, 13, 700, 24)];
    [toolView addSubview:toolTitle];
    var line = [[CPBox alloc] initWithFrame:CGRectMake(0, hh - 1, W, 1)];
    [line setBoxType:CPBoxSeparator];
    [line setAutoresizingMask:CPViewWidthSizable];
    [toolView addSubview:line];

    var fr = CGRectMake(0, hh, W, H - hh);
    tools = {
        editor: { title: "Hornhaut-Editor – Befunde je Schicht zeichnen", view: [self _buildEditorTab:CGRectMake(0, 0, W, H - hh)] },
        oct: { title: "Hornhaut-Messdaten importieren", view: [self _buildMeasureTool:CGRectMake(0, 0, W, H - hh)] },
        iolm: { title: "IOLMaster – Ausdruck importieren", view: [self _buildIOLMasterTab:CGRectMake(0, 0, W, H - hh)] },
        iolcon: { title: "IOL aus der Datenbank IOLCon wählen", view: [self _buildIOLConTool:CGRectMake(0, 0, W, H - hh)] }
    };
    for (var k in tools)
    {
        var v = tools[k].view;
        [v setFrame:fr];
        [v setAutoresizingMask:CPViewWidthSizable | CPViewHeightSizable];
        [v setHidden:YES];
        [toolView addSubview:v];
    }
}

// Messdaten: Unterreiter Topographie-Karten (CSV) und OCT-Schnitte
- (CPView)_buildMeasureTool:(CGRect)f
{
    var tv = [[CPTabView alloc] initWithFrame:f];
    [tv setAutoresizingMask:CPViewWidthSizable | CPViewHeightSizable];
    var inner = CGRectMake(0, 0, CGRectGetWidth(f), CGRectGetHeight(f) - 30);

    var topo = [[CPScrollView alloc] initWithFrame:inner];
    [topo setAutohidesScrollers:YES];
    [topo setAutoresizingMask:CPViewWidthSizable | CPViewHeightSizable];
    var doc = [[CPView alloc] initWithFrame:CGRectMake(0, 0, 440, 100)];
    var y = [self _buildRows:AZTopoRows() into:doc];
    [doc setFrameSize:CGSizeMake(440, y + 20)];
    [topo setDocumentView:doc];
    var i1 = [[CPTabViewItem alloc] initWithIdentifier:"topo"];
    [i1 setLabel:@"Topographie-/Tomographiekarten (CSV)"];
    [i1 setView:topo];

    var i0 = [[CPTabViewItem alloc] initWithIdentifier:"penta"];
    [i0 setLabel:@"Pentacam-Ausdruck (Bild, PDF)"];
    [i0 setView:[self _buildPentacamTab:inner]];
    [tv addTabViewItem:i0];
    [tv addTabViewItem:i1];

    var i2 = [[CPTabViewItem alloc] initWithIdentifier:"oct"];
    [i2 setLabel:@"OCT-Schnitte (z. B. Tomey CASIA)"];
    [i2 setView:[self _buildOCTTab:inner]];
    [tv addTabViewItem:i2];
    return tv;
}

// Pentacam-Ausdruck „4 Maps Refractive": Farbkarten zurückrechnen, prüfen, übernehmen
- (CPView)_buildPentacamTab:(CGRect)f
{
    penta = { result: null, images: [], page: 0, name: "", views: [] };
    var sv = [[CPScrollView alloc] initWithFrame:f];
    [sv setAutoresizingMask:CPViewWidthSizable | CPViewHeightSizable];
    [sv setAutohidesScrollers:YES];
    var doc = [[CPView alloc] initWithFrame:CGRectMake(0, 0, 1040, 900)], me = self, y = 10;
    var text = function(t, x, w, h, color)
    {
        var l = [CPTextField labelWithTitle:t];
        [l setLineBreakMode:CPLineBreakByWordWrapping];
        [l setFrame:CGRectMake(x, y, w, h)];
        if (color) [l setTextColor:[CPColor colorWithHexString:color]];
        [doc addSubview:l];
        return l;
    };
    text("Ausdruck „4 Maps Refractive“ bzw. „4 Farbdarstellungen Refraktiv“ als Bild oder PDF laden. Die Farben der Höhen- und Dickenkarte werden über die mitgedruckte Farbskala in µm zurückgerechnet und an den aufgedruckten Zahlen geprüft. Übernommen werden Vorderfläche und Dicke; daraus folgt die Rückfläche. Das Bild geht nur an das eigene Programm und wird nicht gespeichert.", 10, 1010, 54, "444444");
    y += 62;
    var btn = function(t, x, w, sel)
    {
        var b = [[CPButton alloc] initWithFrame:CGRectMake(x, y, w, 26)];
        [b setTitle:t];
        [b setTarget:me];
        [b setAction:sel];
        [doc addSubview:b];
        return b;
    };
    btn("Ausdruck laden …", 10, 150, @selector(pentaLoad:));
    var l = [CPTextField labelWithTitle:@"BFS-Radius vorn (mm, leer = aus dem Bild):"];
    [l setFrameOrigin:CGPointMake(178, y + 5)];
    [l sizeToFit];
    [doc addSubview:l];
    penta.bfs = [[CPTextField alloc] initWithFrame:CGRectMake(184 + CGRectGetWidth([l frame]), y, 60, 26)];
    [penta.bfs setEditable:YES];
    [penta.bfs setBezeled:YES];
    [penta.bfs setTarget:self];
    [penta.bfs setAction:@selector(pentaRead:)];
    [doc addSubview:penta.bfs];
    penta.apply = btn("Übernehmen & simulieren", 560, 200, @selector(pentaApply:));
    [penta.apply setEnabled:NO];
    y += 38;
    penta.state = text("Noch kein Ausdruck geladen.", 10, 1010, 20, "1b3a5c");
    [penta.state setFont:[CPFont boldSystemFontOfSize:13.0]];
    y += 30;
    for (var i = 0; i < 3; i++)
    {
        var x = 10 + i * 345, iv = [[CPImageView alloc] initWithFrame:CGRectMake(x, y + 24, 330, 162)];
        [iv setImageScaling:CPImageScaleProportionallyDown];
        [doc addSubview:iv];
        var t = text(["Vorderfläche (Höhe)", "Dicke", "Rückfläche (nur zur Kontrolle)"][i], x, 330, 20);
        [t setFont:[CPFont boldSystemFontOfSize:13.0]];
        y += 190;
        var info = text("", x, 330, 66, "444444");
        [info setVerticalAlignment:CPTopVerticalTextAlignment];
        y -= 190;
        penta.views.push({ image: iv, info: info });
    }
    y += 264;
    penta.report = text("", 10, 1010, 420);
    [penta.report setVerticalAlignment:CPTopVerticalTextAlignment];
    [doc setFrameSize:CGSizeMake(1040, y + 440)];
    [sv setDocumentView:doc];
    return sv;
}

- (void)pentaLoad:(id)sender
{
    var me = self;
    AZPickFile("image/png,image/jpeg,application/pdf,.pdf,.bmp", "buffer", function(buf, name)
    {
        var got = function(err, images)
        {
            if (err || !images || !images.length)
            {
                [penta.state setStringValue:"Datei konnte nicht gelesen werden" + (err ? ": " + err : "")];
                AZFlush();
                return;
            }
            penta.images = images;
            penta.page = 0;
            [penta.bfs setStringValue:""];
            [me pentaRead:nil];
        };
        [penta.state setStringValue:"Lese den Ausdruck …"];
        AZFlush();
        if (/\.pdf$/i.test(name)) { AZPdf.pageImages(buf, got); return; }
        var url = URL.createObjectURL(new Blob([buf]));
        AZToPNG(url, function(png) { URL.revokeObjectURL(url); got(png ? null : "kein Bild", png ? [png] : null); });
    });
}

- (void)pentaRead:(id)sender
{
    if (!penta.images.length) return;
    var me = self, v = parseFloat([penta.bfs stringValue].replace(",", "."));
    [penta.apply setEnabled:NO];
    [penta.state setStringValue:"Werte die Karten aus …"];
    AZPost("api/pentacam", { image: penta.images[penta.page], bfsMm: isNaN(v) ? 0 : v }, function(r) { [me _pentaShow:r]; }, function(e)
    {
        // mehrseitige PDF: die Karten stehen nicht immer auf der ersten Seite
        if (penta.page + 1 < penta.images.length) { penta.page++; [me pentaRead:nil]; return; }
        penta.result = null;
        for (var i = 0; i < 3; i++) { [penta.views[i].image setImage:nil]; [penta.views[i].info setStringValue:""]; }
        [penta.report setStringValue:""];
        [penta.state setStringValue:"Nicht lesbar: " + e];
        AZFlush();
    });
}

- (void)_pentaShow:(JSObject)r
{
    penta.result = r;
    var maps = [r.front, r.thick, r.back];
    for (var i = 0; i < 3; i++)
    {
        var m = maps[i];
        [penta.views[i].image setImage:m.preview ? [[CPImage alloc] initWithContentsOfFile:m.preview size:CGSizeMake(490, 240)] : nil];
        [penta.views[i].info setStringValue:(m.ok ? "links Original, rechts zurückgerechnet\n" + AZFmt(m.stepUm, 1) + " µm je Farbstufe; " + m.numbers + " von " + m.checked + " gelesenen Zahlen passen, Streuung " + AZFmt(m.devUm, 1) + " µm" : "nicht verwendbar: " + m.reason)];
    }
    if (r.bfsMm) [penta.bfs setStringValue:AZFmt(r.bfsMm, 2)];
    [penta.apply setEnabled:r.front.ok];
    [penta.state setStringValue:r.front.ok ? (r.thick.ok ? "Vorderfläche und Dicke gelesen. Bitte Original und Rückrechnung vergleichen, dann übernehmen." : "Nur die Vorderfläche ist verwendbar. Dicke und Rückfläche des Modells bleiben unverändert.") : "Die Vorderfläche ist nicht verwendbar, es wird nichts übernommen."];
    var t = (r.warnings || []).map(function(w) { return "⚠ " + w; }).concat((r.signs || []).map(function(s) { return s.name + ": " + s.value; }));
    t.push("", "Grenzen: Feine Narben und Epithelunregelmäßigkeiten enthält der Ausdruck nicht. Außerhalb von 4,3 mm Radius gilt der Randwert. Bei stark unregelmäßiger Hornhaut ist der CSV-Export des Pentacam genauer.");
    [penta.report setStringValue:t.join("\n")];
    AZFlush();
}

- (void)pentaApply:(id)sender
{
    var r = penta.result;
    if (!r || !r.front.ok || busy || !config) return;
    [self _pushFormsIntoConfig];
    var c = config.cornea, M = c.maps;
    M.anterior = { enable: true, csv: r.front.csv, kind: "elevation_bfs", units: "um", bfsR: r.bfsMm, step: 0.1, invert: false };
    M.posterior.enable = false;
    M.pachy.enable = r.thick.ok;
    if (r.thick.ok)
    {
        M.pachy = { enable: true, csv: r.thick.csv, kind: "thickness", units: "um", bfsR: 0, step: 0.1, invert: false };
        if (c.fuchs.enable) c.fuchs.measuredCctUm = Math.round(r.apexUm);
    }
    c.keratoconus.enable = false;
    [self _pullConfigIntoForms];
    [self closeTool:nil];
    [self setStatus:@"Pentacam-Karten übernommen – simuliere …"];
    [self simulate:nil];
}

- (void)_showTool:(CPString)name
{
    for (var k in tools)
        [tools[k].view setHidden:k !== name];
    [toolTitle setStringValue:tools[name].title];
    [leftTabs setHidden:YES];
    [rightTabs setHidden:YES];
    [toolView setHidden:NO];
    if (name === "editor") [self _edSync];
}

- (void)closeTool:(id)sender
{
    [toolView setHidden:YES];
    [leftTabs setHidden:NO];
    [rightTabs setHidden:NO];
}

- (void)_toolSimulate:(id)sender
{
    if (tools.editor && ![tools.editor.view isHidden])
    {
        [self _edApply:nil];
        return;
    }
    [self closeTool:nil];
    [self simulate:nil];
    [rightTabs selectTabViewItemAtIndex:0];
}

- (void)openCorneaEditor:(id)sender { [self _showTool:"editor"]; }
- (void)openCorneaOCT:(id)sender { [self _showTool:"oct"]; }
- (void)openIOLMaster:(id)sender { [self _showTool:"iolm"]; }
- (void)openIOLCon:(id)sender { [self _showTool:"iolcon"]; }

// --------------------------------------------------------------------------------
// IOLCon (https://iolcon.org): Katalog laden, Linse suchen, Spezifikationen und Konstanten übernehmen
// --------------------------------------------------------------------------------

- (CPView)_buildIOLConTool:(CGRect)f
{
    var v = [[CPView alloc] initWithFrame:f], W = CGRectGetWidth(f), H = CGRectGetHeight(f), me = self;
    var y = 14;
    var online = [[CPButton alloc] initWithFrame:CGRectMake(16, y, 250, 28)];
    [online setTitle:@"Katalog von iolcon.org laden"];
    [online setTarget:self];
    [online setAction:@selector(_iolconOnline:)];
    [v addSubview:online];
    iolconConst = [[CPPopUpButton alloc] initWithFrame:CGRectMake(274, y, 220, 28) pullsDown:NO];
    [iolconConst addItemWithTitle:@"optimierte Konstanten"];
    [iolconConst addItemWithTitle:@"nominale Konstanten"];
    [v addSubview:iolconConst];
    var lib = [[CPButton alloc] initWithFrame:CGRectMake(744, y, 260, 28)];
    [lib setTitle:@"Hinterlegte Linsen (Datenblätter)"];
    [lib setTarget:self];
    [lib setAction:@selector(_iolconBuiltin:)];
    [v addSubview:lib];
    var file = [[CPButton alloc] initWithFrame:CGRectMake(504, y, 230, 28)];
    [file setTitle:@"IOLCon-XML-Datei laden …"];
    [file setTarget:self];
    [file setAction:@selector(_iolconFile:)];
    [v addSubview:file];
    y += 38;
    iolconInfo = [CPTextField labelWithTitle:@"Noch kein Katalog geladen. Online-Abruf über den lokalen Server; ohne Internet: XML-Datei von iolcon.org (Lens download) laden."];
    [iolconInfo setFrame:CGRectMake(16, y, W - 32, 18)];
    [iolconInfo setTextColor:[CPColor grayColor]];
    [v addSubview:iolconInfo];
    y += 26;
    var sl = [CPTextField labelWithTitle:@"Suche:"];
    [sl setFrame:CGRectMake(16, y + 4, 60, 20)];
    [v addSubview:sl];
    iolconSearch = [[CPTextField alloc] initWithFrame:CGRectMake(76, y, 420, 28)];
    [iolconSearch setEditable:YES];
    [iolconSearch setBezeled:YES];
    [iolconSearch setPlaceholderString:@"Hersteller, Name oder Konzept (z. B. trifocal, toric)"];
    [iolconSearch setDelegate:self];
    [v addSubview:iolconSearch];
    y += 38;
    var listH = H - y - 16;
    iolconScroll = [[CPScrollView alloc] initWithFrame:CGRectMake(16, y, 560, listH)];
    [iolconScroll setAutohidesScrollers:YES];
    [iolconScroll setAutoresizingMask:CPViewHeightSizable];
    [iolconScroll setBorderType:CPLineBorder];
    [iolconScroll setDocumentView:[[CPView alloc] initWithFrame:CGRectMake(0, 0, 540, 10)]];
    [v addSubview:iolconScroll];
    iolconDetail = [CPTextField labelWithTitle:@""];
    [iolconDetail setLineBreakMode:CPLineBreakByWordWrapping];
    [iolconDetail setFrame:CGRectMake(596, y, Math.max(300, W - 612), 260)];
    [iolconDetail setAutoresizingMask:CPViewWidthSizable];
    [v addSubview:iolconDetail];
    iolconApply = [[CPButton alloc] initWithFrame:CGRectMake(596, y + 270, 300, 30)];
    [iolconApply setTitle:@"In das Modell übernehmen"];
    [iolconApply setTarget:self];
    [iolconApply setAction:@selector(_iolconApply:)];
    [iolconApply setEnabled:NO];
    [v addSubview:iolconApply];
    iolconLenses = [];
    return v;
}

- (void)_iolconLoaded:(id)r
{
    iolconLenses = r.lenses || [];
    iolconSel = null;
    [iolconInfo setStringValue:iolconLenses.length + " Linsen aus " + r.source + (r.downloaded ? " (Stand " + r.downloaded + ")" : "") + ". Linse anklicken, Angaben prüfen, übernehmen."];
    [iolconInfo setTextColor:[CPColor colorWithHexString:@"1b3a5c"]];
    [self _iolconFilter];
}

- (void)_iolconOnline:(id)sender
{
    var me = self, c = [iolconConst indexOfSelectedItem] === 1 ? "nominal" : "optimized";
    [iolconInfo setStringValue:@"Lade Katalog von iolcon.org …"];
    fetch("api/iolcon/online?constants=" + c).then(function(r) { return r.json(); }).then(function(j) {
        if (j.error) { [iolconInfo setStringValue:j.error]; [iolconInfo setTextColor:[CPColor redColor]]; }
        else [me _iolconLoaded:j];
        AZFlush();
    }, function(e) { [iolconInfo setStringValue:String(e)]; AZFlush(); });
}

- (void)_iolconBuiltin:(id)sender
{
    var me = self;
    fetch("api/iolcon/builtin").then(function(r) { return r.json(); }).then(function(j) {
        if (j.error) [iolconInfo setStringValue:j.error];
        else [me _iolconLoaded:j];
        AZFlush();
    });
}

- (void)_iolconFile:(id)sender
{
    var me = self;
    AZPickFile(".xml,text/xml,application/xml", "text", function(text, name)
    {
        fetch("api/iolcon/parse", { method: "POST", body: text }).then(function(r) { return r.json(); }).then(function(j) {
            if (j.error) { [iolconInfo setStringValue:j.error]; [iolconInfo setTextColor:[CPColor redColor]]; }
            else { j.source = name; [me _iolconLoaded:j]; }
            AZFlush();
        });
    });
}

- (void)_iolconFilter
{
    var q = ([iolconSearch stringValue] || "").toLowerCase().split(/\s+/).filter(function(t) { return t; });
    var doc = [[CPView alloc] initWithFrame:CGRectMake(0, 0, 540, 10)], y = 0, n = 0;
    for (var i = 0; i < iolconLenses.length && n < 400; i++)
    {
        var l = iolconLenses[i], hay = (l.label + " " + l.summary).toLowerCase();
        if (!q.every(function(t) { return hay.indexOf(t) >= 0; })) continue;
        var b = [[CPButton alloc] initWithFrame:CGRectMake(4, y, 532, 22)];
        [b setBordered:NO];
        [b setAlignment:CPLeftTextAlignment];
        [b setTitle:l.label + (l.concept ? "  ·  " + l.concept : "")];
        [b setTag:i];
        [b setTarget:self];
        [b setAction:@selector(_iolconSelect:)];
        if (iolconSel === i) [b setFont:[CPFont boldSystemFontOfSize:12.0]];
        [doc addSubview:b];
        y += 23; n++;
    }
    [doc setFrameSize:CGSizeMake(540, Math.max(y, 10))];
    [iolconScroll setDocumentView:doc];
}

- (void)controlTextDidChange:(CPNotification)n
{
    if ([n object] === iolconSearch) { [self _iolconFilter]; return; }
    [self _schematicSoon];
}

- (void)_iolconSelect:(id)sender
{
    iolconSel = [sender tag];
    var l = iolconLenses[iolconSel], k = l.constants || {}, me = self;
    var show = function(l)
    {
        var k = l.constants || {};
        var t = l.label + "\n\n" + (l.summary || "–") + "\n\nKonstanten: " +
            (k.srkt ? "SRK/T A " + AZFmt(k.srkt, 1) : "") +
            (k.a0 || k.a1 ? " · Haigis " + AZFmt(k.a0, 2) + " / " + AZFmt(k.a1, 3) + " / " + AZFmt(k.a2, 3) : "") +
            (k.hofferQ ? " · Hoffer Q pACD " + AZFmt(k.hofferQ, 2) : "") +
            (k.holladay1 ? " · Holladay 1 SF " + AZFmt(k.holladay1, 2) : "") +
            "\n" + (k.source || "") +
            ((l.notes || []).length ? "\n\nHinweise: " + l.notes.join("; ") : "") +
            "\n\nÜbernommen werden Index, Abbe-Zahl, Optik-Ø, Design (Konzept), Addition, Asphärik und die Konstanten; die Position folgt der Haigis-ELP.";
        [iolconDetail setStringValue:t];
        [iolconApply setEnabled:YES];
    };
    [self _iolconFilter];
    if (!l.summary && !k.srkt && l.id)
    {
        // Online-Liste ohne Details: Linse einzeln nachladen
        [iolconDetail setStringValue:@"Lade Details …"];
        var c = [iolconConst indexOfSelectedItem] === 1 ? "nominal" : "optimized";
        fetch("api/iolcon/online?constants=" + c + "&lenses=" + encodeURIComponent(l.id)).then(function(r) { return r.json(); }).then(function(j) {
            if (j.lenses && j.lenses.length) { iolconLenses[iolconSel] = j.lenses[0]; show(j.lenses[0]); }
            else [iolconDetail setStringValue:j.error || "keine Details"];
            AZFlush();
        });
        return;
    }
    show(l);
}

- (void)_iolconApply:(id)sender
{
    if (iolconSel === null || !iolconLenses[iolconSel]) return;
    var l = iolconLenses[iolconSel];
    [self _pushFormsIntoConfig];
    for (var key in l.patch)
        AZSet(config, "lens.iol." + key, l.patch[key]);
    AZSet(config, "lens.type", "iol");
    [self _pullConfigIntoForms];
    [self _refreshTrees];
    [self closeTool:nil];
    [self setStatus:@"IOL übernommen: " + l.label + " – Simulieren zeigt Formelvergleich und Netzhautbild"];
}

@end
