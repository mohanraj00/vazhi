package core

import (
	"slices"
	"strings"
)

// Migration is the result of migrate (M-6, M-8). State is nil in the result for a step ID.
type Migration struct {
	State      *State
	Candidates []Candidate
	Removed    []Fact
	Step       string
}

// Fact is one fact of a state: an outcome ID and its set, "met" or "ruled_out".
type Fact struct {
	Outcome, Set string
}

// Candidate is an outcome of graph B that the application can admit, and the facts of graph A that give it (M-6).
type Candidate struct {
	Fact
	From []string
}

// mapEntry is an entry of a change map (M-2, M-3).
type mapEntry struct {
	kind     string
	from, to []string
}

// changeMap has the entry of each outcome ID and of each step ID of graph A that has one.
type changeMap struct {
	outcomes, steps map[string]*mapEntry
}

// Migrate does the operation migrate (M-4 to M-8).
func Migrate(graphA, graphB, mapBytes, request []byte) Result {
	a, b := &graph{}, &graph{}
	for _, in := range []struct {
		g    *graph
		data []byte
		name string
	}{{a, graphA, "graph_a"}, {b, graphB, "graph_b"}} {
		if refusal := in.g.readGraph(in.data); refusal != nil {
			refusal.Input = in.name
			return *refusal
		}
	}
	m, refusal := readMap(mapBytes, a, b, digest(graphA), digest(graphB))
	if refusal != nil {
		return *refusal
	}
	top, refusal := readInput(request, "request")
	if refusal != nil {
		return *refusal
	}
	members, ok := object(top, "state?", "step?")
	ok = ok && len(members) == 1
	id := optional(members, "step", &ok)
	var state State
	if v, has := members["state"]; has {
		state = stateShape(v, &ok)
	}
	if !ok {
		return *refuse("request", "invalid-request")
	}
	if id != nil {
		return m.step(a, *id)
	}
	if _, refusal := a.checkTurn("request", state, nil, nil, nil, nil); refusal != nil {
		return *refusal
	}
	return m.state(state)
}

// counts tells if an entry has the numbers of IDs of its kind. A member to that is not there has the length -1.
func (e *mapEntry) counts(from, to int, step bool) bool {
	switch e.kind {
	case "rename":
		return from == 1 && to == 1
	case "remove":
		return from == 1 && to == -1
	case "split":
		return !step && from == 1 && to >= 2
	case "merge":
		return !step && from >= 2 && to == 1
	case "changed-meaning":
		return !step && from == 1 && to == -1
	}
	return false
}

func readEntries(v value, step bool, ok *bool) []mapEntry {
	if v.kind != kindArray {
		*ok = false
	}
	entries := make([]mapEntry, 0, len(v.items))
	for _, item := range v.items {
		m, shape := object(item, "kind", "from", "to?")
		e := mapEntry{kind: text(m, "kind", &shape), from: texts(m["from"], &shape)}
		to := -1
		if v, has := m["to"]; has {
			e.to = texts(v, &shape)
			to = len(e.to)
		}
		*ok = *ok && shape && e.counts(len(e.from), to, step)
		entries = append(entries, e)
	}
	return entries
}

// readMap does the checks of M-4 on a change map from the graph a to the graph b.
func readMap(data []byte, a, b *graph, digestA, digestB string) (*changeMap, *Result) {
	top, refusal := readFile(data, "map", "change-map/1")
	if refusal != nil {
		return nil, refusal
	}
	members, ok := object(top, "vazhi", "graph_a", "graph_b", "outcomes", "steps")
	mapA, mapB := text(members, "graph_a", &ok), text(members, "graph_b", &ok)
	outcomes, steps := readEntries(members["outcomes"], false, &ok), readEntries(members["steps"], true, &ok)
	if !ok || !validDigest(mapA) || !validDigest(mapB) {
		return nil, refuse("map", "invalid-shape")
	}
	for _, e := range slices.Concat(outcomes, steps) {
		if !allValid(e.from) || !allValid(e.to) {
			return nil, refuse("map", "invalid-id")
		}
	}
	if mapA != digestA || mapB != digestB {
		return nil, refuse("map", "graph-mismatch")
	}
	// The checks 7 to 11 read the outcomes and the steps in the same way.
	kinds := []struct {
		entries  []mapEntry
		from, to map[string]int // The positions of the IDs of graph A and of graph B.
		entry    map[string]*mapEntry
		twice    least
		unknown  least
		declared least
		missing  least
	}{
		{entries: outcomes, from: a.outcome, to: b.outcome, entry: map[string]*mapEntry{}},
		{entries: steps, from: a.step, to: b.step, entry: map[string]*mapEntry{}},
	}
	for i := range kinds {
		k := &kinds[i]
		for j := range k.entries {
			e := &k.entries[j]
			k.twice.twice(e.to)
			for _, id := range e.to {
				if _, has := k.to[id]; !has {
					k.unknown.add(id)
				}
			}
			for _, id := range e.from {
				if k.entry[id] != nil {
					k.twice.add(id)
				}
				k.entry[id] = e
				_, hasA := k.from[id]
				_, hasB := k.to[id]
				if !hasA || (e.kind == "changed-meaning" && !hasB) {
					k.unknown.add(id)
				}
				if e.kind != "changed-meaning" && hasB {
					k.declared.add(id)
				}
			}
		}
		for id := range k.from {
			if _, has := k.to[id]; !has && k.entry[id] == nil {
				k.missing.add(id)
			}
		}
	}
	o, s := &kinds[0], &kinds[1]
	if refusal := subject("map", "duplicate-id", o.twice, s.twice); refusal != nil {
		return nil, refusal
	}
	if o.unknown.found {
		return nil, refuseSubject("map", "unknown-outcome", "outcome", o.unknown.id)
	}
	if s.unknown.found {
		return nil, refuseSubject("map", "unknown-step", "step", s.unknown.id)
	}
	if refusal := subject("map", "still-declared", o.declared, s.declared); refusal != nil {
		return nil, refusal
	}
	if refusal := subject("map", "missing-entry", o.missing, s.missing); refusal != nil {
		return nil, refusal
	}
	return &changeMap{o.entry, s.entry}, nil
}

// step does M-8: it gives the step ID of graph B for a step ID of graph A.
func (m *changeMap) step(a *graph, id string) Result {
	if !validID(id) {
		return *refuse("request", "invalid-id")
	}
	if _, has := a.step[id]; !has {
		return *refuseSubject("request", "unknown-step", "step", id)
	}
	if e := m.steps[id]; e != nil {
		if e.kind == "remove" {
			return *refuseSubject("request", "removed-step", "step", id)
		}
		id = e.to[0]
	}
	return Result{Status: "ok", Migration: &Migration{Step: id}}
}

// state does M-6 on a state that is valid for graph A.
func (m *changeMap) state(state State) Result {
	moved := map[Fact]bool{}
	candidates := map[Fact][]string{}
	out := &Migration{State: &State{}, Candidates: []Candidate{}, Removed: []Fact{}}
	for set, ids := range map[string][]string{"met": state.Met, "ruled_out": state.RuledOut} {
		for _, id := range ids {
			e := m.outcomes[id]
			switch {
			case e == nil:
				moved[Fact{id, set}] = true
			case e.kind == "rename":
				moved[Fact{e.to[0], set}] = true
			case e.kind == "remove":
				out.Removed = append(out.Removed, Fact{id, set})
			case e.kind == "changed-meaning":
				candidates[Fact{id, set}] = append(candidates[Fact{id, set}], id)
			default:
				for _, to := range e.to {
					candidates[Fact{to, set}] = append(candidates[Fact{to, set}], id)
				}
			}
		}
	}
	var conflict least
	for fact := range moved {
		if fact.Set == "met" {
			out.State.Met = append(out.State.Met, fact.Outcome)
			if moved[Fact{fact.Outcome, "ruled_out"}] {
				conflict.add(fact.Outcome)
			}
		} else {
			out.State.RuledOut = append(out.State.RuledOut, fact.Outcome)
		}
	}
	if conflict.found {
		return *refuseSubject("request", "state-conflict", "outcome", conflict.id)
	}
	for fact, from := range candidates {
		out.Candidates = append(out.Candidates, Candidate{fact, sorted(from)})
	}
	slices.Sort(out.State.Met)
	slices.Sort(out.State.RuledOut)
	slices.SortFunc(out.Candidates, func(a, b Candidate) int { return compareFacts(a.Fact, b.Fact) })
	slices.SortFunc(out.Removed, compareFacts)
	return Result{Status: "ok", Migration: out}
}

// compareFacts gives the order of M-6. The set met comes before the set ruled_out in byte order.
func compareFacts(a, b Fact) int {
	if c := strings.Compare(a.Outcome, b.Outcome); c != 0 {
		return c
	}
	return strings.Compare(a.Set, b.Set)
}
