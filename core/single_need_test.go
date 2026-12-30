package core

import "testing"

// Compare the fast path against the existing exact per-outcome calculation
// for a branching single-need graph, including focus and question worth,
// negative worth, a zero base, and met and ruled-out cuts (R-1 to R-4).
func TestSingleNeedWeights(t *testing.T) {
	graphBytes := []byte(`{"vazhi":"graph/2","outcomes":[{"id":"a","worth":"1","focus_worth":"2"},{"id":"b","worth":"-0.5","needs":[{"any_of":["a"]}]},{"id":"c","worth":"1","question_worth":"3","needs":[{"all_of":["b"]}]},{"id":"d","worth":"2","needs":[{"any_of":["a"]}]},{"id":"e","worth":"0.2","needs":[{"all_of":["d"]}]}],"steps":[]}`)
	tableBytes := []byte(`{"vazhi":"table/1","outcomes":[{"id":"a","probability":"0.33"},{"id":"b","probability":"0.5"},{"id":"c","probability":"0.25"},{"id":"d","probability":"0.7"},{"id":"e","probability":"0"}],"steps":[]}`)
	g, refusal := readPair(graphBytes, tableBytes)
	if refusal != nil {
		t.Fatal(refusal)
	}
	answer := "c"
	states := []State{{}, {Met: []string{"b"}}, {RuledOut: []string{"d"}}, {Met: []string{"a"}, RuledOut: []string{"b"}}}
	for _, state := range states {
		turn, refusal := g.checkTurn("request", state, &answer, []string{"a"}, nil, nil)
		if refusal != nil {
			t.Fatal(refusal)
		}
		p := make([]dec, len(g.outcomes))
		for _, i := range g.order {
			p[i] = g.probability(turn, p, i)
		}
		weights := g.singleNeedWeights(turn)
		if weights == nil {
			t.Fatal("single-need graph used fallback")
		}
		closure := g.closure()
		for i, outcome := range g.outcomes {
			if turn.met[i] || turn.ruledOut[i] {
				continue
			}
			want := g.gain(turn, p, closure, i)
			got := one.sub(p[i]).mul(weights[i])
			if got.cmp(want) != 0 {
				t.Errorf("state %+v outcome %s: gain %s, want %s", state, outcome.id, got.round6(), want.round6())
			}
		}
	}
}
