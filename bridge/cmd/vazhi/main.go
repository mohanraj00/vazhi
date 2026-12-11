// Command vazhi runs one operation of the core for an application.
//
// It reads one call of the format bridge/1 from the standard input and writes the result of the operation as one
// JSON object and a line feed to the standard output. bridge/README.md gives the format and the exit codes.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/mohanraj00/vazhi/bridge/call"
)

func main() {
	// A fault of the call is not a refusal of the core (X-8), so it gets no result and the exit code 2.
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "vazhi:", err)
		os.Exit(2)
	}
}

func run(in io.Reader, out io.Writer) error {
	data, err := io.ReadAll(io.LimitReader(in, call.MaxCall+1))
	if err != nil {
		return err
	}
	result, err := call.Do(data)
	if err != nil {
		return err
	}
	_, err = out.Write(append(result, '\n'))
	return err
}
