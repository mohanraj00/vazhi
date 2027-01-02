// Command vazhi-conform runs one operation of the core for the conformance runner.
//
// It reads one JSON object from the standard input: the member operation, and one member for each input of
// the operation, as a base64 string of the exact bytes. It writes the result of the operation as one JSON
// object to the standard output. conformance/README.md gives this form.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/mohanraj00/vazhi/core"
)

// maxCall is the limit of the bytes of a call. A call of check-version has 23 inputs at most (W-6, W-7). 23 inputs
// of 2 MiB in base64 are in this limit, and the core refuses each input that is larger than 1 MiB (C-10).
const maxCall = 64 << 20

func main() {
	// A fault of the call is not a refusal of the core (X-8), so it gets no result and an exit code that is not 0.
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "vazhi-conform:", err)
		os.Exit(2)
	}
}

func run(in io.Reader, out io.Writer) error {
	data, err := io.ReadAll(io.LimitReader(in, maxCall+1))
	if err != nil {
		return err
	}
	if len(data) > maxCall {
		return fmt.Errorf("the call has more than %d bytes", maxCall)
	}
	// encoding/json reads a base64 string into a byte slice. A nil pointer is a member that is not there.
	var call struct {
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
		return fmt.Errorf("the call is not valid: %w", err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return errors.New("the call has more than one JSON value")
	}
	if call.Operation == "check-version" {
		if call.Graph == nil || call.Table == nil || call.Request == nil || call.Receipt != nil || call.Notes != nil ||
			call.GraphA != nil || call.TableA != nil || call.GraphB != nil || call.TableB != nil {
			return errors.New(`the call does not have the inputs of the operation "check-version"`)
		}
		files := core.VersionFiles{Notes: map[string][]byte{}}
		for role, data := range call.NotesFiles {
			if data == nil {
				return errors.New("a notes file of the call is null")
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
		_, err := out.Write(append(core.CheckVersion(*call.Graph, *call.Table, *call.Request, files).JSON(), '\n'))
		return err
	}
	if call.NotesFiles != nil || call.Base != nil || call.BaseGraph != nil {
		return fmt.Errorf("the call does not have the inputs of the operation %q", call.Operation)
	}
	if (call.Notes != nil) != (call.Operation == "check-notes") {
		return fmt.Errorf("the call does not have the inputs of the operation %q", call.Operation)
	}
	if call.Operation == "migrate" {
		if call.Graph != nil || call.Table != nil || call.Receipt != nil || call.TableA != nil || call.TableB != nil || call.Scenarios != nil ||
			call.GraphA == nil || call.GraphB == nil || call.Map == nil || call.Request == nil {
			return errors.New(`the call does not have the inputs of the operation "migrate"`)
		}
		_, err := out.Write(append(core.Migrate(*call.GraphA, *call.GraphB, *call.Map, *call.Request).JSON(), '\n'))
		return err
	}
	if call.Map != nil {
		return fmt.Errorf("the call does not have the inputs of the operation %q", call.Operation)
	}
	if call.Operation == "compare" {
		return compare(call.Graph, call.Table, call.Request, call.Receipt,
			[]*[]byte{call.GraphA, call.TableA, call.GraphB, call.TableB}, call.Scenarios, out)
	}
	if call.GraphA != nil || call.TableA != nil || call.GraphB != nil || call.TableB != nil || call.Scenarios != nil {
		return fmt.Errorf("the call does not have the inputs of the operation %q", call.Operation)
	}
	if call.Graph == nil || call.Table == nil {
		return errors.New("the call needs the members graph and table")
	}
	last, other := call.Request, call.Receipt
	if call.Operation == "replay" {
		last, other = other, last
	}
	// The request of check-notes is optional (L-7).
	if call.Operation != "check-notes" && (last == nil) != (call.Operation == "check") || other != nil {
		return fmt.Errorf("the call does not have the inputs of the operation %q", call.Operation)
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
		return fmt.Errorf("the operation %q is not an operation of the core", call.Operation)
	}
	_, err = out.Write(append(result.JSON(), '\n'))
	return err
}

// compare runs the operation compare (V-1): four files and an optional scenario file, and no other input.
func compare(graph, table, request, receipt *[]byte, files []*[]byte, scenarios *[]byte, out io.Writer) error {
	if graph != nil || table != nil || request != nil || receipt != nil || slices.Contains(files, nil) {
		return errors.New("the call does not have the inputs of the operation \"compare\"")
	}
	var scenarioBytes []byte
	if scenarios != nil {
		scenarioBytes = *scenarios
	}
	result := core.Compare(*files[0], *files[1], *files[2], *files[3], scenarioBytes)
	_, err := out.Write(append(result.JSON(), '\n'))
	return err
}
