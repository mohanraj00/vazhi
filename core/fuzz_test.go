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
	})
}
