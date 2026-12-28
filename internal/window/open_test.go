package window

import (
	"os"
	"testing"
	"time"

	"github.com/agardenat/heynestor/internal/protocol"
	"github.com/agardenat/heynestor/internal/server"
)

func TestOpenRealWindow(t *testing.T) {
	if os.Getenv("HEYNESTOR_WINDOW") == "" {
		t.Skip("HEYNESTOR_WINDOW absent : aucune fenêtre ouverte")
	}
	s, err := server.Listen("")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	theme := protocol.DefaultTheme()
	s.Send(protocol.Event{Type: protocol.Hello, Protocol: protocol.Version, Theme: &theme})
	w, err := Open(s.URL(), "")
	if err != nil {
		t.Fatal(err)
	}
	if !w.app {
		t.Fatal("aucun navigateur en mode application")
	}
	defer w.Close()
	for start := time.Now(); !s.Connected(); time.Sleep(200 * time.Millisecond) {
		if time.Since(start) > 45*time.Second {
			t.Fatalf("page non connectée, navigateur %s", w.cmd.Path)
		}
	}
	t.Logf("page connectée par %s", w.cmd.Path)
	time.Sleep(2 * time.Second)
	s.Send(protocol.Event{Type: protocol.Bye})
	w.Close()
	select {
	case <-w.exited:
	default:
		t.Fatal("navigateur encore ouvert")
	}
}
