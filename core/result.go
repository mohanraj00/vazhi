// Package core is the vazhi core: the operations check, act, rank, explain, suggest, replay and compare of SPEC.md.
//
// Each operation is a pure function of its inputs (C-1). It gets the exact bytes of the graph file, of the table
// file and of a request or a receipt, and it returns one result. The package keeps no data between two calls (C-3).
package core

// Result is the result of an operation (X-1). JSON gives its JSON form.
type Result struct {
	Status   string    // "ok" or "refused".
	Warnings []Warning // Only with the status "ok" (X-2).
	Reason   string    // Only in a refusal: a reason code of X-9.
	Input    string    // Only in a refusal: the input that has the fault (X-3).
	Subject  *Subject  // Only in a refusal whose reason code has a subject (X-4).
	Role     string    // Only in a refusal of check-version: the role of the notes file that has the fault (X-3).
	List     []Entry   // Only in an "ok" result of rank and of explain (R-12).
	Summary  *Summary  // Only in an "ok" result of rank and of explain (R-13).
	Receipt  *Receipt  // Only in an "ok" result of rank, of explain and of suggest (D-1, U-13).
	// Only in an "ok" result of compare (V-11). Such a result has no member warnings (X-2).
	Compare   *Comparison
	Version   string                // The exact record digest of W-4.
	Absent    []VersionFile         // Only in an "ok" result of check-version (W-8).
	Aggregate *ObservationAggregate // O-6.
	View      *ObservationView      // O-8.
	Explain   *Explanation          // Only in an "ok" result of explain (E-2).
	Notes     *NoteReport           // Only in an "ok" result of check-notes (L-8).
	Migration *Migration            // Only in an "ok" result of migrate (M-6, M-8). It has no member warnings.
}

// Warning is one warning of C-12.
type Warning struct {
	Code    string
	Outcome string
	Below   string // Only with the code shared-need-above (C-16).
}

// Subject is the ID that a refusal names (X-4).
type Subject struct {
	Kind string // "outcome", "step", "scenario" or "label".
	ID   string
}

// Entry is one step of the list (R-12).
type Entry struct {
	Step  string
	Meets string
	Actor string // Empty when the step declares no actor.
	Score string // 6 fraction digits (R-9).
}

// Summary is the summary of the state (R-13).
type Summary struct {
	Met      []string
	RuledOut []string
	Direct   []Probability
}

// Probability is the probability of one direct outcome (R-13).
type Probability struct {
	Outcome     string
	Probability string // 6 fraction digits (R-9).
}

// State is the state of S-1.
type State struct {
	Met      []string
	RuledOut []string
}

// Receipt is the decision receipt of D-2.
type Receipt struct {
	Rule        string // "1" or "2". It gives the marker of the JSON form (D-10).
	Graph       string // The digest of the graph bytes (D-6).
	Table       string // The digest of the table bytes (D-6).
	State       State
	Answer      string   // Empty when the request had no member answer.
	Focus       []string // Not in the JSON form of a receipt of the rule version 1.
	Unavailable []string
	Policy      string
	List        []Entry
	Suggested   []string // nil in a pending receipt (D-3).
}

func refuse(input, reason string) *Result {
	return &Result{Status: "refused", Reason: reason, Input: input}
}

func refuseSubject(input, reason, kind, id string) *Result {
	return &Result{Status: "refused", Reason: reason, Input: input, Subject: &Subject{kind, id}}
}

// JSON gives the result as one JSON object, in the form of SPEC.md.
func (r Result) JSON() []byte {
	w := writer{}
	w.raw(`{"status":`).str(r.Status)
	if r.Status != "ok" {
		w.raw(`,"reason":`).str(r.Reason).raw(`,"input":`).str(r.Input)
		if r.Subject != nil {
			w.raw(`,"subject":{"kind":`).str(r.Subject.Kind).raw(`,"id":`).str(r.Subject.ID).raw(`}`)
		}
		if r.Role != "" {
			w.raw(`,"role":`).str(r.Role)
		}
		return w.raw(`}`).buf
	}
	if r.Compare != nil {
		return w.comparison(r.Compare).raw(`}`).buf
	}
	if r.Migration != nil {
		return w.migration(r.Migration).raw(`}`).buf
	}
	w.raw(`,"warnings":[`)
	for i, warning := range r.Warnings {
		w.comma(i).raw(`{"code":`).str(warning.Code).raw(`,"outcome":`).str(warning.Outcome).below(warning.Below).raw(`}`)
	}
	w.raw(`]`)
	if r.Summary != nil {
		w.raw(`,"list":`).list(r.List)
		w.raw(`,"summary":{"met":`).strs(r.Summary.Met).raw(`,"ruled_out":`).strs(r.Summary.RuledOut).raw(`,"direct":[`)
		for i, p := range r.Summary.Direct {
			w.comma(i).raw(`{"outcome":`).str(p.Outcome).raw(`,"probability":`).str(p.Probability).raw(`}`)
		}
		w.raw(`]}`)
	}
	if r.Version != "" {
		w.raw(`,"version":`).str(r.Version).raw(`,"absent":[`)
		for i, f := range r.Absent {
			w.comma(i).raw(`{"input":`).str(f.Input)
			if f.Role != "" {
				w.raw(`,"role":`).str(f.Role)
			}
			w.raw(`,"digest":`).str(f.Digest).raw(`}`)
		}
		w.raw(`]`)
	}
	if r.Aggregate != nil {
		w.raw(`,"aggregate":`).observationAggregate(r.Aggregate)
	}
	if r.View != nil {
		w.raw(`,"view":`).observationView(r.View)
	}
	if r.Notes != nil {
		w.raw(`,"report":`).noteReport(r.Notes)
	}
	if r.Receipt != nil {
		w.raw(`,"receipt":`).receipt(r.Receipt)
	}
	if r.Explain != nil {
		w.explanation(r.Explain)
	}
	return w.raw(`}`).buf
}

// JSON gives the receipt as one JSON object (D-2).
func (c Receipt) JSON() []byte {
	w := writer{}
	return w.receipt(&c).buf
}

type writer struct{ buf []byte }

func (w *writer) raw(s string) *writer {
	w.buf = append(w.buf, s...)
	return w
}

func (w *writer) comma(i int) *writer {
	if i > 0 {
		w.buf = append(w.buf, ',')
	}
	return w
}

// str writes a JSON string. Each string of a result passed a grammar of SPEC.md, so the escapes are only a guard.
func (w *writer) str(s string) *writer {
	const hex = "0123456789abcdef"
	w.buf = append(w.buf, '"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"' || c == '\\':
			w.buf = append(w.buf, '\\', c)
		case c < 0x20:
			w.buf = append(w.buf, '\\', 'u', '0', '0', hex[c>>4], hex[c&15])
		default:
			w.buf = append(w.buf, c)
		}
	}
	w.buf = append(w.buf, '"')
	return w
}

// below writes the member below of a warning (C-16). Only the code shared-need-above has it.
func (w *writer) below(id string) *writer {
	if id == "" {
		return w
	}
	return w.raw(`,"below":`).str(id)
}

func (w *writer) strs(list []string) *writer {
	w.raw(`[`)
	for i, s := range list {
		w.comma(i).str(s)
	}
	return w.raw(`]`)
}

func (w *writer) list(list []Entry) *writer {
	w.raw(`[`)
	for i, e := range list {
		w.comma(i).raw(`{"step":`).str(e.Step).raw(`,"meets":`).str(e.Meets)
		if e.Actor != "" {
			w.raw(`,"actor":`).str(e.Actor)
		}
		w.raw(`,"score":`).str(e.Score).raw(`}`)
	}
	return w.raw(`]`)
}

func (w *writer) receipt(c *Receipt) *writer {
	marker := receiptMarker
	if c.Rule == rules["receipt/1"] {
		marker = "receipt/1"
	}
	w.raw(`{"vazhi":`).str(marker).raw(`,"rule":`).str(c.Rule).raw(`,"graph":`).str(c.Graph).raw(`,"table":`).str(c.Table)
	w.raw(`,"state":{"met":`).strs(c.State.Met).raw(`,"ruled_out":`).strs(c.State.RuledOut).raw(`}`)
	if c.Answer != "" {
		w.raw(`,"answer":`).str(c.Answer)
	}
	if marker == receiptMarker {
		w.raw(`,"focus":`).strs(c.Focus)
	}
	w.raw(`,"unavailable":`).strs(c.Unavailable).raw(`,"policy":`).str(c.Policy).raw(`,"list":`).list(c.List)
	if c.Suggested != nil {
		w.raw(`,"suggested":`).strs(c.Suggested)
	}
	return w.raw(`}`)
}

// comparison writes the members of an "ok" result of compare after its status (V-11).
func (w *writer) comparison(c *Comparison) *writer {
	w.raw(`,"class":`).str(c.Class)
	for _, v := range []struct {
		name    string
		version Version
	}{{"a", c.A}, {"b", c.B}} {
		w.raw(`,"` + v.name + `":{"graph":`).str(v.version.Graph).raw(`,"table":`).str(v.version.Table).raw(`}`)
	}
	w.raw(`,"structure":[`)
	for i, s := range c.Structure {
		w.comma(i).raw(`{"code":`).str(s.Code).raw(`,"` + s.Kind + `":`).str(s.ID).raw(`}`)
	}
	w.raw(`],"values":[`)
	for i, v := range c.Values {
		w.comma(i).raw(`{"code":`).str(v.Code).raw(`,"` + v.Kind + `":`).str(v.ID)
		if v.A != nil {
			w.raw(`,"a":`).str(*v.A)
		}
		if v.B != nil {
			w.raw(`,"b":`).str(*v.B)
		}
		w.raw(`}`)
	}
	w.raw(`],"warning_changes":[`)
	for i, x := range c.WarningChanges {
		w.comma(i).raw(`{"version":`).str(x.Version).raw(`,"code":`).str(x.Code).raw(`,"outcome":`).str(x.Outcome).below(x.Below).raw(`}`)
	}
	w.raw(`],"scenarios":[`)
	for i, s := range c.Scenarios {
		w.comma(i).raw(`{"id":`).str(s.ID).raw(`,"a":`).scenarioList(&s.A).raw(`,"b":`).scenarioList(&s.B)
		if s.Changes != nil {
			w.raw(`,"changes":`).strs(s.Changes)
		}
		w.raw(`}`)
	}
	return w.raw(`]`)
}

func (w *writer) scenarioList(s *ScenarioList) *writer {
	w.raw(`{"status":`).str(s.Status)
	if s.Status != "ok" {
		w.raw(`,"reason":`).str(s.Reason)
		if s.Subject != nil {
			w.raw(`,"subject":{"kind":`).str(s.Subject.Kind).raw(`,"id":`).str(s.Subject.ID).raw(`}`)
		}
		return w.raw(`}`)
	}
	w.raw(`,"list":`).list(s.List)
	if s.Expect != nil {
		w.raw(`,"expect":{`)
		for i, e := range s.Expect {
			w.comma(i).str(e.Name).raw(`:`).str(e.Result)
		}
		w.raw(`}`)
	}
	return w.raw(`}`)
}

func (w *writer) observationKey(key versionKey) *writer {
	return w.raw(`,"rule":`).str(key.Rule).raw(`,"graph":`).str(key.Graph).raw(`,"table":`).str(key.Table)
}
func (w *writer) observationAggregate(a *ObservationAggregate) *writer {
	w.raw(`{"vazhi":"aggregate/1"`).observationKey(a.Key).raw(`,"counts":[`)
	for i, row := range a.Counts {
		w.comma(i).raw(`{"key":`).strs(row.Key).raw(`,"count":`).str(row.Count).raw(`}`)
	}
	return w.raw(`]}`)
}
func (w *writer) observationView(v *ObservationView) *writer {
	w.raw(`{"vazhi":"aggregate-view/1"`).observationKey(v.Key).raw(`,"breakdown":`).str(v.Breakdown).raw(`,"cells":[`)
	for i, cell := range v.Cells {
		w.comma(i).raw(`{"step":`).str(cell.Step).raw(`,"cell":`).str(cell.Cell).raw(`,"count":`).str(cell.Count).raw(`}`)
	}
	return w.raw(`]}`)
}

func (w *writer) noteReport(r *NoteReport) *writer {
	w.raw(`{"missing":`).valueNames(r.Missing).raw(`,"assumptions":`).valueNames(r.Assumptions).raw(`,"worth_unknown":[`)
	for i, id := range r.WorthUnknown {
		w.comma(i).raw(`{"outcome":`).str(id).raw(`}`)
	}
	w.raw(`]`)
	if r.Old != nil {
		w.raw(`,"old":`).valueNames(r.Old)
	}
	if r.MissingLabels != nil {
		w.raw(`,"missing_labels":[`)
		for i, m := range r.MissingLabels {
			w.comma(i).raw(`{`).str(m.Kind).raw(`:`).str(m.ID).raw(`,"labels":`).strs(m.Labels).raw(`}`)
		}
		w.raw(`]`)
	}
	return w.raw(`}`)
}

func (w *writer) valueNames(list []ValueName) *writer {
	w.raw(`[`)
	for i, v := range list {
		w.comma(i).raw(`{`).str(v.Kind).raw(`:`).str(v.ID).raw(`,"code":`).str(v.Code).raw(`}`)
	}
	return w.raw(`]`)
}

func (w *writer) migration(m *Migration) *writer {
	if m.State == nil {
		return w.raw(`,"step":`).str(m.Step)
	}
	w.raw(`,"state":{"met":`).strs(m.State.Met).raw(`,"ruled_out":`).strs(m.State.RuledOut).raw(`},"candidates":[`)
	for i, c := range m.Candidates {
		w.comma(i).raw(`{"outcome":`).str(c.Outcome).raw(`,"set":`).str(c.Set).raw(`,"from":`).strs(c.From).raw(`}`)
	}
	w.raw(`],"removed":[`)
	for i, fact := range m.Removed {
		w.comma(i).raw(`{"outcome":`).str(fact.Outcome).raw(`,"set":`).str(fact.Set).raw(`}`)
	}
	return w.raw(`]`)
}
