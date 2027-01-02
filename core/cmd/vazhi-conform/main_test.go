package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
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

// A version can have 23 files: the pair, the record, 16 notes files, the scenario file, the base record, its graph
// and the change map (W-6, W-7). Each file has the maximum size of C-10 here.
func TestRunLargestVersion(t *testing.T) {
	pad := func(text string) string { return text + strings.Repeat(" ", 1<<20-len(text)) }
	digest := func(data string) string { return fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(data))) }
	member := func(name, data string) string {
		return `,"` + name + `":"` + base64.StdEncoding.EncodeToString([]byte(data)) + `"`
	}
	graph, table := pad(`{"vazhi":"graph/1","outcomes":[],"steps":[]}`), pad(`{"vazhi":"table/1","outcomes":[],"steps":[]}`)
	old := pad(`{"vazhi":"graph/1", "outcomes":[],"steps":[]}`)
	notes, scenarios := pad(`{"vazhi":"notes/1"}`), pad(`{"vazhi":"scenarios/1","scenarios":[{"id":"start","state":{"met":[],"ruled_out":[]}}]}`)
	change := pad(`{"vazhi":"change-map/1","graph_a":"` + digest(old) + `","graph_b":"` + digest(graph) + `","outcomes":[],"steps":[]}`)
	record := func(graph, more string) string {
		return pad(`{"vazhi":"version/1","rule":"2","graph":"` + digest(graph) + `","table":"` + digest(table) + `","reason":"research","evidence":[]` + more + `}`)
	}
	base := record(old, "")
	var entries, files []string
	for i := range 16 {
		entries = append(entries, fmt.Sprintf(`{"role":"r%d","digest":"%s"}`, i, digest(notes)))
		files = append(files, member(fmt.Sprintf("r%d", i), notes)[1:])
	}
	version := record(graph, `,"base":"`+digest(base)+`","notes":[`+strings.Join(entries, ",")+`],"scenarios":"`+digest(scenarios)+`","map":"`+digest(change)+`"`)
	in := `{"operation":"check-version"` + member("graph", graph) + member("table", table) + member("request", version) +
		`,"notes_files":{` + strings.Join(files, ",") + `}` + member("scenarios", scenarios) + member("base", base) + member("base_graph", old) + member("map", change) + `}`
	want := `{"status":"ok","warnings":[],"version":"` + digest(version) + `","absent":[]}`
	out := &bytes.Buffer{}
	if err := run(strings.NewReader(in), out); err != nil || out.String() != want+"\n" {
		t.Errorf("run gave %.300q and the error %v", out, err)
	}
}
