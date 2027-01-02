package core

import "slices"

// Check does the operation check (C-5): the file checks of C-6 on the graph bytes and the table bytes.
func Check(graph, table []byte) Result {
	g, refusal := readPair(graph, table)
	if refusal != nil {
		return *refusal
	}
	return g.checkOK()
}

// checkOK gives the result "ok" of check and of check-notes, with each warning of C-12 (L-8).
func (g *graph) checkOK() Result {
	return Result{Status: "ok", Warnings: g.checkWarnings()}
}

// ok gives the result "ok" of each other operation, with the warnings of C-12 that are not only for check and check-notes.
func (g *graph) ok() Result {
	return Result{Status: "ok", Warnings: g.warnings()}
}

// warnings gives the warnings of C-12 that each operation gives.
func (g *graph) warnings() []Warning {
	return sortWarnings(g.commonWarnings(g.closure()))
}

// checkWarnings gives the warnings of check and of check-notes: each row of C-12, with no-start (C-14), required-not-need
// (C-15) and shared-need-above (C-16).
func (g *graph) checkWarnings() []Warning {
	closure := g.closure()
	out := g.commonWarnings(closure)
	shared := map[string]bool{}
	for _, w := range out {
		shared[w.Outcome] = shared[w.Outcome] || w.Code == "shared-need"
	}
	reachable := g.reachable()
	for i, o := range g.outcomes {
		if o.stepped && !reachable[i] {
			out = append(out, Warning{Code: "no-start", Outcome: o.id})
		}
	}
	required := make([]bool, len(g.outcomes))
	for _, s := range g.steps {
		for _, q := range s.requires {
			// The closure of an outcome also has the outcome itself, which C-15 does not count.
			required[q] = required[q] || closure[s.meets][q/64]&(1<<(q%64)) == 0
		}
	}
	for i, o := range g.outcomes {
		if required[i] {
			out = append(out, Warning{Code: "required-not-need", Outcome: o.id})
		}
	}
	return sortWarnings(append(out, g.sharedAbove(shared)...))
}

// sharedAbove gives the warnings shared-need-above (C-16). shared has the IDs of the outcomes with the warning
// shared-need. A need comes before its outcome in graph.order, so one pass gives each nearest outcome.
func (g *graph) sharedAbove(shared map[string]bool) []Warning {
	type nearest struct {
		distance int // 0 for an outcome with the warning shared-need.
		id       string
	}
	var out []Warning
	found := make([]*nearest, len(g.outcomes))
	for _, i := range g.order {
		o := &g.outcomes[i]
		if shared[o.id] {
			found[i] = &nearest{0, o.id}
			continue
		}
		for _, group := range o.groups {
			for _, need := range group.needs {
				below, best := found[need], found[i]
				if below != nil && (best == nil || below.distance+1 < best.distance || below.distance+1 == best.distance && below.id < best.id) {
					found[i] = &nearest{below.distance + 1, below.id}
				}
			}
		}
		if found[i] != nil {
			out = append(out, Warning{"shared-need-above", o.id, found[i].id})
		}
	}
	return out
}

// reachable gives, for each position in graph.outcomes, if the outcome is in the reachable set of C-14. Each step
// waits for its required outcomes, which are all different (G-6). Thus the work is linear in the size of the graph.
func (g *graph) reachable() []bool {
	set := make([]bool, len(g.outcomes))
	waiting := make([]int, len(g.steps))
	requiredBy := make([][]int, len(g.outcomes))
	var added []int
	add := func(outcome int) {
		if !set[outcome] {
			set[outcome] = true
			added = append(added, outcome)
		}
	}
	for at, s := range g.steps {
		waiting[at] = len(s.requires)
		for _, need := range s.requires {
			requiredBy[need] = append(requiredBy[need], at)
		}
		if len(s.requires) == 0 {
			add(s.meets)
		}
	}
	for next := 0; next < len(added); next++ {
		for _, at := range requiredBy[added[next]] {
			if waiting[at]--; waiting[at] == 0 {
				add(g.steps[at].meets)
			}
		}
	}
	return set
}

// commonWarnings gives the warnings of C-12 that each operation gives, in no order.
func (g *graph) commonWarnings(closure [][]uint64) []Warning {
	out := []Warning{}
	for i, o := range g.outcomes {
		if o.worthText == nil && o.questionText == nil && !o.path {
			out = append(out, Warning{Code: "no-direct-path", Outcome: o.id})
		}
		// Two need entries have an outcome in common when the sets of their outcomes have a common bit (G-13).
		union, shared := make([]uint64, len(closure[i])), false
		for _, group := range o.groups {
			for _, need := range group.needs {
				for w, bits := range closure[need] {
					shared = shared || union[w]&bits != 0
					union[w] |= bits
				}
			}
		}
		if shared {
			out = append(out, Warning{Code: "shared-need", Outcome: o.id})
		}
		if o.stepped && o.base.sign() == 0 {
			out = append(out, Warning{Code: "zero-base", Outcome: o.id})
		}
	}
	return out
}

// sortWarnings puts the warnings in the byte order of their codes, then of their outcome IDs (X-2).
func sortWarnings(list []Warning) []Warning {
	slices.SortFunc(list, func(a, b Warning) int {
		if c := compare(a.Code, b.Code); c != 0 {
			return c
		}
		return compare(a.Outcome, b.Outcome)
	})
	return list
}

// closure gives, for each outcome, the set of the outcome and of each outcome in its unfolded need tree (G-13).
// A set is a bit for each position in graph.outcomes.
func (g *graph) closure() [][]uint64 {
	words := (len(g.outcomes) + 63) / 64
	sets := make([][]uint64, len(g.outcomes))
	for _, i := range g.order {
		set := make([]uint64, words)
		set[i/64] |= 1 << (i % 64)
		for _, group := range g.outcomes[i].groups {
			for _, need := range group.needs {
				for w, bits := range sets[need] {
					set[w] |= bits
				}
			}
		}
		sets[i] = set
	}
	return sets
}
