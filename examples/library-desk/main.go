// Command library-desk runs three turns of a library desk with the vazhi core. It calls no model.
//
// The program is the application of SPEC.md, section 11. It owns the state, it admits each fact and it keeps
// each receipt. The function suggestStep is in the place of the model call.
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/mohanraj00/vazhi/core"
)

// The core gets the exact bytes of the two files, because the digest of the bytes is the version of a file (D-6).
//
//go:embed graph.json
var graph []byte

//go:embed table.json
var table []byte

// turn is one message of the user. answer is the answer outcome of the question in the message (U-6). It is
// empty when the message has no question with an answer outcome.
type turn struct{ message, answer string }

var turns = []turn{
	{"I want a library card.", ""},
	{"Here is a letter with my address.", ""},
	{"Here is my identity card. Can I borrow a book today?", "loan-answer"},
}

// state is the state of S-1.
type state struct {
	Met      []string `json:"met"`
	RuledOut []string `json:"ruled_out"`
}

type actRequest struct {
	State state  `json:"state"`
	Step  string `json:"step"`
}

type rankRequest struct {
	State  state  `json:"state"`
	Answer string `json:"answer,omitempty"`
}

type suggestRequest struct {
	Receipt   json.RawMessage `json:"receipt"`
	Suggested []string        `json:"suggested"`
}

// suggestStep is in the place of the model call (U-1, item 4). It calls no model. It returns the first step of
// the list, or no step when the list is empty (U-11).
func suggestStep(list []core.Entry) []string {
	if len(list) == 0 {
		return []string{}
	}
	return []string{list[0].Step}
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "library-desk:", err)
		os.Exit(1)
	}
}

func run(out io.Writer) error {
	fmt.Fprintln(out, "Library desk: three turns with the vazhi core. No model runs.")
	checked, err := ok("check", core.Check(graph, table))
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "\nResult of check: ok, with %d warnings.\n", len(checked.Warnings))

	current := state{Met: []string{}, RuledOut: []string{}}
	// done is the step that the last turn suggested. In this example, the user does that step before the next message.
	var done *core.Entry
	var receipts [][]byte
	for i, t := range turns {
		fmt.Fprintf(out, "\n== Turn %d ==\nMessage of the user: %s\n", i+1, t.message)

		// U-1, items 1 and 2: vazhi checks that the step of the action is possible. Then the application admits the fact.
		if done != nil {
			if _, err := ok("act", core.Act(graph, table, toJSON(actRequest{current, done.Step}))); err != nil {
				return err
			}
			current.Met = append(current.Met, done.Meets)
			fmt.Fprintf(out, "Action: %s. The result of act is ok. The application admits %s.\n", done.Step, done.Meets)
		}
		if t.answer != "" {
			fmt.Fprintf(out, "Answer outcome of the question: %s\n", t.answer)
		}
		fmt.Fprintf(out, "State: %s\n", toJSON(current))

		// U-1, item 3: vazhi calculates the list.
		ranked, err := ok("rank", core.Rank(graph, table, toJSON(rankRequest{current, t.answer})))
		if err != nil {
			return err
		}
		fmt.Fprintln(out, "Ranked list:")
		for n, entry := range ranked.List {
			fmt.Fprintf(out, "  %d. %s, score %s, meets %s", n+1, entry.Step, entry.Score, entry.Meets)
			if entry.Actor != "" {
				fmt.Fprintf(out, ", actor %s", entry.Actor)
			}
			fmt.Fprintln(out)
		}
		fmt.Fprintln(out, "Probability of each direct outcome:")
		for _, direct := range ranked.Summary.Direct {
			fmt.Fprintf(out, "  %s %s\n", direct.Outcome, direct.Probability)
		}

		// U-1, items 4 and 5: the fixed function gives the suggestion, and vazhi checks it against the receipt of this rank.
		suggested := suggestStep(ranked.List)
		completed, err := ok("suggest", core.Suggest(graph, table, toJSON(suggestRequest{ranked.Receipt.JSON(), suggested})))
		if err != nil {
			return err
		}
		done = nil
		if len(suggested) == 0 {
			fmt.Fprintln(out, "Suggested step: none")
		} else {
			fmt.Fprintf(out, "Suggested step: %s\n", suggested[0])
			for n := range ranked.List {
				if ranked.List[n].Step == suggested[0] {
					done = &ranked.List[n]
				}
			}
		}

		// The application keeps the completed receipt (D-8).
		receipt := completed.Receipt.JSON()
		receipts = append(receipts, receipt)
		var indented bytes.Buffer
		if err := json.Indent(&indented, receipt, "", "  "); err != nil {
			return err
		}
		fmt.Fprintf(out, "Receipt:\n%s\n", indented.Bytes())
	}

	// A replay calculates the list again from the files and the receipt, and it compares the two lists (Y-2).
	fmt.Fprintln(out, "\nReplay of each receipt:")
	for i, receipt := range receipts {
		if _, err := ok("replay", core.Replay(graph, table, receipt)); err != nil {
			return err
		}
		fmt.Fprintf(out, "  Turn %d: ok\n", i+1)
	}
	return nil
}

// ok gives an error for a refusal, with the JSON form of the result.
func ok(operation string, result core.Result) (core.Result, error) {
	if result.Status != "ok" {
		return result, fmt.Errorf("%s: %s", operation, result.JSON())
	}
	return result, nil
}

// toJSON gives the JSON form of a request or of the state. These types have only strings and arrays of strings.
func toJSON(value any) []byte {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return data
}
