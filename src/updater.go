package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Set at build time.
var (
	version       = "dev"
	defaultSource = ""
)

const exeName = "BougaiElevator.exe"

type release struct {
	BuildID string `json:"build_id"`
	BuiltAt string `json:"built_at"`
	Zip     string `json:"zip"`
	SHA256  string `json:"sha256"`
	Notes   string `json:"notes"`
}

// updater replaces the program folder as a whole. New versions are fetched
// in the background and swapped in only at the next start, or when the user
// presses the button. Settings live elsewhere and are never touched.
type updater struct {
	mu     sync.Mutex
	app    string // program folder, "" when this copy does not update
	source string // address or folder that holds release.json
	state  string // small file with results, kept with the settings
	text   string
	ready  *release
	busy   bool
	now    bool
}

type updateState struct {
	Failed []string `json:"failed"`
	Result string   `json:"result"`
	Notes  string   `json:"notes"`
}

func newUpdater(dir string) *updater {
	u := &updater{state: filepath.Join(dir, "update.json"), text: "この版は自動で新しくなりません。"}
	self, err := os.Executable()
	if err != nil || version == "dev" || filepath.Base(self) != exeName {
		return u
	}
	app := filepath.Dir(self)
	if _, err := os.Stat(filepath.Join(app, "build_info.json")); err != nil {
		return u
	}
	u.source = defaultSource
	if b, err := os.ReadFile(filepath.Join(app, "update_source.txt")); err == nil {
		u.source = strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff"))
	}
	if u.source == "" {
		u.text = "更新の置き場がまだ決まっていません。"
		return u
	}
	u.app = app
	u.text = "新しい版があるか、これから確かめます。"
	if r, err := readRelease(filepath.Join(u.dir("ready"), "release.json")); err == nil && u.wanted(r) {
		u.ready = r
	}
	return u
}

func (u *updater) dir(name string) string { return filepath.Join(u.app, "_update", name) }

func (u *updater) load() (s updateState) {
	if b, err := os.ReadFile(u.state); err == nil {
		json.Unmarshal(b, &s)
	}
	return
}

func (u *updater) store(s updateState) {
	b, _ := json.Marshal(s)
	os.WriteFile(u.state, b, 0o600)
}

func (u *updater) wanted(r *release) bool {
	return r.BuildID > version && !slices.Contains(u.load().Failed, r.BuildID)
}

func parseRelease(b []byte) (*release, error) {
	var r release
	if json.Unmarshal([]byte(strings.TrimPrefix(string(b), "\ufeff")), &r) != nil || r.BuildID == "" || r.Zip == "" || len(r.SHA256) != 64 {
		return nil, errors.New("更新の情報の形が違います")
	}
	return &r, nil
}

func readRelease(p string) (*release, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	return parseRelease(b)
}

func (u *updater) open(name string) (io.ReadCloser, error) {
	if !strings.HasPrefix(u.source, "https://") && !strings.HasPrefix(u.source, "http://127.0.0.1") {
		return os.Open(filepath.Join(u.source, name))
	}
	c := http.Client{Timeout: 10 * time.Minute}
	res, err := c.Get(u.source[:strings.LastIndex(u.source, "/")+1] + name)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != 200 {
		res.Body.Close()
		return nil, errors.New(res.Status)
	}
	return res.Body, nil
}

func (u *updater) say(s string) { u.mu.Lock(); u.text = s; u.mu.Unlock() }

func (u *updater) check() {
	u.mu.Lock()
	if u.app == "" || u.busy {
		u.mu.Unlock()
		return
	}
	u.busy = true
	u.mu.Unlock()
	defer func() { u.mu.Lock(); u.busy = false; u.mu.Unlock() }()
	f, err := u.open("release.json")
	if err != nil {
		u.say("更新の置き場を見られませんでした。あとでもう一度確かめます。")
		return
	}
	b, _ := io.ReadAll(io.LimitReader(f, 1<<20))
	f.Close()
	r, err := parseRelease(b)
	if err != nil {
		u.say(err.Error())
		return
	}
	if !u.wanted(r) {
		u.say("最新の版です。")
		return
	}
	u.mu.Lock()
	have := u.ready != nil && u.ready.BuildID == r.BuildID
	u.mu.Unlock()
	if !have {
		u.say("新しい版を受け取っています…")
		if err := u.stage(r); err != nil {
			u.say("新しい版を受け取れませんでした（" + err.Error() + "）。あとでもう一度試します。")
			return
		}
	}
	u.mu.Lock()
	u.ready = r
	u.text = "新しい版の準備ができました。次に開いたとき、自動で新しくなります。"
	u.mu.Unlock()
}

func (u *updater) stage(r *release) error {
	if r.Zip != filepath.Base(r.Zip) || strings.ContainsAny(r.Zip, `/\`) {
		return errors.New("zipの名前が正しくありません")
	}
	tmp, dl := u.dir("tmp"), u.dir("download.zip")
	os.RemoveAll(tmp)
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return errors.New("フォルダに書きこめません")
	}
	in, err := u.open(r.Zip)
	if err != nil {
		return errors.New("通信エラー")
	}
	defer in.Close()
	out, err := os.Create(dl)
	if err != nil {
		return errors.New("書きこめません")
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(out, h), in)
	out.Close()
	defer os.Remove(dl)
	if err != nil {
		return errors.New("通信が切れました")
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), r.SHA256) {
		return errors.New("中身の確認が合いません")
	}
	if err := unzip(dl, tmp); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(tmp, exeName)); err != nil {
		return errors.New("中身が足りません")
	}
	b, _ := json.Marshal(r)
	if err := os.WriteFile(filepath.Join(tmp, "release.json"), b, 0o644); err != nil {
		return err
	}
	os.RemoveAll(u.dir("ready"))
	return os.Rename(tmp, u.dir("ready"))
}

// unzip drops the single top folder of the archive.
func unzip(src, dst string) error {
	z, err := zip.OpenReader(src)
	if err != nil {
		return errors.New("zipを開けません")
	}
	defer z.Close()
	for _, f := range z.File {
		_, name, ok := strings.Cut(f.Name, "/")
		if !ok || name == "" || strings.HasSuffix(name, "/") {
			continue
		}
		if !filepath.IsLocal(name) || strings.Contains(name, `\`) || !f.Mode().IsRegular() {
			return errors.New("zipの中身が正しくありません")
		}
		p := filepath.Join(dst, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		in, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err == nil {
			_, err = io.Copy(out, in)
			if e := out.Close(); err == nil {
				err = e
			}
		}
		in.Close()
		if err != nil {
			return errors.New("ファイルを書けません")
		}
	}
	return nil
}

func rename(a, b string) (err error) {
	for i := 0; i < 20; i++ {
		if err = os.Rename(a, b); err == nil {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return
}

// apply swaps the folders, starts the new version and waits until it says it
// works. Otherwise everything is put back. It reports whether to quit.
func (u *updater) apply() bool {
	r := u.ready
	if u.app == "" || r == nil {
		return false
	}
	old, ready := u.dir("old"), u.dir("ready")
	os.RemoveAll(old)
	list, err := os.ReadDir(ready)
	if err != nil || os.MkdirAll(old, 0o755) != nil {
		return false
	}
	type move struct {
		name string
		had  bool
	}
	var done []move
	back := func(why string) {
		for _, m := range slices.Backward(done) {
			p := filepath.Join(u.app, m.name)
			os.RemoveAll(p)
			if _, err := os.Stat(p); err == nil {
				rename(p, filepath.Join(u.dir("bad-"+r.BuildID), m.name))
			}
			if m.had {
				rename(filepath.Join(old, m.name), p)
			}
		}
		s := u.load()
		s.Failed = append(s.Failed, r.BuildID)
		s.Result, s.Notes = "新しい版がうまく動かなかったので、前の版に戻しました（"+why+"）。", ""
		u.store(s)
		os.RemoveAll(ready)
		u.ready = nil
		u.text = "前の版のまま動いています。"
	}
	os.MkdirAll(u.dir("bad-"+r.BuildID), 0o755)
	defer os.Remove(u.dir("bad-" + r.BuildID))
	for _, e := range list {
		n := e.Name()
		if n == "release.json" || n == "update_source.txt" || n == "_update" {
			continue
		}
		p := filepath.Join(u.app, n)
		_, err := os.Stat(p)
		had := err == nil
		if had {
			if err := rename(p, filepath.Join(old, n)); err != nil {
				back("ファイルが使用中")
				return false
			}
		}
		done = append(done, move{n, had})
		if err := rename(filepath.Join(ready, n), p); err != nil {
			back("入れ替えに失敗")
			return false
		}
	}
	ok := u.dir("ok")
	os.Remove(ok)
	c := exec.Command(filepath.Join(u.app, exeName))
	c.Dir = u.app
	c.Env = append(os.Environ(), "BOUGAI_UPDATE_OK="+ok)
	if err := c.Start(); err != nil {
		back("起動できません")
		return false
	}
	gone := make(chan struct{})
	go func() { c.Wait(); close(gone) }()
	for i := 0; i < 180; i++ {
		if _, err := os.Stat(ok); err == nil {
			s := u.load()
			s.Result, s.Notes = "新しい版（"+r.BuildID+"）になりました。", r.Notes
			u.store(s)
			os.RemoveAll(ready)
			return true
		}
		select {
		case <-gone:
			back("すぐに終わってしまう")
			return false
		case <-time.After(250 * time.Millisecond):
		}
	}
	c.Process.Kill()
	<-gone
	time.Sleep(time.Second)
	back("返事がない")
	return false
}

// started tells the previous version that this one works, then keeps looking
// for newer ones.
func (u *updater) started() {
	if p := os.Getenv("BOUGAI_UPDATE_OK"); p != "" {
		os.WriteFile(p, []byte("ok"), 0o644)
	}
	if u.app == "" {
		return
	}
	go func() {
		time.Sleep(12 * time.Second)
		os.RemoveAll(u.dir("old"))
		os.Remove(u.dir("ok"))
		for {
			u.check()
			time.Sleep(10 * time.Minute)
		}
	}()
}

func (u *updater) info(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		go u.check()
	}
	s := u.load()
	u.mu.Lock()
	defer u.mu.Unlock()
	json.NewEncoder(w).Encode(map[string]any{"version": version, "text": u.text, "ready": u.ready != nil, "on": u.app != "", "result": s.Result, "notes": s.Notes})
}
