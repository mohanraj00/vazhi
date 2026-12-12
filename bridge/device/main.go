//go:build js && wasm

// Command device is the device form of the core: a WebAssembly build for a web browser.
//
// It sets the global function vazhiCall. The function takes one call of the format bridge/1 as a string and
// returns the result of the core as a JSON string. A fault of the call throws an Error and gives no result
// (X-8). The program reads no clock, no file and no network, as the core (C-1). device/README.md gives the use.
package main

import (
	"syscall/js"

	"github.com/mohanraj00/vazhi/bridge/call"
)

func main() {
	js.Global().Set("vazhiCall", js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return js.Global().Get("Error").New("vazhiCall takes one string")
		}
		result, err := call.Do([]byte(args[0].String()))
		if err != nil {
			return js.Global().Get("Error").New(err.Error())
		}
		return string(result)
	}))
	// The functions stay available while the program runs.
	select {}
}
