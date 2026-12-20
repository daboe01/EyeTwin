// Augenzwilling – Server: liefert die Cappuccino-Oberfläche aus und stellt die Simulations-API bereit.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"augenzwilling/eye"
	"augenzwilling/iolm"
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
		out := map[string]interface{}{}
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
		out["eye"] = eyeSel
		var ld *iolm.LensDensity
		if req.Anterior != "" {
			if g, err := iolm.DecodeGray(req.Anterior); err == nil {
				v := iolm.AnalyzeAnteriorOCT(g, req.D0, req.D1)
				ld = &v
				out["lens"] = v
				if !v.OK {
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
			out["foveaNote"] = "Das Makula-OCT wird nur angezeigt: retinale Veränderungen sind nicht Teil des optischen Modells und begrenzen den Visus zusätzlich."
		}
		out["config"] = cfg
		out["changes"] = changes
		out["warnings"] = warns
		writeJSON(w, out)
	})
	if dir != "" {
		mux.Handle("/", http.FileServer(http.Dir(dir)))
		log.Printf("Weboberfläche aus %s", dir)
	} else {
		log.Printf("WARNUNG: kein web-Verzeichnis gefunden, nur API verfügbar")
	}
	url := "http://" + *addr + "/"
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
