package main

import (
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// The game's author allowed the owner of this PC to keep a copy beside the
// program ("game" folder). It is never part of the distributed zip. Without
// that folder the official page is opened as before.
const (
	gameAddr = "127.0.0.1:47834"
	gamePath = "/games/fiftieth-floor/"
)

func localGameDir() string {
	self, err := os.Executable()
	if err != nil {
		return ""
	}
	d := filepath.Join(filepath.Dir(self), "game")
	if _, err := os.Stat(filepath.Join(d, "index.html")); err != nil {
		return ""
	}
	return d
}

// Windows may have odd types registered, and scripts need the right one.
var gameTypes = map[string]string{
	".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".mjs": "text/javascript; charset=utf-8",
	".css": "text/css; charset=utf-8", ".json": "application/json", ".svg": "image/svg+xml", ".png": "image/png",
	".webp": "image/webp", ".gif": "image/gif", ".wav": "audio/wav",
}

func gameHandler(dir string) http.Handler {
	files := http.StripPrefix(gamePath, http.FileServer(http.Dir(dir)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != gameAddr || (r.Method != "GET" && r.Method != "HEAD") {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		switch {
		case r.URL.Path == "/": // "back to the game list" stays in the game
			http.Redirect(w, r, gamePath, http.StatusFound)
		case strings.HasPrefix(r.URL.Path, gamePath):
			if t := gameTypes[strings.ToLower(filepath.Ext(r.URL.Path))]; t != "" {
				w.Header().Set("Content-Type", t)
			}
			w.Header().Set("Cache-Control", "no-cache")
			files.ServeHTTP(w, r)
		case strings.HasPrefix(r.URL.Path, "/pages/"):
			http.Redirect(w, r, "https://tesaguridesu.com"+r.URL.Path, http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	})
}

// serveGame returns nil when there is no local copy.
func serveGame() (net.Listener, error) {
	dir := localGameDir()
	if dir == "" {
		return nil, nil
	}
	ln, err := net.Listen("tcp", gameAddr)
	if err != nil {
		return nil, err
	}
	gameURL = "http://" + gameAddr + gamePath
	go http.Serve(ln, gameHandler(dir))
	return ln, nil
}
