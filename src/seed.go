package main

import (
	"os"
	"path/filepath"
)

// seed gives someone who opens the program for the first time the settings and
// characters that came with it ("first" folder). It never touches a PC that
// already has settings.
func seed(from, dir string) {
	own := filepath.Join(dir, "settings.json")
	if _, err := os.Stat(own); err == nil {
		return
	}
	if _, err := os.Stat(filepath.Join(dir, "chars")); err != nil {
		files, _ := filepath.Glob(filepath.Join(from, "chars", "*.json"))
		for _, f := range files {
			if b, err := os.ReadFile(f); err == nil {
				os.MkdirAll(filepath.Join(dir, "chars"), 0o700)
				os.WriteFile(filepath.Join(dir, "chars", filepath.Base(f)), b, 0o600)
			}
		}
	}
	if b, err := os.ReadFile(filepath.Join(from, "settings.json")); err == nil {
		os.WriteFile(own, b, 0o600)
	}
}
