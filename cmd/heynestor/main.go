package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/agardenat/heynestor/internal/demo"
	"github.com/agardenat/heynestor/internal/native"
	"github.com/agardenat/heynestor/internal/protocol"
	"github.com/agardenat/heynestor/internal/server"
	"github.com/agardenat/heynestor/internal/window"
)

var version = "dev"

const usage = `heynestor : personnage holographique et discussion pour assistant vocal

  heynestor           pilotage par un assistant : événements JSON sur stdin, commandes JSON sur stdout
  heynestor demo      démonstration
  heynestor version   version et protocole

Options :
`

type options struct {
	browser  string
	theme    string
	avatar   string
	fade     time.Duration
	noWindow bool
	demo     bool
}

func main() {
	args := os.Args[1:]
	var o options
	if len(args) > 0 {
		switch args[0] {
		case "version":
			fmt.Printf("heynestor %s (protocole %d)\n", version, protocol.Version)
			return
		case native.Command:
			if err := native.Main(os.Stdin, os.Stdout); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		case "demo":
			o.demo, args = true, args[1:]
		}
	}
	fl := flag.NewFlagSet("heynestor", flag.ExitOnError)
	fl.StringVar(&o.browser, "browser", "", "navigateur de la famille Chromium à utiliser")
	fl.StringVar(&o.theme, "theme", "", "demo : fichier JSON de thème")
	fl.StringVar(&o.avatar, "avatar", os.Getenv("HEYNESTOR_AVATAR"), "répertoire d'un autre personnage, contenant avatar.js")
	fl.DurationVar(&o.fade, "fade", fade(os.Getenv("HEYNESTOR_FADE")), "fond transparent après cette durée de repos, par exemple 8s (Linux, macOS)")
	fl.BoolVar(&o.noWindow, "no-window", false, "afficher l'adresse sans ouvrir de fenêtre")
	fl.Usage = func() {
		fmt.Fprint(fl.Output(), usage)
		fl.PrintDefaults()
	}
	_ = fl.Parse(args)
	if fl.NArg() > 0 {
		fl.Usage()
		os.Exit(2)
	}
	if err := run(o, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "heynestor :", err)
		os.Exit(1)
	}
}

func fade(v string) time.Duration {
	d, err := time.ParseDuration(v)
	if v != "" && err != nil {
		fmt.Fprintln(os.Stderr, "heynestor : HEYNESTOR_FADE ignoré :", err)
	}
	return d
}

func run(o options, in io.Reader, out io.Writer) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	theme := protocol.DefaultTheme()
	if o.theme != "" {
		data, err := os.ReadFile(o.theme)
		if err != nil {
			return err
		}
		theme = protocol.Theme{}
		if err := json.Unmarshal(data, &theme); err != nil {
			return fmt.Errorf("%s : %w", o.theme, err)
		}
		theme = theme.Complete()
		if err := theme.Validate(); err != nil {
			return fmt.Errorf("%s : %w", o.theme, err)
		}
	}
	if o.avatar != "" {
		if _, err := os.Stat(filepath.Join(o.avatar, "avatar.js")); err != nil {
			return err
		}
	}
	s, err := server.Listen(o.avatar)
	if err != nil {
		return err
	}
	defer s.Close()
	if o.demo {
		s.Send(protocol.Event{Type: protocol.Hello, Protocol: protocol.Version, Theme: &theme})
	}

	ended := make(chan error, 1)
	commands := json.NewEncoder(out)
	commands.SetEscapeHTML(false)
	if !o.demo {
		if err := commands.Encode(protocol.Command{Type: protocol.Ready, Protocol: protocol.Version, Version: version}); err != nil {
			return err
		}
		go func() { ended <- read(in, s) }()
	}

	if o.noWindow {
		fmt.Fprintln(os.Stderr, s.URL())
	} else {
		w, err := window.Open(window.Options{URL: s.URL(), Browser: o.browser, Fade: o.fade, Log: os.Stderr})
		if err != nil {
			return err
		}
		defer w.Close()
	}
	defer s.Send(protocol.Event{Type: protocol.Bye})

	if o.demo {
		go (&demo.Demo{Send: s.Send, Commands: s.Commands, Theme: theme}).Run(ctx)
		select {
		case <-ctx.Done():
		case <-s.Closed():
		}
		return nil
	}
	late := time.NewTimer(time.Minute)
	defer late.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-ended:
			return err
		case <-late.C:
			if !o.noWindow && !s.Connected() {
				return errors.New("fenêtre non ouverte après une minute")
			}
		case <-s.Closed():
			return commands.Encode(protocol.Command{Type: protocol.Closed})
		case c := <-s.Commands:
			if err := commands.Encode(c); err != nil {
				return err
			}
		}
	}
}

func read(in io.Reader, s *server.Server) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 64<<10), protocol.MaxLine)
	for sc.Scan() {
		if len(sc.Bytes()) == 0 {
			continue
		}
		e, err := protocol.ParseEvent(sc.Bytes())
		switch {
		case errors.Is(err, protocol.ErrUnknown):
		case err != nil && e.Type == protocol.Hello:
			return err
		case err != nil:
			fmt.Fprintln(os.Stderr, "heynestor : événement ignoré :", err)
		case e.Type == protocol.Bye:
			return nil
		default:
			s.Send(e)
		}
	}
	return sc.Err()
}
