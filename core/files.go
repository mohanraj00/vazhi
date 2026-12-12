package core

import (
	"slices"
	"strings"
)

const (
	maxItems    = 1024 // C-10: the outcomes and the steps of a file.
	maxNeeds    = 4096 // C-10: the need entries of a graph.
	maxUnfolded = 1000 // C-10: the unfolded size of an outcome.
)

type outcome struct {
	id           string
	worthText    *string // nil for a derived outcome (G-3).
	questionText *string // nil for an outcome with no question worth.
	focusText    *string // nil for an outcome with no focus worth (G-14).
	worth        dec
	question     dec
	focus        dec
	groups       []group
	base         dec // The base probability (T-2).
	baseText     string
	stepped      bool // One step or more meets the outcome.
	path         bool // The outcome has a path to a direct outcome (G-10).
}

type group struct {
	any   bool
	ids   []string
	needs []int // The positions of the IDs in graph.outcomes.
}

type step struct {
	id, meetsID, costText string
	actor                 *string
	requiresIDs           []string
	meets                 int
	requires              []int
	cost, success         dec
	successText           string
}

// graph is the pair of a graph file and its table file after the file checks (C-6).
type graph struct {
	outcomes []outcome
	steps    []step
	outcome  map[string]int // The position of each outcome ID.
	step     map[string]int // The position of each step ID.
	order    []int          // The outcomes, each one after its needs.
}

// least keeps the smallest ID in byte order that fails a check (C-8).
type least struct {
	id    string
	found bool
}

func (l *least) add(id string) {
	if !l.found || id < l.id {
		l.id, l.found = id, true
	}
}

// twice adds each ID that is two times in the list.
func (l *least) twice(ids []string) {
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if seen[id] {
			l.add(id)
		}
		seen[id] = true
	}
}

// subject gives the refusal for a check that reads outcome IDs and step IDs. An outcome comes first (C-8).
func subject(input, reason string, outcomes, steps least) *Result {
	if outcomes.found {
		return refuseSubject(input, reason, "outcome", outcomes.id)
	}
	if steps.found {
		return refuseSubject(input, reason, "step", steps.id)
	}
	return nil
}

// readFile does the checks 1 to 3 of C-9.
func readFile(data []byte, input string, markers ...string) (value, *Result) {
	if len(data) > maxBytes {
		return value{}, refuse(input, "file-too-large")
	}
	top, err := readJSON(data)
	if err != nil {
		return value{}, refuse(input, "invalid-json")
	}
	if m, ok := top.get("vazhi"); !ok || m.kind != kindString || !slices.Contains(markers, m.str) {
		return value{}, refuse(input, "unknown-format")
	}
	return top, nil
}

// object gives the members of an object. It fails for a value that is not an object, for a name that is not in
// the list and for a missing name. A name with "?" at its end is optional.
func object(v value, names ...string) (map[string]value, bool) {
	if v.kind != kindObject {
		return nil, false
	}
	members := make(map[string]value, len(v.members))
	for _, m := range v.members {
		members[m.name] = m.value
	}
	known := 0
	for _, name := range names {
		if _, ok := members[strings.TrimSuffix(name, "?")]; ok {
			known++
		} else if !strings.HasSuffix(name, "?") {
			return nil, false
		}
	}
	return members, known == len(members)
}

// text gives a member that must be a string. It clears ok for a different type and for a missing member.
func text(members map[string]value, name string, ok *bool) string {
	v := members[name]
	if v.kind != kindString {
		*ok = false
	}
	return v.str
}

// optional gives a member that must be a string when the object has it.
func optional(members map[string]value, name string, ok *bool) *string {
	v, has := members[name]
	if !has {
		return nil
	}
	if v.kind != kindString {
		*ok = false
	}
	return &v.str
}

// texts gives a value that must be an array of strings.
func texts(v value, ok *bool) []string {
	if v.kind != kindArray {
		*ok = false
	}
	out := make([]string, 0, len(v.items))
	for _, item := range v.items {
		if item.kind != kindString {
			*ok = false
		}
		out = append(out, item.str)
	}
	return out
}

// decimal reads a decimal of N-2 and checks its range (N-3): the value is not smaller than low, and it is
// 1 maximum when unit is set.
func decimal(s string, low *dec, unit bool) (dec, bool) {
	d, ok := parseDec(s)
	if !ok || (low != nil && d.cmp(*low) < 0) || (unit && d.cmp(one) > 0) {
		return dec{}, false
	}
	return d, true
}

// readPair does the file checks of C-6 on the graph bytes, then on the table bytes.
func readPair(graphBytes, tableBytes []byte) (*graph, *Result) {
	g := &graph{}
	if refusal := g.readGraph(graphBytes); refusal != nil {
		return nil, refusal
	}
	if refusal := g.readTable(tableBytes); refusal != nil {
		return nil, refusal
	}
	return g, nil
}

// graphShape does check 4 of C-9 on a graph file.
func (g *graph) graphShape(top value) bool {
	members, ok := object(top, "vazhi", "outcomes", "steps")
	if !ok || members["outcomes"].kind != kindArray || members["steps"].kind != kindArray {
		return false
	}
	names := []string{"id", "worth?", "question_worth?", "needs?"}
	if members["vazhi"].str == "graph/2" {
		names = append(names, "focus_worth?") // G-2: an unknown member in graph/1.
	}
	for _, v := range members["outcomes"].items {
		m, ok := object(v, names...)
		o := outcome{id: text(m, "id", &ok)}
		o.worthText, o.questionText = optional(m, "worth", &ok), optional(m, "question_worth", &ok)
		o.focusText = optional(m, "focus_worth", &ok)
		needs, has := m["needs"]
		ok = ok && (!has || needs.kind == kindArray)
		for _, item := range needs.items {
			// G-4: a group has exactly one member, all_of or any_of, with 1 or more IDs.
			if item.kind != kindObject || len(item.members) != 1 {
				return false
			}
			only := item.members[0]
			ids := texts(only.value, &ok)
			ok = ok && (only.name == "all_of" || only.name == "any_of") && len(ids) > 0
			o.groups = append(o.groups, group{any: only.name == "any_of", ids: ids})
		}
		if !ok {
			return false
		}
		g.outcomes = append(g.outcomes, o)
	}
	for _, v := range members["steps"].items {
		m, ok := object(v, "id", "meets", "cost", "requires?", "actor?")
		s := step{id: text(m, "id", &ok), meetsID: text(m, "meets", &ok), costText: text(m, "cost", &ok)}
		s.actor = optional(m, "actor", &ok)
		if requires, has := m["requires"]; has {
			s.requiresIDs = texts(requires, &ok)
		}
		if !ok {
			return false
		}
		g.steps = append(g.steps, s)
	}
	return true
}

// readGraph does the checks 1 to 12 and 15 of C-9. Each check reads the full file before the next check starts (C-7).
func (g *graph) readGraph(data []byte) *Result {
	top, refusal := readFile(data, "graph", "graph/1", "graph/2")
	if refusal != nil {
		return refusal
	}
	if !g.graphShape(top) {
		return refuse("graph", "invalid-shape")
	}
	// Check 5.
	valid, entries := true, 0
	for _, o := range g.outcomes {
		valid = valid && validID(o.id)
		for _, group := range o.groups {
			entries += len(group.ids)
			for _, id := range group.ids {
				valid = valid && validID(id)
			}
		}
	}
	for _, s := range g.steps {
		valid = valid && validID(s.id) && validID(s.meetsID) && (s.actor == nil || validID(*s.actor))
		for _, id := range s.requiresIDs {
			valid = valid && validID(id)
		}
	}
	if !valid {
		return refuse("graph", "invalid-id")
	}
	// Check 6. A question worth and a focus worth are larger than 0, and a cost is 0 or larger (N-3).
	smallest := dec{pow10(0), 6}
	for i := range g.outcomes {
		o, ok := &g.outcomes[i], true
		if o.worthText != nil {
			o.worth, ok = decimal(*o.worthText, nil, false)
		}
		if ok && o.questionText != nil {
			o.question, ok = decimal(*o.questionText, &smallest, false)
		}
		if ok && o.focusText != nil {
			o.focus, ok = decimal(*o.focusText, &smallest, false)
		}
		valid = valid && ok
	}
	for i := range g.steps {
		var ok bool
		g.steps[i].cost, ok = decimal(g.steps[i].costText, &zero, false)
		valid = valid && ok
	}
	if !valid {
		return refuse("graph", "invalid-number")
	}
	// Check 7. The ID of a group and of a requires array is an outcome ID.
	var outcomes, steps least
	ids := make([]string, 0, len(g.outcomes))
	for _, o := range g.outcomes {
		ids = append(ids, o.id)
		for _, group := range o.groups {
			outcomes.twice(group.ids)
		}
	}
	outcomes.twice(ids)
	ids = make([]string, 0, len(g.steps))
	for _, s := range g.steps {
		ids = append(ids, s.id)
		outcomes.twice(s.requiresIDs)
	}
	steps.twice(ids)
	if refusal := subject("graph", "duplicate-id", outcomes, steps); refusal != nil {
		return refusal
	}
	// Check 8.
	if len(g.outcomes) > maxItems || len(g.steps) > maxItems || entries > maxNeeds {
		return refuse("graph", "too-many-items")
	}
	// Check 9.
	g.outcome, g.step = make(map[string]int, len(g.outcomes)), make(map[string]int, len(g.steps))
	for i, o := range g.outcomes {
		g.outcome[o.id] = i
	}
	var unknown least
	position := func(ids []string) []int {
		out := make([]int, 0, len(ids))
		for _, id := range ids {
			at, ok := g.outcome[id]
			if !ok {
				unknown.add(id)
			}
			out = append(out, at)
		}
		return out
	}
	for i := range g.outcomes {
		for j := range g.outcomes[i].groups {
			group := &g.outcomes[i].groups[j]
			group.needs = position(group.ids)
		}
	}
	for i := range g.steps {
		s := &g.steps[i]
		g.step[s.id] = i
		s.meets, s.requires = position([]string{s.meetsID})[0], position(s.requiresIDs)
	}
	if unknown.found {
		return refuseSubject("graph", "unknown-outcome", "outcome", unknown.id)
	}
	for _, s := range g.steps {
		g.outcomes[s.meets].stepped = true
	}
	return g.checkNeeds()
}

// checkNeeds does the checks 10 to 12 of C-9 on the need relation.
func (g *graph) checkNeeds() *Result {
	// Check 10. The order takes an outcome after each of its needs. An outcome on a cycle never gets into it.
	parents, open := make([][]int, len(g.outcomes)), make([]int, len(g.outcomes))
	for i, o := range g.outcomes {
		for _, group := range o.groups {
			for _, need := range group.needs {
				parents[need] = append(parents[need], i)
				open[i]++
			}
		}
	}
	for i := range g.outcomes {
		if open[i] == 0 {
			g.order = append(g.order, i)
		}
	}
	for next := 0; next < len(g.order); next++ {
		for _, parent := range parents[g.order[next]] {
			if open[parent]--; open[parent] == 0 {
				g.order = append(g.order, parent)
			}
		}
	}
	if len(g.order) < len(g.outcomes) {
		var cycle least
		for i, o := range g.outcomes {
			if open[i] > 0 && g.needsItself(i) {
				cycle.add(o.id)
			}
		}
		return refuseSubject("graph", "cycle", "outcome", cycle.id)
	}
	// Check 11. The count stops at 1001 (C-11).
	var large least
	size := make([]int, len(g.outcomes))
	for _, i := range g.order {
		size[i] = 1
		for _, group := range g.outcomes[i].groups {
			for _, need := range group.needs {
				size[i] = min(size[i]+size[need], maxUnfolded+1)
			}
		}
		if size[i] > maxUnfolded {
			large.add(g.outcomes[i].id)
		}
	}
	if large.found {
		return refuseSubject("graph", "unfolded-size-exceeded", "outcome", large.id)
	}
	// The checks 12 and 15. The reverse order takes an outcome before its needs, so its own path is complete (G-10).
	var noPath, noFocusPath least
	for at := len(g.order) - 1; at >= 0; at-- {
		o := &g.outcomes[g.order[at]]
		if o.worthText == nil && o.questionText != nil && !o.path {
			noPath.add(o.id)
		}
		if o.worthText == nil && o.focusText != nil && !o.path {
			noFocusPath.add(o.id)
		}
		for _, group := range o.groups {
			for _, need := range group.needs {
				g.outcomes[need].path = g.outcomes[need].path || o.worthText != nil || o.path
			}
		}
	}
	if noPath.found {
		return refuseSubject("graph", "question-worth-no-path", "outcome", noPath.id)
	}
	if noFocusPath.found {
		return refuseSubject("graph", "focus-worth-no-path", "outcome", noFocusPath.id)
	}
	return nil
}

// needsItself tells if the outcome is a need of itself, directly or through other outcomes (G-5).
func (g *graph) needsItself(start int) bool {
	seen, stack := make([]bool, len(g.outcomes)), []int{start}
	for len(stack) > 0 {
		at := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, group := range g.outcomes[at].groups {
			for _, need := range group.needs {
				if need == start {
					return true
				}
				if !seen[need] {
					seen[need] = true
					stack = append(stack, need)
				}
			}
		}
	}
	return false
}

// readTable does the checks 1 to 8, 13 and 14 of C-9 on the table file of the graph.
func (g *graph) readTable(data []byte) *Result {
	top, refusal := readFile(data, "table", "table/1")
	if refusal != nil {
		return refusal
	}
	// Check 4. Each entry has an ID and one decimal (T-2, T-3).
	members, ok := object(top, "vazhi", "outcomes", "steps")
	if !ok {
		return refuse("table", "invalid-shape")
	}
	type entry struct{ id, number string }
	read := func(v value, number string) (entries []entry, ids []string) {
		if v.kind != kindArray {
			ok = false
		}
		for _, item := range v.items {
			m, shape := object(item, "id", number)
			entries = append(entries, entry{text(m, "id", &shape), text(m, number, &shape)})
			ids = append(ids, entries[len(entries)-1].id)
			ok = ok && shape
		}
		return entries, ids
	}
	outcomes, outcomeIDs := read(members["outcomes"], "probability")
	steps, stepIDs := read(members["steps"], "success")
	if !ok {
		return refuse("table", "invalid-shape")
	}
	// Checks 5 and 6. A probability is from 0 to 1 (N-3).
	values := make([]dec, 0, len(outcomes)+len(steps))
	valid, numbers := true, true
	for _, e := range append(outcomes[:len(outcomes):len(outcomes)], steps...) {
		d, ok := decimal(e.number, &zero, true)
		valid, numbers, values = valid && validID(e.id), numbers && ok, append(values, d)
	}
	if !valid {
		return refuse("table", "invalid-id")
	}
	if !numbers {
		return refuse("table", "invalid-number")
	}
	// Checks 7 and 8.
	var twiceOutcome, twiceStep least
	twiceOutcome.twice(outcomeIDs)
	twiceStep.twice(stepIDs)
	if refusal := subject("table", "duplicate-id", twiceOutcome, twiceStep); refusal != nil {
		return refusal
	}
	if len(outcomes) > maxItems || len(steps) > maxItems {
		return refuse("table", "too-many-items")
	}
	// Check 13.
	var unknownOutcome, unknownStep least
	hasOutcome, hasStep := make([]bool, len(g.outcomes)), make([]bool, len(g.steps))
	for i, e := range outcomes {
		if at, ok := g.outcome[e.id]; ok {
			g.outcomes[at].base, g.outcomes[at].baseText, hasOutcome[at] = values[i], e.number, true
		} else {
			unknownOutcome.add(e.id)
		}
	}
	for i, e := range steps {
		if at, ok := g.step[e.id]; ok {
			g.steps[at].success, g.steps[at].successText, hasStep[at] = values[len(outcomes)+i], e.number, true
		} else {
			unknownStep.add(e.id)
		}
	}
	if refusal := subject("table", "unknown-table-id", unknownOutcome, unknownStep); refusal != nil {
		return refusal
	}
	// Check 14. No default replaces a probability that the table does not give (T-5).
	var missingOutcome, missingStep least
	for i, o := range g.outcomes {
		if !hasOutcome[i] {
			missingOutcome.add(o.id)
		}
	}
	for i, s := range g.steps {
		if !hasStep[i] {
			missingStep.add(s.id)
		}
	}
	return subject("table", "missing-probability", missingOutcome, missingStep)
}
