package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSeed(t *testing.T) {
	from, dir := t.TempDir(), t.TempDir()
	os.MkdirAll(filepath.Join(from, "chars"), 0o700)
	os.WriteFile(filepath.Join(from, "settings.json"), []byte("new"), 0o600)
	os.WriteFile(filepath.Join(from, "chars", "abcd.json"), []byte("c"), 0o600)
	read := func(p ...string) string {
		b, _ := os.ReadFile(filepath.Join(append([]string{dir}, p...)...))
		return string(b)
	}
	seed(from, dir)
	if read("settings.json") != "new" || read("chars", "abcd.json") != "c" {
		t.Fatal("first start got nothing")
	}
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte("mine"), 0o600)
	os.Remove(filepath.Join(dir, "chars", "abcd.json"))
	seed(from, dir)
	if read("settings.json") != "mine" || read("chars", "abcd.json") != "" {
		t.Fatal("existing settings were changed")
	}
}
