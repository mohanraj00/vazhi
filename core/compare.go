package core

import (
	"slices"
	"strings"
)

// maxScenarios is the limit of the scenarios of a scenario file (K-4).
const maxScenarios = 100

// maxCompareWork is the limit of the work of one compare call (V-13).
const maxCompareWork = 10_000_000

// Comparison is the content of an "ok" result of compare (V-11).
type Comparison struct {
	Class          string // "none", "values" or "structure".
	A, B           Version
	Structure      []Change      // V-4.
	Values         []ValueChange // V-6.
	WarningChanges []WarningChange
	Scenarios      []ScenarioResult
}

// Version gives the digests of the two files of one version (D-6).
type Version struct {
	Graph, Table string
}

// Change is one structure change (V-4). Kind is "outcome" or "step": the member of the ID.
type Change struct {
	Code, Kind, ID string
}

// ValueChange is one value change (V-6). A or B is nil when that version has no value.
type ValueChange struct {
	Code, Kind, ID string
	A, B           *string
}

// WarningChange is a warning that the check of only one version gives (V-7).
type WarningChange struct {
	Version, Code, Outcome string
	Below                  string // Only with the code shared-need-above (C-16).
}

// ScenarioResult is the result of one scenario (V-10). Changes is nil when a version refused the scenario.
type ScenarioResult struct {
	ID      string
	A, B    ScenarioList
	Changes []string
}

// ScenarioList is the result of one version for one scenario (V-8).
type ScenarioList struct {
	Status  string // "ok" or "refused".
	List    []Entry
	Expect  []Expectation // nil when the scenario has no member expect.
	Reason  string        // Only with the status "refused".
	Subject *Subject
}

// Expectation is the result of one expectation (K-3): Result is "passed" or "failed".
type Expectation struct {
	Name, Result string
}

// scenario is one scenario of a scenario file after the checks of K-4.
type scenario struct {
	id                    string
	state                 State
	answer, policy        *string
	focus, unavailable    []string
	expect                bool
	first                 []string // nil when expect has no member first.
	includes, excludes    []string // nil when expect does not have the member.
	hasIncludes, hasFirst bool
	hasExcludes           bool
}

// Compare does the operation compare (V-1, V-2, V-11). scenarios is nil when the call has no scenario file.
func Compare(graphA, tableA, graphB, tableB, scenarios []byte) Result {
	a, refusal := readVersion(graphA, tableA, "a")
	if refusal != nil {
		return *refusal
	}
	b, refusal := readVersion(graphB, tableB, "b")
	if refusal != nil {
		return *refusal
	}
	var list []scenario
	if scenarios != nil {
		if list, refusal = readScenarios(scenarios); refusal != nil {
			return *refusal
		}
	}
	// The work limit of V-13. Each factor has a limit (C-10, K-4), so the product cannot overflow.
	if na, nb := int64(len(a.outcomes)), int64(len(b.outcomes)); int64(len(list))*(na*na+nb*nb) > maxCompareWork {
		return *refuse("scenarios", "work-limit-exceeded")
	}
	c := &Comparison{A: Version{digest(graphA), digest(tableA)}, B: Version{digest(graphB), digest(tableB)}}
	c.Structure, c.Values = structure(a, b), values(a, b)
	c.WarningChanges = warningChanges(a.checkWarnings(), b.checkWarnings())
	c.Scenarios = []ScenarioResult{}
	slices.SortFunc(list, func(x, y scenario) int { return compare(x.id, y.id) })
	for i := range list {
		s := &list[i]
		r := ScenarioResult{ID: s.id, A: a.scenario(s), B: b.scenario(s)}
		if r.A.Status == "ok" && r.B.Status == "ok" {
			r.Changes = listChanges(r.A.List, r.B.List)
		}
		c.Scenarios = append(c.Scenarios, r)
	}
	switch {
	case len(c.Structure) > 0:
		c.Class = "structure"
	case len(c.Values) > 0:
		c.Class = "values"
	default:
		c.Class = "none"
	}
	return Result{Status: "ok", Compare: c}
}

// readVersion does the file checks of C-6 on the files of one version. A refusal names the input of the version
// (V-2), for example table_b.
func readVersion(graphBytes, tableBytes []byte, version string) (*graph, *Result) {
	g, refusal := readPair(graphBytes, tableBytes)
	if refusal != nil {
		named := *refusal
		named.Input += "_" + version
		return nil, &named
	}
	return g, nil
}

// readScenarios does the checks of K-4 on a scenario file.
func readScenarios(data []byte) ([]scenario, *Result) {
	top, refusal := readFile(data, "scenarios", "scenarios/1")
	if refusal != nil {
		return nil, refusal
	}
	// Check 4.
	members, ok := object(top, "vazhi", "scenarios")
	if ok && members["scenarios"].kind != kindArray {
		ok = false
	}
	var list []scenario
	for _, v := range members["scenarios"].items {
		m, shape := object(v, "id", "state", "answer?", "focus?", "unavailable?", "policy?", "expect?")
		s := scenario{id: text(m, "id", &shape), state: stateShape(m["state"], &shape)}
		s.answer, s.policy = optional(m, "answer", &shape), optional(m, "policy", &shape)
		if f, has := m["focus"]; has {
			s.focus = texts(f, &shape)
		}
		if u, has := m["unavailable"]; has {
			s.unavailable = texts(u, &shape)
		}
		if e, has := m["expect"]; has {
			s.expect = true
			em, eok := object(e, "first?", "includes?", "excludes?")
			shape = shape && eok
			if f, has := em["first"]; has {
				s.first, s.hasFirst = texts(f, &shape), true
				shape = shape && len(s.first) <= 1
			}
			if f, has := em["includes"]; has {
				s.includes, s.hasIncludes = texts(f, &shape), true
			}
			if f, has := em["excludes"]; has {
				s.excludes, s.hasExcludes = texts(f, &shape), true
			}
		}
		ok = ok && shape
		list = append(list, s)
	}
	if !ok {
		return nil, refuse("scenarios", "invalid-shape")
	}
	// Check 5. The IDs of the state, answer, focus and unavailable get the checks of V-8 for each version.
	ids := make([]string, 0, len(list))
	for _, s := range list {
		ids = append(ids, s.id)
		if !validID(s.id) || !allValid(s.first) || !allValid(s.includes) || !allValid(s.excludes) {
			return nil, refuse("scenarios", "invalid-id")
		}
	}
	// Checks 6 and 7.
	var twice least
	twice.twice(ids)
	if twice.found {
		return nil, refuseSubject("scenarios", "duplicate-id", "scenario", twice.id)
	}
	if len(list) > maxScenarios {
		return nil, refuse("scenarios", "too-many-items")
	}
	return list, nil
}

// structure gives the structure changes of V-4, in the order of V-12.
func structure(a, b *graph) []Change {
	out := []Change{}
	for _, o := range a.outcomes {
		if at, ok := b.outcome[o.id]; !ok {
			out = append(out, Change{"outcome-removed", "outcome", o.id})
		} else if !slices.Equal(groupKeys(o.groups), groupKeys(b.outcomes[at].groups)) {
			out = append(out, Change{"needs-changed", "outcome", o.id})
		}
	}
	for _, o := range b.outcomes {
		if _, ok := a.outcome[o.id]; !ok {
			out = append(out, Change{"outcome-added", "outcome", o.id})
		}
	}
	for _, s := range a.steps {
		at, ok := b.step[s.id]
		if !ok {
			out = append(out, Change{"step-removed", "step", s.id})
			continue
		}
		t := &b.steps[at]
		if s.meetsID != t.meetsID {
			out = append(out, Change{"meets-changed", "step", s.id})
		}
		if !slices.Equal(sorted(s.requiresIDs), sorted(t.requiresIDs)) {
			out = append(out, Change{"requires-changed", "step", s.id})
		}
		if (s.actor == nil) != (t.actor == nil) || (s.actor != nil && *s.actor != *t.actor) {
			out = append(out, Change{"actor-changed", "step", s.id})
		}
	}
	for _, s := range b.steps {
		if _, ok := a.step[s.id]; !ok {
			out = append(out, Change{"step-added", "step", s.id})
		}
	}
	slices.SortFunc(out, func(x, y Change) int {
		if order := compare(x.Code, y.Code); order != 0 {
			return order
		}
		return compare(x.ID, y.ID)
	})
	return out
}

// groupKeys gives one key for each group: its kind and its set of IDs. The sorted keys compare the groups of an
// outcome as a set with counts (V-5).
func groupKeys(groups []group) []string {
	keys := make([]string, 0, len(groups))
	for _, g := range groups {
		kind := "all_of"
		if g.any {
			kind = "any_of"
		}
		// An ID has no space, so the space separates the parts of a key with no ambiguity (N-4).
		keys = append(keys, kind+" "+strings.Join(sorted(g.ids), " "))
	}
	return sorted(keys)
}

func sorted(ids []string) []string {
	out := slices.Clone(ids)
	slices.Sort(out)
	return out
}

// values gives the value changes of V-6, in the order of V-12.
func values(a, b *graph) []ValueChange {
	out := []ValueChange{}
	add := func(code, kind, id string, x, y *string, dx, dy dec) {
		if (x == nil) != (y == nil) || (x != nil && dx.cmp(dy) != 0) {
			out = append(out, ValueChange{code, kind, id, x, y})
		}
	}
	for _, o := range a.outcomes {
		at, ok := b.outcome[o.id]
		if !ok {
			continue
		}
		p := &b.outcomes[at]
		add("worth", "outcome", o.id, o.worthText, p.worthText, o.worth, p.worth)
		add("question-worth", "outcome", o.id, o.questionText, p.questionText, o.question, p.question)
		add("focus-worth", "outcome", o.id, o.focusText, p.focusText, o.focus, p.focus)
		add("probability", "outcome", o.id, &o.baseText, &p.baseText, o.base, p.base)
	}
	for _, s := range a.steps {
		at, ok := b.step[s.id]
		if !ok {
			continue
		}
		t := &b.steps[at]
		add("cost", "step", s.id, &s.costText, &t.costText, s.cost, t.cost)
		add("success", "step", s.id, &s.successText, &t.successText, s.success, t.success)
	}
	slices.SortFunc(out, func(x, y ValueChange) int {
		if order := compare(x.Code, y.Code); order != 0 {
			return order
		}
		return compare(x.ID, y.ID)
	})
	return out
}

// warningChanges gives the warnings of only one version (V-7). Each list is in the order of X-2, so the result is
// in the order of V-12.
func warningChanges(a, b []Warning) []WarningChange {
	out := []WarningChange{}
	for _, side := range []struct {
		version     string
		this, other []Warning
	}{{"a", a, b}, {"b", b, a}} {
		for _, w := range side.this {
			if !slices.Contains(side.other, w) {
				out = append(out, WarningChange{side.version, w.Code, w.Outcome, w.Below})
			}
		}
	}
	return out
}

// scenario gives the result of this version for one scenario (V-8).
func (g *graph) scenario(s *scenario) ScenarioList {
	t, refusal := g.checkTurn("scenarios", s.state, s.answer, s.focus, s.unavailable, s.policy)
	if refusal != nil {
		return ScenarioList{Status: "refused", Reason: refusal.Reason, Subject: refusal.Subject}
	}
	_, gain := g.values(t)
	list := g.list(t, gain)
	r := ScenarioList{Status: "ok", List: list}
	if !s.expect {
		return r
	}
	steps := make(map[string]bool, len(list))
	for _, e := range list {
		steps[e.Step] = true
	}
	result := func(passed bool) string {
		if passed {
			return "passed"
		}
		return "failed"
	}
	r.Expect = []Expectation{}
	if s.hasFirst {
		passed := len(s.first) == 0 && len(list) == 0 || len(s.first) == 1 && len(list) > 0 && list[0].Step == s.first[0]
		r.Expect = append(r.Expect, Expectation{"first", result(passed)})
	}
	if s.hasIncludes {
		passed := true
		for _, id := range s.includes {
			passed = passed && steps[id]
		}
		r.Expect = append(r.Expect, Expectation{"includes", result(passed)})
	}
	if s.hasExcludes {
		passed := true
		for _, id := range s.excludes {
			passed = passed && !steps[id]
		}
		r.Expect = append(r.Expect, Expectation{"excludes", result(passed)})
	}
	return r
}

// listChanges gives the list changes of V-9 in byte order.
func listChanges(a, b []Entry) []string {
	inA, inB := map[string]bool{}, map[string]bool{}
	for _, e := range a {
		inA[e.Step] = true
	}
	for _, e := range b {
		inB[e.Step] = true
	}
	first := func(list []Entry) string {
		if len(list) == 0 {
			return "" // No step ID is empty (N-4), so this is "no step".
		}
		return list[0].Step
	}
	common := func(list []Entry, other map[string]bool) []Entry {
		out := []Entry{}
		for _, e := range list {
			if other[e.Step] {
				out = append(out, e)
			}
		}
		return out
	}
	commonA, commonB := common(a, inB), common(b, inA)
	out := []string{}
	if len(b) > len(commonB) {
		out = append(out, "entered")
	}
	if first(a) != first(b) {
		out = append(out, "first-changed")
	}
	if len(a) > len(commonA) {
		out = append(out, "left")
	}
	reordered, rescored := false, false
	for i := range commonA {
		reordered = reordered || commonA[i].Step != commonB[i].Step
		rescored = rescored || commonA[i].Score != commonB[i].Score
	}
	if reordered {
		out = append(out, "reordered")
	} else if rescored {
		out = append(out, "rescored")
	}
	return out
}
