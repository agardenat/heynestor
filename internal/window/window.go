package window

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/agardenat/heynestor/internal/native"
)

type Finder struct {
	GOOS     string
	Home     string
	Cache    string
	Class    string
	Programs []string
	LookPath func(string) (string, error)
	Exists   func(string) bool
}

const (
	DefaultClass = "heynestor"
	readyWait    = 10 * time.Second
)

var classes = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

func class(name string) string {
	if classes.MatchString(name) {
		return name
	}
	return DefaultClass
}

func System() Finder {
	home, _ := os.UserHomeDir()
	cache, _ := os.UserCacheDir()
	var programs []string
	for _, k := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
		if v := os.Getenv(k); v != "" {
			programs = append(programs, v)
		}
	}
	return Finder{GOOS: runtime.GOOS, Home: home, Cache: cache, Class: class(os.Getenv("HEYNESTOR_CLASS")), Programs: programs, LookPath: exec.LookPath, Exists: func(p string) bool {
		_, err := os.Stat(p)
		return err == nil
	}}
}

var (
	linux   = []string{"google-chrome-stable", "google-chrome", "chromium", "chromium-browser", "brave-browser", "microsoft-edge-stable", "microsoft-edge"}
	darwin  = []string{"Google Chrome", "Chromium", "Brave Browser", "Microsoft Edge"}
	windows = []string{`Google\Chrome\Application\chrome.exe`, `Chromium\Application\chrome.exe`, `BraveSoftware\Brave-Browser\Application\brave.exe`, `Microsoft\Edge\Application\msedge.exe`}
)

func (f Finder) app() string {
	if f.GOOS == "darwin" {
		for _, dir := range []string{"/Applications", filepath.Join(f.Home, "Applications")} {
			for _, name := range darwin {
				if p := filepath.Join(dir, name+".app", "Contents", "MacOS", name); f.Exists(p) {
					return p
				}
			}
		}
		return ""
	}
	if f.GOOS == "windows" {
		for _, name := range windows {
			for _, dir := range f.Programs {
				if p := dir + `\` + name; f.Exists(p) {
					return p
				}
			}
		}
		return ""
	}
	for _, name := range linux {
		if p, err := f.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

func (f Finder) profile(browser string) string {
	if strings.Contains(browser, "/snap/") {
		return filepath.Join(f.Home, "snap", filepath.Base(browser), "common", "heynestor")
	}
	return filepath.Join(f.Cache, "heynestor", "browser")
}

func (f Finder) Command(url, browser string) (args []string, app bool, err error) {
	if browser == "" {
		browser = f.app()
	}
	if browser != "" {
		return []string{
			browser,
			"--app=" + url,
			"--user-data-dir=" + f.profile(browser),
			"--window-size=480,860",
			"--class=" + f.Class,
			"--no-first-run",
			"--no-default-browser-check",
			"--disable-extensions",
			"--disable-sync",
			"--disable-features=Translate",
			"--password-store=basic",
		}, true, nil
	}
	opener := []string{"xdg-open", url}
	switch f.GOOS {
	case "darwin":
		opener = []string{"open", url}
	case "windows":
		opener = []string{"rundll32", "url.dll,FileProtocolHandler", url}
	}
	if _, err := f.LookPath(opener[0]); err != nil {
		return nil, false, errors.New("aucun navigateur trouvé")
	}
	return opener, false, nil
}

type Options struct {
	URL     string
	Browser string
	Fade    time.Duration
	Log     io.Writer
}

type Window struct {
	cmd    *exec.Cmd
	stdin  io.Closer
	exited chan struct{}
	app    bool
}

func Open(o Options) (*Window, error) {
	f := System()
	if o.Fade > 0 && o.Browser == "" && native.Supported {
		w, err := f.native(o)
		if err == nil {
			return w, nil
		}
		if o.Log != nil {
			fmt.Fprintln(o.Log, "heynestor : fenêtre transparente indisponible :", err)
		}
	}
	args, app, err := f.Command(o.URL, o.Browser)
	if err != nil {
		return nil, err
	}
	w := &Window{cmd: exec.Command(args[0], args[1:]...), exited: make(chan struct{}), app: app}
	if err := w.start(); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *Window) start() error {
	ownGroup(w.cmd)
	if err := w.cmd.Start(); err != nil {
		return err
	}
	go func() {
		_ = w.cmd.Wait()
		close(w.exited)
	}()
	return nil
}

func (f Finder) native(o Options) (*Window, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(f.Cache, "heynestor")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	ask, err := json.Marshal(native.Options{
		URL:   o.URL + "?fade=" + strconv.FormatInt(o.Fade.Milliseconds(), 10),
		Class: f.Class,
		Place: filepath.Join(dir, f.Class+".json"),
	})
	if err != nil {
		return nil, err
	}
	w := &Window{cmd: exec.Command(exe, native.Command), exited: make(chan struct{}), app: true}
	w.cmd.Env = append(os.Environ(), "GODEBUG=asyncpreemptoff=1")
	stdin, err := w.cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	w.stdin = stdin
	r, out, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	w.cmd.Stdout = out
	var problem tail
	w.cmd.Stderr = &problem
	err = w.start()
	out.Close()
	if err != nil {
		return nil, err
	}
	answer := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(r).ReadString('\n')
		answer <- strings.TrimSpace(line)
	}()
	if _, err := stdin.Write(append(ask, '\n')); err != nil {
		w.stop()
		return nil, err
	}
	select {
	case line := <-answer:
		if line == native.Ready {
			return w, nil
		}
		w.stop()
		return nil, errors.New(problem.last("arrêt au lancement"))
	case <-time.After(readyWait):
		w.stop()
		return nil, errors.New("aucune réponse")
	}
}

func (w *Window) Close() {
	if w == nil || !w.app {
		return
	}
	select {
	case <-w.exited:
		return
	case <-time.After(700 * time.Millisecond):
	}
	w.stop()
}

func (w *Window) stop() {
	if w.stdin != nil {
		w.stdin.Close()
	}
	terminate(w.cmd)
	select {
	case <-w.exited:
	case <-time.After(3 * time.Second):
	}
}
