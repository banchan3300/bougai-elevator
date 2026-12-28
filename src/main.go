// 妨害エレベーター: opens the official game page in its own window and
// changes the running game there. No game files are copied or stored.
package main

import (
	"bufio"
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed chars.js
var charsJS string

//go:embed shots.js
var shotsJS string

//go:embed engine.js
var engineJS string

var engine = charsJS + shotsJS + engineJS

//go:embed panel.html
var panel []byte

//go:embed board.html
var boardHTML []byte

//go:embed gifts_default.json
var giftsDefault []byte

const addr = "127.0.0.1:47833"

var gameURL = "https://tesaguridesu.com/games/fiftieth-floor/"

// ---- small WebSocket client for the browser's local control port ----
type wsConn struct {
	c  net.Conn
	r  *bufio.Reader
	wm sync.Mutex
}

func dial(raw string) (*wsConn, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	c, err := net.DialTimeout("tcp", u.Host, 3*time.Second)
	if err != nil {
		return nil, err
	}
	key := make([]byte, 16)
	rand.Read(key)
	fmt.Fprintf(c, "GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n", u.RequestURI(), u.Host, base64.StdEncoding.EncodeToString(key))
	r := bufio.NewReader(c)
	res, err := http.ReadResponse(r, nil)
	if err != nil || res.StatusCode != 101 {
		c.Close()
		return nil, errors.New("handshake")
	}
	return &wsConn{c: c, r: r}, nil
}

func (w *wsConn) send(op byte, p []byte) error {
	w.wm.Lock()
	defer w.wm.Unlock()
	b := []byte{0x80 | op}
	switch n := len(p); {
	case n < 126:
		b = append(b, 0x80|byte(n))
	case n < 65536:
		b = append(b, 0x80|126, byte(n>>8), byte(n))
	default:
		b = append(b, 0x80|127)
		b = binary.BigEndian.AppendUint64(b, uint64(n))
	}
	m := make([]byte, 4)
	rand.Read(m)
	b = append(b, m...)
	for i, x := range p {
		b = append(b, x^m[i&3])
	}
	w.c.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err := w.c.Write(b)
	return err
}

func (w *wsConn) read() ([]byte, error) {
	var out []byte
	for {
		h := make([]byte, 2)
		if _, err := io.ReadFull(w.r, h); err != nil {
			return nil, err
		}
		n := uint64(h[1] & 127)
		if n == 126 {
			e := make([]byte, 2)
			if _, err := io.ReadFull(w.r, e); err != nil {
				return nil, err
			}
			n = uint64(binary.BigEndian.Uint16(e))
		} else if n == 127 {
			e := make([]byte, 8)
			if _, err := io.ReadFull(w.r, e); err != nil {
				return nil, err
			}
			n = binary.BigEndian.Uint64(e)
		}
		if n > 64<<20 {
			return nil, errors.New("too large")
		}
		p := make([]byte, n)
		if _, err := io.ReadFull(w.r, p); err != nil {
			return nil, err
		}
		switch h[0] & 15 {
		case 8:
			return nil, io.EOF
		case 9:
			w.send(10, p)
			continue
		case 10:
			continue
		}
		out = append(out, p...)
		if h[0]&0x80 != 0 {
			return out, nil
		}
	}
}

// ---- game page connection ----
type game struct {
	mu   sync.Mutex
	ws   *wsConn
	id   int
	wait map[int]chan json.RawMessage
}

var g = &game{wait: map[int]chan json.RawMessage{}}

func (g *game) call(method string, params any) (json.RawMessage, error) {
	g.mu.Lock()
	ws := g.ws
	if ws == nil {
		g.mu.Unlock()
		return nil, errors.New("offline")
	}
	g.id++
	id := g.id
	ch := make(chan json.RawMessage, 1)
	g.wait[id] = ch
	g.mu.Unlock()
	defer func() { g.mu.Lock(); delete(g.wait, id); g.mu.Unlock() }()
	b, _ := json.Marshal(map[string]any{"id": id, "method": method, "params": params})
	if err := ws.send(1, b); err != nil {
		return nil, err
	}
	select {
	case r := <-ch:
		return r, nil
	case <-time.After(3 * time.Second):
		return nil, errors.New("timeout")
	}
}

// eval returns the JSON text produced by a script in the game page.
func (g *game) eval(js string) (string, error) {
	r, err := g.call("Runtime.evaluate", map[string]any{"expression": js, "returnByValue": true})
	if err != nil {
		return "", err
	}
	var v struct {
		Result struct {
			Value any `json:"value"`
		} `json:"result"`
	}
	json.Unmarshal(r, &v)
	s, _ := v.Result.Value.(string)
	return s, nil
}

func (g *game) connect(wsurl string) (chan struct{}, error) {
	ws, err := dial(wsurl)
	if err != nil {
		return nil, err
	}
	g.mu.Lock()
	g.ws = ws
	g.mu.Unlock()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			b, err := ws.read()
			if err != nil {
				return
			}
			var m struct {
				ID     int             `json:"id"`
				Result json.RawMessage `json:"result"`
			}
			if json.Unmarshal(b, &m) == nil && m.ID > 0 {
				g.mu.Lock()
				if ch := g.wait[m.ID]; ch != nil {
					select {
					case ch <- m.Result:
					default:
					}
				}
				g.mu.Unlock()
			}
		}
	}()
	return done, nil
}

func (g *game) attach(wsurl string) {
	done, err := g.connect(wsurl)
	if err != nil {
		return
	}
	ws := g.ws
	g.call("Page.enable", map[string]any{})
	g.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": "addEventListener('DOMContentLoaded',()=>{" + engine + "})"})
	// A page that is still loading gets neither the line above nor a single
	// try here, so keep looking until the parts are in.
	for in := true; in; {
		if need, _ := g.eval("window.__bougai||document.readyState==='loading'?'':'need'"); need == "need" {
			g.eval("(()=>{" + engine + ";return ''})()")
		}
		select {
		case <-done:
			in = false
		case <-time.After(700 * time.Millisecond):
		}
	}
	g.mu.Lock()
	g.ws = nil
	g.mu.Unlock()
	ws.c.Close()
}

type target struct {
	Type, URL            string
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

func targets(profile string) (list []target) {
	b, err := os.ReadFile(filepath.Join(profile, "DevToolsActivePort"))
	if err != nil {
		return
	}
	port := strings.TrimSpace(strings.SplitN(string(b), "\n", 2)[0])
	c := http.Client{Timeout: 2 * time.Second}
	res, err := c.Get("http://127.0.0.1:" + port + "/json/list")
	if err != nil {
		return
	}
	defer res.Body.Close()
	json.NewDecoder(res.Body).Decode(&list)
	return
}

func (g *game) loop(profile string) {
	for ; ; time.Sleep(400 * time.Millisecond) {
		for _, t := range targets(profile) {
			if t.Type == "page" && strings.HasPrefix(t.URL, gameURL) && t.WebSocketDebuggerURL != "" {
				g.attach(t.WebSocketDebuggerURL)
				break
			}
		}
	}
}

func findBrowser() string {
	if p := os.Getenv("BOUGAI_BROWSER"); p != "" {
		return p
	}
	for _, rel := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
		for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
			if d := os.Getenv(env); d != "" {
				p := filepath.Join(d, rel)
				if _, err := os.Stat(p); err == nil {
					return p
				}
			}
		}
	}
	return ""
}

// windowsOpen tells whether the game or the panel is still on screen.
func windowsOpen(profile string) bool {
	return slices.ContainsFunc(targets(profile), func(t target) bool { return t.Type == "page" })
}

// windowCount also tells whether the browser answered at all: a busy computer
// that does not answer must not look like closed windows.
func windowCount(profile string) (n int, ok bool) {
	l := targets(profile)
	for _, t := range l {
		if t.Type == "page" {
			n++
		}
	}
	return n, l != nil
}

// waitBrowser returns when the browser process ends. Edge can stay in the
// background after its last window is closed; then nothing would end here and
// a waiting update could never be put in. In that case it is asked to close.
func waitBrowser(ended <-chan error, count func() (int, bool), step time.Duration, stay func()) error {
	seen, none := false, 0
	for {
		select {
		case err := <-ended:
			return err
		case <-time.After(step):
		}
		n, ok := count()
		switch {
		case ok && n > 0:
			seen, none = true, 0
		case ok && seen:
			none++
		default:
			none = 0
		}
		if none < 6 {
			continue
		}
		stay()
		select {
		case err := <-ended:
			return err
		case <-time.After(10 * step):
			return nil
		}
	}
}

// waitWindows returns when the windows are really gone. Edge may restart
// itself (after its own update, for example): the process started here ends at
// once while the windows stay, so its end alone must not stop this program.
func waitWindows(open func() bool, grace, step time.Duration) (seen bool) {
	start := time.Now()
	for miss := 0; miss < 3; time.Sleep(step) {
		if open() {
			seen, miss = true, 0
		} else if seen || time.Since(start) >= grace {
			miss++
		}
	}
	return seen
}

func closeBrowser(profile string) {
	b, err := os.ReadFile(filepath.Join(profile, "DevToolsActivePort"))
	if err != nil {
		return
	}
	l := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(l) < 2 {
		return
	}
	p := &game{wait: map[int]chan json.RawMessage{}}
	if _, err := p.connect("ws://127.0.0.1:" + strings.TrimSpace(l[0]) + strings.TrimSpace(l[1])); err == nil {
		p.call("Browser.close", map[string]any{})
	}
}

func private(browser string) string {
	if strings.Contains(strings.ToLower(filepath.Base(browser)), "msedge") {
		return "--inprivate"
	}
	return "--incognito"
}

// placePanel puts the panel beside the game: both would open at the same spot.
func placePanel(profile, prefix string) {
	for i := 0; i < 25; i++ {
		time.Sleep(300 * time.Millisecond)
		for _, t := range targets(profile) {
			if t.Type != "page" || !strings.HasPrefix(t.URL, prefix) {
				continue
			}
			p := &game{wait: map[int]chan json.RawMessage{}}
			done, err := p.connect(t.WebSocketDebuggerURL)
			if err != nil {
				return
			}
			r, _ := p.call("Browser.getWindowForTarget", map[string]any{})
			var w struct {
				WindowID int `json:"windowId"`
			}
			json.Unmarshal(r, &w)
			if w.WindowID != 0 {
				p.call("Browser.setWindowBounds", map[string]any{"windowId": w.WindowID, "bounds": map[string]any{"left": 1310, "top": 20, "width": 560, "height": 800}})
			}
			p.ws.c.Close()
			<-done
			return
		}
	}
}

// note keeps a short record of starts and ends, to find out later why the
// program stopped. It holds no names and no settings.
func note(dir, text string) {
	p := filepath.Join(dir, "log.txt")
	if i, err := os.Stat(p); err == nil && i.Size() > 100<<10 {
		os.Remove(p)
	}
	if f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
		fmt.Fprintln(f, time.Now().Format("2006-01-02 15:04:05"), text)
		f.Close()
	}
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println(version)
		return
	}
	home, err := os.UserConfigDir()
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		home = d
	} else if err != nil {
		home = os.TempDir()
	}
	dir := filepath.Join(home, "BougaiElevator")
	profile := filepath.Join(dir, "private-window")
	if err := os.MkdirAll(filepath.Join(profile, "Default"), 0o700); err != nil {
		fail("設定の保存場所を作れませんでした。\n" + err.Error())
		return
	}
	ln, err := net.Listen("tcp", addr)
	// The last run may still be finishing for a few seconds.
	for i := 0; err != nil && i < 12; i++ {
		time.Sleep(500 * time.Millisecond)
		ln, err = net.Listen("tcp", addr)
	}
	if err != nil {
		fail("もう起動しています。\n出ている窓を全部閉じてから、もう一度開いてください。")
		return
	}
	if f, err := os.OpenFile(filepath.Join(dir, "crash.txt"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
		debug.SetCrashOutput(f, debug.CrashOptions{})
		f.Close()
	}
	if self, err := os.Executable(); err == nil {
		seed(filepath.Join(filepath.Dir(self), "first"), dir)
	}
	up := newUpdater(dir)
	if os.Getenv("BOUGAI_UPDATE_OK") == "" && up.ready != nil {
		ln.Close()
		if up.apply() {
			return
		}
		if ln, err = net.Listen("tcp", addr); err != nil {
			fail("もう一度開いてください。")
			return
		}
	}
	gln, err := serveGame()
	if err != nil {
		fail("自分用のゲームを開く準備ができませんでした。\n少し待ってから、もう一度開いてください。")
		return
	}
	browser := findBrowser()
	if browser == "" {
		fail("Microsoft Edge が見つかりませんでした。\nEdge か Chrome を入れてから、もう一度開いてください。")
		return
	}
	// The first version let Edge sign in by itself, which put the streamer's
	// mail address on screen. Drop that profile and never allow sign-in here.
	os.RemoveAll(filepath.Join(dir, "window"))
	prefs := filepath.Join(profile, "Default", "Preferences")
	if _, err := os.Stat(prefs); err != nil {
		os.WriteFile(prefs, []byte(`{"signin":{"allowed":false,"allowed_on_next_startup":false},"credentials_enable_service":false}`), 0o600)
	}
	cfg := filepath.Join(dir, "settings.json")
	key := make([]byte, 16)
	rand.Read(key)
	token := fmt.Sprintf("%x", key)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/"+token {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(panel)
	})
	// Other web pages must not be able to send commands: they lack the key.
	api := func(path string, f http.HandlerFunc) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if r.Host != addr || r.Header.Get("X-Key") != token {
				http.Error(w, "no", http.StatusForbidden)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			f(w, r)
		})
	}
	api("/state", func(w http.ResponseWriter, r *http.Request) {
		s, err := g.eval("JSON.stringify(window.__bougai?window.__bougai.state():{ready:false,error:''})")
		if err != nil || s == "" {
			s = `{"ready":false,"offline":true,"error":""}`
		}
		io.WriteString(w, s)
	})
	api("/fx", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			ID, Text, By string
			Good         bool
			Sec, Time    float64
			N            int
		}
		if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&q) != nil {
			http.Error(w, "bad", 400)
			return
		}
		a, _ := json.Marshal([]any{q.ID, q.Text, q.Good, q.Sec, q.By, q.Time, q.N})
		s, _ := g.eval("JSON.stringify(!!(window.__bougai&&window.__bougai.run(..." + string(a) + ")))")
		if s == "" {
			s = "false"
		}
		io.WriteString(w, s)
	})
	tt := &feed{}
	defer tt.stop()
	api("/tiktok", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ User string }
		if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&q) != nil || (q.User != "" && !userRE.MatchString(q.User)) {
			io.WriteString(w, "false")
			return
		}
		if q.User == "" {
			tt.stop()
		} else {
			tt.start(dir, q.User)
		}
		io.WriteString(w, "true")
	})
	api("/events", func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.URL.Query().Get("after"))
		json.NewEncoder(w).Encode(tt.since(n))
	})
	chars := &charStore{dir: filepath.Join(dir, "chars")}
	api("/chars", chars.serve)
	api("/sync", func(w http.ResponseWriter, r *http.Request) {
		list, rev := chars.active()
		a, _ := json.Marshal(rev)
		g.eval("window.__bougai&&window.__bougai.setChars&&window.__bougai.setChars(" + list + "," + string(a) + ");''")
		io.WriteString(w, "true")
	})
	board := &boardStore{path: filepath.Join(dir, "board.json")}
	api("/setboard", board.set)
	board.public(mux)
	pics := &picStore{dir: filepath.Join(dir, "pics")}
	api("/pics", pics.list)
	api("/savepics", pics.save)
	api("/pic", pics.add)
	pics.public(mux)
	gifts := filepath.Join(dir, "gifts.json")
	if _, err := os.Stat(gifts); err != nil {
		os.WriteFile(gifts, giftsDefault, 0o600)
	}
	api("/gifts", func(w http.ResponseWriter, r *http.Request) {
		f, why := readGifts(gifts), ""
		if r.Method == "POST" {
			f, why = fetchGifts(dir, gifts)
		}
		json.NewEncoder(w).Encode(map[string]any{"updated": f.Updated, "list": append([]giftInfo{}, f.List...), "error": why})
	})
	api("/say", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Name, Text, Img string
			N, Sec          int
		}
		if json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&q) != nil {
			http.Error(w, "false", 400)
			return
		}
		a, _ := json.Marshal([]any{q.Name, q.Text, q.N, q.Img, q.Sec})
		g.eval("window.__bougai&&window.__bougai.say&&window.__bougai.say(..." + string(a) + ");''")
		io.WriteString(w, "true")
	})
	api("/door", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Max int }
		if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&q) != nil {
			http.Error(w, "false", 400)
			return
		}
		g.eval(fmt.Sprintf("window.__bougai&&window.__bougai.setDoor&&window.__bougai.setDoor(%d);''", q.Max))
		io.WriteString(w, "true")
	})
	api("/sound", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ BGM, SE int }
		if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&q) != nil {
			http.Error(w, "false", 400)
			return
		}
		g.eval(fmt.Sprintf("window.__bougai&&window.__bougai.setSound&&window.__bougai.setSound(%d,%d);''", q.BGM, q.SE))
		io.WriteString(w, "true")
	})
	api("/keep", func(w http.ResponseWriter, r *http.Request) {
		q := struct {
			On    bool
			Floor int
		}{Floor: -1}
		if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&q) != nil {
			http.Error(w, "false", 400)
			return
		}
		g.eval(fmt.Sprintf("window.__bougai&&window.__bougai.setKeep&&window.__bougai.setKeep(%t,%d);''", q.On, q.Floor))
		io.WriteString(w, "true")
	})
	api("/crowd", func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Max int }
		if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&q) != nil {
			http.Error(w, "false", 400)
			return
		}
		g.eval(fmt.Sprintf("window.__bougai&&window.__bougai.setCrowd&&window.__bougai.setCrowd(%d);''", q.Max))
		io.WriteString(w, "true")
	})
	api("/pry", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			On   bool
			Base int
			Rate string
			Add  int
			Each map[string]int
		}
		if json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&q) != nil {
			http.Error(w, "false", 400)
			return
		}
		a, _ := json.Marshal([]any{q.On, q.Base, q.Rate, q.Add, q.Each})
		g.eval("window.__bougai&&window.__bougai.setPry&&window.__bougai.setPry(..." + string(a) + ");''")
		io.WriteString(w, "true")
	})
	api("/gauge", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			On     bool
			N, Max int
			Label  string
		}
		if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&q) != nil || q.Max < 1 {
			http.Error(w, "false", 400)
			return
		}
		a, _ := json.Marshal([]any{q.On, q.N, q.Max, q.Label})
		g.eval("window.__bougai&&window.__bougai.setGauge&&window.__bougai.setGauge(..." + string(a) + ");''")
		io.WriteString(w, "true")
	})
	api("/update", up.info)
	api("/update-now", func(w http.ResponseWriter, r *http.Request) {
		up.mu.Lock()
		ok := up.ready != nil
		up.now = ok
		up.mu.Unlock()
		json.NewEncoder(w).Encode(ok)
		if ok {
			go func() {
				time.Sleep(400 * time.Millisecond)
				tt.stop()
				closeBrowser(profile)
			}()
		}
	})
	api("/count", func(w http.ResponseWriter, r *http.Request) {
		g.eval("window.__bougai&&window.__bougai.setCount&&window.__bougai.setCount({dead:0,clear:0,saved:0});''")
		io.WriteString(w, "true")
	})
	api("/cfg", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			if err != nil || !json.Valid(b) || saveFile(cfg, b) != nil {
				http.Error(w, "false", 500)
				return
			}
			io.WriteString(w, "true")
			return
		}
		b, err := os.ReadFile(cfg)
		if err != nil || !json.Valid(b) {
			b = []byte("null")
		}
		w.Write(b)
	})
	go http.Serve(ln, mux)

	// Windows left behind by an earlier run would swallow the new ones.
	if windowsOpen(profile) {
		note(dir, "old windows closed")
		closeBrowser(profile)
		for i := 0; i < 25 && windowsOpen(profile); i++ {
			time.Sleep(200 * time.Millisecond)
		}
		time.Sleep(time.Second)
	}
	os.Remove(filepath.Join(profile, "DevToolsActivePort"))
	common := []string{"--user-data-dir=" + profile, "--no-first-run", "--no-default-browser-check",
		"--disable-sync", "--disable-features=msImplicitSignin,msEdgeImplicitSignIn", private(browser)}
	args := append([]string{}, common...)
	args = append(args, "--remote-debugging-port=0", "--disable-background-timer-throttling", "--disable-backgrounding-occluded-windows",
		"--disable-renderer-backgrounding", "--window-size=1280,800", "--window-position=20,20")
	args = append(args, strings.Fields(os.Getenv("BOUGAI_ARGS"))...)
	args = append(args, "--app="+gameURL)
	note(dir, "start "+version)
	start := time.Now()
	cmd := exec.Command(browser, args...)
	if err := cmd.Start(); err != nil {
		fail("ゲームの窓を開けませんでした。\n" + err.Error())
		return
	}
	go g.loop(profile)
	go func() {
		// "Works" means that the window answers, not only that it started.
		for i := 0; i < 100 && len(targets(profile)) == 0; i++ {
			time.Sleep(300 * time.Millisecond)
		}
		if len(targets(profile)) > 0 {
			up.started()
		}
	}()
	go func() {
		for i := 0; i < 50; i++ {
			if _, err := os.Stat(filepath.Join(profile, "DevToolsActivePort")); err == nil {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
		time.Sleep(700 * time.Millisecond)
		c := exec.Command(browser, append(append([]string{}, common...), "--window-size=560,820", "--app=http://"+addr+"/"+token)...)
		if c.Start() == nil {
			placePanel(profile, "http://"+addr+"/")
			c.Wait()
		}
	}()
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	err = waitBrowser(ended, func() (int, bool) { return windowCount(profile) }, 500*time.Millisecond, func() {
		note(dir, "windows gone but browser still running")
		closeBrowser(profile)
	})
	early := time.Since(start) < 3*time.Second
	note(dir, fmt.Sprintf("browser process ended after %s (%v)", time.Since(start).Round(time.Second), err))
	grace := 2 * time.Second
	if early {
		grace = 15 * time.Second
	}
	seen := waitWindows(func() bool { return windowsOpen(profile) }, grace, 300*time.Millisecond)
	note(dir, fmt.Sprintf("windows closed (restarted=%v)", seen))
	up.mu.Lock()
	now := up.now
	up.mu.Unlock()
	if now {
		ln.Close()
		if gln != nil {
			gln.Close()
		}
		tt.stop()
		if !up.apply() {
			// Back on the old version: open it again.
			if self, err := os.Executable(); err == nil {
				exec.Command(self).Start()
			}
		}
		return
	}
	if early && !seen {
		fail("前の窓が残っているようです。\n窓を全部閉じて、少し待ってからもう一度開いてください。")
	}
}
