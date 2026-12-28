package protocol

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
)

const (
	Version      = 1
	MaxLine      = 1 << 20
	MaxText      = 64 << 10
	MaxLevels    = 4096
	MaxGradient  = 8
	MaxMeshes    = 16
	MaxVertices  = 4096
	MaxTriangles = 8192
	MaxPoints    = 30000
	MaxOptions   = 16
	MaxChoices   = 64
	MaxValue     = 512
)

const (
	Hello    = "hello"
	State    = "state"
	Message  = "message"
	Activity = "activity"
	Speech   = "speech"
	Gesture  = "gesture"
	Mic      = "mic"
	Options  = "options"
	Bye      = "bye"

	Ready  = "ready"
	Ask    = "ask"
	Stop   = "stop"
	Option = "option"
	Closed = "closed"
)

var (
	States      = []string{"idle", "hearing", "thinking", "waiting", "speaking", "asking", "error"}
	Roles       = []string{"user", "assistant", "notice"}
	Gestures    = []string{"nod", "shake", "greet", "puzzled"}
	Accessories = []string{"bowtie", "bowler", "beard", "moustache", "short_hair", "long_hair", "glasses"}
	Attaches    = []string{"head", "jaw", "body"}
	Languages   = []string{"fr", "en"}
)

type Colors struct {
	Primary     string   `json:"primary,omitempty"`
	Accent      string   `json:"accent,omitempty"`
	Background  string   `json:"background,omitempty"`
	Accessories []string `json:"accessories,omitempty"`
}

type Theme struct {
	Title       string   `json:"title,omitempty"`
	Language    string   `json:"language,omitempty"`
	Colors      Colors   `json:"colors,omitzero"`
	Accessories []string `json:"accessories"`
	Meshes      []Mesh   `json:"meshes,omitempty"`
}

type Mesh struct {
	Attach    string       `json:"attach"`
	Vertices  [][3]float64 `json:"vertices"`
	Triangles [][3]int     `json:"triangles"`
	Points    int          `json:"points"`
	Glow      float64      `json:"glow,omitempty"`
	Gradient  bool         `json:"gradient,omitempty"`
}

func (m Mesh) validate() error {
	if !slices.Contains(Attaches, m.Attach) {
		return fmt.Errorf("attach : %q, attendu l'une des valeurs %v", m.Attach, Attaches)
	}
	if n := len(m.Vertices); n < 3 || n > MaxVertices {
		return fmt.Errorf("%d sommets, attendu de 3 à %d", n, MaxVertices)
	}
	if n := len(m.Triangles); n < 1 || n > MaxTriangles {
		return fmt.Errorf("%d triangles, attendu de 1 à %d", n, MaxTriangles)
	}
	if m.Points < 1 || m.Points > MaxPoints {
		return fmt.Errorf("points : %d, attendu de 1 à %d", m.Points, MaxPoints)
	}
	if m.Glow < 0 || m.Glow > 4 {
		return fmt.Errorf("glow : %v, attendu de 0 à 4", m.Glow)
	}
	for _, v := range m.Vertices {
		for _, c := range v {
			if c < -4 || c > 4 {
				return fmt.Errorf("sommet %v hors de la scène (-4 à 4)", v)
			}
		}
	}
	for _, t := range m.Triangles {
		for _, i := range t {
			if i < 0 || i >= len(m.Vertices) {
				return fmt.Errorf("triangle %v : sommet inconnu", t)
			}
		}
	}
	return nil
}

type Choice struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type Setting struct {
	ID      string   `json:"id"`
	Label   string   `json:"label"`
	Value   string   `json:"value"`
	Choices []Choice `json:"choices"`
}

func (s Setting) validate() error {
	if s.ID == "" || s.Label == "" || len(s.ID) > MaxValue || len(s.Label) > MaxValue {
		return errors.New("id ou label vide ou trop long")
	}
	if n := len(s.Choices); n < 1 || n > MaxChoices {
		return fmt.Errorf("%s : %d choix, attendu de 1 à %d", s.ID, n, MaxChoices)
	}
	known := map[string]bool{}
	for _, c := range s.Choices {
		if c.Label == "" || len(c.Label) > MaxValue || len(c.Value) > MaxValue || known[c.Value] {
			return fmt.Errorf("%s : choix %q sans label, trop long ou en double", s.ID, c.Value)
		}
		known[c.Value] = true
	}
	if !known[s.Value] {
		return fmt.Errorf("%s : value %q absente des choix", s.ID, s.Value)
	}
	return nil
}

type Event struct {
	Type     string    `json:"type"`
	Protocol int       `json:"protocol,omitempty"`
	Theme    *Theme    `json:"theme,omitempty"`
	Value    string    `json:"value,omitempty"`
	ForMS    int       `json:"for_ms,omitempty"`
	Role     string    `json:"role,omitempty"`
	Text     string    `json:"text,omitempty"`
	Labels   []string  `json:"labels,omitempty"`
	Levels   []float64 `json:"levels,omitempty"`
	HopMS    int       `json:"hop_ms,omitempty"`
	InMS     int       `json:"in_ms,omitempty"`
	Reset    bool      `json:"reset,omitempty"`
	Name     string    `json:"name,omitempty"`
	Muted    bool      `json:"muted,omitempty"`
	Options  []Setting `json:"options,omitempty"`
}

type Command struct {
	Type     string  `json:"type"`
	Protocol int     `json:"protocol,omitempty"`
	Version  string  `json:"version,omitempty"`
	Text     string  `json:"text,omitempty"`
	Muted    *bool   `json:"muted,omitempty"`
	ID       string  `json:"id,omitempty"`
	Value    *string `json:"value,omitempty"`
}

var (
	ErrUnknown = errors.New("type inconnu")
	color      = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

func DefaultTheme() Theme {
	return Theme{
		Title:       "Nestor",
		Language:    "fr",
		Colors:      Colors{Primary: "#5fd4ff", Accent: "#ffffff", Background: "#05080f"},
		Accessories: []string{"bowler", "short_hair", "moustache", "bowtie"},
	}
}

func (t Theme) Complete() Theme {
	d := DefaultTheme()
	def := func(v *string, d string) {
		if *v == "" {
			*v = d
		}
	}
	def(&t.Title, d.Title)
	def(&t.Language, d.Language)
	def(&t.Colors.Primary, d.Colors.Primary)
	def(&t.Colors.Accent, d.Colors.Accent)
	def(&t.Colors.Background, d.Colors.Background)
	if t.Accessories == nil {
		t.Accessories = d.Accessories
	}
	return t
}

func (t Theme) Validate() error {
	if !slices.Contains(Languages, t.Language) {
		return fmt.Errorf("theme.language : %q, attendu l'une des valeurs %v", t.Language, Languages)
	}
	for _, c := range []struct{ name, value string }{{"primary", t.Colors.Primary}, {"accent", t.Colors.Accent}, {"background", t.Colors.Background}} {
		if !color.MatchString(c.value) {
			return fmt.Errorf("theme.colors.%s : %q, attendu #rrggbb", c.name, c.value)
		}
	}
	if n := len(t.Colors.Accessories); n > MaxGradient {
		return fmt.Errorf("theme.colors.accessories : %d couleurs, maximum %d", n, MaxGradient)
	}
	for _, c := range t.Colors.Accessories {
		if !color.MatchString(c) {
			return fmt.Errorf("theme.colors.accessories : %q, attendu #rrggbb", c)
		}
	}
	if n := len(t.Meshes); n > MaxMeshes {
		return fmt.Errorf("theme.meshes : %d maillages, maximum %d", n, MaxMeshes)
	}
	for i, m := range t.Meshes {
		if err := m.validate(); err != nil {
			return fmt.Errorf("theme.meshes[%d] : %w", i, err)
		}
	}
	for _, a := range t.Accessories {
		if !slices.Contains(Accessories, a) {
			return fmt.Errorf("theme.accessories : %q, attendu l'une des valeurs %v", a, Accessories)
		}
	}
	return nil
}

func ParseEvent(line []byte) (Event, error) {
	var e Event
	if err := json.Unmarshal(line, &e); err != nil {
		return e, err
	}
	in := func(what, v string, list []string) error {
		if !slices.Contains(list, v) {
			return fmt.Errorf("%s.%s : %q, attendu l'une des valeurs %v", e.Type, what, v, list)
		}
		return nil
	}
	switch e.Type {
	case Hello:
		if e.Protocol != Version {
			return e, fmt.Errorf("protocole %d non pris en charge, attendu %d", e.Protocol, Version)
		}
		var t Theme
		if e.Theme != nil {
			t = *e.Theme
		}
		t = t.Complete()
		e.Theme = &t
		return e, t.Validate()
	case State:
		return e, in("value", e.Value, States)
	case Message:
		if len(e.Text) > MaxText {
			return e, fmt.Errorf("message.text : %d octets, maximum %d", len(e.Text), MaxText)
		}
		return e, in("role", e.Role, Roles)
	case Speech:
		if len(e.Levels) > MaxLevels || len(e.Levels) > 0 && e.HopMS <= 0 {
			return e, errors.New("speech : levels (4096 au plus) et hop_ms positif attendus")
		}
		return e, nil
	case Gesture:
		return e, in("name", e.Name, Gestures)
	case Options:
		if n := len(e.Options); n > MaxOptions {
			return e, fmt.Errorf("options : %d réglages, maximum %d", n, MaxOptions)
		}
		known := map[string]bool{}
		for _, s := range e.Options {
			if err := s.validate(); err != nil {
				return e, fmt.Errorf("options : %w", err)
			}
			if known[s.ID] {
				return e, fmt.Errorf("options : id %q en double", s.ID)
			}
			known[s.ID] = true
		}
		return e, nil
	case Activity, Mic, Bye:
		return e, nil
	}
	return e, fmt.Errorf("%w : %q", ErrUnknown, e.Type)
}

func ParseCommand(data []byte) (Command, error) {
	var c Command
	if err := json.Unmarshal(data, &c); err != nil {
		return c, err
	}
	switch c.Type {
	case Ask:
		if c.Text == "" || len(c.Text) > MaxText {
			return c, errors.New("ask.text vide ou trop long")
		}
		return Command{Type: Ask, Text: c.Text}, nil
	case Stop:
		return Command{Type: Stop}, nil
	case Mic:
		if c.Muted == nil {
			return c, errors.New("mic.muted absent")
		}
		return Command{Type: Mic, Muted: c.Muted}, nil
	case Options:
		return Command{Type: Options}, nil
	case Option:
		if c.ID == "" || len(c.ID) > MaxValue || c.Value == nil || len(*c.Value) > MaxValue {
			return c, errors.New("option : id ou value absent ou trop long")
		}
		return Command{Type: Option, ID: c.ID, Value: c.Value}, nil
	}
	return c, fmt.Errorf("%w : %q", ErrUnknown, c.Type)
}
