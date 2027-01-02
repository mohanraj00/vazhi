package call

import (
	"encoding/base64"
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
