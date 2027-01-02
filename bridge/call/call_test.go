package call

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

func TestDo(t *testing.T) {
	graph := base64.StdEncoding.EncodeToString([]byte(`{"vazhi":"graph/1","outcomes":[],"steps":[]}`))
	table := base64.StdEncoding.EncodeToString([]byte(`{"vazhi":"table/1","outcomes":[],"steps":[]}`))
	files := `"vazhi":"bridge/1","graph":"` + graph + `","table":"` + table + `"`
	state := base64.StdEncoding.EncodeToString([]byte(`{"state":{"met":[],"ruled_out":[]}}`))
	notes := base64.StdEncoding.EncodeToString([]byte(`{"vazhi":"notes/1"}`))
	versions := `"vazhi":"bridge/1","graph_a":"` + graph + `","table_a":"` + table + `","graph_b":"` + graph + `","table_b":"` + table + `"`
	graphs := `"vazhi":"bridge/1","graph_a":"` + graph + `","graph_b":"` + graph + `"`
	results := map[string]string{
		`{"operation":"migrate",` + graphs + `,"map":"e30=","request":"e30="}`:                `{"status":"refused","reason":"unknown-format","input":"map"}`,
		`{"operation":"check",` + files + `}`:                                                 `{"status":"ok","warnings":[]}`,
		`{"vazhi":"bridge/1","operation":"check","graph":"bnVsbA==","table":"` + table + `"}`: `{"status":"refused","reason":"unknown-format","input":"graph"}`,
		// The bytes FF FE are not strict UTF-8 (F-1). Only a base64 input can give them to the core.
		`{"vazhi":"bridge/1","operation":"check","graph":"//4=","table":"` + table + `"}`: `{"status":"refused","reason":"invalid-json","input":"graph"}`,
		`{"operation":"replay",` + files + `,"receipt":"e30="}`:                           `{"status":"refused","reason":"unknown-format","input":"receipt"}`,
		`{"operation":"act",` + files + `,"request":"` + state + `"}`:                     `{"status":"refused","reason":"invalid-request","input":"request"}`,
		`{"operation":"rank",` + files + `,"request":"` + state + `"}`:                    `{"status":"ok","warnings":[],"list":[]`,
		`{"operation":"compare",` + versions + `}`:                                        `{"status":"ok","class":"none",`,
		`{"operation":"compare",` + versions + `,"scenarios":"e30="}`:                     `{"status":"refused","reason":"unknown-format","input":"scenarios"}`,
		`{"operation":"check-notes",` + files + `,"notes":"e30="}`:                        `{"status":"refused","reason":"unknown-format","input":"notes"}`,
		`{"operation":"check-notes",` + files + `,"notes":"` + notes + `"}`:               `{"status":"ok","warnings":[],"report":{"missing":[]`,
		`{"operation":"check-notes",` + files + `,"notes":"` + notes + `","request":""}`:  `{"status":"refused","reason":"invalid-json","input":"request"}`,
	}
	for in, want := range results {
		out, err := Do([]byte(in))
		if err != nil || !strings.HasPrefix(string(out), want) {
			t.Errorf("Do(%s) gave %q and the error %v", in, out, err)
		}
	}
	// A fault of the call gives an error and no result (X-8).
	faults := []string{``, `null`, `[]`, `{"operation":"check","graph":"` + graph + `","table":"` + table + `"}`,
		`{"vazhi":"bridge/2","operation":"check","graph":"` + graph + `","table":"` + table + `"}`,
		`{"vazhi":null,"operation":"check","graph":"` + graph + `","table":"` + table + `"}`,
		`{"vazhi":"bridge/1","operation":"check"}`, `{"vazhi":"bridge/1","operation":"check","graph":"bnVsbA=="}`,
		`{"operation":"check",` + files + `,"request":"e30="}`, `{"operation":"rank",` + files + `}`,
		`{"operation":"rank",` + files + `,"receipt":"e30="}`, `{"operation":"replay",` + files + `,"request":"e30="}`,
		`{"operation":"sort",` + files + `,"request":"e30="}`, `{"vazhi":"bridge/1","operation":"check","graph":"*","table":"` + table + `"}`,
		`{"operation":"check",` + files + `,"other":"e30="}`, `{"operation":"check",` + files + `} {}`,
		`{"operation":"compare",` + files + `}`, `{"operation":"compare",` + versions + `,"graph":"` + graph + `"}`,
		`{"vazhi":"bridge/1","operation":"compare","graph_a":"` + graph + `","table_a":"` + table + `"}`,
		`{"operation":"check-notes",` + files + `}`, `{"operation":"check",` + files + `,"notes":"e30="}`,
		`{"operation":"check-notes",` + files + `,"notes":"e30=","receipt":"e30="}`, `{"operation":"compare",` + versions + `,"notes":"e30="}`,
		`{"operation":"check-version",` + files + `}`, `{"operation":"check-version",` + files + `,"request":"e30=","receipt":"e30="}`,
		`{"operation":"check-version",` + files + `,"request":"e30=","notes":"e30="}`, `{"operation":"check-version",` + files + `,"request":"e30=","graph_a":"e30="}`,
		`{"operation":"check-version",` + files + `,"request":"e30=","notes_files":{"labels":null}}`, `{"operation":"check-version",` + files + `,"request":"e30=","notes_files":"e30="}`,
		`{"operation":"check",` + files + `,"notes_files":{}}`, `{"operation":"check",` + files + `,"base":"e30="}`, `{"operation":"check",` + files + `,"base_graph":"e30="}`,
		`{"operation":"migrate",` + graphs + `,"map":"e30=","request":"e30=","base":"e30="}`, `{"operation":"compare",` + versions + `,"notes_files":{}}`,
		`{"operation":"migrate",` + graphs + `,"map":"e30="}`, `{"operation":"migrate",` + graphs + `,"request":"e30="}`,
		`{"operation":"migrate",` + versions + `,"map":"e30=","request":"e30="}`, `{"operation":"check",` + files + `,"map":"e30="}`,
		`{"operation":"migrate",` + graphs + `,"map":"e30=","request":"e30=","notes":"e30="}`, `{"operation":"compare",` + versions + `,"map":"e30="}`,
		`{"operation":"check",` + files + `,"graph_a":"` + graph + `"}`, `{"operation":"rank",` + files + `,"request":"e30=","scenarios":"e30="}`,
		`{"operation":"check",` + files + `,"pad":"` + strings.Repeat("a", MaxCall) + `"}`}
	for _, in := range faults {
		if out, err := Do([]byte(in)); err == nil || out != nil {
			t.Errorf("Do(%.80s) gave %q and no error", in, out)
		}
	}
}

// A version can have 23 files: the pair, the record, 16 notes files, the scenario file, the base record, its graph
// and the change map (W-6, W-7). Each file has the maximum size of C-10 here.
func TestDoLargestVersion(t *testing.T) {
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
	in := `{"vazhi":"bridge/1","operation":"check-version"` + member("graph", graph) + member("table", table) + member("request", version) +
		`,"notes_files":{` + strings.Join(files, ",") + `}` + member("scenarios", scenarios) + member("base", base) + member("base_graph", old) + member("map", change) + `}`
	want := `{"status":"ok","warnings":[],"version":"` + digest(version) + `","absent":[]}`
	if out, err := Do([]byte(in)); err != nil || string(out) != want {
		t.Errorf("Do gave %.300q and the error %v", out, err)
	}
}
