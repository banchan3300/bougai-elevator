package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestGameHandler(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "index.html"), []byte("<p>game"), 0o600)
	os.WriteFile(filepath.Join(d, "a.js"), []byte("1"), 0o600)
	os.WriteFile(filepath.Join(filepath.Dir(d), "secret.txt"), []byte("x"), 0o600)
	h := gameHandler(d)
	for _, c := range []struct {
		method, host, path string
		code               int
		kind               string
	}{
		{"GET", gameAddr, gamePath, 200, "text/html; charset=utf-8"},
		{"GET", gameAddr, gamePath + "a.js", 200, "text/javascript; charset=utf-8"},
		{"GET", gameAddr, "/", 302, ""},
		{"GET", gameAddr, "/other", 404, ""},
		{"GET", "evil.example", gamePath, 403, ""},
		{"POST", gameAddr, gamePath, 403, ""},
		{"GET", gameAddr, gamePath + "../../../secret.txt", 404, ""},
	} {
		r := httptest.NewRequest(c.method, "http://"+c.host+c.path, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.code || c.kind != "" && w.Header().Get("Content-Type") != c.kind {
			t.Errorf("%s %s%s: %d %s", c.method, c.host, c.path, w.Code, w.Header().Get("Content-Type"))
		}
	}
}
