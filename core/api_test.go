package core

import (
	"os"
	"testing"
)

func fixture(t testing.TB, name string) []byte {
	data, err := os.ReadFile(set + "/fixtures/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// The check order of C-6 and C-9 for inputs that no vector has.
func TestRefusals(t *testing.T) {
	graph := fixture(t, "a.graph.json")
	cases := []struct {
		result        Result
		reason, input string
	}{
		{Check(graph, []byte(`{"vazhi":"table/1","outcomes":{},"steps":[]}`)), "invalid-shape", "table"},
		{Check(graph, []byte(`{"vazhi":"table/1","outcomes":[],"steps":"none"}`)), "invalid-shape", "table"},
	}
	for i, c := range cases {
		if c.result.Status != "refused" || c.result.Reason != c.reason || c.result.Input != c.input || c.result.Subject != nil {
			t.Errorf("case %d gave %+v", i, c.result)
		}
	}
}

// A string of a result that needs an escape gets one, so the JSON form is always one JSON object.
func TestResultEscapes(t *testing.T) {
	got := string(Result{Status: "refused", Reason: "a\"b\\c\n", Input: "request"}.JSON())
	if want := `{"status":"refused","reason":"a\"b\\c` + "\\" + `u000a","input":"request"}`; got != want {
		t.Errorf("JSON gave %s, not %s", got, want)
	}
}
