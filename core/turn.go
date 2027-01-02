package core

import "slices"

// turn is the checked input of one calculation: the state, the answer outcome, the focus outcomes,
// the unavailable steps and the suggestion policy.
type turn struct {
	state       State
	met         []bool // For each position in graph.outcomes.
	ruledOut    []bool
	answer      int    // The position of the answer outcome, or -1.
	focus       []bool // For each position in graph.outcomes (U-15).
	unavailable []bool // For each position in graph.steps.
	policy      string
}

// readInput does the checks 1 and 2 of C-13 on a request, and check 1 of Y-2 on a receipt.
func readInput(data []byte, input string) (value, *Result) {
	if len(data) > maxBytes {
		return value{}, refuse(input, "file-too-large")
	}
	top, err := readJSON(data)
	if err != nil {
		return value{}, refuse(input, "invalid-json")
	}
	return top, nil
}

// stateShape does check 1 of S-3.
func stateShape(v value, ok *bool) State {
	members, shape := object(v, "met", "ruled_out")
	*ok = *ok && shape
	return State{texts(members["met"], ok), texts(members["ruled_out"], ok)}
}

func allValid(ids []string) bool {
	for _, id := range ids {
		if !validID(id) {
			return false
		}
	}
	return true
}

// checkTurn does the checks 2 to 5 of S-3, then the checks of U-6, U-15, U-7 and U-8. answer, focus, unavailable
// and policy are nil when the input does not have the member.
func (g *graph) checkTurn(input string, state State, answer *string, focus, unavailable []string, policy *string) (*turn, *Result) {
	t := &turn{state: state, answer: -1, policy: "best"}
	t.met, t.ruledOut = make([]bool, len(g.outcomes)), make([]bool, len(g.outcomes))
	t.focus, t.unavailable = make([]bool, len(g.outcomes)), make([]bool, len(g.steps))
	if !allValid(state.Met) || !allValid(state.RuledOut) {
		return nil, refuse(input, "invalid-id")
	}
	var twice, unknown, conflict least
	twice.twice(state.Met)
	twice.twice(state.RuledOut)
	if twice.found {
		return nil, refuseSubject(input, "duplicate-id", "outcome", twice.id)
	}
	for at, set := range [][]string{state.Met, state.RuledOut} {
		for _, id := range set {
			i, ok := g.outcome[id]
			switch {
			case !ok:
				unknown.add(id)
			case at == 0:
				t.met[i] = true
			default:
				t.ruledOut[i] = true
				if t.met[i] {
					conflict.add(id)
				}
			}
		}
	}
	if unknown.found {
		return nil, refuseSubject(input, "unknown-outcome", "outcome", unknown.id)
	}
	if conflict.found {
		return nil, refuseSubject(input, "state-conflict", "outcome", conflict.id)
	}
	if answer != nil {
		if !validID(*answer) {
			return nil, refuse(input, "invalid-id")
		}
		at, ok := g.outcome[*answer]
		if !ok {
			return nil, refuseSubject(input, "unknown-outcome", "outcome", *answer)
		}
		if g.outcomes[at].questionText == nil {
			return nil, refuseSubject(input, "not-an-answer-outcome", "outcome", *answer)
		}
		t.answer = at
	}
	if !allValid(focus) {
		return nil, refuse(input, "invalid-id")
	}
	var noWorth least
	twice, unknown = least{}, least{}
	twice.twice(focus)
	if twice.found {
		return nil, refuseSubject(input, "duplicate-id", "outcome", twice.id)
	}
	for _, id := range focus {
		at, ok := g.outcome[id]
		switch {
		case !ok:
			unknown.add(id)
		case g.outcomes[at].focusText == nil:
			noWorth.add(id)
		default:
			t.focus[at] = true
		}
	}
	if unknown.found {
		return nil, refuseSubject(input, "unknown-outcome", "outcome", unknown.id)
	}
	if noWorth.found {
		return nil, refuseSubject(input, "not-a-focus-outcome", "outcome", noWorth.id)
	}
	if !allValid(unavailable) {
		return nil, refuse(input, "invalid-id")
	}
	twice, unknown = least{}, least{}
	twice.twice(unavailable)
	if twice.found {
		return nil, refuseSubject(input, "duplicate-id", "step", twice.id)
	}
	for _, id := range unavailable {
		if at, ok := g.step[id]; ok {
			t.unavailable[at] = true
		} else {
			unknown.add(id)
		}
	}
	if unknown.found {
		return nil, refuseSubject(input, "unknown-step", "step", unknown.id)
	}
	if policy != nil {
		if *policy != "best" && *policy != "listed" {
			return nil, refuse(input, "unknown-policy")
		}
		t.policy = *policy
	}
	return t, nil
}

// possible tells if a step is possible in the state (R-3).
func (g *graph) possible(t *turn, s *step) bool {
	for _, need := range s.requires {
		if !t.met[need] {
			return false
		}
	}
	return !t.met[s.meets] && !t.ruledOut[s.meets]
}

// Act does the operation act (U-3): it checks that the step of the request is possible in the state.
func Act(graph, table, request []byte) Result {
	g, refusal := readPair(graph, table)
	if refusal != nil {
		return *refusal
	}
	top, refusal := readInput(request, "request")
	if refusal != nil {
		return *refusal
	}
	members, ok := object(top, "state", "step")
	state, id := stateShape(members["state"], &ok), text(members, "step", &ok)
	if !ok {
		return *refuse("request", "invalid-request")
	}
	t, refusal := g.checkTurn("request", state, nil, nil, nil, nil)
	if refusal != nil {
		return *refusal
	}
	if !validID(id) {
		return *refuse("request", "invalid-id")
	}
	at, ok := g.step[id]
	if !ok {
		return *refuseSubject("request", "unknown-step", "step", id)
	}
	// U-4: no gain, no score and no unavailable step is a part of this check.
	if !g.possible(t, &g.steps[at]) {
		return *refuseSubject("request", "step-not-possible", "step", id)
	}
	return g.ok()
}

// Rank does the operation rank (R-10, R-11): it calculates the list, the summary and the pending receipt.
func Rank(graph, table, request []byte) Result {
	result, _ := rank(graph, table, request)
	return result
}

// ranking has the values of one calculation of a list.
type ranking struct {
	graph       *graph
	turn        *turn
	probability []dec
	gain        func(i int) dec // R-4, only for an outcome that is not met and not ruled out.
}

// rank gives the result of Rank and, only for the status "ok", the values of its calculation.
func rank(graph, table, request []byte) (Result, *ranking) {
	g, refusal := readPair(graph, table)
	if refusal != nil {
		return *refusal, nil
	}
	top, refusal := readInput(request, "request")
	if refusal != nil {
		return *refusal, nil
	}
	members, ok := object(top, "state", "answer?", "focus?", "unavailable?", "policy?")
	state := stateShape(members["state"], &ok)
	answer, policy := optional(members, "answer", &ok), optional(members, "policy", &ok)
	focus, unavailable := []string{}, []string{}
	if v, has := members["focus"]; has {
		focus = texts(v, &ok)
	}
	if v, has := members["unavailable"]; has {
		unavailable = texts(v, &ok)
	}
	if !ok {
		return *refuse("request", "invalid-request"), nil
	}
	t, refusal := g.checkTurn("request", state, answer, focus, unavailable, policy)
	if refusal != nil {
		return *refusal, nil
	}
	// D-5: the receipt has the sets of the request in byte order.
	slices.Sort(focus)
	slices.Sort(state.Met)
	slices.Sort(state.RuledOut)
	slices.Sort(unavailable)
	probability, gain := g.values(t)
	list := g.list(t, gain)
	result := g.ok()
	result.List = list
	result.Summary = &Summary{Met: state.Met, RuledOut: state.RuledOut, Direct: []Probability{}}
	for i, o := range g.outcomes {
		if o.worthText != nil {
			result.Summary.Direct = append(result.Summary.Direct, Probability{o.id, probability[i].round6()})
		}
	}
	slices.SortFunc(result.Summary.Direct, func(a, b Probability) int { return compare(a.Outcome, b.Outcome) })
	result.Receipt = &Receipt{Rule: rules[receiptMarker], Graph: digest(graph), Table: digest(table),
		State: state, Focus: focus, Unavailable: unavailable, Policy: t.policy, List: list}
	if answer != nil {
		result.Receipt.Answer = *answer
	}
	return result, &ranking{g, t, probability, gain}
}
