// Package call reads one call of the bridge format bridge/1, runs the operation of the core and gives its result.
//
// A call is one JSON object with the member vazhi, which is "bridge/1", the member operation, and one member for
// each input of the operation: graph, table, and request or receipt. Each input is a base64 string of the exact
// bytes, because an operation takes the exact bytes (C-2) and a JSON string cannot hold bytes that are not
// strict UTF-8 (F-1). bridge/README.md gives this format.
package call

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/mohanraj00/vazhi/core"
)

// Marker is the value of the member vazhi of a call.
const Marker = "bridge/1"

// MaxCall is the limit of the bytes of a call. Three inputs of 4 MiB are in this limit, and the core refuses
// each input that is larger than 1 MiB (C-10).
const MaxCall = 16 << 20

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
	if call.Graph == nil || call.Table == nil {
		return nil, errors.New("the call needs the members graph and table")
	}
	last, other := call.Request, call.Receipt
	if call.Operation == "replay" {
		last, other = other, last
	}
	if (last == nil) != (call.Operation == "check") || other != nil {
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
	case "suggest":
		result = core.Suggest(*call.Graph, *call.Table, *last)
	case "replay":
		result = core.Replay(*call.Graph, *call.Table, *last)
	default:
		return nil, fmt.Errorf("the operation %q is not an operation of the core", call.Operation)
	}
	return result.JSON(), nil
}
