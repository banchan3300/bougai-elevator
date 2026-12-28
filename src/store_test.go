package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestSaveFileConcurrent(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b, _ := json.Marshal(string(bytes.Repeat([]byte("x"), 20+i*7)))
			if err := saveFile(p, b); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if b, err := os.ReadFile(p); err != nil || !json.Valid(b) {
		t.Fatalf("broken file: %v %q", err, b)
	}
}
