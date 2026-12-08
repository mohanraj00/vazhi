package core

import (
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

// An operation is a pure function of its inputs (C-1), and the core has no third-party dependency. Thus the
// source of the package imports only these packages: no clock, no random source, no environment, no file,
// no network and no process.
func TestImports(t *testing.T) {
	permitted := map[string]bool{"crypto/sha256": true, "encoding/hex": true, "errors": true, "math/big": true,
		"slices": true, "strings": true, "unicode/utf8": true}
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".go") || strings.HasSuffix(file.Name(), "_test.go") {
			continue
		}
		source, err := parser.ParseFile(token.NewFileSet(), file.Name(), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range source.Imports {
			if path, _ := strconv.Unquote(spec.Path.Value); !permitted[path] {
				t.Errorf("%s imports %s", file.Name(), path)
			}
		}
	}
}
