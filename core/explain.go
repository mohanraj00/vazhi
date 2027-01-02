package core

import "slices"

// Explanation has the members that explain adds to the result of rank (E-2).
type Explanation struct {
	Steps    []StepStatus    // In the byte order of the step IDs.
	Outcomes []OutcomeStatus // In the byte order of the outcome IDs.
}

// StepStatus is the entry of one step (E-3).
type StepStatus struct {
	Step           string
	Meets          string
	Actor          string   // Empty when the step declares no actor.
	Status         string   // A status of E-4.
	RequiresNotMet []string // Only with the status "requires-not-met".
	Gain           string   // 6 fraction digits (R-9). Empty for a step that is not possible (R-3).
	Score          string   // As Gain.
}

// OutcomeStatus is the entry of one outcome (E-6).
type OutcomeStatus struct {
	Outcome     string
	State       string // "met", "ruled-out" or "open".
	Probability string // 6 fraction digits (R-9).
	Gain        string // 6 fraction digits (R-9). Empty for an outcome that is not open.
	NeedsMet    bool   // E-7.
}

// Explain does the operation explain (E-1, E-2): the result of rank, with the status of each step and each outcome.
func Explain(graph, table, request []byte) Result {
	result, r := rank(graph, table, request)
	if r == nil {
		return result
	}
	x := &Explanation{Steps: []StepStatus{}, Outcomes: []OutcomeStatus{}}
	for at := range r.graph.steps {
		x.Steps = append(x.Steps, r.step(at))
	}
	for i := range r.graph.outcomes {
		x.Outcomes = append(x.Outcomes, r.outcome(i))
	}
	slices.SortFunc(x.Steps, func(a, b StepStatus) int { return compare(a.Step, b.Step) })
	slices.SortFunc(x.Outcomes, func(a, b OutcomeStatus) int { return compare(a.Outcome, b.Outcome) })
	result.Explain = x
	return result
}

// step gives the entry of a step, with the first status of E-4 whose condition is true.
func (r *ranking) step(at int) StepStatus {
	s, t := &r.graph.steps[at], r.turn
	entry := StepStatus{Step: s.id, Meets: s.meetsID}
	if s.actor != nil {
		entry.Actor = *s.actor
	}
	for _, need := range s.requires {
		if !t.met[need] {
			entry.RequiresNotMet = append(entry.RequiresNotMet, r.graph.outcomes[need].id)
		}
	}
	switch {
	case t.met[s.meets]:
		entry.Status = "outcome-met"
	case t.ruledOut[s.meets]:
		entry.Status = "outcome-ruled-out"
	case entry.RequiresNotMet != nil:
		entry.Status = "requires-not-met"
		slices.Sort(entry.RequiresNotMet)
		return entry
	}
	entry.RequiresNotMet = nil
	if entry.Status != "" {
		return entry
	}
	gain := r.gain(s.meets)
	entry.Gain, entry.Score = gain.round6(), s.score(gain).round6()
	switch {
	case t.unavailable[at]:
		entry.Status = "unavailable"
	case gain.sign() <= 0:
		entry.Status = "no-gain"
	case s.success.sign() <= 0:
		entry.Status = "no-success"
	default:
		entry.Status = "listed"
	}
	return entry
}

// outcome gives the entry of an outcome (E-6).
func (r *ranking) outcome(i int) OutcomeStatus {
	entry := OutcomeStatus{Outcome: r.graph.outcomes[i].id, State: "open", Probability: r.probability[i].round6(), NeedsMet: r.needsMet(i)}
	switch {
	case r.turn.met[i]:
		entry.State = "met"
	case r.turn.ruledOut[i]:
		entry.State = "ruled-out"
	default:
		entry.Gain = r.gain(i).round6()
	}
	return entry
}

// needsMet tells if each all-of group has only met outcomes and each any-of group has a met outcome (E-7).
func (r *ranking) needsMet(i int) bool {
	for _, group := range r.graph.outcomes[i].groups {
		met := 0
		for _, need := range group.needs {
			if r.turn.met[need] {
				met++
			}
		}
		if met == 0 || (!group.any && met < len(group.needs)) {
			return false
		}
	}
	return true
}

func (w *writer) explanation(x *Explanation) *writer {
	w.raw(`,"steps":[`)
	for i, s := range x.Steps {
		w.comma(i).raw(`{"step":`).str(s.Step).raw(`,"meets":`).str(s.Meets)
		if s.Actor != "" {
			w.raw(`,"actor":`).str(s.Actor)
		}
		w.raw(`,"status":`).str(s.Status)
		if s.RequiresNotMet != nil {
			w.raw(`,"requires_not_met":`).strs(s.RequiresNotMet)
		}
		if s.Gain != "" {
			w.raw(`,"gain":`).str(s.Gain).raw(`,"score":`).str(s.Score)
		}
		w.raw(`}`)
	}
	w.raw(`],"outcomes":[`)
	for i, o := range x.Outcomes {
		w.comma(i).raw(`{"outcome":`).str(o.Outcome).raw(`,"state":`).str(o.State).raw(`,"probability":`).str(o.Probability)
		if o.Gain != "" {
			w.raw(`,"gain":`).str(o.Gain)
		}
		w.raw(`,"needs_met":`)
		if o.NeedsMet {
			w.raw(`true}`)
		} else {
			w.raw(`false}`)
		}
	}
	return w.raw(`]`)
}
