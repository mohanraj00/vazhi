package core

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
)

// rules has the rule version of each receipt marker (D-10). Rank writes the marker receiptMarker.
var rules = map[string]string{"receipt/1": "1", receiptMarker: "2"}

const receiptMarker = "receipt/2"

// compare gives the byte order of two IDs (N-6).
func compare(a, b string) int {
	return strings.Compare(a, b)
}

// digest gives the version of a file: the SHA-256 value of its exact bytes (D-6).
func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// probability gives P(o) of one outcome from the probability of each of its needs (P-1, P-2).
func (g *graph) probability(t *turn, p []dec, i int) dec {
	if t.met[i] {
		return one
	}
	if t.ruledOut[i] {
		return zero
	}
	value := g.outcomes[i].base
	for _, group := range g.outcomes[i].groups {
		// P-2: both kinds of a group with one entry have that entry's probability.
		if len(group.needs) == 1 {
			value = value.mul(p[group.needs[0]])
			continue
		}
		product := one
		for _, need := range group.needs {
			if group.any {
				product = product.mul(one.sub(p[need]))
			} else {
				product = product.mul(p[need])
			}
		}
		if group.any {
			product = one.sub(product)
		}
		value = value.mul(product)
	}
	return value
}

// worth gives the turn worth of an outcome (R-1), and false for a turn worth of zero.
func (g *graph) worth(t *turn, i int) (dec, bool) {
	o := &g.outcomes[i]
	sum, has := zero, false
	add := func(term dec) {
		if has {
			term = sum.add(term)
		}
		sum, has = term, true
	}
	if o.worthText != nil {
		add(o.worth)
	}
	if i == t.answer {
		add(o.question)
	}
	if t.focus[i] {
		add(o.focus)
	}
	return sum, has
}

// gain gives the gain of an outcome that is not met and not ruled out (R-4). The probability of an outcome
// changes only when the outcome has the met outcome in its unfolded need tree. Thus the two expected worths
// are different only in the terms of those outcomes, and the gain is the sum of the differences of those terms.
func (g *graph) gain(t *turn, p []dec, closure [][]uint64, met int) dec {
	with := slices.Clone(p)
	sum := zero
	t.met[met] = true
	for _, i := range g.order {
		if closure[i][met/64]&(1<<(met%64)) == 0 {
			continue
		}
		with[i] = g.probability(t, with, i)
		if worth, ok := g.worth(t, i); ok {
			sum = sum.add(worth.mul(with[i].sub(p[i])))
		}
	}
	t.met[met] = false
	return sum
}

// singleNeedWeights gives the change in expected worth per unit change of the
// probability of each outcome (R-1 to R-4), for graphs with at most one need
// per outcome. A met or ruled-out outcome has a fixed probability (P-1), so
// it stops the transfer to its need. Each other outcome with a need has a
// probability equal to base × P(need) (P-2). Its weight times its base is
// therefore the contribution to its need's weight. A reverse need order sums
// each downstream contribution once. The gain of marking outcome i met is
// (1 - P(i)) × weight(i). A graph with several need entries uses gain instead;
// the probability of an outcome with a shared need need not be linear.
func (g *graph) singleNeedWeights(t *turn) []dec {
	weights := make([]dec, len(g.outcomes))
	for i, o := range g.outcomes {
		if len(o.groups) > 1 || (len(o.groups) == 1 && len(o.groups[0].needs) != 1) {
			return nil
		}
		weights[i], _ = g.worth(t, i)
	}
	for position := len(g.order) - 1; position >= 0; position-- {
		i := g.order[position]
		o := &g.outcomes[i]
		if t.met[i] || t.ruledOut[i] || len(o.groups) == 0 || o.base.sign() == 0 || weights[i].sign() == 0 {
			continue
		}
		need := o.groups[0].needs[0]
		weights[need] = weights[need].add(o.base.mul(weights[i]))
	}
	return weights
}

// values gives the probability of each outcome in the state, and a function for the gain of an outcome that is not met
// and not ruled out (R-4). The function keeps each gain that it calculates.
func (g *graph) values(t *turn) ([]dec, func(i int) dec) {
	p := make([]dec, len(g.outcomes))
	for _, i := range g.order {
		p[i] = g.probability(t, p, i)
	}
	weights := g.singleNeedWeights(t)
	var closure [][]uint64
	if weights == nil {
		closure = g.closure()
	}
	gains := make([]*dec, len(g.outcomes))
	return p, func(i int) dec {
		if gains[i] == nil {
			gain := zero
			if weights == nil {
				gain = g.gain(t, p, closure, i)
			} else if weights[i].sign() != 0 {
				gain = one.sub(p[i]).mul(weights[i])
			}
			gains[i] = &gain
		}
		return *gains[i]
	}
}

// score gives the score of a step from the gain of its outcome (R-5).
func (s *step) score(gain dec) dec {
	return s.success.mul(gain).sub(s.cost)
}

// list gives the list of R-6 in the order of R-7.
func (g *graph) list(t *turn, gain func(i int) dec) []Entry {
	type scored struct {
		entry Entry
		score dec
	}
	var steps []scored
	for at := range g.steps {
		s := &g.steps[at]
		if !g.possible(t, s) || t.unavailable[at] || s.success.sign() <= 0 {
			continue
		}
		if gain(s.meets).sign() <= 0 {
			continue
		}
		// R-5. The cost changes the order only, so a score of 0 or less stays in the list (R-8).
		score := s.score(gain(s.meets))
		entry := Entry{Step: s.id, Meets: s.meetsID, Score: score.round6()}
		if s.actor != nil {
			entry.Actor = *s.actor
		}
		steps = append(steps, scored{entry, score})
	}
	// R-7: the order uses the exact scores, then the byte order of the IDs.
	slices.SortFunc(steps, func(a, b scored) int {
		if order := b.score.cmp(a.score); order != 0 {
			return order
		}
		return compare(a.entry.Step, b.entry.Step)
	})
	list := make([]Entry, 0, len(steps))
	for _, s := range steps {
		list = append(list, s.entry)
	}
	return list
}
