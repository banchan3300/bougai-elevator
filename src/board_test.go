package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

// The open table can only notice an update when both answers carry the mark.
func TestBoardMark(t *testing.T) {
	mux := http.NewServeMux()
	(&boardStore{path: filepath.Join(t.TempDir(), "board.json")}).public(mux)
	get := func(path string) string {
		r := httptest.NewRequest("GET", "http://localtest.me:47833"+path, nil)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatal(path, w.Code)
		}
		return w.Header().Get("X-Board")
	}
	if a, b := get("/board"), get("/board.json"); a == "" || a != b {
		t.Fatalf("mark %q %q", a, b)
	}
}
