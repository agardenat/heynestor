package server

import (
	"bufio"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agardenat/heynestor/internal/protocol"
)

func start(t *testing.T) (*Server, *http.Client, string) {
	return startWith(t, "")
}

func startWith(t *testing.T, avatar string) (*Server, *http.Client, string) {
	t.Helper()
	s, err := Listen(avatar)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	jar, _ := cookiejar.New(nil)
	return s, &http.Client{Jar: jar, Transport: &http.Transport{Proxy: nil}}, "http://" + s.host
}

func status(t *testing.T, c *http.Client, method, url, body string, header map[string]string) int {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range header {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

func TestAccess(t *testing.T) {
	s, c, base := start(t)
	json := map[string]string{"Content-Type": "application/json"}
	for _, path := range []string{"/", "/main.js", "/events", "/open/x"} {
		if got := status(t, c, "GET", base+path, "", nil); got != http.StatusForbidden {
			t.Errorf("GET %s sans jeton : %d", path, got)
		}
	}
	if got := status(t, c, "POST", base+"/command", `{"type":"stop"}`, json); got != http.StatusForbidden {
		t.Errorf("commande sans jeton : %d", got)
	}
	if got := status(t, c, "GET", s.URL(), "", nil); got != http.StatusOK {
		t.Fatalf("ouverture : %d", got)
	}
	if got := status(t, &http.Client{Transport: &http.Transport{Proxy: nil}}, "GET", s.URL(), "", nil); got != http.StatusForbidden {
		t.Errorf("seconde ouverture : %d", got)
	}
	for _, path := range []string{"/main.js", "/avatar.js", "/shape.js", "/rig.js", "/rest.js", "/words.js", "/style.css", "/icon.svg"} {
		if got := status(t, c, "GET", base+path, "", nil); got != http.StatusOK {
			t.Errorf("GET %s : %d", path, got)
		}
	}
	for name, h := range map[string]map[string]string{
		"hôte étranger":     {"Content-Type": "application/json", "Host": "example.com"},
		"origine étrangère": {"Content-Type": "application/json", "Origin": "http://example.com"},
	} {
		if got := status(t, c, "POST", base+"/command", `{"type":"stop"}`, h); got != http.StatusForbidden {
			t.Errorf("%s : %d", name, got)
		}
	}
	if got := status(t, c, "POST", base+"/command", `{"type":"stop"}`, map[string]string{"Content-Type": "text/plain"}); got != http.StatusUnsupportedMediaType {
		t.Errorf("texte brut : %d", got)
	}
	if len(s.Commands) != 0 {
		t.Fatal("commande refusée transmise")
	}
	if got := status(t, c, "POST", base+"/command", `{"type":"ask","text":"bonjour"}`, json); got != http.StatusNoContent {
		t.Fatalf("commande : %d", got)
	}
	if cmd := <-s.Commands; cmd.Type != protocol.Ask || cmd.Text != "bonjour" {
		t.Fatalf("%+v", cmd)
	}
}

func TestFade(t *testing.T) {
	for query, want := range map[string]string{"": "/", "?fade=8000": "/?fade=8000", "?fade=x": "/", "?fade=1%0d%0aA": "/", "?autre=1": "/"} {
		s, c, _ := start(t)
		c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		r, err := c.Get(s.URL() + query)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if got := r.Header.Get("Location"); got != want {
			t.Errorf("%q : %q, attendu %q", query, got, want)
		}
	}
}

func TestEventsAndClose(t *testing.T) {
	s, c, base := start(t)
	s.Grace = 50 * time.Millisecond
	theme := protocol.DefaultTheme()
	s.Send(protocol.Event{Type: protocol.State, Value: "asking", ForMS: 5000})
	s.Send(protocol.Event{Type: protocol.Message, Role: "user", Text: "avant"})
	s.Send(protocol.Event{Type: protocol.Options, Options: []protocol.Setting{{ID: "a"}}})
	s.Send(protocol.Event{Type: protocol.Options, Options: []protocol.Setting{{ID: "b"}}})
	s.Send(protocol.Event{Type: protocol.Hello, Protocol: 1, Theme: &theme})
	status(t, c, "GET", s.URL(), "", nil)
	resp, err := c.Get(base + "/events")
	if err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(resp.Body)
	next := func() string {
		for sc.Scan() {
			if v, ok := strings.CutPrefix(sc.Text(), "data: "); ok {
				return v
			}
		}
		return ""
	}
	for _, want := range []string{`"type":"hello"`, `"id":"b"`, `"text":"avant"`, `"value":"asking"`} {
		if got := next(); !strings.Contains(got, want) || strings.Contains(got, "for_ms") {
			t.Fatalf("%s, attendu %s", got, want)
		}
	}
	s.Send(protocol.Event{Type: protocol.Gesture, Name: "nod"})
	if got := next(); got != `{"type":"gesture","name":"nod"}` {
		t.Fatal(got)
	}
	select {
	case <-s.Closed():
		t.Fatal("fermé alors que la page est connectée")
	default:
	}
	resp.Body.Close()
	select {
	case <-s.Closed():
	case <-time.After(5 * time.Second):
		t.Fatal("fermeture non détectée")
	}
}

func TestAvatar(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "ada")
	for name, data := range map[string]string{"ada/avatar.js": "ada", "ada/mesh/head.bin": "tête", "secret": "secret"} {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s, c, base := startWith(t, dir)
	if got := status(t, c, "GET", base+"/avatar.js", "", nil); got != http.StatusForbidden {
		t.Errorf("personnage sans jeton : %d", got)
	}
	if got := status(t, c, "GET", s.URL(), "", nil); got != http.StatusOK {
		t.Fatalf("ouverture : %d", got)
	}
	for path, want := range map[string]string{"/avatar.js": "ada", "/mesh/head.bin": "tête", "/": "<!doctype html>", "/rig.js": "const NEUTRAL"} {
		resp, err := c.Get(base + path)
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || !strings.HasPrefix(string(data), want) {
			t.Errorf("%s : %d %.40q", path, resp.StatusCode, data)
		}
	}
	for _, path := range []string{"/../secret", "/%2e%2e/secret", "/..%2fsecret", "/absent.js"} {
		if got := status(t, c, "GET", base+path, "", nil); got == http.StatusOK {
			t.Errorf("%s : servi", path)
		}
	}
}
