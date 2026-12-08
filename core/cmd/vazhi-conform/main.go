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

	"github.com/mohanraj00/vazhi/core"
)

// maxCall is the limit of the bytes of a call. Three inputs of 4 MiB are in this limit, and the core refuses
// each input that is larger than 1 MiB (C-10).
const maxCall = 16 << 20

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
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&call); err != nil {
		return fmt.Errorf("the call is not valid: %w", err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return errors.New("the call has more than one JSON value")
	}
	if call.Graph == nil || call.Table == nil {
		return errors.New("the call needs the members graph and table")
	}
	last, other := call.Request, call.Receipt
	if call.Operation == "replay" {
		last, other = other, last
	}
	if (last == nil) != (call.Operation == "check") || other != nil {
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
	case "suggest":
		result = core.Suggest(*call.Graph, *call.Table, *last)
	case "replay":
		result = core.Replay(*call.Graph, *call.Table, *last)
	default:
		return fmt.Errorf("the operation %q is not an operation of the core", call.Operation)
	}
	_, err = out.Write(append(result.JSON(), '\n'))
	return err
}
