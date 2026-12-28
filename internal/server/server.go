package server

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/agardenat/heynestor/internal/protocol"
)

//go:embed web
var web embed.FS

const (
	history   = 200
	keepAlive = 15 * time.Second
	csp       = "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
)

type Server struct {
	Commands chan protocol.Command
	Grace    time.Duration

	host   string
	launch string
	cookie string
	secret string
	ln     net.Listener
	srv    *http.Server
	closed chan struct{}
	once   sync.Once

	mu       sync.Mutex
	opened   bool
	clients  map[chan []byte]bool
	leaving  *time.Timer
	hello    *protocol.Event
	state    *protocol.Event
	mic      *protocol.Event
	options  *protocol.Event
	messages []protocol.Event
}

type layers []fs.FS

func (l layers) Open(name string) (fs.File, error) {
	for _, f := range l[:len(l)-1] {
		if name == "." {
			break
		}
		if file, err := f.Open(name); err == nil {
			return file, nil
		}
	}
	return l[len(l)-1].Open(name)
}

func Listen(avatar string) (*Server, error) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &Server{
		Commands: make(chan protocol.Command, 16),
		Grace:    3 * time.Second,
		host:     ln.Addr().String(),
		launch:   rand.Text(),
		secret:   rand.Text(),
		ln:       ln,
		closed:   make(chan struct{}),
		clients:  map[chan []byte]bool{},
	}
	s.cookie = "heynestor_" + s.host[strings.LastIndex(s.host, ":")+1:]
	files, err := fs.Sub(web, "web")
	if err != nil {
		return nil, err
	}
	if avatar != "" {
		files = layers{os.DirFS(avatar), files}
	}
	s.srv = &http.Server{Handler: s.handler(files), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = s.srv.Serve(ln) }()
	return s, nil
}

func (s *Server) URL() string {
	return "http://" + s.host + "/open/" + s.launch
}

func (s *Server) Closed() <-chan struct{} {
	return s.closed
}

func (s *Server) Connected() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.clients) > 0
}

func (s *Server) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	if s.srv.Shutdown(ctx) != nil {
		_ = s.srv.Close()
	}
}

func (s *Server) Send(e protocol.Event) {
	data, err := json.Marshal(e)
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch e.Type {
	case protocol.Hello:
		s.hello = &e
	case protocol.State:
		s.state = &e
	case protocol.Mic:
		s.mic = &e
	case protocol.Options:
		s.options = &e
	case protocol.Message:
		if s.messages = append(s.messages, e); len(s.messages) > history {
			s.messages = s.messages[1:]
		}
	}
	for ch := range s.clients {
		select {
		case ch <- data:
		default:
			delete(s.clients, ch)
			close(ch)
		}
	}
}

func (s *Server) join() chan []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.leaving != nil {
		s.leaving.Stop()
		s.leaving = nil
	}
	ch := make(chan []byte, history+256)
	past := []*protocol.Event{s.hello, s.mic, s.options}
	for i := range s.messages {
		past = append(past, &s.messages[i])
	}
	if s.state != nil {
		st := *s.state
		st.ForMS = 0
		past = append(past, &st)
	}
	for _, e := range past {
		if e == nil {
			continue
		}
		if data, err := json.Marshal(e); err == nil {
			ch <- data
		}
	}
	s.clients[ch] = true
	return ch
}

func (s *Server) leave(ch chan []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.clients, ch)
	if len(s.clients) > 0 || s.leaving != nil {
		return
	}
	s.leaving = time.AfterFunc(s.Grace, func() {
		if !s.Connected() {
			s.once.Do(func() { close(s.closed) })
		}
	})
}

func (s *Server) handler(files fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /open/{token}", s.open)
	mux.Handle("GET /", s.private(http.FileServerFS(files)))
	mux.Handle("GET /events", s.private(http.HandlerFunc(s.events)))
	mux.Handle("POST /command", s.private(http.HandlerFunc(s.command)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		if r.Host != s.host {
			http.Error(w, "hôte refusé", http.StatusForbidden)
			return
		}
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+s.host {
			http.Error(w, "origine refusée", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func same(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func (s *Server) open(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	ok := !s.opened && same(r.PathValue("token"), s.launch)
	if ok {
		s.opened = true
	}
	s.mu.Unlock()
	if !ok {
		http.Error(w, "lien expiré", http.StatusForbidden)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: s.cookie, Value: s.secret, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	to := "/"
	if ms, err := strconv.ParseUint(r.URL.Query().Get("fade"), 10, 32); err == nil {
		to += "?fade=" + strconv.FormatUint(ms, 10)
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

func (s *Server) private(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(s.cookie)
		if err != nil || !same(c.Value, s.secret) {
			http.Error(w, "accès refusé", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	w.Header().Set("Content-Type", "text/event-stream")
	ch := s.join()
	defer s.leave(ch)
	tick := time.NewTicker(keepAlive)
	defer tick.Stop()
	for {
		var err error
		select {
		case <-r.Context().Done():
			return
		case data, ok := <-ch:
			if !ok {
				return
			}
			_, err = fmt.Fprintf(w, "data: %s\n\n", data)
		case <-tick.C:
			_, err = io.WriteString(w, ": \n\n")
		}
		if err != nil || rc.Flush() != nil {
			return
		}
	}
}

func (s *Server) command(w http.ResponseWriter, r *http.Request) {
	if ct, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";"); ct != "application/json" {
		http.Error(w, "JSON attendu", http.StatusUnsupportedMediaType)
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2*protocol.MaxText))
	if err != nil {
		var big *http.MaxBytesError
		code := http.StatusBadRequest
		if errors.As(err, &big) {
			code = http.StatusRequestEntityTooLarge
		}
		http.Error(w, "commande illisible", code)
		return
	}
	c, err := protocol.ParseCommand(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	select {
	case s.Commands <- c:
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "commandes en attente", http.StatusServiceUnavailable)
	}
}
