package main

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	graph := base64.StdEncoding.EncodeToString([]byte(`{"vazhi":"graph/1","outcomes":[],"steps":[]}`))
	table := base64.StdEncoding.EncodeToString([]byte(`{"vazhi":"table/1","outcomes":[],"steps":[]}`))
	files := `"graph":"` + graph + `","table":"` + table + `"`
	state := base64.StdEncoding.EncodeToString([]byte(`{"state":{"met":[],"ruled_out":[]}}`))
	results := map[string]string{
		`{"operation":"check",` + files + `}`:                              `{"status":"ok","warnings":[]}`,
		`{"operation":"check","graph":"bnVsbA==","table":"` + table + `"}`: `{"status":"refused","reason":"unknown-format","input":"graph"}`,
		`{"operation":"replay",` + files + `,"receipt":"e30="}`:            `{"status":"refused","reason":"unknown-format","input":"receipt"}`,
		`{"operation":"act",` + files + `,"request":"` + state + `"}`:      `{"status":"refused","reason":"invalid-request","input":"request"}`,
	}
	for call, want := range results {
		out := &bytes.Buffer{}
		if err := run(strings.NewReader(call), out); err != nil || out.String() != want+"\n" {
			t.Errorf("run(%s) gave %q and the error %v", call, out, err)
		}
	}
	// A fault of the call gives an error and no result (X-8).
	faults := []string{``, `null`, `[]`, `{"operation":"check"}`, `{"operation":"check","graph":"bnVsbA=="}`,
		`{"operation":"check",` + files + `,"request":"e30="}`, `{"operation":"rank",` + files + `}`,
		`{"operation":"rank",` + files + `,"receipt":"e30="}`, `{"operation":"replay",` + files + `,"request":"e30="}`,
		`{"operation":"sort",` + files + `,"request":"e30="}`, `{"operation":"check","graph":"*","table":"` + table + `"}`,
		`{"operation":"check",` + files + `,"other":"e30="}`, `{"operation":"check",` + files + `} {}`,
		`{"operation":"check",` + files + `,"pad":"` + strings.Repeat("a", maxCall) + `"}`}
	for _, call := range faults {
		out := &bytes.Buffer{}
		if err := run(strings.NewReader(call), out); err == nil || out.Len() != 0 {
			t.Errorf("run(%.80s) gave %q and no error", call, out)
		}
	}
}
