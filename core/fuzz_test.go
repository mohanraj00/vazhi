package core

import (
	"encoding/json"
	"testing"
)

// FuzzOperations gives each operation bytes that are not valid inputs. Each call must end with one result in
// the JSON form: an internal fault is not a refusal (X-8), so the core must have no input that stops it.
func FuzzOperations(f *testing.F) {
	graph, table := fixture(f, "c.graph.json"), fixture(f, "c.table.json")
	request := []byte(`{"state": {"met": ["address-shown"], "ruled_out": ["passport-shown"]}, "unavailable": [], "policy": "listed"}`)
	receipt := Rank(graph, table, request).Receipt.JSON()
	f.Add(graph, table, request)
	f.Add(graph, table, receipt)
	f.Add(graph, table, []byte(`{"receipt":`+string(receipt)+`,"suggested":["ask-licence"]}`))
	f.Add(graph, table, []byte(`{"state": {"met": [], "ruled_out": []}, "step": "ask-address"}`))
	f.Add(graph, table, []byte(`{"vazhi": "scenarios/1", "scenarios": [{"id": "a", "state": {"met": [], "ruled_out": []}, "expect": {"first": []}}]}`))
	f.Add(graph, table, []byte(`{"vazhi": "notes/1", "values": [{"step": "ask-address", "code": "cost", "basis": "estimate", "date": "2026-11-30", "range": {"low": "0", "high": "9"}}], "labels": [{"step": "ask-address", "strings": {"title": "x"}}]}`))
	f.Add(graph, table, []byte(`{"before": "2026-12-01", "required_labels": ["title"]}`))
	f.Add(graph, table, []byte(`{"vazhi":"change-map/1","graph_a":"`+digest(graph)+`","graph_b":"`+digest(graph)+`","outcomes":[{"kind":"changed-meaning","from":["address-shown"]}],"steps":[]}`))
	f.Add(graph, table, []byte(`{"state": {"met": ["address-shown"], "ruled_out": []}}`))
	graph, table = fixture(f, "g.graph.json"), fixture(f, "g.table.json")
	request = []byte(`{"state": {"met": [], "ruled_out": []}, "focus": ["room-booked"]}`)
	f.Add(graph, table, request)
	f.Add(graph, table, Rank(graph, table, request).Receipt.JSON())
	f.Fuzz(func(t *testing.T, graph, table, last []byte) {
		for name, operation := range operations {
			var result struct{ Status string }
			text := operation(graph, table, last).JSON()
			if err := json.Unmarshal(text, &result); err != nil || (result.Status != "ok" && result.Status != "refused") {
				t.Errorf("%s gave %s", name, text)
			}
		}
		// compare reads the third input as a scenario file, with the same files as the two versions.
		var result struct{ Status string }
		text := Compare(graph, table, graph, table, last).JSON()
		if err := json.Unmarshal(text, &result); err != nil || (result.Status != "ok" && result.Status != "refused") {
			t.Errorf("compare gave %s", text)
		}
		// migrate reads the third input as a change map, and as a request with an empty map.
		empty := []byte(`{"vazhi":"change-map/1","graph_a":"` + digest(graph) + `","graph_b":"` + digest(graph) + `","outcomes":[],"steps":[]}`)
		for _, result := range []Result{Migrate(graph, graph, last, []byte(`{"step":"a"}`)), Migrate(graph, graph, empty, last)} {
			if !json.Valid(result.JSON()) || (result.Status != "ok" && result.Status != "refused") {
				t.Errorf("migrate gave %s", result.JSON())
			}
		}
		// check-version reads the third input as each file of a record that names it (W-8).
		name := digest(last)
		record := []byte(`{"vazhi":"version/1","rule":"2","graph":"` + digest(graph) + `","table":"` + digest(table) + `","reason":"research","evidence":[],"base":"` + name +
			`","notes":[{"role":"a","digest":"` + name + `"}],"scenarios":"` + name + `","map":"` + name + `"}`)
		for _, files := range []VersionFiles{{Notes: map[string][]byte{"a": last}}, {Scenarios: last}, {Base: last}, {Base: last, BaseGraph: graph}, {Base: last, BaseGraph: graph, Map: last}} {
			if result := CheckVersion(graph, table, record, files); !json.Valid(result.JSON()) || (result.Status != "ok" && result.Status != "refused") {
				t.Errorf("check-version gave %s", result.JSON())
			}
		}
		// check-notes reads the third input as a notes file, and as a request with a notes file that passes.
		for _, result := range []Result{CheckNotes(graph, table, last, nil), CheckNotes(graph, table, []byte(`{"vazhi":"notes/1"}`), last)} {
			if !json.Valid(result.JSON()) || (result.Status != "ok" && result.Status != "refused") {
				t.Errorf("check-notes gave %s", result.JSON())
			}
		}
	})
}
