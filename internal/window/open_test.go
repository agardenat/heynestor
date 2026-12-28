package window

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/agardenat/heynestor/internal/native"
	"github.com/agardenat/heynestor/internal/protocol"
	"github.com/agardenat/heynestor/internal/server"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == native.Command {
		if err := native.Main(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

func TestOpenRealWindow(t *testing.T) {
	if os.Getenv("HEYNESTOR_WINDOW") == "" {
		t.Skip("HEYNESTOR_WINDOW absent : aucune fenêtre ouverte")
	}
	t.Run("navigateur", func(t *testing.T) { openReal(t, 0) })
	t.Run("transparente", func(t *testing.T) {
		if !native.Supported {
			t.Skip(native.ErrUnsupported)
		}
		openReal(t, time.Second)
	})
}

func openReal(t *testing.T, fade time.Duration) {
	s, err := server.Listen("")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	theme := protocol.DefaultTheme()
	s.Send(protocol.Event{Type: protocol.Hello, Protocol: protocol.Version, Theme: &theme})
	var log strings.Builder
	w, err := Open(Options{URL: s.URL(), Fade: fade, Log: &log})
	if err != nil {
		t.Fatal(err)
	}
	if log.Len() > 0 {
		t.Fatal(log.String())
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
