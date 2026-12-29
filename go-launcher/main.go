package main

import (
	"archive/zip"
	"bytes"
	"context"
	_ "embed"
	"io"
	"mime"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed assets.zip
var assetsZip []byte

//go:embed icon.ico
var iconIco []byte

const (
	preferredAddr = "127.0.0.1:49321"
	pingPath      = "/__qamal_ping"
	hbPath        = "/__qamal_hb"
	hbInject      = `<link rel="icon" href="/favicon.ico">` +
		`<script>(function(){` +
		`var p=function(){fetch('/__qamal_hb',{cache:'no-store'}).catch(function(){});};` +
		`p();setInterval(p,4000);` +
		`addEventListener('keydown',function(e){if(e.key==='F11'){e.preventDefault();` +
		`if(!document.fullscreenElement)document.documentElement.requestFullscreen().catch(function(){});` +
		`else document.exitFullscreen().catch(function(){});}});` +
		`})();</script>`
)

func loadAssets(zipData []byte) (map[string][]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return nil, err
	}
	files := make(map[string][]byte, len(zr.File))
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		name := "/" + strings.TrimPrefix(path.Clean(f.Name), "/")
		if name == "/index.html" {
			data = injectIntoHTML(data, hbInject)
		}
		files[name] = data
	}
	return files, nil
}

func injectIntoHTML(html []byte, snippet string) []byte {
	lower := bytes.ToLower(html)
	idx := bytes.LastIndex(lower, []byte("</body>"))
	if idx < 0 {
		out := make([]byte, 0, len(html)+len(snippet))
		out = append(out, html...)
		out = append(out, snippet...)
		return out
	}
	out := make([]byte, 0, len(html)+len(snippet))
	out = append(out, html[:idx]...)
	out = append(out, snippet...)
	out = append(out, html[idx:]...)
	return out
}

func contentTypeFor(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".js", ".mjs":
		return "application/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".png":
		return "image/png"
	case ".ico":
		return "image/x-icon"
	case ".wasm":
		return "application/wasm"
	default:
		if mt := mime.TypeByExtension(filepath.Ext(name)); mt != "" {
			return mt
		}
		return "application/octet-stream"
	}
}

func newHandler(files map[string][]byte, lastHB *atomic.Int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := path.Clean("/" + r.URL.Path)
		switch p {
		case pingPath:
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write([]byte("qamal-3d"))
			return
		case hbPath:
			lastHB.Store(time.Now().UnixNano())
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusNoContent)
			return
		case "/favicon.ico":
			w.Header().Set("Content-Type", "image/x-icon")
			w.Header().Set("Cache-Control", "max-age=3600")
			_, _ = w.Write(iconIco)
			return
		case "/":
			p = "/index.html"
		}

		data, ok := files[p]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", contentTypeFor(p))
		w.Header().Set("Cache-Control", "no-cache")
		if p == "/index.html" {
			lastHB.Store(time.Now().UnixNano())
		}
		_, _ = w.Write(data)
	})
}

func existingQamalRunning(addr string) bool {
	client := &http.Client{Timeout: 600 * time.Millisecond}
	resp, err := client.Get("http://" + addr + pingPath)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32))
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(body)) == "qamal-3d"
}

func listenLocal() (net.Listener, string, bool, error) {
	ln, err := net.Listen("tcp", preferredAddr)
	if err == nil {
		return ln, "http://" + preferredAddr + "/index.html", false, nil
	}
	if existingQamalRunning(preferredAddr) {
		return nil, "http://" + preferredAddr + "/index.html", true, nil
	}
	ln, err = net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, "", false, err
	}
	return ln, "http://" + ln.Addr().String() + "/index.html", false, nil
}

func main() {
	ln, gameURL, reused, err := listenLocal()
	if err != nil {
		os.Exit(1)
	}
	if reused {
		_ = launchWindow(gameURL, nil)
		return
	}

	files, err := loadAssets(assetsZip)
	if err != nil {
		_ = ln.Close()
		os.Exit(1)
	}

	var lastHB atomic.Int64
	lastHB.Store(time.Now().UnixNano())

	srv := &http.Server{
		Handler:           newHandler(files, &lastHB),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		_ = srv.Serve(ln)
	}()

	procDone := make(chan struct{})
	start := time.Now()
	launchedDedicated := launchWindow(gameURL, procDone)

	if launchedDedicated {
		select {
		case <-procDone:
			// If browser handed off to an existing process quickly, keep serving while heartbeats arrive.
			if time.Since(start) < 6*time.Second {
				waitForIdle(&lastHB, 20*time.Second)
			}
		}
	} else {
		waitForIdle(&lastHB, 30*time.Second)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func waitForIdle(lastHB *atomic.Int64, idleLimit time.Duration) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	// Give initial window launch up to 45s to send its first heartbeat/page load.
	deadline := time.Now().Add(45 * time.Second)
	for range ticker.C {
		last := time.Unix(0, lastHB.Load())
		if time.Now().Before(deadline) && time.Since(last) < 45*time.Second {
			continue
		}
		if time.Since(last) > idleLimit {
			return
		}
	}
}
