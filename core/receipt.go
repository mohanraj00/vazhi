package core

// receipt is a receipt after its shape check. The pointers keep the difference between a member that is not
// there and a member with an empty string.
type receipt struct {
	marker, rule, graph, table, policy string
	state                              State
	answer                             *string
	focus                              []string // nil with the marker receipt/1 (D-10).
	unavailable                        []string
	list                               []listed
	suggested                          []string // nil in a pending receipt (D-3).
}

type listed struct {
	step, meets, score string
	actor              *string
}

// validDigest does the digest form of D-9: the string "sha256:" and 64 lowercase hex digits.
func validDigest(s string) bool {
	if len(s) != 71 || s[:7] != "sha256:" {
		return false
	}
	for _, c := range []byte(s[7:]) {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// validScore does the score form of D-9: -?(0|[1-9][0-9]*)\.[0-9]{6}, and not -0.000000.
func validScore(s string) bool {
	digits := s
	if len(s) > 0 && s[0] == '-' {
		digits = s[1:]
	}
	whole := len(digits) - 7
	if whole < 1 || digits[whole] != '.' || (whole > 1 && digits[0] == '0') || s == "-0.000000" {
		return false
	}
	for i := 0; i < len(digits); i++ {
		if i != whole && (digits[i] < '0' || digits[i] > '9') {
			return false
		}
	}
	return true
}

// readReceipt does the checks 2 and 3 of Y-2 on the value of a receipt.
func readReceipt(top value) (*receipt, *Result) {
	marker, has := top.get("vazhi")
	if !has || marker.kind != kindString || rules[marker.str] == "" {
		return nil, refuse("receipt", "unknown-format")
	}
	names := []string{"vazhi", "rule", "graph", "table", "state", "answer?", "unavailable", "policy", "list", "suggested?"}
	if marker.str != "receipt/1" {
		names = append(names, "focus")
	}
	members, ok := object(top, names...)
	c := &receipt{marker: marker.str, rule: text(members, "rule", &ok), graph: text(members, "graph", &ok), table: text(members, "table", &ok),
		policy: text(members, "policy", &ok), state: stateShape(members["state"], &ok),
		answer: optional(members, "answer", &ok), unavailable: texts(members["unavailable"], &ok)}
	if v, has := members["focus"]; has {
		c.focus = texts(v, &ok)
	}
	list := members["list"]
	ok = ok && list.kind == kindArray && validDigest(c.graph) && validDigest(c.table)
	for _, item := range list.items {
		m, shape := object(item, "step", "meets", "score", "actor?")
		entry := listed{text(m, "step", &shape), text(m, "meets", &shape), text(m, "score", &shape), optional(m, "actor", &shape)}
		ok = ok && shape && validScore(entry.score)
		c.list = append(c.list, entry)
	}
	if v, has := members["suggested"]; has {
		// D-3: an array with one step ID, or an empty array for "no step".
		c.suggested = texts(v, &ok)
		ok = ok && len(c.suggested) <= 1
	}
	if !ok {
		return nil, refuse("receipt", "invalid-receipt")
	}
	return c, nil
}

// replay does the checks 4 to 8 of Y-2. It gives the receipt with the list that vazhi calculated.
func (g *graph) replay(c *receipt, graphBytes, tableBytes []byte) (*Receipt, *Result) {
	if c.rule != rules[c.marker] {
		return nil, refuse("receipt", "unknown-rule")
	}
	if c.graph != digest(graphBytes) {
		return nil, refuse("receipt", "graph-mismatch")
	}
	if c.table != digest(tableBytes) {
		return nil, refuse("receipt", "table-mismatch")
	}
	t, refusal := g.checkTurn("receipt", c.state, c.answer, c.focus, c.unavailable, &c.policy)
	if refusal != nil {
		return nil, refusal
	}
	// Y-4: the two lists have the same entries in the same order. No separate check reads the IDs of the list.
	_, gain := g.values(t)
	list := g.list(t, gain)
	equal := len(list) == len(c.list)
	for i := 0; equal && i < len(list); i++ {
		a, b := list[i], c.list[i]
		equal = a.Step == b.step && a.Meets == b.meets && a.Score == b.score && (a.Actor != "") == (b.actor != nil) &&
			(b.actor == nil || a.Actor == *b.actor)
	}
	if !equal {
		return nil, refuse("receipt", "list-mismatch")
	}
	out := &Receipt{Rule: c.rule, Graph: c.graph, Table: c.table, State: c.state, Focus: c.focus,
		Unavailable: c.unavailable, Policy: c.policy, List: list, Suggested: c.suggested}
	if c.answer != nil {
		out.Answer = *c.answer
	}
	return out, nil
}

// suggestion does the suggestion rule of U-10 for a suggestion with 0 or 1 step ID.
func (g *graph) suggestion(input string, suggested []string, c *Receipt) *Result {
	if len(suggested) == 0 {
		if len(c.List) > 0 {
			return refuse(input, "step-expected")
		}
		return nil
	}
	id := suggested[0]
	if !validID(id) {
		return refuse(input, "invalid-id")
	}
	if _, ok := g.step[id]; !ok {
		return refuseSubject(input, "unknown-step", "step", id)
	}
	for at, entry := range c.List {
		if entry.Step == id {
			// U-11: the policy "best" accepts only the first step of the list.
			if at > 0 && c.Policy == "best" {
				return refuseSubject(input, "not-best", "step", id)
			}
			return nil
		}
	}
	return refuseSubject(input, "not-in-list", "step", id)
}

// Suggest does the operation suggest (U-12, U-13): a replay of the pending receipt of the request, then
// the check of the suggestion. The result has the completed receipt.
func Suggest(graph, table, request []byte) Result {
	g, refusal := readPair(graph, table)
	if refusal != nil {
		return *refusal
	}
	top, refusal := readInput(request, "request")
	if refusal != nil {
		return *refusal
	}
	members, ok := object(top, "receipt", "suggested")
	suggested := texts(members["suggested"], &ok)
	if !ok || members["receipt"].kind != kindObject || len(suggested) > 1 {
		return *refuse("request", "invalid-request")
	}
	c, refusal := readReceipt(members["receipt"])
	if refusal != nil {
		return *refusal
	}
	if c.suggested != nil {
		return *refuse("receipt", "receipt-complete")
	}
	completed, refusal := g.replay(c, graph, table)
	if refusal != nil {
		return *refusal
	}
	if refusal := g.suggestion("request", suggested, completed); refusal != nil {
		return *refusal
	}
	completed.Suggested = suggested
	result := g.ok()
	result.Receipt = completed
	return result
}

// Replay does the operation replay (Y-1 to Y-3) on a pending receipt or a completed receipt.
func Replay(graph, table, receipt []byte) Result {
	g, refusal := readPair(graph, table)
	if refusal != nil {
		return *refusal
	}
	top, refusal := readInput(receipt, "receipt")
	if refusal != nil {
		return *refusal
	}
	c, refusal := readReceipt(top)
	if refusal != nil {
		return *refusal
	}
	checked, refusal := g.replay(c, graph, table)
	if refusal != nil {
		return *refusal
	}
	if c.suggested != nil {
		if refusal := g.suggestion("receipt", c.suggested, checked); refusal != nil {
			return *refusal
		}
	}
	return g.ok()
}
