package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

var idRE = regexp.MustCompile(`^[a-z0-9]{4,24}$`)

type character struct {
	ID   string            `json:"id"`
	Name string            `json:"name"`
	Role string            `json:"role"`
	H    float64           `json:"h"`
	On   bool              `json:"on"`
	Tag  bool              `json:"tag"`
	Imgs map[string]string `json:"imgs"`
}

// charStore keeps added characters on this PC, one file each.
type charStore struct {
	mu  sync.Mutex
	dir string
}

func (s *charStore) all() []character {
	files, _ := filepath.Glob(filepath.Join(s.dir, "*.json"))
	sort.Strings(files)
	out := []character{}
	for _, f := range files {
		var c character
		if b, err := os.ReadFile(f); err == nil && json.Unmarshal(b, &c) == nil && idRE.MatchString(c.ID) {
			out = append(out, c)
		}
	}
	return out
}

func (s *charStore) active() (string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	on := []character{}
	for _, c := range s.all() {
		if c.On {
			on = append(on, c)
		}
	}
	b, _ := json.Marshal(on)
	return string(b), fmt.Sprintf("%x", sha256.Sum256(b))[:16]
}

func (s *charStore) serve(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		_, rev := s.active()
		s.mu.Lock()
		defer s.mu.Unlock()
		json.NewEncoder(w).Encode(map[string]any{"list": s.all(), "rev": rev})
	case "POST":
		var c character
		err := json.NewDecoder(io.LimitReader(r.Body, 24<<20)).Decode(&c)
		ok := err == nil && idRE.MatchString(c.ID) && c.Name != "" && c.Imgs["stand"] != ""
		for k, v := range c.Imgs {
			ok = ok && (k == "stand" || k == "walk1" || k == "walk2" || k == "attack") && strings.HasPrefix(v, "data:image/png;base64,")
		}
		if !ok {
			http.Error(w, "false", 400)
			return
		}
		b, _ := json.Marshal(c)
		s.mu.Lock()
		defer s.mu.Unlock()
		os.MkdirAll(s.dir, 0o700)
		if os.WriteFile(filepath.Join(s.dir, c.ID+".json"), b, 0o600) != nil {
			http.Error(w, "false", 500)
			return
		}
		io.WriteString(w, "true")
	case "DELETE":
		id := r.URL.Query().Get("id")
		if !idRE.MatchString(id) {
			http.Error(w, "false", 400)
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if err := os.Remove(filepath.Join(s.dir, id+".json")); err != nil {
			http.Error(w, "false", 500)
			return
		}
		io.WriteString(w, "true")
	}
}
