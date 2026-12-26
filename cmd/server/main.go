// Digitaler Augenzwilling – Server: liefert die Cappuccino-Oberfläche aus und stellt die Simulations-API bereit.
//
// Copyright © 2026 Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg.
// Alle Rechte vorbehalten. Nur für Forschung sowie Aus- und Weiterbildung, kein Medizinprodukt.
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"math"
	"net/http"
	neturl "net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"augenzwilling/cornoct"
	"augenzwilling/eye"
	"augenzwilling/iolcon"
	"augenzwilling/iolm"
	"augenzwilling/optics"
	"augenzwilling/penta"
	"augenzwilling/sim"
)

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnprocessableEntity)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

// decodeConfig liest eine (ggf. unvollständige) Konfiguration über die Standardwerte.
func decodeConfig(r *http.Request, into interface{}) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 64<<20)
	return json.NewDecoder(r.Body).Decode(into)
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "Adresse des Webservers")
	webDir := flag.String("web", "", "Verzeichnis der Weboberfläche (Standard: ./web neben dem Programm)")
	open := flag.Bool("open", false, "Browser automatisch öffnen")
	flag.Parse()

	dir := *webDir
	if dir == "" {
		exe, _ := os.Executable()
		for _, cand := range []string{"web", filepath.Join(filepath.Dir(exe), "web"), filepath.Join(filepath.Dir(exe), "..", "web")} {
			if st, err := os.Stat(filepath.Join(cand, "index.html")); err == nil && !st.IsDir() {
				dir = cand
				break
			}
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/defaults", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]interface{}{"config": eye.Default(), "sampleMap": eye.SampleMapCSV()})
	})
	mux.HandleFunc("/api/simulate", func(w http.ResponseWriter, r *http.Request) {
		c := eye.Default()
		if err := decodeConfig(r, &c); err != nil {
			fail(w, err)
			return
		}
		t0 := time.Now()
		res, err := sim.Simulate(c)
		if err != nil {
			fail(w, err)
			return
		}
		log.Printf("simulate: %v", time.Since(t0).Round(time.Millisecond))
		writeJSON(w, res)
	})
	// nur Modell und Strahlengang, ohne Beugungsrechnung: für das Schnittbild beim Editieren
	mux.HandleFunc("/api/schematic", func(w http.ResponseWriter, r *http.Request) {
		c := eye.Default()
		if err := decodeConfig(r, &c); err != nil {
			fail(w, err)
			return
		}
		t0 := time.Now()
		pr, err := sim.Prepare(c)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, map[string]interface{}{"schematicSvg": sim.SchematicSVG(pr), "elapsedMs": time.Since(t0).Milliseconds()})
	})
	mux.HandleFunc("/api/throughfocus", func(w http.ResponseWriter, r *http.Request) {
		req := struct {
			Config         eye.Config `json:"config"`
			From, To, Step float64
		}{Config: eye.Default(), From: -4, To: 1, Step: 0.25}
		if err := decodeConfig(r, &req); err != nil {
			fail(w, err)
			return
		}
		if req.Step < 0.1 {
			req.Step = 0.1
		}
		res, err := sim.ThroughFocus(req.Config, req.From, req.To, req.Step)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, res)
	})
	mux.HandleFunc("/api/solveiol", func(w http.ResponseWriter, r *http.Request) {
		c := eye.Default()
		if err := decodeConfig(r, &c); err != nil {
			fail(w, err)
			return
		}
		p, err := sim.SolveIOL(c)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, map[string]float64{"power": p})
	})
	mux.HandleFunc("/api/iolmaster", func(w http.ResponseWriter, r *http.Request) {
		req := struct {
			Config    eye.Config     `json:"config"`
			TextLeft  string         `json:"textLeft"`
			TextRight string         `json:"textRight"`
			Text      string         `json:"text"`
			Eye       string         `json:"eye"` // "OD" | "OS" | "" (automatisch)
			Anterior  string         `json:"anterior"`
			Frontal   string         `json:"frontal"`
			Fovea     string         `json:"fovea"`
			Apply     iolm.ApplyOpts `json:"apply"`
			D0        float64        `json:"d0"`
			D1        float64        `json:"d1"`
			Calibrate bool           `json:"calibrate"`
			RefSE     *float64       `json:"refSE"`
		}{Config: eye.Default(), D0: 0.05, D1: 0.5}
		if err := decodeConfig(r, &req); err != nil {
			fail(w, err)
			return
		}
		out := map[string]interface{}{"analysis": 3} // Stand der Auswertung (2: Linsenrückfläche am Signal geprüft, 3: Linsenstatus nicht mehr aus der IOL-Tabelle)
		var warns []string
		// Biometrie je Spalte; Zuordnung OD/OS über Beschriftung, sonst links = OD
		cols := map[string]iolm.Biometry{}
		if req.TextLeft != "" || req.TextRight != "" {
			bl, br := iolm.ParseBiometry(req.TextLeft), iolm.ParseBiometry(req.TextRight)
			el, er := iolm.EyeLabel(req.TextLeft), iolm.EyeLabel(req.TextRight)
			if el == "OS" || er == "OD" {
				bl, br = br, bl
			}
			bl.Eye, br.Eye = "OD", "OS"
			cols["OD"], cols["OS"] = bl, br
		}
		if req.Text != "" {
			b := iolm.ParseBiometry(req.Text)
			b.Eye = iolm.EyeLabel(req.Text)
			if b.Eye == "" {
				b.Eye = "OD"
			}
			if _, ok := cols[b.Eye]; !ok || cols[b.Eye].Found < b.Found {
				cols[b.Eye] = b
			}
		}
		eyeSel := req.Eye
		if eyeSel == "" {
			if cols["OD"].Found >= cols["OS"].Found {
				eyeSel = "OD"
			} else {
				eyeSel = "OS"
			}
		}
		bio := cols[eyeSel]
		bio.Eye = eyeSel
		out["biometry"] = cols
		if bio.Device == "500" {
			warns = append(warns, "IOLMaster 500: Der Ausdruck enthält kein OCT von Hornhaut und Linse sowie keine Linsen- und Hornhautdicke; diese Werte bleiben unverändert")
		}
		out["eye"] = eyeSel
		var ld *iolm.LensDensity
		if req.Anterior != "" {
			if g, err := iolm.DecodeGray(req.Anterior); err == nil {
				v := iolm.AnalyzeAnteriorOCT(g, req.D0, req.D1)
				ld = &v
				if (bio.Status == "pseudophak" || bio.Status == "aphak") && v.OK && bio.LT > 2.5 {
					// Eine Kunstlinse ist höchstens etwa 1,5 mm dick: Bild und Messwert zeigen die eigene Linse
					warns = append(warns, fmt.Sprintf("Linsenstatus im Ausdruck: %s, gemessen wurde aber eine eigene Linse von %.2f mm. Verwendet wird „phak“", bio.Status, bio.LT))
					bio.Status = "phak"
					cols[eyeSel] = bio
				}
				out["lens"] = v
				if s, dev, cct, ok := v.ScaleCheck(bio); ok {
					out["octScale"] = map[string]float64{"mmPerPx": s, "deviation": dev, "cctUm": cct}
					if dev > 0.1 {
						warns = append(warns, fmt.Sprintf("Vorderabschnitts-OCT: Segmentgrenzen passen nicht zu den gedruckten Messwerten (Abweichung %.0f %%)", 100*dev))
					}
				}
				if lt, wrong, ok := v.LensThickness(bio); ok {
					out["octLens"] = map[string]interface{}{"thickMm": lt, "deviceWrong": wrong}
					if wrong && bio.LT > 0 {
						warns = append(warns, fmt.Sprintf("Die hintere Linsenlinie des IOLMaster liegt nicht auf der Linsenrückfläche (gedruckte Linsendicke %.2f mm, im Bild %.2f mm). Verwendet wird der Wert aus dem Bild; IOL-Formeln, die mit der Linsendicke rechnen, bitte prüfen", bio.LT, lt))
						bio.LT = math.Round(lt*100) / 100
					}
				}
				if !v.OK && bio.Status != "pseudophak" && bio.Status != "aphak" {
					warns = append(warns, "Vorderabschnitts-OCT: "+v.Note)
				}
			} else {
				warns = append(warns, "Vorderabschnitts-OCT nicht lesbar: "+err.Error())
			}
		}
		var pr *iolm.PupilResult
		if req.Frontal != "" {
			if g, err := iolm.DecodeGray(req.Frontal); err == nil {
				v := iolm.AnalyzeFrontal(g, bio.WTW)
				pr = &v
				out["pupil"] = v
				if !v.OK {
					warns = append(warns, "Frontalbild: "+v.Note)
				}
			} else {
				warns = append(warns, "Frontalbild nicht lesbar: "+err.Error())
			}
		}
		cfg, changes, w2 := iolm.Apply(req.Config, bio, ld, pr, req.Apply)
		warns = append(warns, w2...)
		se := (*float64)(nil)
		if req.RefSE != nil {
			se = req.RefSE
		} else if bio.HasRef {
			v := bio.RefSph + bio.RefCyl/2
			se = &v
		}
		if req.Calibrate {
			if se == nil {
				warns = append(warns, "Keine Refraktion bekannt – Linsenkalibrierung übersprungen")
			} else if dn, err := sim.CalibrateLens(cfg, *se); err != nil {
				warns = append(warns, "Kalibrierung: "+err.Error())
			} else {
				cfg.Lens.NOffset = dn
				changes = append(changes, fmt.Sprintf("Linsenindex um %+.4f angepasst → Modellrefraktion = gemessenes SÄ %+.2f dpt", dn, *se))
			}
		}
		if req.Fovea != "" {
			note := "Retinale Veränderungen sind nicht Teil des optischen Modells und begrenzen den Visus zusätzlich."
			if g, err := iolm.DecodeGray(req.Fovea); err == nil {
				v := iolm.AnalyzeFovea(g)
				out["foveaScan"] = v
				note = v.Note + ". " + note
			}
			out["foveaNote"] = note
		}
		out["config"] = cfg
		out["changes"] = changes
		out["warnings"] = warns
		writeJSON(w, out)
	})
	mux.HandleFunc("/api/pentacam", func(w http.ResponseWriter, r *http.Request) {
		// Ausdruck „4 Maps Refractive" (Bild) → Höhen- und Dickenkarten
		req := struct {
			Image string `json:"image"`
			penta.Options
		}{}
		if err := decodeConfig(r, &req); err != nil {
			fail(w, err)
			return
		}
		data, err := base64.StdEncoding.DecodeString(req.Image[strings.Index(req.Image, ",")+1:])
		if err != nil {
			fail(w, fmt.Errorf("Bild nicht lesbar: %v", err))
			return
		}
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width*cfg.Height > 60e6 {
			fail(w, fmt.Errorf("Bild nicht lesbar oder zu groß (erwartet PNG oder JPEG bis 60 Megapunkte)"))
			return
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			fail(w, fmt.Errorf("Bild nicht lesbar: %v", err))
			return
		}
		res, err := penta.Read(img, req.Options)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, res)
	})
	mux.HandleFunc("/api/maptogrid", func(w http.ResponseWriter, r *http.Request) {
		// CSV-Karte auf das Raster des Editors abtasten
		req := struct {
			CSV    string  `json:"csv"`
			Step   float64 `json:"step"`
			Factor float64 `json:"factor"` // Multiplikator für die Werte (z. B. 1000 für mm → µm)
			X0     float64 `json:"x0"`
			Y0     float64 `json:"y0"`
			DStep  float64 `json:"dstep"`
			NX     int     `json:"nx"`
			NY     int     `json:"ny"`
		}{Step: 0.1, Factor: 1}
		if err := decodeConfig(r, &req); err != nil {
			fail(w, err)
			return
		}
		g, note, err := eye.ParseMapCSV(req.CSV, req.Step, req.Factor)
		if err != nil {
			fail(w, err)
			return
		}
		if req.NX <= 0 || req.NY <= 0 || req.NX*req.NY > 4000000 || req.DStep <= 0 {
			fail(w, fmt.Errorf("ungültiges Zielraster"))
			return
		}
		out := &optics.Grid{X0: req.X0, Y0: req.Y0, DX: req.DStep, DY: req.DStep, NX: req.NX, NY: req.NY, V: make([]float64, req.NX*req.NY)}
		xmin, xmax := g.X0, g.X0+float64(g.NX-1)*g.DX
		ymin, ymax := g.Y0, g.Y0+float64(g.NY-1)*g.DY
		mn, mx := math.Inf(1), math.Inf(-1)
		for j := 0; j < req.NY; j++ {
			y := req.Y0 + float64(j)*req.DStep
			for i := 0; i < req.NX; i++ {
				x := req.X0 + float64(i)*req.DStep
				if x < xmin || x > xmax || y < ymin || y > ymax {
					continue
				}
				v := g.Eval(x, y)
				out.V[j*req.NX+i] = v
				mn, mx = math.Min(mn, v), math.Max(mx, v)
			}
		}
		writeJSON(w, map[string]interface{}{"data": eye.EncodeGrid(out), "note": note, "min": mn, "max": mx})
	})
	// IOLCon: Linsendaten aus einer XML-Datei (Export von iolcon.org) …
	mux.HandleFunc("/api/iolcon/parse", func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(io.LimitReader(r.Body, 64<<20))
		if err != nil {
			fail(w, err)
			return
		}
		ls, dl, err := iolcon.Parse(data)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, map[string]interface{}{"lenses": ls, "downloaded": dl, "source": "Datei"})
	})
	// … oder direkt von iolcon.org (Schnittstelle v2.3, downloadLenses.php); zwischengespeichert im Cache-Ordner
	// hinterlegte Linsen aus Herstellerdatenblättern (gleiches Format)
	mux.HandleFunc("/api/iolcon/builtin", func(w http.ResponseWriter, r *http.Request) {
		ls, dl, err := iolcon.Parse([]byte(iolcon.Builtin))
		if err != nil {
			fail(w, err)
			return
		}
		for i := range ls {
			ls[i].Constant.Source = "Herstellerdatenblatt"
			ls[i].Patch["const"] = ls[i].Constant
		}
		writeJSON(w, map[string]interface{}{"lenses": ls, "downloaded": dl, "source": "hinterlegten Datenblättern"})
	})
	mux.HandleFunc("/api/iolcon/online", func(w http.ResponseWriter, r *http.Request) {
		consts := r.URL.Query().Get("constants")
		if consts != "nominal" {
			consts = "optimized"
		}
		url := "https://iolcon.org/downloadLenses.php?action=download&constants=" + consts +
			"&ethnicity=all&biometer=all&institution=all&surgeon=all"
		if ids := r.URL.Query().Get("lenses"); ids != "" {
			url += "&lenses=" + neturl.QueryEscape(ids)
		}
		cache := ""
		if dir, err := os.UserCacheDir(); err == nil {
			_ = os.MkdirAll(filepath.Join(dir, "augenzwilling"), 0o755)
			cache = filepath.Join(dir, "augenzwilling", "iolcon-"+consts+".xml")
		}
		var data []byte
		src := "iolcon.org"
		cl := &http.Client{Timeout: 45 * time.Second}
		resp, err := cl.Get(url)
		if err == nil {
			data, err = io.ReadAll(io.LimitReader(resp.Body, 64<<20))
			resp.Body.Close()
			if err == nil && resp.StatusCode != 200 {
				err = fmt.Errorf("iolcon.org antwortet mit Status %d", resp.StatusCode)
			}
		}
		if err == nil && r.URL.Query().Get("lenses") == "" && cache != "" {
			_ = os.WriteFile(cache, data, 0o644)
		}
		if err != nil {
			// offline: letzter Abruf aus dem Zwischenspeicher
			if cache != "" {
				if b, e2 := os.ReadFile(cache); e2 == nil {
					data, err, src = b, nil, "Zwischenspeicher (iolcon.org nicht erreichbar)"
				}
			}
			if err != nil {
				fail(w, fmt.Errorf("IOLCon nicht erreichbar (%v) – alternativ die XML-Datei von iolcon.org herunterladen und hier laden", err))
				return
			}
		}
		ls, dl, err := iolcon.Parse(data)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, map[string]interface{}{"lenses": ls, "downloaded": dl, "source": src})
	})
	mux.HandleFunc("/api/corneaoct", func(w http.ResponseWriter, r *http.Request) {
		// Hornhaut-OCT-Schnitte segmentieren und als Dickenkarte (Stroma) relativ zum Modell liefern
		req := struct {
			Config eye.Config        `json:"config"`
			Scans  []cornoct.ScanReq `json:"scans"`
			Opts   cornoct.Opts      `json:"opts"`
			NX     int               `json:"nx"`
			X0     float64           `json:"x0"`
			Step   float64           `json:"step"`
		}{Config: eye.Default()}
		if err := decodeConfig(r, &req); err != nil {
			fail(w, err)
			return
		}
		if req.NX <= 0 || req.NX > 2000 || req.Step <= 0 {
			fail(w, fmt.Errorf("ungültiges Zielraster"))
			return
		}
		zf, err := eye.CorneaZ(req.Config)
		if err != nil {
			fail(w, err)
			return
		}
		res, err := cornoct.Analyze(req.Scans, req.Opts, zf, req.NX, req.X0, req.Step)
		if err != nil && res == nil {
			fail(w, err)
			return
		}
		out := map[string]interface{}{"scans": res.Scans, "note": res.Note, "svg": res.SVG}
		if err != nil {
			out["error"] = err.Error()
		} else {
			g := &optics.Grid{X0: req.X0, Y0: req.X0, DX: req.Step, DY: req.Step, NX: req.NX, NY: req.NX, V: res.Map}
			mn, mx := 0.0, 0.0
			for _, v := range res.Map {
				mn, mx = math.Min(mn, v), math.Max(mx, v)
			}
			out["data"], out["min"], out["max"] = eye.EncodeGrid(g), mn, mx
		}
		writeJSON(w, out)
	})
	if dir != "" {
		mux.Handle("/", http.FileServer(http.Dir(dir)))
		log.Printf("Weboberfläche aus %s", dir)
	} else {
		log.Printf("WARNUNG: kein web-Verzeichnis gefunden, nur API verfügbar")
	}
	url := "http://" + *addr + "/"
	log.Printf("Digitaler Augenzwilling – © Prof. Dr. Daniel Böhringer, Klinik für Augenheilkunde, Universitätsklinikum Freiburg")
	log.Printf("Nur für Forschung sowie Aus- und Weiterbildung – kein Medizinprodukt, nicht zur Berechnung von Behandlungen")
	log.Printf("Augenzwilling läuft auf %s (%d CPU-Kerne)", url, runtime.NumCPU())
	if *open {
		go func() {
			time.Sleep(400 * time.Millisecond)
			switch runtime.GOOS {
			case "windows":
				exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
			case "darwin":
				exec.Command("open", url).Start()
			default:
				exec.Command("xdg-open", url).Start()
			}
		}()
	}
	log.Fatal(http.ListenAndServe(*addr, mux))
}
