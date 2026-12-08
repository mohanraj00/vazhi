package core

import "slices"

// Check does the operation check (C-5): the file checks of C-6 on the graph bytes and the table bytes.
func Check(graph, table []byte) Result {
	g, refusal := readPair(graph, table)
	if refusal != nil {
		return *refusal
	}
	return g.ok()
}

// ok gives the result "ok" with the warnings of C-12.
func (g *graph) ok() Result {
	return Result{Status: "ok", Warnings: g.warnings()}
}

// warnings gives the warnings in the byte order of their codes, then of their outcome IDs (X-2).
func (g *graph) warnings() []Warning {
	lists := map[string][]string{}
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
	for _, code := range []string{"no-direct-path", "shared-need", "zero-base"} {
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
