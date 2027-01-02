package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// call is one call of an operation, with the exact bytes of its inputs in the order of C-1.
type call struct {
	Operation string
	Inputs    [][]byte
}

func (c call) run() []byte {
	if c.Operation == "compare" {
		return Compare(c.Inputs[0], c.Inputs[1], c.Inputs[2], c.Inputs[3], c.Inputs[4]).JSON()
	}
	if c.Operation == "migrate" {
		return Migrate(c.Inputs[0], c.Inputs[1], c.Inputs[2], c.Inputs[3]).JSON()
	}
	if c.Operation == "check-notes" {
		return CheckNotes(c.Inputs[0], c.Inputs[1], c.Inputs[2], c.Inputs[3]).JSON()
	}
	if c.Operation == "check-version" {
		return CheckVersion(c.Inputs[0], c.Inputs[1], c.Inputs[2], VersionFiles{Notes: map[string][]byte{"sources": c.Inputs[3]}, Scenarios: c.Inputs[4]}).JSON()
	}
	var last []byte
	if len(c.Inputs) == 3 {
		last = c.Inputs[2]
	}
	return operations[c.Operation](c.Inputs[0], c.Inputs[1], last).JSON()
}

const freshCall = "VAZHI_TEST_FRESH_CALL"

// TestMain runs one call and no test if fresh started this process.
func TestMain(m *testing.M) {
	if os.Getenv(freshCall) == "" {
		os.Exit(m.Run())
	}
	var c call
	if err := json.NewDecoder(os.Stdin).Decode(&c); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Stdout.Write(c.run())
}

// fresh gives the result of a call in a new process, which has no data of a different call.
func fresh(t *testing.T, c call) []byte {
	t.Helper()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	text, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	command := exec.Command(program)
	command.Env = append(os.Environ(), freshCall+"=1")
	command.Stdin = bytes.NewReader(text)
	command.Stderr = os.Stderr
	result, err := command.Output()
	if err != nil || len(result) == 0 {
		t.Fatalf("%s in a new process gave %q and the error %v", c.Operation, result, err)
	}
	return result
}

// checkedCall is one call of a sequence, with the result of the same call in a new process.
type checkedCall struct {
	call call
	want []byte
}

// sequence has the calls of one operation: A, B, A, C, A and so on. Each call after A changes only one input of A, and it
// has a different result. Thus data that stays from one call changes the result of a later call.
type sequence struct {
	name    string
	calls   []checkedCall
	changed []int // the position of the changed input of B, of C and so on
}

func isolationSequences(t *testing.T) []sequence {
	t.Helper()
	change := func(data []byte, old, new string) []byte {
		if strings.Count(string(data), old) != 1 {
			t.Fatalf("%q is not one time in %s", old, data)
		}
		return []byte(strings.Replace(string(data), old, new, 1))
	}
	graph, table := fixture(t, "a.graph.json"), fixture(t, "a.table.json")
	noWorth := change(graph, `"worth": "10",`, ``)
	requires := change(graph, `"cost": "0.1"`, `"cost": "0.1", "requires": ["address-shown"]`)
	zeroBase := change(table, `"probability": "0.5"`, `"probability": "0"`)
	notValid := change(table, `"probability": "0.5"`, `"probability": "2"`)
	state := []byte(`{"state": {"met": [], "ruled_out": []}, "policy": "listed"}`)
	otherState := change(state, `"met": []`, `"met": ["identity-shown"]`)
	action := []byte(`{"state": {"met": [], "ruled_out": []}, "step": "ask-identity"}`)
	receipt := fresh(t, call{"rank", [][]byte{graph, table, state}})
	var ranked struct{ Receipt json.RawMessage }
	if err := json.Unmarshal(receipt, &ranked); err != nil || ranked.Receipt == nil {
		t.Fatalf("rank gave %s", receipt)
	}
	receipt = ranked.Receipt
	suggestion := []byte(`{"receipt":` + string(receipt) + `,"suggested":["ask-address"]}`)
	scenarios := []byte(`{"vazhi": "scenarios/1", "scenarios": [{"id": "a", "state": {"met": [], "ruled_out": []}}]}`)

	notes := []byte(`{"vazhi": "notes/1", "values": [{"step": "ask-address", "code": "cost", "basis": "estimate", "date": "2026-11-30"}]}`)
	notesRequest := []byte(`{"before": "2026-12-01", "required_labels": ["title"]}`)

	// A change of a graph file changes its digest, so the map refuses it.
	changes := []byte(`{"vazhi": "change-map/1", "graph_a": "` + digest(graph) + `", "graph_b": "` + digest(noWorth) + `", "outcomes": [{"kind": "changed-meaning", "from": ["card-issued"]}], "steps": []}`)
	oldState := []byte(`{"state": {"met": ["card-issued"], "ruled_out": []}}`)

	version := []byte(`{"vazhi": "version/1", "rule": "2", "graph": "` + digest(graph) + `", "table": "` + digest(table) + `", "reason": "research", "evidence": [], "notes": [{"role": "sources", "digest": "` + digest(notes) + `"}], "scenarios": "` + digest(scenarios) + `"}`)

	questionGraph, questionTable := fixture(t, "b.graph.json"), fixture(t, "b.table.json")
	goalGraph, goalTable := fixture(t, "g.graph.json"), fixture(t, "g.table.json")

	// The first list has the inputs of A. The second list has the changed input at its position, or nil for no change.
	cases := []struct {
		name, operation string
		inputs, changed [][]byte
	}{
		{"check", "check", [][]byte{graph, table}, [][]byte{noWorth, zeroBase}},
		{"act", "act", [][]byte{graph, table, action},
			[][]byte{requires, notValid, change(action, `"met": []`, `"met": ["identity-shown"]`)}},
		{"rank", "rank", [][]byte{graph, table, state}, [][]byte{noWorth, zeroBase, otherState}},
		{"explain", "explain", [][]byte{graph, table, state}, [][]byte{noWorth, zeroBase, otherState}},
		// A question worth and a focus worth apply to one request only (R-14, limits 5 and 8).
		{"rank with an answer", "rank", [][]byte{questionGraph, questionTable, state},
			[][]byte{nil, nil, change(state, `"policy"`, `"answer": "loan-answer", "policy"`)}},
		{"rank with a focus", "rank", [][]byte{goalGraph, goalTable, state},
			[][]byte{nil, nil, change(state, `"policy"`, `"focus": ["room-booked"], "policy"`)}},
		// The application can remove an ID from ruled_out in a later state (S-2).
		{"rank with a ruled-out outcome", "rank", [][]byte{graph, table, state},
			[][]byte{nil, nil, change(state, `"ruled_out": []`, `"ruled_out": ["identity-shown"]`)}},
		{"suggest", "suggest", [][]byte{graph, table, suggestion},
			[][]byte{noWorth, zeroBase, change(suggestion, `"suggested":["ask-address"]`, `"suggested":["ask-identity"]`)}},
		{"replay", "replay", [][]byte{graph, table, receipt},
			[][]byte{noWorth, zeroBase, change(receipt, `"score":"1.960000"`, `"score":"1.970000"`)}},
		{"check-notes", "check-notes", [][]byte{graph, table, notes, notesRequest},
			[][]byte{noWorth, zeroBase, change(notes, `"estimate"`, `"assumption"`), change(notesRequest, `"2026-12-01"`, `"2026-11-30"`)}},
		{"migrate", "migrate", [][]byte{graph, noWorth, changes, oldState},
			[][]byte{noWorth, graph, change(changes, `"card-issued"`, `"address-shown"`), change(oldState, `"card-issued"`, `"address-shown"`)}},
		{"check-version", "check-version", [][]byte{graph, table, version, notes, scenarios},
			[][]byte{noWorth, zeroBase, change(version, `"research"`, `"report"`), change(notes, `"estimate"`, `"assumption"`), change(scenarios, `"a"`, `"b"`)}},
		{"compare", "compare", [][]byte{graph, table, graph, zeroBase, scenarios},
			[][]byte{noWorth, zeroBase, noWorth, table, change(scenarios, `"met": []`, `"met": ["identity-shown"]`)}},
	}
	var sequences []sequence
	for _, c := range cases {
		a := call{c.operation, c.inputs}
		first := checkedCall{a, fresh(t, a)}
		s := sequence{name: c.name, calls: []checkedCall{first}}
		for position, changed := range c.changed {
			if changed == nil {
				continue
			}
			b := call{c.operation, append([][]byte{}, c.inputs...)}
			b.Inputs[position] = changed
			second := checkedCall{b, fresh(t, b)}
			if bytes.Equal(first.want, second.want) {
				t.Fatalf("%s: the change of input %d does not change the result %s", c.name, position, first.want)
			}
			s.calls = append(s.calls, second, first)
			s.changed = append(s.changed, position)
		}
		sequences = append(sequences, s)
	}
	return sequences
}

// different runs a sequence in this process. It gives the positions of the calls whose result is not the result of a
// new process.
func different(calls []checkedCall, run func(call) []byte) []int {
	var positions []int
	for position, c := range calls {
		if !bytes.Equal(run(c.call), c.want) {
			positions = append(positions, position)
		}
	}
	return positions
}

// The core keeps no data between two calls (C-3). A vector cannot show this, because the runner starts a new process for
// each vector.
func TestNoDataBetweenCalls(t *testing.T) {
	for _, s := range isolationSequences(t) {
		for _, position := range different(s.calls, call.run) {
			t.Errorf("%s: the result of call %d of the sequence is not the result of a new process", s.name, position)
		}
	}
}

// The comparison of TestNoDataBetweenCalls finds an operation that keeps data between two calls.
func TestDataBetweenCallsIsFound(t *testing.T) {
	for _, s := range isolationSequences(t) {
		// The operation keeps each result, and the key of the kept result does not have one of the inputs. The call that
		// changes only this input then gets the result of the first call.
		for i, missing := range s.changed {
			kept := map[string][]byte{}
			positions := different(s.calls, func(c call) []byte {
				inputs := append([][]byte{}, c.Inputs...)
				inputs[missing] = nil
				key := fmt.Sprintf("%q", inputs)
				if kept[key] == nil {
					kept[key] = c.run()
				}
				return kept[key]
			})
			if want := []int{2*i + 1}; !slices.Equal(positions, want) {
				t.Errorf("%s with no input %d in the key: the calls %v are different, and not %v", s.name, missing, positions, want)
			}
		}
		// The operation gives the result of the call before it for each repeat of the first inputs.
		var last []byte
		count := 0
		positions := different(s.calls, func(c call) []byte {
			if count%2 == 0 && last != nil {
				count++
				return last
			}
			count++
			last = c.run()
			return last
		})
		if len(positions) != len(s.changed) {
			t.Errorf("%s: only the calls %v are different", s.name, positions)
		}
	}
}
