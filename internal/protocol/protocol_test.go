package protocol

import (
	"errors"
	"strings"
	"testing"
)

func TestParseEvent(t *testing.T) {
	for _, line := range []string{
		`{"type":"hello","protocol":1}`,
		`{"type":"hello","protocol":1,"theme":{"title":"Ada","language":"en","colors":{"primary":"#00ff88","accessories":["#112233"]},"accessories":[]}}`,
		`{"type":"hello","protocol":1,"theme":{"meshes":[{"attach":"head","vertices":[[0,0,0],[1,0,0],[0,1,0]],"triangles":[[0,1,2]],"points":10}]}}`,
		`{"type":"state","value":"asking","for_ms":2000}`,
		`{"type":"message","role":"assistant","text":"Bonjour","inconnu":1}`,
		`{"type":"speech","levels":[0,0.5],"hop_ms":40,"in_ms":100}`,
		`{"type":"speech","reset":true}`,
		`{"type":"gesture","name":"nod"}`,
		`{"type":"activity","labels":["a"]}`,
		`{"type":"mic","muted":true}`,
		`{"type":"bye"}`,
	} {
		if _, err := ParseEvent([]byte(line)); err != nil {
			t.Errorf("%s : %v", line, err)
		}
	}
	for line, want := range map[string]string{
		`{"type":"hello","protocol":2}`:                                                                                                               "protocole 2",
		`{"type":"hello","protocol":1,"theme":{"language":"xx"}}`:                                                                                     "theme.language",
		`{"type":"hello","protocol":1,"theme":{"colors":{"primary":"red"}}}`:                                                                          "theme.colors.primary",
		`{"type":"hello","protocol":1,"theme":{"accessories":["cape"]}}`:                                                                              "theme.accessories",
		`{"type":"hello","protocol":1,"theme":{"meshes":[{"attach":"foot"}]}}`:                                                                        "theme.meshes[0]",
		`{"type":"hello","protocol":1,"theme":{"meshes":[{"attach":"head","vertices":[[0,0,0],[1,0,0],[0,1,0]],"triangles":[[0,1,3]],"points":10}]}}`: "sommet inconnu",
		`{"type":"hello","protocol":1,"theme":{"meshes":[{"attach":"head","vertices":[[0,0,9],[1,0,0],[0,1,0]],"triangles":[[0,1,2]],"points":10}]}}`: "hors de la scène",
		`{"type":"state","value":"flying"}`:                                                                                                           "state.value",
		`{"type":"message","role":"system","text":"x"}`:                                                                                               "message.role",
		`{"type":"speech","levels":[1]}`:                                                                                                              "hop_ms",
		`{"type":"gesture","name":"jump"}`:                                                                                                            "gesture.name",
	} {
		if _, err := ParseEvent([]byte(line)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s : %v, attendu %q", line, err, want)
		}
	}
	if _, err := ParseEvent([]byte(`{"type":"future"}`)); !errors.Is(err, ErrUnknown) {
		t.Fatal(err)
	}
}

func TestDefaultTheme(t *testing.T) {
	e, err := ParseEvent([]byte(`{"type":"hello","protocol":1,"theme":{"title":"Ada"}}`))
	if err != nil {
		t.Fatal(err)
	}
	d := DefaultTheme()
	if e.Theme.Title != "Ada" || e.Theme.Colors.Primary != d.Colors.Primary || len(e.Theme.Accessories) != len(d.Accessories) {
		t.Fatalf("%+v", e.Theme)
	}
}

func TestParseCommand(t *testing.T) {
	for _, line := range []string{`{"type":"ask","text":"oui"}`, `{"type":"stop"}`, `{"type":"mic","muted":false}`, `{"type":"options"}`, `{"type":"option","id":"mic","value":""}`} {
		if _, err := ParseCommand([]byte(line)); err != nil {
			t.Errorf("%s : %v", line, err)
		}
	}
	for _, line := range []string{`{"type":"ask"}`, `{"type":"mic"}`, `{"type":"option","id":"mic"}`, `{"type":"option","value":"x"}`, `{"type":"ready"}`, `{"type":"closed"}`, `x`} {
		if _, err := ParseCommand([]byte(line)); err == nil {
			t.Errorf("%s accepté", line)
		}
	}
}

func TestOptions(t *testing.T) {
	ok := `{"type":"options","options":[{"id":"mic","label":"Micro","value":"","choices":[{"value":"","label":"Par défaut"},{"value":"a","label":"A"}]}]}`
	for _, line := range []string{ok, `{"type":"options"}`} {
		if _, err := ParseEvent([]byte(line)); err != nil {
			t.Errorf("%s : %v", line, err)
		}
	}
	for _, r := range [][2]string{
		{`"value":"","choices"`, `"value":"b","choices"`},
		{`"id":"mic"`, `"id":""`},
		{`"value":"a","label":"A"`, `"value":"","label":"A"`},
		{`"value":"a","label":"A"`, `"value":"a","label":""`},
		{`[{"value":"","label":"Par défaut"},{"value":"a","label":"A"}]`, `[]`},
	} {
		line := strings.Replace(ok, r[0], r[1], 1)
		if _, err := ParseEvent([]byte(line)); line == ok || err == nil {
			t.Errorf("%s accepté", line)
		}
	}
}
