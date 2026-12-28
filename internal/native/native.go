package native

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
)

const (
	Command = "window"
	Ready   = "ready"
	bridge  = "heynestor"
	width   = 480
	height  = 860
)

var ErrUnsupported = errors.New("système sans fenêtre transparente")

type Options struct {
	URL   string `json:"url"`
	Class string `json:"class"`
	Place string `json:"place"`
}

type place struct {
	X, Y, W, H int32
	Pin        bool
}

func init() {
	runtime.LockOSThread()
}

func Main(in io.Reader, out io.Writer) error {
	r := bufio.NewReader(in)
	line, err := r.ReadBytes('\n')
	if err != nil {
		return err
	}
	var o Options
	if err := json.Unmarshal(line, &o); err != nil {
		return err
	}
	return run(o, func() error {
		if _, err := fmt.Fprintln(out, Ready); err != nil {
			return err
		}
		go func() {
			_, _ = io.Copy(io.Discard, r)
			os.Exit(0)
		}()
		return nil
	})
}

func load(path string) (place, bool) {
	var p place
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &p) != nil || p.W < 200 || p.H < 200 || p.W > 1<<14 || p.H > 1<<14 {
		return place{}, false
	}
	return p, true
}

func pinned(on bool) string {
	return fmt.Sprintf(`dispatchEvent(new CustomEvent("pin",{detail:%t}))`, on)
}

func save(path string, p place) {
	if data, err := json.Marshal(p); err == nil {
		_ = os.WriteFile(path, data, 0o600)
	}
}
