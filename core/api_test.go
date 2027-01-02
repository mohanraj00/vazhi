package core

import (
	"bytes"
	"os"
	"reflect"
	"testing"
)

func fixture(t testing.TB, name string) []byte {
	data, err := os.ReadFile(set + "/fixtures/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// The fields of a result in Go have the values of the JSON form (C-4). The example is fixture A of section 10.
func TestRankFields(t *testing.T) {
	graph, table := fixture(t, "a.graph.json"), fixture(t, "a.table.json")
	result := Rank(graph, table, []byte(`{"state": {"met": [], "ruled_out": []}}`))
	list := []Entry{{Step: "ask-address", Meets: "address-shown", Actor: "member", Score: "1.960000"},
		{Step: "ask-identity", Meets: "identity-shown", Score: "0.710000"}}
	want := Result{Status: "ok", Warnings: []Warning{}, List: list,
		Summary: &Summary{Met: []string{}, RuledOut: []string{}, Direct: []Probability{{"card-issued", "0.360000"}}},
		Receipt: &Receipt{Rule: "2", Graph: digest(graph), Table: digest(table),
			State: State{[]string{}, []string{}}, Focus: []string{}, Unavailable: []string{}, Policy: "best", List: list}}
	if !reflect.DeepEqual(result, want) {
		t.Errorf("Rank gave %+v", result)
	}
	refusal := Act(graph, table, []byte(`{"state": {"met": ["identity-shown"], "ruled_out": []}, "step": "ask-identity"}`))
	if !reflect.DeepEqual(refusal, Result{Status: "refused", Reason: "step-not-possible", Input: "request",
		Subject: &Subject{"step", "ask-identity"}}) {
		t.Errorf("Act gave %+v", refusal)
	}
}

// The core keeps no data between two calls (C-3): the bytes of a receipt are sufficient for suggest and replay.
func TestReceiptBytes(t *testing.T) {
	graph, table := fixture(t, "b.graph.json"), fixture(t, "b.table.json")
	request := `{"state": {"met": [], "ruled_out": []}, "answer": "loan-answer", "unavailable": ["ask-identity"], "policy": "listed"}`
	ranked := Rank(graph, table, []byte(request))
	if ranked.Status != "ok" || Replay(graph, table, ranked.Receipt.JSON()).Status != "ok" {
		t.Fatalf("Rank gave %+v", ranked)
	}
	suggested := Suggest(graph, table, []byte(`{"receipt":`+string(ranked.Receipt.JSON())+`,"suggested":["ask-address"]}`))
	if suggested.Status != "ok" || !reflect.DeepEqual(suggested.Receipt.Suggested, []string{"ask-address"}) {
		t.Fatalf("Suggest gave %+v", suggested)
	}
	if again := Replay(graph, table, suggested.Receipt.JSON()); again.Status != "ok" {
		t.Errorf("Replay of the completed receipt gave %+v", again)
	}
	if other := Replay(table, graph, suggested.Receipt.JSON()); other.Reason != "unknown-format" || other.Input != "graph" {
		t.Errorf("Replay with the two files in the wrong positions gave %+v", other)
	}
}

// A receipt of the rule version 1 that a caller makes from its fields has the form of receipt/1, and it replays (D-10).
// The list is the list of fixture G with no focus outcome: 0.9 × 5 - 0.5 = 4 and 0.9 × 2 - 0.5 = 1.3.
func TestReceiptOfRule1(t *testing.T) {
	graph, table := fixture(t, "g.graph.json"), fixture(t, "g.table.json")
	receipt := Receipt{Rule: "1", Graph: digest(graph), Table: digest(table), Policy: "best",
		List: []Entry{{Step: "issue-card", Meets: "card-issued", Score: "4.000000"},
			{Step: "book-room", Meets: "room-booked", Score: "1.300000"}}}
	if result := Replay(graph, table, receipt.JSON()); result.Status != "ok" {
		t.Errorf("Replay of %s gave %+v", receipt.JSON(), result)
	}
}

// R-1: the turn worth of a direct outcome that is the answer outcome is the sum of its worth and its question worth.
// One outcome has the worth 5, the question worth 2 and the base probability 0.5. One step meets it, with the
// success probability 0.5 and the cost 0.25.
func TestDirectAnswerOutcome(t *testing.T) {
	graph := []byte(`{"vazhi":"graph/1","outcomes":[{"id":"loan-answer","worth":"5","question_worth":"2"}],
		"steps":[{"id":"answer-loan","meets":"loan-answer","cost":"0.25"}]}`)
	table := []byte(`{"vazhi":"table/1","outcomes":[{"id":"loan-answer","probability":"0.5"}],
		"steps":[{"id":"answer-loan","success":"0.5"}]}`)
	// With no answer outcome: the gain is 5 × 1 - 5 × 0.5 = 2.5, and the score is 0.5 × 2.5 - 0.25 = 1.
	// With the answer outcome: the gain is 7 × 1 - 7 × 0.5 = 3.5, and the score is 0.5 × 3.5 - 0.25 = 1.5.
	for request, score := range map[string]string{`{"state":{"met":[],"ruled_out":[]}}`: "1.000000",
		`{"state":{"met":[],"ruled_out":[]},"answer":"loan-answer"}`: "1.500000"} {
		result := Rank(graph, table, []byte(request))
		if result.Status != "ok" || len(result.List) != 1 || result.List[0].Score != score {
			t.Errorf("Rank(%s) gave %+v, and the score must be %s", request, result, score)
		}
	}
}

// The check order of C-6 and C-9 for inputs that no vector has.
func TestRefusals(t *testing.T) {
	graph, table := fixture(t, "a.graph.json"), fixture(t, "a.table.json")
	cases := []struct {
		result        Result
		reason, input string
	}{
		{Check(graph, []byte(`{"vazhi":"table/1","outcomes":{},"steps":[]}`)), "invalid-shape", "table"},
		{Check(graph, []byte(`{"vazhi":"table/1","outcomes":[],"steps":"none"}`)), "invalid-shape", "table"},
		{Act(graph, table, []byte(`{"state":`)), "invalid-json", "request"},
		{Act(graph, table, make([]byte, maxBytes+1)), "file-too-large", "request"},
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

// check-notes changes no byte of its inputs, and the notes do not change the list and the receipt of rank (L-9).
func TestNotesChangeNothing(t *testing.T) {
	graph, table := fixture(t, "a.graph.json"), fixture(t, "a.table.json")
	request := []byte(`{"state": {"met": [], "ruled_out": []}}`)
	notes := []byte(`{"vazhi": "notes/1", "values": [{"outcome": "card-issued", "code": "worth", "basis": "assumption"}]}`)
	notesRequest := []byte(`{"required_labels": ["title", "component"]}`)
	inputs := [][]byte{graph, table, notes, notesRequest}
	var before [][]byte
	for _, in := range inputs {
		before = append(before, bytes.Clone(in))
	}
	ranked := Rank(graph, table, request).JSON()
	if result := CheckNotes(graph, table, notes, notesRequest); result.Status != "ok" || result.Notes == nil {
		t.Fatalf("check-notes gave %s", result.JSON())
	}
	for i, in := range inputs {
		if !bytes.Equal(in, before[i]) {
			t.Errorf("check-notes changed the input %d", i)
		}
	}
	if after := Rank(graph, table, request).JSON(); !bytes.Equal(after, ranked) {
		t.Errorf("rank gave %s before the notes check and %s after it", ranked, after)
	}
}
