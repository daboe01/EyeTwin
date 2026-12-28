#!/usr/bin/env python3
# Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
# Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.
"""Erzeugt aus der laufenden Anwendung die automatisch gepflegten Teile des Handbuchs:

  docs/parameter_referenz.tex   alle Felder der Oberfläche mit Schlüssel, Standardwert und Bereich
  docs/vorlagen_tabelle.tex     alle Beispielfälle mit berechneter Refraktion und Visus

Aufruf (Server läuft auf Port 8090, Playwright mit Chrome installiert):
  python3 docs/werkzeuge/handbuch_daten.py [http://127.0.0.1:8090/]
"""
import asyncio, json, os, re, sys
from playwright.async_api import async_playwright

URL = sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:8090/"
DOCS = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
CHROME = os.environ.get("CHROME", "/usr/bin/google-chrome")

# Was ein Beispielfall zeigt (Schlüssel = Anfang des Namens in web/Presets.j)
ZEIGT = {
    "Gesundes Auge": "Ausgangspunkt; Aberrationen höherer Ordnung und Farbfehler eines Normalauges",
    "Myopie −3 dpt, unkorrigiert": "Defokusunschärfe; die Refraktion wird korrekt ermittelt",
    "Myopie −3 dpt mit Brille": "Korrektur; Bild 3,6 % kleiner als mit Kontaktlinse",
    "Myopie −3 dpt mit weicher KL": "Korrektur ohne Brillenverkleinerung",
    "Hohe Myopie −10 dpt mit Brille": "Brillenverkleinerung deutlich sichtbar (Bildgröße wie auf der Netzhaut)",
    "Hohe Myopie −10 dpt mit weicher KL": "Bild 11,6 % größer als mit Brille",
    "Astigmatismus": "richtungsabhängige Unschärfe der Landolt-Lücken",
    "Keratokonus, unkorrigiert": "Koma, irreguläre Unschärfe, Doppelkonturen",
    "Keratokonus mit Brille": "beste sphärische Brille: die irregulären Anteile bleiben",
    "Keratokonus mit formstabiler KL": "Tränenlinse gleicht die Vorderfläche aus, Rest von der Rückfläche",
    "Keratokonus mit weicher KL": "weiche Linse schmiegt sich an: kein Ausgleich",
    "Keratokonus vor CAIRS": "Durchschnittsauge der CAIRS-Kohorte von Veselý et al. vor dem Eingriff",
    "Keratokonus nach CAIRS": "dasselbe Auge mit Ringsegment: flacher, weniger Koma, Astigmatismus bleibt",
    "Trockenes Auge": "Epitheldefekte und Tränenfilmaufriss; wechselt mit dem Lidschlag",
    "Fuchs-Dystrophie Stadium 5": "Guttae, Ödem mit Rückflächen-Vorwölbung, Streulicht; Ödemprognose unter Kennzahlen",
    "Fuchs Stadium 5 nach DMEK": "Guttae entfernt, Ödem nach Zander et al. zurückgebildet",
    "Map-Dot-Fingerprint": "unregelmäßige Epitheloberfläche, monokulare Doppelbilder",
    "Nach LASIK −6 dpt mit Makrostriae": "Flapfalten: Streifen senkrecht zur Faltenrichtung",
    "Nach LASIK −6 dpt": "abgeflachte Hornhaut, induzierte sphärische Aberration, K für IOL-Formeln",
    "Nach PRK": "subepithelialer Haze: Kontrastverlust und Blendung",
    "DMEK mit Transplantatfalten": "Wirkung von Falten im Transplantat",
    "DSAEK (Hyperopieshift)": "Hyperopieshift durch den Meniskus des Lentikels",
    "DSAEK mit Interface-Trübung": "Interface-Streuung, Welligkeit, unregelmäßige Rückfläche, Wirtstrübung",
    "PKP": "hoher, schräger Astigmatismus des Transplantats",
    "Kernkatarakt": "Schleier und Gelbstich (RGB)",
    "Hintere Schalentrübung": "starke Wirkung bei enger Pupille",
    "Rindenkatarakt": "Speichen wirken erst bei weiter Pupille",
    "Pseudophakie monofokal": "automatisch berechnete IOL",
    "Pseudophakie torisch, korrekt": "torische IOL auf dem steilen Meridian gleicht den Hornhautastigmatismus aus",
    "Pseudophakie torisch, 15°": "gleiche Planung, Linse 15° verdreht: Restzylinder schräg",
    "Trifokale IOL – Ferne": "Halos durch die defokussierten Nah- und Intermediärbilder",
    "Trifokale IOL – Lesen": "Nahfokus mit Schleier des Fernbildes",
    "Bifokale IOL": "Halos, Ringe in der PSF bei weiter Pupille",
    "EDOF-IOL": "verlängerte Schärfentiefe durch sphärische Aberration",
    "Pseudophakie + trifokales Add-on": "Add-on-Linse im Sulcus",
    "Phake ICL": "phake Hinterkammerlinse vor der natürlichen Linse",
    "Nachstar (Fibrose)": "Streuung und Lichtverlust an der Hinterkapsel",
    "Nachstar nach YAG": "klare zentrale Öffnung, Reststreuung am Rand",
    "Lesen 40 cm": "beginnende Presbyopie (1,5 dpt Akkommodation reichen nicht)",
}

def tex(s):
    s = str(s)
    for a, b in (("\\", r"\textbackslash{}"), ("&", r"\&"), ("%", r"\%"), ("#", r"\#"), ("_", r"\_"), ("{", r"\{"), ("}", r"\}"),
                 ("≈", r"$\approx$"), ("≥", r"$\geq$"), ("≤", r"$\leq$"), ("→", r"$\rightarrow$"), ("●", r"\textbullet"),
                 ("Δ", r"$\Delta$"), ("σ", r"$\sigma$"), ("λ", r"$\lambda$"), ("′", r"\arcmin{}"), ("−", r"$-$"), ("×", r"$\times$"),
                 ("Ø", r"\O{}"), ("µ", r"\textmu{}"), ("…", r"\dots{}"), ("„", r"\glqq{}"), ("“", r"\grqq{}"), ("∞", r"$\infty$"),
                 ("⁴", r"\textsuperscript{4}"), ("²", r"\textsuperscript{2}"), ("α", r"$\alpha$"), ("ρ", r"$\rho$")):
        s = s.replace(a, b)
    return s

def key(k):
    """Konfigurationsschlüssel mit Trennstellen nach Punkten und vor Großbuchstaben"""
    return re.sub(r"(?<=[a-z])(?=[A-Z])", lambda m: r"\allowbreak{}", tex(k).replace(".", r".\allowbreak{}"))

def trenn(s):
    """Trennhilfen für lange Wörter in schmalen Spalten"""
    return s.replace("polychromatisch", r"poly\-chro\-matisch").replace("konventionell", r"konven\-tionell")

def num(v):
    if isinstance(v, bool):
        return "ein" if v else "aus"
    if isinstance(v, (int, float)):
        t = ("%.4f" % v).rstrip("0").rstrip(".") if isinstance(v, float) else str(v)
        return t.replace(".", ",").replace("-", "−")
    if v is None or v == "":
        return "–"
    return str(v)

def get(cfg, path):
    cur = cfg
    for k in path.split("."):
        if not isinstance(cur, dict) or k not in cur:
            return None
        cur = cur[k]
    return cur

async def main():
    async with async_playwright() as p:
        b = await p.chromium.launch(executable_path=CHROME, args=["--no-sandbox"])
        pg = await b.new_page()
        await pg.goto(URL)
        await pg.wait_for_function("document.body.innerText.includes('Fertig in')", timeout=120000)
        tabs = await pg.evaluate("JSON.parse(JSON.stringify(AZFormTabs()))")
        defaults = await pg.evaluate("JSON.parse(JSON.stringify(CPApp._delegate.defaults))")
        # --- Parameterreferenz ---
        out = ["% Automatisch erzeugt von docs/werkzeuge/handbuch_daten.py – nicht von Hand ändern.",
               r"\begin{longtable}{L{5.2cm}L{4.3cm}L{1.9cm}L{2.6cm}}", r"\toprule",
               r"\textbf{Feld} & \textbf{Schlüssel} & \textbf{Standard} & \textbf{Bereich / Auswahl}\\\midrule\endhead"]
        n = 0
        for name, rows in tabs:
            out.append(r"\multicolumn{4}{l}{\rule{0pt}{3.2ex}\textbf{\large Reiter „%s“}}\\\midrule" % tex(name))
            for r in rows:
                kind = r[0]
                if kind in ("sec", "sub") and len(r) > 1 and r[1]:
                    if out[-1].startswith(r"\multicolumn{4}{l}{\rule{0pt}{2.6ex}"):
                        out.pop()  # Abschnitt ohne Felder
                    out.append(r"\multicolumn{4}{l}{\rule{0pt}{2.6ex}\textit{%s}}\\" % tex(r[1]))
                elif kind in ("num", "text"):
                    rng = "–"
                    if len(r) > 3 and isinstance(r[3], list) and len(r[3]) == 2:
                        rng = "%s … %s" % (num(r[3][0]), num(r[3][1]))
                    elif "(S 0–1)" in r[1] or "(0–1)" in r[1]:
                        rng = "0 … 1"
                    out.append(r"%s & \cfg{%s} & %s & %s\\" % (tex(r[1]), key(r[2]), tex(num(get(defaults, r[2]))), tex(rng)))
                    n += 1
                elif kind == "chk":
                    out.append(r"%s & \cfg{%s} & %s & ein / aus\\" % (tex(r[1]), key(r[2]), tex(num(bool(get(defaults, r[2]))))))
                    n += 1
                elif kind == "pop":
                    d = get(defaults, r[2])
                    dn = next((o[1] for o in r[3] if o[0] == d or (o[0] in ("", None) and d in ("", None))), num(d))
                    out.append(r"%s & \cfg{%s} & %s & %s\\" % (tex(r[1]), key(r[2]), tex(dn.split(" (")[0]), tex("; ".join(o[1].split(" (")[0] for o in r[3]))))
                    n += 1
                elif kind == "file":
                    out.append(r"%s & \cfg{%s} & – & Datei\\" % (tex(r[1]), key(r[2])))
                    n += 1
        out += [r"\bottomrule", r"\end{longtable}", ""]
        open(os.path.join(DOCS, "parameter_referenz.tex"), "w").write(trenn("\n".join(out)))
        print("Parameterreferenz:", n, "Felder")
        # --- Beispielfälle ---
        np_ = await pg.evaluate("AZPresets().length")
        rows = []
        for i in range(np_):
            r = await pg.evaluate("""async (i) => { var d=CPApp._delegate, ps=AZPresets(), c=JSON.parse(JSON.stringify(d.defaults)); ps[i][1](c);
               var resp = await fetch('api/simulate',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(c)});
               var j = await resp.json(); if (j.error) return [ps[i][0], 'FEHLER', j.error];
               var m={}; (j.metrics||[]).forEach(function(k){m[k.name]=k.value});
               var g=function(p){for (var k in m) if (k.indexOf(p)===0) return m[k]; return ''};
               return [ps[i][0], g('Refraktion'), g('Geschätzter').split(' ')[0], (j.warnings||[]).join(' | ')]; }""", i)
            if r[1] == "FEHLER" or r[3]:
                print("ACHTUNG", r)
            rows.append(r)
            print(i + 1, r[0], r[1], r[2], flush=True)
        out = ["% Automatisch erzeugt von docs/werkzeuge/handbuch_daten.py – nicht von Hand ändern.",
               r"\begin{longtable}{r L{4.1cm} L{4.5cm} L{3.4cm} r}",
               r"\caption{Beispielfälle im Reiter \ui{Auge} $\rightarrow$ \ui{Vorlage} mit der berechneten Refraktion (Brillenebene) und dem geschätzten Visus}\label{tab:presets}\\",
               r"\toprule", r"\textbf{Nr.} & \textbf{Fall} & \textbf{Was er zeigt} & \textbf{Refraktion} & \textbf{Visus}\\\midrule\endfirsthead",
               r"\toprule", r"\textbf{Nr.} & \textbf{Fall} & \textbf{Was er zeigt} & \textbf{Refraktion} & \textbf{Visus}\\\midrule\endhead"]
        for i, r in enumerate(rows):
            keys = sorted((k for k in ZEIGT if r[0].startswith(k)), key=len, reverse=True)
            if not keys:
                print("ACHTUNG: keine Beschreibung für", r[0])
            refr = r[1].replace("-", "−").replace(" / ", "/").replace(" × ", "×").replace(".", ",").replace("−0,00×", "0,00×")
            out.append(r"%d & %s & %s & %s & %s\\" % (i + 1, tex(r[0]), tex(ZEIGT[keys[0]] if keys else ""), tex(refr).replace("°", r"\textdegree{}"), tex(r[2])))
        out += [r"\bottomrule", r"\end{longtable}", ""]
        open(os.path.join(DOCS, "vorlagen_tabelle.tex"), "w").write("\n".join(out))
        await b.close()

asyncio.run(main())
