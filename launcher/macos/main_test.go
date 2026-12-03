package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAssetsPhotosAndMethods(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"vendor", "images"} {
		if err := os.Mkdir(filepath.Join(root, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{"index.html": "Christmas Tree", "vendor/probe.mjs": "export default 1",
		"vendor/probe.wasm": "\x00asm", "images/我的照片 #1%.png": "photo", "images/说明.txt": "not a photo"}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := assetRoot(root); err != nil {
		t.Fatal(err)
	}
	h := handler(root, "127.0.0.1:1234")
	request := func(method, path string, headers map[string]string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://127.0.0.1:1234"+path, nil)
		for k, v := range headers {
			r.Header.Set(k, v)
		}
		if host, ok := headers["Host"]; ok {
			r.Host = host
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := request("GET", "/", nil); w.Code != 200 || w.Body.String() != "Christmas Tree" {
		t.Fatalf("page: %v", w)
	}
	if w := request("GET", "/vendor/probe.mjs", nil); !strings.Contains(w.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("module MIME: %v", w.Header())
	}
	if w := request("GET", "/vendor/probe.wasm", nil); w.Header().Get("Content-Type") != "application/wasm" {
		t.Fatal("WASM MIME")
	}
	manifest := request("GET", "/photos.json", nil)
	var photos struct {
		Photos []string `json:"photos"`
	}
	if err := json.Unmarshal(manifest.Body.Bytes(), &photos); err != nil {
		t.Fatal(err)
	}
	if len(photos.Photos) != 1 || photos.Photos[0] != "images/我的照片 #1%.png" {
		t.Fatalf("photos: %+v", photos)
	}
	if w := request("GET", "/images/"+url.PathEscape("我的照片 #1%.png"), nil); w.Body.String() != "photo" {
		t.Fatalf("unicode photo: %v", w)
	}
	if w := request("HEAD", "/photos.json", nil); w.Body.Len() != 0 || w.Header().Get("Content-Length") == "0" {
		t.Fatal("HEAD must retain size without body")
	}
	for _, c := range []struct {
		method, path string
		headers      map[string]string
		status       int
	}{
		{"GET", "/%2e%2e/secret", nil, http.StatusForbidden},
		{"GET", "/.git/config", nil, http.StatusForbidden},
		{"GET", "/launcher/main.go", nil, http.StatusNotFound},
		{"POST", "/index.html", nil, http.StatusMethodNotAllowed},
		{"GET", "/index.html", map[string]string{"Host": "other.example"}, http.StatusForbidden},
		{"GET", "/images/test.png", map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		{"GET", "/vendor/", nil, http.StatusNotFound},
	} {
		if w := request(c.method, c.path, c.headers); w.Code != c.status {
			t.Errorf("%s %s: got %d want %d", c.method, c.path, w.Code, c.status)
		}
	}
}

func TestMissingAssetsAndEmptyPhotos(t *testing.T) {
	root := t.TempDir()
	if _, err := assetRoot(root); err == nil {
		t.Fatal("missing assets should fail")
	}
	body, err := photoManifest(root)
	if err != nil || string(body) != `{"photos":[]}` {
		t.Fatalf("empty photos: %s %v", body, err)
	}
}

func TestSymlinksAreNotServed(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "images"), 0755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "private.png")
	if err := os.WriteFile(outside, []byte("private"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "images", "link.png")); err != nil {
		t.Skip("symlink unavailable: ", err)
	}
	if _, ok := safeFile(root, "images/link.png"); ok {
		t.Fatal("symlink should be rejected")
	}
	body, err := photoManifest(root)
	if err != nil || strings.Contains(string(body), "link.png") {
		t.Fatalf("symlink appeared in manifest: %s %v", body, err)
	}
}
