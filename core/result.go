// Package core is the vazhi core: the operations check, act, rank, suggest and replay of SPEC.md.
//
// Each operation is a pure function of its inputs (C-1). It gets the exact bytes of the graph file, of the table
// file and of a request or a receipt, and it returns one result. The package keeps no data between two calls (C-3).
package core

// Result is the result of an operation (X-1). JSON gives its JSON form.
type Result struct {
	Status   string    // "ok" or "refused".
	Warnings []Warning // Only with the status "ok" (X-2).
	Reason   string    // Only in a refusal: a reason code of X-9.
	Input    string    // Only in a refusal: "graph", "table", "request" or "receipt" (X-3).
	Subject  *Subject  // Only in a refusal whose reason code has a subject (X-4).
	List     []Entry   // Only in an "ok" result of rank (R-12).
	Summary  *Summary  // Only in an "ok" result of rank (R-13).
	Receipt  *Receipt  // Only in an "ok" result of rank and of suggest (D-1, U-13).
}

// Warning is one warning of C-12.
type Warning struct {
	Code    string
	Outcome string
}

// Subject is the ID that a refusal names (X-4).
type Subject struct {
	Kind string // "outcome" or "step".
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
	Rule        string
	Graph       string // The digest of the graph bytes (D-6).
	Table       string // The digest of the table bytes (D-6).
	State       State
	Answer      string // Empty when the request had no member answer.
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
		return w.raw(`}`).buf
	}
	w.raw(`,"warnings":[`)
	for i, warning := range r.Warnings {
		w.comma(i).raw(`{"code":`).str(warning.Code).raw(`,"outcome":`).str(warning.Outcome).raw(`}`)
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
	if r.Receipt != nil {
		w.raw(`,"receipt":`).receipt(r.Receipt)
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
	w.raw(`{"vazhi":"receipt/1","rule":`).str(c.Rule).raw(`,"graph":`).str(c.Graph).raw(`,"table":`).str(c.Table)
	w.raw(`,"state":{"met":`).strs(c.State.Met).raw(`,"ruled_out":`).strs(c.State.RuledOut).raw(`}`)
	if c.Answer != "" {
		w.raw(`,"answer":`).str(c.Answer)
	}
	w.raw(`,"unavailable":`).strs(c.Unavailable).raw(`,"policy":`).str(c.Policy).raw(`,"list":`).list(c.List)
	if c.Suggested != nil {
		w.raw(`,"suggested":`).strs(c.Suggested)
	}
	return w.raw(`}`)
}
