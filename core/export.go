package core

import (
	"math/big"
	"slices"
	"strings"
)

// CheckExport checks structural consistency of a state-free export (O-9).
// Only a receipt that has the state can be used to calculate the list again.
func CheckExport(graph, table, request []byte) Result {
	g, refusal := readPair(graph, table)
	if refusal != nil {
		return *refusal
	}
	top, refusal := readFile(request, "request", "export/1")
	if refusal != nil {
		return *refusal
	}
	m, ok := object(top, "vazhi", "rule", "graph", "table", "policy", "list", "suggested", "unavailable", "answer?")
	key := keyShape(m, &ok)
	policy := text(m, "policy", &ok)
	suggested := texts(m["suggested"], &ok)
	unavailable := texts(m["unavailable"], &ok)
	answer := optional(m, "answer", &ok)
	ok = ok && (policy == "best" || policy == "listed") && len(suggested) <= 1 && m["list"].kind == kindArray
	entries := []listed{}
	for _, item := range m["list"].items {
		fields, shape := object(item, "step", "meets", "score", "actor?")
		entry := listed{text(fields, "step", &shape), text(fields, "meets", &shape), text(fields, "score", &shape), optional(fields, "actor", &shape)}
		ok = ok && shape && validScore(entry.score)
		entries = append(entries, entry)
	}
	if !ok {
		return *refuse("request", "invalid-export")
	}
	if refusal := key.check(graph, table); refusal != nil {
		return *refusal
	}
	if !declared(unavailable, g.step, true) || (answer != nil && !g.answerID(*answer)) {
		return *refuse("request", "invalid-export")
	}
	seen := map[string]bool{}
	list := []Entry{}
	var previous *big.Int
	for _, entry := range entries {
		i, known := g.step[entry.step]
		if !known || seen[entry.step] || slices.Contains(unavailable, entry.step) {
			return *refuse("request", "invalid-export")
		}
		step := g.steps[i]
		if entry.meets != step.meetsID || (entry.actor == nil) != (step.actor == nil) || (entry.actor != nil && *entry.actor != *step.actor) {
			return *refuse("request", "invalid-export")
		}
		score, _ := new(big.Int).SetString(strings.ReplaceAll(entry.score, ".", ""), 10)
		if previous != nil && previous.Cmp(score) < 0 {
			return *refuse("request", "invalid-export")
		}
		previous = score
		seen[entry.step] = true
		actor := ""
		if entry.actor != nil {
			actor = *entry.actor
		}
		list = append(list, Entry{Step: entry.step, Meets: entry.meets, Actor: actor, Score: entry.score})
	}
	if refusal := g.suggestion("request", suggested, &Receipt{Policy: policy, List: list}); refusal != nil {
		return *refusal
	}
	return g.ok()
}
