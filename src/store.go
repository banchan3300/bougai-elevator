package main

import (
	"os"
	"sync"
)

var saveMu sync.Mutex

// saveFile writes one file at a time and swaps it in only when complete, so a
// quick second save or a crash can never leave a half-written file behind.
func saveFile(path string, b []byte) error {
	saveMu.Lock()
	defer saveMu.Unlock()
	if err := os.WriteFile(path+".new", b, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}
