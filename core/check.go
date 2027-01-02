package core

import "slices"

// Check does the operation check (C-5): the file checks of C-6 on the graph bytes and the table bytes.
func Check(graph, table []byte) Result {
	g, refusal := readPair(graph, table)
	if refusal != nil {
		return *refusal
	}
	return Result{Status: "ok", Warnings: g.checkWarnings()}
}

// ok gives the result "ok" of an operation other than check, with the warnings of C-12 and without no-start (C-14).
func (g *graph) ok() Result {
	return Result{Status: "ok", Warnings: g.warnings()}
}

// warnings gives the warnings of C-12 without no-start.
func (g *graph) warnings() []Warning {
	return g.warningsWith(map[string][]string{})
}

// checkWarnings gives the warnings of the operation check: the warnings of C-12 with no-start (C-14).
func (g *graph) checkWarnings() []Warning {
	lists := map[string][]string{}
	reachable := g.reachable()
	for i, o := range g.outcomes {
		if o.stepped && !reachable[i] {
			lists["no-start"] = append(lists["no-start"], o.id)
		}
	}
	return g.warningsWith(lists)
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

// warningsWith adds the other warnings of C-12 to the lists. It gives all of them in the byte order of their codes,
// then of their outcome IDs (X-2).
func (g *graph) warningsWith(lists map[string][]string) []Warning {
	closure := g.closure()
	for i, o := range g.outcomes {
		if o.worthText == nil && o.questionText == nil && !o.path {
			lists["no-direct-path"] = append(lists["no-direct-path"], o.id)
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
			lists["shared-need"] = append(lists["shared-need"], o.id)
		}
		if o.stepped && o.base.sign() == 0 {
			lists["zero-base"] = append(lists["zero-base"], o.id)
		}
	}
	out := []Warning{}
	for _, code := range []string{"no-direct-path", "no-start", "shared-need", "zero-base"} {
		slices.Sort(lists[code])
		for _, id := range lists[code] {
			out = append(out, Warning{code, id})
		}
	}
	return out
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
