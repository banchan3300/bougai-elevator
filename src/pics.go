package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// picStore keeps the pictures for the gift table on this PC only. The game
// page draws them from its own scenes; the user may add others.
type picStore struct{ dir string }

var picRE = regexp.MustCompile(`^[a-z0-9_-]{1,60}$`)

func picName(id string) string { return strings.ReplaceAll(id, ":", "_") }

func decodeJPEG(s string) []byte {
	raw, ok := strings.CutPrefix(s, "data:image/jpeg;base64,")
	if !ok {
		return nil
	}
	b, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil
	}
	return b
}

func (p *picStore) list(w http.ResponseWriter, r *http.Request) {
	rev, _ := os.ReadFile(filepath.Join(p.dir, "rev.txt"))
	files, _ := filepath.Glob(filepath.Join(p.dir, "*.jpg"))
	names := []string{}
	for _, f := range files {
		names = append(names, strings.TrimSuffix(filepath.Base(f), ".jpg"))
	}
	json.NewEncoder(w).Encode(map[string]any{"rev": string(rev), "names": names})
}

func (p *picStore) save(w http.ResponseWriter, r *http.Request) {
	s, err := g.eval("JSON.stringify([window.__bougai.state().picsRev,window.__bougai.pics])")
	var v []json.RawMessage
	var rev string
	pics := map[string]string{}
	if err != nil || json.Unmarshal([]byte(s), &v) != nil || len(v) != 2 || json.Unmarshal(v[0], &rev) != nil || json.Unmarshal(v[1], &pics) != nil || rev == "" {
		http.Error(w, "false", 500)
		return
	}
	os.MkdirAll(p.dir, 0o700)
	for id, d := range pics {
		if b := decodeJPEG(d); b != nil && picRE.MatchString(picName(id)) {
			os.WriteFile(filepath.Join(p.dir, picName(id)+".jpg"), b, 0o600)
		}
	}
	os.WriteFile(filepath.Join(p.dir, "rev.txt"), []byte(rev), 0o600)
	p.list(w, r)
}

func (p *picStore) add(w http.ResponseWriter, r *http.Request) {
	var q struct{ Data string }
	json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&q)
	b := decodeJPEG(q.Data)
	if b == nil {
		http.Error(w, "false", 400)
		return
	}
	os.MkdirAll(p.dir, 0o700)
	name := fmt.Sprintf("u-%x", sha256.Sum256(b))[:18]
	if os.WriteFile(filepath.Join(p.dir, name+".jpg"), b, 0o600) != nil {
		http.Error(w, "false", 500)
		return
	}
	json.NewEncoder(w).Encode(name)
}

func (p *picStore) public(mux *http.ServeMux) {
	mux.HandleFunc("/fxpic/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/fxpic/")
		b, err := os.ReadFile(filepath.Join(p.dir, name+".jpg"))
		if !localPage(r) || !picRE.MatchString(name) || err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "max-age=86400")
		w.Write(b)
	})
}
