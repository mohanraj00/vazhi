package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mohanraj00/vazhi/bridge/call"
)

func TestRun(t *testing.T) {
	in := `{"vazhi":"bridge/1","operation":"check","graph":"bnVsbA==","table":"bnVsbA=="}`
	out := &bytes.Buffer{}
	if err := run(strings.NewReader(in), out); err != nil || out.String() != `{"status":"refused","reason":"unknown-format","input":"graph"}`+"\n" {
		t.Errorf("run gave %q and the error %v", out, err)
	}
	// A fault of the call writes no result. A call larger than the limit is a fault.
	for _, in := range []string{`{}`, strings.Repeat(" ", call.MaxCall+1)} {
		out := &bytes.Buffer{}
		if err := run(strings.NewReader(in), out); err == nil || out.Len() != 0 {
			t.Errorf("run(%.40q) gave %q and no error", in, out)
		}
	}
}
