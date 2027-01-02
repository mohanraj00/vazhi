package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const set = "../conformance"

// operations has each operation of the core (C-1).
var operations = map[string]func(graph, table, last []byte) Result{
	"check":          func(graph, table, _ []byte) Result { return Check(graph, table) },
	"act":            Act,
	"rank":           Rank,
	"explain":        Explain,
	"suggest":        Suggest,
	"replay":         Replay,
	"check-version":  func(graph, table, record []byte) Result { return CheckVersion(graph, table, record, VersionFiles{}) },
	"aggregate":      Aggregate,
	"add-aggregates": AddAggregates,
	"aggregate-view": AggregateView,
	"check-export":   CheckExport,
}

type input struct {
	File   *string         `json:"file"`
	SHA256 string          `json:"sha256"`
	Text   *string         `json:"text"`
	Base64 *string         `json:"base64"`
	JSON   json.RawMessage `json:"json"`
	Parts  []any           `json:"parts"`
	PadTo  int             `json:"pad_to"`
}

// bytes gives the exact bytes of an input, as conformance/README.md defines them.
func (in input) bytes(t *testing.T) []byte {
	var data []byte
	var err error
	switch {
	case in.File != nil:
		data, err = os.ReadFile(filepath.Join(set, *in.File))
		if sum := sha256.Sum256(data); err == nil && hex.EncodeToString(sum[:]) != in.SHA256 {
			err = fmt.Errorf("%s does not have the sha256 of the vector", *in.File)
		}
	case in.Text != nil:
		data = []byte(*in.Text)
	case in.Base64 != nil:
		data, err = base64.StdEncoding.DecodeString(*in.Base64)
	case in.Parts != nil:
		for _, part := range in.Parts {
			if s, ok := part.(string); ok {
				data = append(data, s...)
				continue
			}
			repeat := part.(map[string]any)
			separator, _ := repeat["separator"].(string)
			for i := 1; i <= int(repeat["count"].(float64)); i++ {
				if i > 1 {
					data = append(data, separator...)
				}
				data = append(data, strings.ReplaceAll(repeat["repeat"].(string), "#", fmt.Sprintf("%04d", i))...)
			}
		}
	default:
		// A vector uses this form only when the result does not depend on the exact bytes.
		buf := &bytes.Buffer{}
		err = json.Compact(buf, in.JSON)
		data = buf.Bytes()
	}
	if err != nil {
		t.Fatal(err)
	}
	for len(data) < in.PadTo {
		data = append(data, ' ')
	}
	return data
}

// TestVectors runs each conformance vector of the operations above against the core, with no process.
func TestVectors(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(set, "vectors", "*", "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no vector in %s: %v", set, err)
	}
	ran := map[string]int{}
	for _, path := range paths {
		var vector struct {
			ID                    string
			Operation             string
			Graph, Table, Receipt input
			Request               *input
			GraphA                input            `json:"graph_a"`
			TableA                input            `json:"table_a"`
			GraphB                input            `json:"graph_b"`
			TableB                input            `json:"table_b"`
			Scenarios             *input           `json:"scenarios"`
			Notes                 input            `json:"notes"`
			Map                   *input           `json:"map"`
			NotesFiles            map[string]input `json:"notes_files"`
			Base                  *input           `json:"base"`
			BaseGraph             *input           `json:"base_graph"`
			Expected              any
		}
		text, err := os.ReadFile(path)
		if err == nil {
			err = json.Unmarshal(text, &vector)
		}
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		operation, ok := operations[vector.Operation]
		if vector.Operation == "compare" {
			// V-1: compare has five inputs, and the scenario file is optional.
			operation, ok = func(_, _, _ []byte) Result {
				var scenarios []byte
				if vector.Scenarios != nil {
					scenarios = vector.Scenarios.bytes(t)
				}
				return Compare(vector.GraphA.bytes(t), vector.TableA.bytes(t), vector.GraphB.bytes(t), vector.TableB.bytes(t), scenarios)
			}, true
		}
		if vector.Operation == "migrate" {
			// M-4: two graph files and no table file.
			operation, ok = func(_, _, request []byte) Result {
				return Migrate(vector.GraphA.bytes(t), vector.GraphB.bytes(t), vector.Map.bytes(t), request)
			}, true
		}
		if vector.Operation == "check-notes" {
			// L-6: the notes file is a third file, and the request is optional.
			operation, ok = func(graph, table, request []byte) Result {
				return CheckNotes(graph, table, vector.Notes.bytes(t), request)
			}, true
		}
		if vector.Operation == "check-version" {
			// W-7: each other file is optional.
			operation = func(graph, table, record []byte) Result {
				files := VersionFiles{Notes: map[string][]byte{}}
				for role, in := range vector.NotesFiles {
					files.Notes[role] = in.bytes(t)
				}
				for to, in := range map[*[]byte]*input{&files.Scenarios: vector.Scenarios, &files.Base: vector.Base, &files.BaseGraph: vector.BaseGraph, &files.Map: vector.Map} {
					if in != nil {
						*to = in.bytes(t)
					}
				}
				return CheckVersion(graph, table, record, files)
			}
		}
		if !ok {
			t.Fatalf("%s: %q is not an operation of the core", path, vector.Operation)
		}
		ran[vector.Operation]++
		t.Run(vector.ID, func(t *testing.T) {
			last := vector.Request
			if vector.Operation == "replay" {
				last = &vector.Receipt
			}
			var lastBytes []byte
			if last != nil {
				lastBytes = append([]byte{}, last.bytes(t)...) // An empty request is not the same as no request.
			} else if vector.Operation != "check" && vector.Operation != "compare" && vector.Operation != "check-notes" {
				t.Fatal("the vector has no request")
			}
			var graph, table []byte
			if vector.Operation != "compare" && vector.Operation != "migrate" {
				graph, table = vector.Graph.bytes(t), vector.Table.bytes(t)
			}
			result := operation(graph, table, lastBytes).JSON()
			var actual any
			if err := json.Unmarshal(result, &actual); err != nil {
				t.Fatalf("the result is not JSON: %v: %s", err, result)
			}
			if !reflect.DeepEqual(actual, vector.Expected) {
				want, _ := json.Marshal(vector.Expected)
				t.Errorf("the result is not equal to the expected result\n got: %s\nwant: %s", result, want)
			}
			if vector.Operation == "rank" {
				checkExplain(t, Rank(graph, table, lastBytes), Explain(graph, table, lastBytes))
			}
		})
	}
	t.Logf("vectors by operation: %v", ran)
}
