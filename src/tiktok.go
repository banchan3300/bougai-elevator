package main

import (
	"bufio"
	"context"
	_ "embed"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed listener.py
var listener []byte

var userRE = regexp.MustCompile(`^[A-Za-z0-9._]{2,30}$`)

type event struct {
	N int             `json:"n"`
	E json.RawMessage `json:"e"`
}

// feed runs the TikTok listener as a child process and keeps recent events.
type feed struct {
	mu    sync.Mutex
	n     int
	list  []event
	stdin io.Closer
	cmd   *exec.Cmd
}

func (f *feed) add(b []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.n++
	f.list = append(f.list, event{f.n, append(json.RawMessage{}, b...)})
	if len(f.list) > 2000 {
		f.list = append([]event{}, f.list[1000:]...)
	}
}

func (f *feed) status(s string) {
	b, _ := json.Marshal(map[string]any{"event": "status", "data": map[string]any{"text": s, "ok": false}})
	f.add(b)
}

func (f *feed) since(n int) []event {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []event{}
	for _, e := range f.list {
		if e.N > n {
			out = append(out, e)
		}
	}
	return out
}

func (f *feed) stop() {
	f.mu.Lock()
	c, in := f.cmd, f.stdin
	f.cmd, f.stdin = nil, nil
	f.mu.Unlock()
	if c != nil {
		in.Close()
		c.Process.Kill()
	}
}

// listenerCmd prefers the bundled helper, so other PCs need nothing installed.
func listenerCmd(dir, arg string) *exec.Cmd {
	if self, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(self), "tiktok", "tiktok-listener.exe")
		if _, err := os.Stat(p); err == nil {
			return exec.Command(p, arg)
		}
	}
	// For development: a Python that has the parts installed.
	if p := os.Getenv("BOUGAI_PYTHON"); p != "" {
		script := filepath.Join(dir, "listener.py")
		if os.WriteFile(script, listener, 0o600) == nil {
			return exec.Command(p, "-B", "-u", script, arg)
		}
	}
	return nil
}

func (f *feed) start(dir, user string) {
	f.stop()
	c := listenerCmd(dir, user)
	if c == nil {
		f.status("TikTokとつなぐ部品が見つかりません。zipを全部展開してから、その中のexeを開いてください。")
		return
	}
	c.Dir = dir
	hide(c)
	in, e1 := c.StdinPipe()
	so, e2 := c.StdoutPipe()
	if e1 != nil || e2 != nil || c.Start() != nil {
		f.status("TikTokとつなぐ部品を動かせませんでした。")
		return
	}
	f.mu.Lock()
	f.cmd, f.stdin = c, in
	f.mu.Unlock()
	go func() {
		sc := bufio.NewScanner(so)
		sc.Buffer(nil, 1<<20)
		for sc.Scan() {
			f.mu.Lock()
			mine := f.cmd == c
			f.mu.Unlock()
			if mine && json.Valid(sc.Bytes()) {
				f.add(sc.Bytes())
			}
		}
		c.Wait()
		f.mu.Lock()
		mine := f.cmd == c
		if mine {
			f.cmd, f.stdin = nil, nil
		}
		f.mu.Unlock()
		if mine {
			f.status("TikTokとの受け取りが止まりました。もう一度「つなぐ」を押してください。")
		}
	}()
}

type giftInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	En    string `json:"en,omitempty"`
	Coins int    `json:"coins"`
	Image string `json:"image"`
}

type giftFile struct {
	Updated int64      `json:"updated"`
	List    []giftInfo `json:"list"`
}

func readGifts(path string) (f giftFile) {
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &f)
	}
	return
}

var giftMu sync.Mutex

// fetchGifts asks TikTok for the gift list. Gifts that vanished from the
// list are kept, so that rules made with them still show a name.
func fetchGifts(dir, path string) (giftFile, string) {
	giftMu.Lock()
	defer giftMu.Unlock()
	old := readGifts(path)
	c := listenerCmd(dir, "--gifts")
	if c == nil {
		return old, "TikTokとつなぐ部品が見つかりません。"
	}
	hide(c)
	ctx, cancel := context.WithTimeout(context.Background(), 70*time.Second)
	defer cancel()
	stop := context.AfterFunc(ctx, func() {
		if c.Process != nil {
			c.Process.Kill()
		}
	})
	defer stop()
	b, err := c.Output()
	var m struct {
		Data struct {
			List  []giftInfo `json:"list"`
			Error string     `json:"error"`
		} `json:"data"`
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	json.Unmarshal([]byte(lines[len(lines)-1]), &m)
	if len(m.Data.List) == 0 {
		why := m.Data.Error
		if why == "" && err != nil {
			why = "時間切れか、部品のエラー"
		}
		return old, "ギフト一覧を取れませんでした（" + why + "）。少し待って、もう一度押してください。"
	}
	have := map[string]bool{}
	for _, v := range m.Data.List {
		have[v.ID] = true
	}
	out := giftFile{time.Now().Unix(), m.Data.List}
	for _, v := range old.List {
		if !have[v.ID] {
			out.List = append(out.List, v)
		}
	}
	j, _ := json.Marshal(out)
	os.WriteFile(path, j, 0o600)
	return out, ""
}
