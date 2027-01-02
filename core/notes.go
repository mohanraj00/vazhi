package core

import (
	"slices"
	"strings"
)

// maxLabels is the limit of the label names of a check-notes request (L-7).
const maxLabels = 32

// NoteReport is the report of check-notes (L-8). Old is nil when the request has no member before, and
// MissingLabels is nil when it has no member required_labels.
type NoteReport struct {
	Missing, Assumptions []ValueName
	WorthUnknown         []string
	Old                  []ValueName
	MissingLabels        []MissingLabel
}

// ValueName names one value of the graph file or of the table file: a code of V-6 and its outcome or its step.
type ValueName struct {
	Kind, ID, Code string // Kind is "outcome" or "step".
}

// MissingLabel has the label names of the request that one outcome or one step does not have.
type MissingLabel struct {
	Kind, ID string
	Labels   []string
}

// valueNote is one value note of L-2.
type valueNote struct {
	ValueName
	basis     string
	date      *string
	low, high *string // nil when the note has no range.
}

// labelEntry is one label entry of L-4.
type labelEntry struct {
	kind, id string
	names    map[string]bool
}

type notes struct {
	values  []valueNote
	unknown []string
	labels  []labelEntry
}

var outcomeCodes = []string{"focus-worth", "probability", "question-worth", "worth"}
var stepCodes = []string{"cost", "success"}

// CheckNotes does the operation check-notes (L-6 to L-8). request is nil when the call has no request.
func CheckNotes(graphBytes, tableBytes, notesBytes, request []byte) Result {
	g, refusal := readPair(graphBytes, tableBytes)
	if refusal != nil {
		return *refusal
	}
	n, refusal := g.readNotes(notesBytes)
	if refusal != nil {
		return *refusal
	}
	var before *string
	var labels []string
	if request != nil {
		if before, labels, refusal = readNotesRequest(request); refusal != nil {
			return *refusal
		}
	}
	result := g.checkOK()
	result.Notes = g.noteReport(n, before, labels)
	return result
}

// named gives the kind and the ID of an entry that has the member outcome or the member step, and not the two.
func named(m map[string]value, ok *bool) (string, string) {
	outcome, step := optional(m, "outcome", ok), optional(m, "step", ok)
	switch {
	case outcome != nil && step == nil:
		return "outcome", *outcome
	case step != nil && outcome == nil:
		return "step", *step
	}
	*ok = false
	return "", ""
}

// notesShape does the check 4 of L-6.
func notesShape(top value) (*notes, bool) {
	members, ok := object(top, "vazhi", "values?", "worth_unknown?", "labels?")
	n := &notes{}
	for _, name := range []string{"values", "labels"} {
		if v, has := members[name]; has && v.kind != kindArray {
			ok = false
		}
	}
	if v, has := members["worth_unknown"]; has {
		n.unknown = texts(v, &ok)
	}
	for _, item := range members["values"].items {
		m, valid := object(item, "outcome?", "step?", "code", "basis", "source?", "author?", "why?", "date?", "range?")
		v := valueNote{basis: text(m, "basis", &valid), date: optional(m, "date", &valid)}
		v.Kind, v.ID = named(m, &valid)
		v.Code = text(m, "code", &valid)
		optional(m, "source", &valid)
		optional(m, "author", &valid)
		optional(m, "why", &valid)
		codes := outcomeCodes
		if v.Kind == "step" {
			codes = stepCodes
		}
		valid = valid && slices.Contains(codes, v.Code) && slices.Contains([]string{"measured", "estimate", "assumption"}, v.basis)
		if item, has := m["range"]; has {
			limits, closed := object(item, "low", "high")
			low, high := text(limits, "low", &closed), text(limits, "high", &closed)
			v.low, v.high, valid = &low, &high, valid && closed
		}
		ok = ok && valid
		n.values = append(n.values, v)
	}
	for _, item := range members["labels"].items {
		m, valid := object(item, "outcome?", "step?", "strings")
		l := labelEntry{names: map[string]bool{}}
		l.kind, l.id = named(m, &valid)
		strings := m["strings"]
		valid = valid && strings.kind == kindObject
		for _, label := range strings.members {
			valid = valid && label.value.kind == kindString
			l.names[label.name] = true
		}
		ok = ok && valid
		n.labels = append(n.labels, l)
	}
	return n, ok
}

// readNotes does the checks of L-6 on a notes file. Each check reads the full file before the next check (C-7).
func (g *graph) readNotes(data []byte) (*notes, *Result) {
	top, refusal := readFile(data, "notes", "notes/1")
	if refusal != nil {
		return nil, refusal
	}
	n, ok := notesShape(top)
	if !ok {
		return nil, refuse("notes", "invalid-shape")
	}
	// Check 5.
	ok = allValid(n.unknown)
	for _, v := range n.values {
		ok = ok && validID(v.ID)
	}
	for _, l := range n.labels {
		ok = ok && validID(l.id)
		for name := range l.names {
			ok = ok && validID(name)
		}
	}
	if !ok {
		return nil, refuse("notes", "invalid-id")
	}
	// Check 6.
	for _, v := range n.values {
		if v.date != nil && !validDate(*v.date) {
			return nil, refuse("notes", "invalid-date")
		}
	}
	// Check 7.
	limits := make([][2]dec, len(n.values))
	for i, v := range n.values {
		if v.low != nil {
			low, lowOK := noteDecimal(v.Code, *v.low)
			high, highOK := noteDecimal(v.Code, *v.high)
			if !lowOK || !highOK {
				return nil, refuse("notes", "invalid-number")
			}
			limits[i] = [2]dec{low, high}
		}
	}
	// Check 8.
	var outcomes, steps least
	add := func(kind, id string) {
		if kind == "step" {
			steps.add(id)
		} else {
			outcomes.add(id)
		}
	}
	outcomes.twice(n.unknown)
	values, labels := map[ValueName]bool{}, map[ValueName]bool{}
	for _, v := range n.values {
		if values[v.ValueName] {
			add(v.Kind, v.ID)
		}
		values[v.ValueName] = true
	}
	for _, l := range n.labels {
		name := ValueName{Kind: l.kind, ID: l.id}
		if labels[name] {
			add(l.kind, l.id)
		}
		labels[name] = true
	}
	if refusal := subject("notes", "duplicate-id", outcomes, steps); refusal != nil {
		return nil, refusal
	}
	// Checks 9 and 10.
	outcomes, steps = least{}, least{}
	known := func(kind, id string) {
		positions := g.outcome
		if kind == "step" {
			positions = g.step
		}
		if _, has := positions[id]; !has {
			add(kind, id)
		}
	}
	for _, id := range n.unknown {
		known("outcome", id)
	}
	for _, v := range n.values {
		known(v.Kind, v.ID)
	}
	for _, l := range n.labels {
		known(l.kind, l.id)
	}
	if outcomes.found {
		return nil, refuseSubject("notes", "unknown-outcome", "outcome", outcomes.id)
	}
	if steps.found {
		return nil, refuseSubject("notes", "unknown-step", "step", steps.id)
	}
	// Check 11.
	for _, v := range n.values {
		if _, has := g.value(v.ValueName); !has {
			outcomes.add(v.ID)
		}
	}
	if outcomes.found {
		return nil, refuseSubject("notes", "absent-value", "outcome", outcomes.id)
	}
	// Check 12.
	for _, id := range n.unknown {
		if g.outcomes[g.outcome[id]].worthText != nil {
			outcomes.add(id)
		}
	}
	if outcomes.found {
		return nil, refuseSubject("notes", "worth-present", "outcome", outcomes.id)
	}
	// Check 13.
	for i, v := range n.values {
		at, _ := g.value(v.ValueName)
		if v.low != nil && (at.cmp(limits[i][0]) < 0 || at.cmp(limits[i][1]) > 0) {
			add(v.Kind, v.ID)
		}
	}
	if refusal := subject("notes", "outside-range", outcomes, steps); refusal != nil {
		return nil, refusal
	}
	return n, nil
}

// noteDecimal reads a limit of a range, in the range of N-3 for the value with the code.
func noteDecimal(code, s string) (dec, bool) {
	smallest := dec{pow10(0), 6}
	switch code {
	case "worth":
		return decimal(s, nil, false)
	case "question-worth", "focus-worth":
		return decimal(s, &smallest, false)
	case "cost":
		return decimal(s, &zero, false)
	}
	return decimal(s, &zero, true)
}

// value gives the value with a name. The graph declares the ID. The second result is false when an outcome does not
// have the value.
func (g *graph) value(name ValueName) (dec, bool) {
	if name.Kind == "step" {
		s := &g.steps[g.step[name.ID]]
		if name.Code == "cost" {
			return s.cost, true
		}
		return s.success, true
	}
	o := &g.outcomes[g.outcome[name.ID]]
	switch name.Code {
	case "worth":
		return o.worth, o.worthText != nil
	case "question-worth":
		return o.question, o.questionText != nil
	case "focus-worth":
		return o.focus, o.focusText != nil
	}
	return o.base, true
}

// readNotesRequest does the checks of C-13 and of L-7. labels is nil when the request does not have the member.
func readNotesRequest(data []byte) (before *string, labels []string, refusal *Result) {
	top, refusal := readInput(data, "request")
	if refusal != nil {
		return nil, nil, refusal
	}
	m, ok := object(top, "before?", "required_labels?")
	before = optional(m, "before", &ok)
	if v, has := m["required_labels"]; has {
		labels = texts(v, &ok)
	}
	if !ok {
		return nil, nil, refuse("request", "invalid-request")
	}
	if !allValid(labels) {
		return nil, nil, refuse("request", "invalid-id")
	}
	if before != nil && !validDate(*before) {
		return nil, nil, refuse("request", "invalid-date")
	}
	var twice least
	twice.twice(labels)
	if twice.found {
		return nil, nil, refuseSubject("request", "duplicate-id", "label", twice.id)
	}
	if len(labels) > maxLabels {
		return nil, nil, refuse("request", "too-many-items")
	}
	slices.Sort(labels)
	return before, labels, nil
}

// validDate does L-5: the form YYYY-MM-DD and a day of the Gregorian calendar from the year 1.
func validDate(s string) bool {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return false
	}
	number := func(from, to int) int {
		n := 0
		for _, c := range []byte(s[from:to]) {
			if c < '0' || c > '9' {
				return -1
			}
			n = n*10 + int(c-'0')
		}
		return n
	}
	year, month, day := number(0, 4), number(5, 7), number(8, 10)
	if year < 1 || month < 1 || month > 12 || day < 1 {
		return false
	}
	days := []int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}[month-1]
	if month == 2 && year%4 == 0 && (year%100 != 0 || year%400 == 0) {
		days = 29
	}
	return day <= days
}

// noteReport gives the report of L-8 for a notes file that passed each check. labels is in byte order.
func (g *graph) noteReport(n *notes, before *string, labels []string) *NoteReport {
	r := &NoteReport{Missing: []ValueName{}, Assumptions: []ValueName{}, WorthUnknown: sorted(n.unknown)}
	if before != nil {
		r.Old = []ValueName{}
	}
	noted := map[ValueName]bool{}
	for _, v := range n.values {
		noted[v.ValueName] = true
		if v.basis == "assumption" {
			r.Assumptions = append(r.Assumptions, v.ValueName)
		}
		if before != nil && v.date != nil && *v.date < *before {
			r.Old = append(r.Old, v.ValueName)
		}
	}
	has := map[ValueName]map[string]bool{}
	for _, l := range n.labels {
		has[ValueName{Kind: l.kind, ID: l.id}] = l.names
	}
	if labels != nil {
		r.MissingLabels = []MissingLabel{}
	}
	each := func(kind, id string, codes []string) {
		for _, code := range codes {
			name := ValueName{kind, id, code}
			if _, present := g.value(name); present && !noted[name] {
				r.Missing = append(r.Missing, name)
			}
		}
		var missing []string
		for _, label := range labels {
			if !has[ValueName{Kind: kind, ID: id}][label] {
				missing = append(missing, label)
			}
		}
		if missing != nil {
			r.MissingLabels = append(r.MissingLabels, MissingLabel{kind, id, missing})
		}
	}
	for _, o := range g.outcomes {
		each("outcome", o.id, outcomeCodes)
	}
	for _, s := range g.steps {
		each("step", s.id, stepCodes)
	}
	// The kind outcome comes before the kind step in byte order.
	order := func(a, b ValueName) int {
		return strings.Compare(a.Kind+" "+a.ID+" "+a.Code, b.Kind+" "+b.ID+" "+b.Code)
	}
	slices.SortFunc(r.Missing, order)
	slices.SortFunc(r.Assumptions, order)
	slices.SortFunc(r.Old, order)
	slices.SortFunc(r.MissingLabels, func(a, b MissingLabel) int {
		return order(ValueName{a.Kind, a.ID, ""}, ValueName{b.Kind, b.ID, ""})
	})
	return r
}
