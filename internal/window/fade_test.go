package window

import (
	"strings"
	"testing"
)

func TestTail(t *testing.T) {
	var p tail
	if got := p.last("rien"); got != "rien" {
		t.Errorf("vide : %q", got)
	}
	_, _ = p.Write([]byte(strings.Repeat("x", 2*tailSize) + "\npremière\n"))
	_, _ = p.Write([]byte("dernière\n"))
	if got := p.last("rien"); got != "dernière" || len(p.data) > tailSize {
		t.Errorf("%q, %d octets", got, len(p.data))
	}
}
