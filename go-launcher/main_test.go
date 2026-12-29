package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestLoadAndServeAssets(t *testing.T) {
	files, err := loadAssets(assetsZip)
	if err != nil {
		t.Fatalf("loadAssets failed: %v", err)
	}
	want := []string{"/index.html", "/three.min.js", "/GLTFLoader.js", "/SkeletonUtils.js", "/peerjs.min.js"}
	for _, k := range want {
		if len(files[k]) == 0 {
			t.Fatalf("missing or empty asset: %s", k)
		}
	}
	html := string(files["/index.html"])
	if !strings.Contains(html, "ҚАМАЛ 3D") {
		t.Fatal("index.html missing game title")
	}
	if !strings.Contains(html, "/__qamal_hb") {
		t.Fatal("index.html missing heartbeat injection")
	}

	var hb atomic.Int64
	ts := httptest.NewServer(newHandler(files, &hb))
	defer ts.Close()

	// Root serves index.html
	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Content-Type"), "text/html") || len(body) != len(files["/index.html"]) {
		t.Fatalf("unexpected / response: status=%d ct=%s len=%d", resp.StatusCode, resp.Header.Get("Content-Type"), len(body))
	}

	// JS serves application/javascript
	resp, err = http.Get(ts.URL + "/three.min.js")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Content-Type"), "javascript") {
		t.Fatalf("unexpected JS response: status=%d ct=%s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}

	// Ping
	resp, err = http.Get(ts.URL + pingPath)
	if err != nil {
		t.Fatal(err)
	}
	pingBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(pingBody) != "qamal-3d" {
		t.Fatalf("unexpected ping body: %q", string(pingBody))
	}

	// Heartbeat
	resp, err = http.Get(ts.URL + hbPath)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent || hb.Load() == 0 {
		t.Fatalf("unexpected heartbeat response: status=%d hb=%d", resp.StatusCode, hb.Load())
	}

	// Favicon
	resp, err = http.Get(ts.URL + "/favicon.ico")
	if err != nil {
		t.Fatal(err)
	}
	favBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || len(favBody) != len(iconIco) {
		t.Fatalf("unexpected favicon response: status=%d len=%d", resp.StatusCode, len(favBody))
	}
}
