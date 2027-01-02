package core

import (
	"reflect"
	"slices"
	"testing"
)

// checkExplain compares the results of rank and of explain for the same inputs: explain has each member of rank with
// the same value (E-1, E-2), and its steps with the status "listed" are the steps of the list with the same scores (E-4).
func checkExplain(t *testing.T, ranked, explained Result) {
	x := explained.Explain
	explained.Explain = nil
	if !reflect.DeepEqual(ranked, explained) {
		t.Errorf("rank gave %s and explain gave %s", ranked.JSON(), explained.JSON())
	}
	if (x != nil) != (ranked.Status == "ok") {
		t.Fatalf("the status is %q, and the explanation is %+v", ranked.Status, x)
	}
	if x == nil {
		return
	}
	listed := []Entry{}
	for _, s := range x.Steps {
		if s.Status == "listed" {
			listed = append(listed, Entry{Step: s.Step, Meets: s.Meets, Actor: s.Actor, Score: s.Score})
		}
	}
	list := slices.Clone(ranked.List)
	slices.SortFunc(list, func(a, b Entry) int { return compare(a.Step, b.Step) })
	if !slices.Equal(list, listed) {
		t.Errorf("the list is %+v, and the listed steps are %+v", list, listed)
	}
}
