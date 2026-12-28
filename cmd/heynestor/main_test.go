package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunEndsWithInput(t *testing.T) {
	var out bytes.Buffer
	in := strings.NewReader("{\"type\":\"hello\",\"protocol\":1}\n{\"type\":\"future\"}\npas du json\n{\"type\":\"state\",\"value\":\"idle\"}\n")
	if err := run(options{noWindow: true}, in, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), `{"type":"ready","protocol":1,`) {
		t.Fatal(out.String())
	}
}

func TestRunRefusesOtherProtocol(t *testing.T) {
	var out bytes.Buffer
	err := run(options{noWindow: true}, strings.NewReader("{\"type\":\"hello\",\"protocol\":99}\n"), &out)
	if err == nil || !strings.Contains(err.Error(), "protocole 99") {
		t.Fatal(err)
	}
}
