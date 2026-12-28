package window

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
)

func finder(goos string, present ...string) Finder {
	return Finder{GOOS: goos, Home: "/home/ada", Cache: "/home/ada/.cache", Class: "ada", Programs: []string{`C:\Program Files`, `C:\Program Files (x86)`},
		LookPath: func(n string) (string, error) {
			for _, p := range present {
				if p == "/usr/bin/"+n || p == "/snap/bin/"+n {
					return p, nil
				}
			}
			return "", errors.New("absent")
		},
		Exists: func(p string) bool {
			return slices.Contains(present, filepath.ToSlash(p)) || slices.Contains(present, p)
		},
	}
}

func TestCommand(t *testing.T) {
	edge := `C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`
	mac := "/Applications/Brave Browser.app/Contents/MacOS/Brave Browser"
	for _, c := range []struct {
		name    string
		f       Finder
		browser string
		first   string
		profile string
		app     bool
	}{
		{"chrome", finder("linux", "/usr/bin/chromium", "/usr/bin/google-chrome"), "", "/usr/bin/google-chrome", "/home/ada/.cache/heynestor/browser", true},
		{"snap", finder("linux", "/snap/bin/chromium"), "", "/snap/bin/chromium", "/home/ada/snap/chromium/common/heynestor", true},
		{"mac", finder("darwin", mac), "", mac, "/home/ada/.cache/heynestor/browser", true},
		{"imposé", finder("linux", "/usr/bin/chromium"), "/opt/edge", "/opt/edge", "/home/ada/.cache/heynestor/browser", true},
		{"défaut linux", finder("linux", "/usr/bin/xdg-open"), "", "xdg-open", "", false},
		{"windows", finder("windows", edge), "", edge, "/home/ada/.cache/heynestor/browser", true},
		{"défaut windows", finder("windows", "/usr/bin/rundll32"), "", "rundll32", "", false},
		{"défaut mac", finder("darwin", "/usr/bin/open"), "", "open", "", false},
	} {
		args, app, err := c.f.Command("http://127.0.0.1:1/open/x", c.browser)
		if err != nil || filepath.ToSlash(args[0]) != filepath.ToSlash(c.first) || app != c.app {
			t.Errorf("%s : %v %v %v", c.name, args, app, err)
			continue
		}
		if app && !slices.Contains(args, "--user-data-dir="+filepath.FromSlash(c.profile)) {
			t.Errorf("%s : profil absent de %v", c.name, args)
		}
		if app && !slices.Contains(args, "--class=ada") {
			t.Errorf("%s : nom d'application absent de %v", c.name, args)
		}
	}
	if _, _, err := finder("linux").Command("http://127.0.0.1:1/", ""); err == nil {
		t.Error("aucun navigateur : erreur attendue")
	}
}

func TestClass(t *testing.T) {
	for in, want := range map[string]string{"": DefaultClass, "ada": "ada", "org.exemple.Ada-2": "org.exemple.Ada-2", "-x": DefaultClass, "a b": DefaultClass, "a\n": DefaultClass} {
		if got := class(in); got != want {
			t.Errorf("%q : %q, attendu %q", in, got, want)
		}
	}
}
