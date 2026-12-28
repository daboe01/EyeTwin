#!/usr/bin/env python3
# Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
# Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.
"""Nimmt die Bildschirmfotos des Handbuchs neu auf (docs/abbildungen/*.jpg).

Server auf Port 8090 starten, dann: python3 docs/werkzeuge/abbildungen.py [Name ...]   (ohne Namen: alle)
Benötigt Playwright mit Chrome und Pillow. OCT, Frontalfoto und IOLMaster-Ausdruck sind synthetisch.
"""
import asyncio, io, os, sys
from PIL import Image
from playwright.async_api import async_playwright
OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "abbildungen")
# Anteil der Bildhöhe, der erhalten bleibt (leerer unterer Rand entfällt)
KEEP = {n: 0.80 for n in ("lasik_striae", "fuchs", "katarakt", "pkp", "kk_rgp", "kk_unkorrigiert", "torisch_ok", "torisch_15", "groesse_brille", "groesse_kl")}
KEEP.update({n: 0.715 for n in ("nacht_gesund", "nacht_katarakt", "nacht_trifokal")})
W,H=1400,950
async def main(only=None):
    async with async_playwright() as p:
        b = await p.chromium.launch(executable_path="/usr/bin/google-chrome", args=["--no-sandbox"])
        pg = await b.new_page(viewport={"width":W,"height":H}, device_scale_factor=1.5)
        errs=[]
        pg.on("pageerror", lambda e: errs.append(str(e)))
        await pg.goto("http://127.0.0.1:8090/")
        await pg.wait_for_function("document.body.innerText.includes('Fertig in')", timeout=120000)
        async def done():
            await pg.wait_for_timeout(400)
            await pg.wait_for_function("document.body.innerText.includes('Fertig in')", timeout=90000)
            await pg.wait_for_timeout(900)
        async def preset(name, extra="function(c){}"):
            await pg.evaluate("""([name, extra]) => { var d=CPApp._delegate, ps=AZPresets(), c=JSON.parse(JSON.stringify(d.defaults));
                for (var i=0;i<ps.length;i++) if (ps[i][0]===name) ps[i][1](c);
                (eval('('+extra+')'))(c); d.config=c; objj_msgSend(d,'_pullConfigIntoForms'); objj_msgSend(d,'simulate:',null); }""", [name, extra])
            await done()
        RT=["Netzhautbild","Vorlage","PSF/Wellenfront","MTF/Zernike","Defokuskurve","Schnittbild","Kennzahlen"]
        async def rtab(i):
            for l in await pg.get_by_text(RT[i], exact=True).all():
                box = await l.bounding_box()
                if box and box["y"]<80 and box["x"]>520:
                    await pg.mouse.click(box["x"]+5, box["y"]+5); break
            await pg.mouse.move(700, 948)
            await pg.wait_for_timeout(1000)
        LT=["Auge","Hornhaut","Erkrankungen","KPL","Linse/IOL","Korrektur","Bild"]
        async def ltab(i):
            for l in await pg.get_by_text(LT[i], exact=True).all():
                box = await l.bounding_box()
                if box and box["y"]<80 and box["x"]<520:
                    await pg.mouse.click(box["x"]+5, box["y"]+5); break
            await pg.wait_for_timeout(700)
        async def opensec(title):
            st = await pg.evaluate("(k)=>{try{return localStorage.getItem('augenzwilling.open.'+k)}catch(e){return null}}", title)
            if st != 'true':
                import re as _re
                loc = pg.get_by_text(_re.compile("^"+_re.escape(title))).first
                bb = await loc.bounding_box(); await pg.mouse.click(bb["x"]+5, bb["y"]+5); await pg.wait_for_timeout(800)
        async def click(text, last=False):
            loc = pg.get_by_text(text, exact=True); loc = loc.last if last else loc.first
            bb = await loc.bounding_box(); await pg.mouse.click(bb["x"]+5, bb["y"]+5); await pg.wait_for_timeout(500)
        async def shot(name, x=0, y=0, w=W, h=H):
            raw = await pg.screenshot(clip={"x":x,"y":y,"width":w,"height":h})
            im = Image.open(io.BytesIO(raw)).convert("RGB")
            if name in KEEP: im = im.crop((0, 0, im.width, int(im.height*KEEP[name])))
            if im.width > 1500: im = im.resize((1500, int(im.height*1500/im.width)), Image.LANCZOS)
            im.save(os.path.join(OUT, name+".jpg"), quality=86)
        RX=521  # rechte Spalte
        jobs={}
        def job(f): jobs[f.__name__]=f; return f
        @job
        async def uebersicht():
            await preset("Gesundes Auge (Standard)"); await ltab(0); await rtab(0); await shot("uebersicht")
        @job
        async def parameter():
            await preset("Keratokonus, unkorrigiert", "function(c){c.view.pupilMm=5;}"); await ltab(2)
            await opensec("Keratokonus")
            await shot("parameter_erkrankungen",0,46,520,900)
            await rtab(0); await shot("kk_unkorrigiert",RX,46,W-RX,890)
            await rtab(2); await shot("kk_psf",RX,46,W-RX,520)
            await preset("Keratokonus mit formstabiler KL", "function(c){c.view.pupilMm=5;}"); await rtab(0); await shot("kk_rgp",RX,46,W-RX,890)
        @job
        async def cairs():
            await preset("Keratokonus nach CAIRS (Kmax 52 dpt)"); await rtab(5); await shot("schnitt_cairs",RX,46,W-RX,890); await rtab(0)
        @job
        async def bifokal():
            await preset("Bifokale IOL bei großer Pupille (Halos)"); await ltab(4); await opensec("IOL im Kapselsack")
            await shot("parameter_linse",0,46,520,900)
            await rtab(2); await shot("psf_bifokal",RX,46,W-RX,520)
            await rtab(3); await shot("mtf_bifokal",RX,46,W-RX,720)
        @job
        async def defokus():
            await preset("Trifokale IOL – Ferne", "function(c){c.view.pupilMm=3.5;}"); await rtab(4)
            await pg.wait_for_timeout(1500); await pg.wait_for_function("!document.body.innerText.includes('Berechne Defokuskurve')", timeout=240000); await pg.wait_for_timeout(1200)
            await shot("defokus_trifokal",RX,46,W-RX,640); await rtab(0)
        @job
        async def pkp():
            await preset("PKP mit hohem Astigmatismus"); await rtab(0); await shot("pkp",RX,46,W-RX,890)
            await rtab(5); await shot("schnitt_pkp",RX,46,W-RX,890)
            await rtab(6); await shot("kennzahlen",RX,46,W-RX,890)
        @job
        async def katarakt():
            await preset("Kernkatarakt (mittel, RGB)"); await rtab(0); await shot("katarakt",RX,46,W-RX,890)
        @job
        async def fuchs():
            await preset("Fuchs-Dystrophie Stadium 5 (Guttae + Ödem)"); await rtab(5); await shot("schnitt_fuchs",RX,46,W-RX,890)
            await rtab(0); await shot("fuchs",RX,46,W-RX,890)
        @job
        async def lasik():
            await preset("Nach LASIK −6 dpt mit Makrostriae")
            await ltab(2); await opensec("Zustand nach LASIK / PRK / SMILE"); await rtab(5); await shot("lasik",0,0,W,H)
            await rtab(0); await shot("lasik_striae",RX,46,W-RX,890)
        @job
        async def nacht():
            for nm,ex in (("nacht_gesund","function(c){c.image.source='night';c.view.pupilMm=6;}"),("nacht_trifokal","function(c){c.image.source='night';c.view.pupilMm=6;}"),("nacht_katarakt","function(c){c.image.source='night';c.view.pupilMm=6;c.lens.cataract.enable=true;c.lens.cataract.nuclear=0.6;c.sim.glare.ageY=70;}")):
                await preset("Trifokale IOL – Ferne" if "trifokal" in nm else "Gesundes Auge (Standard)", ex); await rtab(0)
                await pg.evaluate("()=>{}"); await shot(nm,RX,46,W-RX,890)
        @job
        async def brille():
            for nm,pr in (("groesse_brille","Hohe Myopie −10 dpt mit Brille"),("groesse_kl","Hohe Myopie −10 dpt mit weicher KL")):
                await preset(pr); await rtab(0); await shot(nm,RX,46,W-RX,890)
        @job
        async def torisch():
            for nm,pr in (("torisch_ok","Pseudophakie torisch, korrekt ausgerichtet"),("torisch_15","Pseudophakie torisch, 15° verdreht")):
                await preset(pr); await rtab(0); await shot(nm,RX,46,W-RX,890)
        @job
        async def iolcon():
            await preset("Pseudophakie monofokal"); await ltab(4)
            await pg.evaluate("()=>{var d=CPApp._delegate; objj_msgSend(d,'openIOLCon:',null);}"); await pg.wait_for_timeout(1500)
            await click("Hinterlegte Linsen (Datenblätter)"); await pg.wait_for_timeout(1500)
            try:
                loc = pg.get_by_text("Clareon", exact=False).first
                bb = await loc.bounding_box(); await pg.mouse.click(bb["x"]+10, bb["y"]+5); await pg.wait_for_timeout(800)
            except Exception as e: print("iolcon sel", e)
            await shot("iolcon",0,0,W,H)
            await pg.evaluate("()=>{var d=CPApp._delegate; objj_msgSend(d,'closeTool:',null);}"); await pg.wait_for_timeout(600)
        async def chooser(click_text, path):
            async with pg.expect_file_chooser() as fc:
                await click(click_text)
            await (await fc.value).set_files(path); await pg.wait_for_timeout(1500)
        async def canvas_box():
            return await pg.evaluate("()=>{var c=[...document.querySelectorAll('canvas')].filter(c=>c.width===600&&c.height===600&&c.getBoundingClientRect().width>500)[0]; var r=c.getBoundingClientRect(); return [r.left,r.top,r.width];}")
        @job
        async def editor():
            await preset("Gesundes Auge (Standard)"); await ltab(2)
            await pg.evaluate("()=>{objj_msgSend(CPApp._delegate,'openCorneaEditor:',null);}"); await pg.wait_for_timeout(1000)
            await pg.evaluate("""()=>{ var ed=CPApp._delegate.ed;
                for (var i=0;i<7;i++) ed.commit({layer:'back',kind:'height',tool:'line',value:4,width:60,soft:true,pts:[[-1.8,0.7-0.25*i],[1.8,-0.1-0.25*i]],seed:10+i});
                ed.commit({layer:'back',kind:'points',tool:'spray',width:1800,density:600,pdiam:20,pheight:-5,pts:[[-1.3,-1.4],[1.3,-0.8]],seed:77});
                ed.commit({layer:'stroma',kind:'scatter',tool:'circle',value:0.7,width:300,soft:true,corrUm:15,pts:[[1.6,1.2],[2.2,1.2]],seed:88});
                }""")
            await click("alle Schichten/Größen anzeigen")
            await pg.wait_for_timeout(800); await shot("editor",0,46,940,900)
            await click("Simulieren"); await done(); await rtab(0); await shot("editor_ergebnis",RX,46,W-RX,890)
            await rtab(2); await shot("editor_psf",RX,46,W-RX,520)
        @job
        async def foto():
            import math, random
            im = Image.new("RGB",(800,600)); px = im.load(); random.seed(3)
            for y in range(600):
                for x in range(800):
                    r = math.hypot(x-400,y-300); rp = math.hypot(x-408,y-296)
                    v = 200 if r>220 else 95+25*math.sin(math.atan2(y-300,x-400)*40)*min(1,r/220)
                    if rp<75: v = 18
                    if abs(rp-30)<5 and int(math.atan2(y-296,x-408)*6/math.pi*2)%2==0: v = 240
                    v = int(max(0,min(255,v+random.gauss(0,6)))); px[x,y] = (v,int(v*0.93),int(v*0.86))
            im.save("/tmp/frontal_synthetisch.png")
            await preset("Gesundes Auge (Standard)")
            await pg.evaluate("()=>{var d=CPApp._delegate; objj_msgSend(d,'openCorneaEditor:',null); d.ed.clearAll();}"); await pg.wait_for_timeout(800)
            await chooser("Foto laden …", "/tmp/frontal_synthetisch.png")
            await click("Limbuspunkte setzen")
            bx,by,bw = await canvas_box()
            pos = await pg.evaluate("""()=>{var ed=CPApp._delegate.ed,b=ed.bg; return [[620,300],[400,80],[180,300],[400,520]].map(function(p){return ed.toPX((p[0]-b.pcx)*b.a,(b.pcy-p[1])*b.a);});}""")
            for q in pos:
                await pg.mouse.click(bx+q[0]*bw/600, by+q[1]*bw/600); await pg.wait_for_timeout(150)
            await shot("editor_limbuspunkte",bx-3,by-3,bw+6,bw+6)
            await click("Limbus übernehmen"); await click("Pupillenmitte setzen")
            q = await pg.evaluate("()=>{var ed=CPApp._delegate.ed,b=ed.bg; return ed.toPX((408-b.pcx)*b.a,(b.pcy-296)*b.a);}")
            await pg.mouse.click(bx+q[0]*bw/600, by+q[1]*bw/600); await pg.wait_for_timeout(300)
            await pg.evaluate("()=>{var ed=CPApp._delegate.ed; for (var i=0;i<5;i++) ed.commit({layer:'back',kind:'height',tool:'line',value:4,width:60,soft:true,pts:[[-1.6,0.6-0.3*i],[1.6,0.0-0.3*i]],seed:10+i});}")
            await click("alle Schichten/Größen anzeigen")
            await pg.wait_for_timeout(400); await shot("editor_foto",bx-3,by-3,bw+6,bw+6)
            await pg.evaluate("()=>{var d=CPApp._delegate; d.ed.clearAll(); d.ed.removeBackground(); objj_msgSend(d,'closeTool:',null);}")
        @job
        async def oct():
            import math, random
            random.seed(1); im = Image.new("RGB",(1000,500)); px = im.load(); s_=0.015
            for x in range(1000):
                u=(x-500)*s_; za=7.8-math.sqrt(7.8**2-u*u) if abs(u)<7.8 else 9; zp=0.55+6.5-math.sqrt(max(0,6.5**2-u*u))
                if u>2.5: zp-=0.08
                for y in range(500):
                    z=(y-60)*s_; v=0.05+0.05*random.random()
                    if za<=z<=zp: v=0.45+0.3*random.random()
                    if abs(x-500)<1.5: v=min(1,v+0.5)
                    c=int(255*v); px[x,y]=(c,c,c)
            im.save("/tmp/synth_dsaek.png")
            await preset("Gesundes Auge (Standard)")
            await pg.evaluate("()=>{objj_msgSend(CPApp._delegate,'openCorneaOCT:',null);}"); await pg.wait_for_timeout(1000)
            await click("OCT-Schnitte (z. B. Tomey CASIA)")
            await chooser("Bild hinzufügen …", "/tmp/synth_dsaek.png")
            await click("Segmentieren"); await pg.wait_for_timeout(5000)
            await shot("hornhaut_oct",0,46,1100,900)
            await pg.evaluate("()=>{objj_msgSend(CPApp._delegate,'closeTool:',null);}")
        @job
        async def iolmaster():
            await preset("Gesundes Auge (Standard)")
            await pg.evaluate("()=>{objj_msgSend(CPApp._delegate,'openIOLMaster:',null);}"); await pg.wait_for_timeout(1000)
            await chooser("PDF-Ausdruck laden …", os.path.join(OUT,"..","..","testdata","Testausdruck_synthetisch.pdf")); await pg.wait_for_timeout(2500)
            await click("Analysieren & übernehmen"); await pg.wait_for_timeout(6000)
            await shot("iolmaster_analyse",0,46,1110,900)
            await pg.evaluate("()=>{objj_msgSend(CPApp._delegate,'closeTool:',null);}")
        d=jobs.pop("defokus"); jobs["defokus"]=d
        for n,f in jobs.items():
            if only and n not in only: continue
            try:
                await f(); print("ok",n)
            except Exception as e: print("FAIL",n,repr(e)[:300])
        print("ERRS",errs[:5])
        await b.close()
asyncio.run(main(sys.argv[1:] or None))
