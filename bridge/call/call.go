// Package call reads one call of the bridge format bridge/1, runs the operation of the core and gives its result.
//
// A call is one JSON object with the member vazhi, which is "bridge/1", the member operation, and one member for
// each input of the operation: graph, table, and request or receipt, or for compare graph_a, table_a, graph_b,
// table_b and optionally scenarios (V-1), and for check-notes also notes (L-6),
// or for migrate graph_a, graph_b, map and request (M-4). check-version optionally has notes_files, scenarios, base,
// base_graph and map (W-7). notes_files is an object with one file for each role. Each input is a base64 string of the exact
// bytes, because an operation takes the exact bytes (C-2) and a JSON string cannot hold bytes that are not
// strict UTF-8 (F-1). bridge/README.md gives this format.
package call

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/mohanraj00/vazhi/core"
)

// Marker is the value of the member vazhi of a call.
const Marker = "bridge/1"

// MaxCall is the limit of the bytes of a call. A call of check-version has 23 inputs at most (W-6, W-7). 23 inputs
// of 2 MiB in base64 are in this limit, and the core refuses each input that is larger than 1 MiB (C-10).
const MaxCall = 64 << 20

// Do runs one call and gives the JSON form of the result of the core. An error is a fault of the call, not a
// refusal of the core (X-8): the call has no result.
func Do(data []byte) ([]byte, error) {
	if len(data) > MaxCall {
		return nil, fmt.Errorf("the call has more than %d bytes", MaxCall)
	}
	// encoding/json reads a base64 string into a byte slice. A nil pointer is a member that is not there.
	var call struct {
		Vazhi                          *string
		Operation                      string
		Graph, Table, Request, Receipt *[]byte
		GraphA                         *[]byte            `json:"graph_a"`
		TableA                         *[]byte            `json:"table_a"`
		GraphB                         *[]byte            `json:"graph_b"`
		TableB                         *[]byte            `json:"table_b"`
		Scenarios                      *[]byte            `json:"scenarios"`
		Notes                          *[]byte            `json:"notes"`
		Map                            *[]byte            `json:"map"`
		NotesFiles                     map[string]*[]byte `json:"notes_files"`
		Base                           *[]byte            `json:"base"`
		BaseGraph                      *[]byte            `json:"base_graph"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&call); err != nil {
		return nil, fmt.Errorf("the call is not valid: %w", err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("the call has more than one JSON value")
	}
	if call.Vazhi == nil || *call.Vazhi != Marker {
		return nil, fmt.Errorf("the member vazhi of the call must be %q", Marker)
	}
	if call.Operation == "check-version" {
		if call.Graph == nil || call.Table == nil || call.Request == nil || call.Receipt != nil || call.Notes != nil ||
			call.GraphA != nil || call.TableA != nil || call.GraphB != nil || call.TableB != nil {
			return nil, errors.New(`the call does not have the inputs of the operation "check-version"`)
		}
		files := core.VersionFiles{Notes: map[string][]byte{}}
		for role, data := range call.NotesFiles {
			if data == nil {
				return nil, errors.New("a notes file of the call is null")
			}
			files.Notes[role] = *data
		}
		// A file that is not there is nil. An empty file is not nil.
		for _, file := range []struct {
			to   *[]byte
			from *[]byte
		}{{&files.Scenarios, call.Scenarios}, {&files.Base, call.Base}, {&files.BaseGraph, call.BaseGraph}, {&files.Map, call.Map}} {
			if file.from != nil {
				*file.to = append([]byte{}, *file.from...)
			}
		}
		return core.CheckVersion(*call.Graph, *call.Table, *call.Request, files).JSON(), nil
	}
	if call.NotesFiles != nil || call.Base != nil || call.BaseGraph != nil {
		return nil, fmt.Errorf("the call does not have the inputs of the operation %q", call.Operation)
	}
	if (call.Notes != nil) != (call.Operation == "check-notes") {
		return nil, fmt.Errorf("the call does not have the inputs of the operation %q", call.Operation)
	}
	if call.Operation == "migrate" {
		if call.Graph != nil || call.Table != nil || call.Receipt != nil || call.TableA != nil || call.TableB != nil || call.Scenarios != nil ||
			call.GraphA == nil || call.GraphB == nil || call.Map == nil || call.Request == nil {
			return nil, errors.New(`the call does not have the inputs of the operation "migrate"`)
		}
		return core.Migrate(*call.GraphA, *call.GraphB, *call.Map, *call.Request).JSON(), nil
	}
	if call.Map != nil {
		return nil, fmt.Errorf("the call does not have the inputs of the operation %q", call.Operation)
	}
	versions := []*[]byte{call.GraphA, call.TableA, call.GraphB, call.TableB}
	if call.Operation == "compare" {
		if call.Graph != nil || call.Table != nil || call.Request != nil || call.Receipt != nil || slices.Contains(versions, nil) {
			return nil, errors.New(`the call does not have the inputs of the operation "compare"`)
		}
		var scenarios []byte
		if call.Scenarios != nil {
			scenarios = *call.Scenarios
		}
		return core.Compare(*call.GraphA, *call.TableA, *call.GraphB, *call.TableB, scenarios).JSON(), nil
	}
	if slices.ContainsFunc(append(versions, call.Scenarios), func(p *[]byte) bool { return p != nil }) {
		return nil, fmt.Errorf("the call does not have the inputs of the operation %q", call.Operation)
	}
	if call.Graph == nil || call.Table == nil {
		return nil, errors.New("the call needs the members graph and table")
	}
	last, other := call.Request, call.Receipt
	if call.Operation == "replay" {
		last, other = other, last
	}
	// The request of check-notes is optional (L-7).
	if call.Operation != "check-notes" && (last == nil) != (call.Operation == "check") || other != nil {
		return nil, fmt.Errorf("the call does not have the inputs of the operation %q", call.Operation)
	}
	var result core.Result
	switch call.Operation {
	case "check":
		result = core.Check(*call.Graph, *call.Table)
	case "act":
		result = core.Act(*call.Graph, *call.Table, *last)
	case "rank":
		result = core.Rank(*call.Graph, *call.Table, *last)
	case "explain":
		result = core.Explain(*call.Graph, *call.Table, *last)
	case "suggest":
		result = core.Suggest(*call.Graph, *call.Table, *last)
	case "aggregate":
		result = core.Aggregate(*call.Graph, *call.Table, *last)
	case "add-aggregates":
		result = core.AddAggregates(*call.Graph, *call.Table, *last)
	case "aggregate-view":
		result = core.AggregateView(*call.Graph, *call.Table, *last)
	case "check-export":
		result = core.CheckExport(*call.Graph, *call.Table, *last)
	case "check-notes":
		var request []byte
		if last != nil {
			request = append([]byte{}, *last...) // An empty request is not the same as no request.
		}
		result = core.CheckNotes(*call.Graph, *call.Table, *call.Notes, request)
	case "replay":
		result = core.Replay(*call.Graph, *call.Table, *last)
	default:
		return nil, fmt.Errorf("the operation %q is not an operation of the core", call.Operation)
	}
	return result.JSON(), nil
}
