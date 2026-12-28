package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
)

// boardStore holds the gift table that the streaming software shows. The
// panel sends it again whenever a setting changes.
type boardStore struct {
	mu   sync.Mutex
	path string
	data []byte
}

func (b *boardStore) set(w http.ResponseWriter, r *http.Request) {
	d, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil || !json.Valid(d) {
		http.Error(w, "false", 400)
		return
	}
	b.mu.Lock()
	b.data = d
	b.mu.Unlock()
	os.WriteFile(b.path, d, 0o600)
	io.WriteString(w, "true")
}

// public serves only the table, without the key: its address must stay the
// same so that it can be saved in the streaming software.
func (b *boardStore) public(mux *http.ServeMux) {
	// The streaming software keeps the page open across updates of this app,
	// so the page reloads itself when this mark changes.
	mark := fmt.Sprintf("%x", sha256.Sum256(boardHTML))[:16]
	page := func(path, kind string, body func() []byte) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if !localPage(r) {
				http.Error(w, "no", http.StatusForbidden)
				return
			}
			w.Header().Set("Content-Type", kind)
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Board", mark)
			w.Write(body())
		})
	}
	page("/board", "text/html; charset=utf-8", func() []byte { return boardHTML })
	page("/board.json", "application/json", func() []byte {
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.data == nil {
			b.data, _ = os.ReadFile(b.path)
		}
		if !json.Valid(b.data) {
			return []byte("null")
		}
		return b.data
	})
}

// localPage refuses other sites that point their own name at this PC.
func localPage(r *http.Request) bool {
	host, _, _ := strings.Cut(r.Host, ":")
	return r.Method == "GET" && (host == "127.0.0.1" || host == "localtest.me" || host == "localhost")
}
