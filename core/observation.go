package core

import (
	"math/big"
	"slices"
	"strings"
)

// versionKey binds each observation and count to exact pair bytes (O-1).
type versionKey struct{ Rule, Graph, Table string }

type countRow struct {
	Key   []string
	Count string
}
type ObservationAggregate struct {
	Key    versionKey
	Counts []countRow
}
type viewCell struct{ Step, Cell, Count string }
type ObservationView struct {
	Key       versionKey
	Breakdown string
	Cells     []viewCell
}

type counts map[string]*big.Int

func countKey(parts ...string) string { return strings.Join(parts, "\x00") }
func (c counts) get(parts ...string) *big.Int {
	if n := c[countKey(parts...)]; n != nil {
		return n
	}
	return zero.n
}
func (c counts) add(n *big.Int, parts ...string) {
	if n.Sign() == 0 {
		return
	}
	key := countKey(parts...)
	c[key] = new(big.Int).Add(c.get(parts...), n)
}
func (c counts) inc(parts ...string) { c.add(one.n, parts...) }

func parseCount(s string) (*big.Int, bool) {
	if len(s) == 0 || (len(s) > 1 && s[0] == '0') {
		return nil, false
	}
	for _, digit := range s {
		if digit < '0' || digit > '9' {
			return nil, false
		}
	}
	return new(big.Int).SetString(s, 10)
}
func isPosition(s string) bool {
	n, ok := parseCount(s)
	return ok && n.Sign() > 0 && n.IsInt64() && n.Int64() <= maxItems
}
func keyShape(m map[string]value, ok *bool) versionKey {
	key := versionKey{text(m, "rule", ok), text(m, "graph", ok), text(m, "table", ok)}
	*ok = *ok && validDigest(key.Graph) && validDigest(key.Table)
	return key
}
func (k versionKey) check(graph, table []byte) *Result {
	if k.Rule != "1" && k.Rule != "2" {
		return refuse("request", "unknown-rule")
	}
	if k.Graph != digest(graph) {
		return refuse("request", "graph-mismatch")
	}
	if k.Table != digest(table) {
		return refuse("request", "table-mismatch")
	}
	return nil
}
func declared(ids []string, index map[string]int, sorted bool) bool {
	seen := make(map[string]bool, len(ids))
	for i, id := range ids {
		if _, ok := index[id]; !ok || seen[id] || (sorted && i > 0 && ids[i-1] >= id) {
			return false
		}
		seen[id] = true
	}
	return true
}
func subset(part, whole []string) bool {
	set := make(map[string]bool, len(whole))
	for _, id := range whole {
		set[id] = true
	}
	for _, id := range part {
		if !set[id] {
			return false
		}
	}
	return true
}
func metResult(s string) bool { return s == "met" || s == "not-met" }
func (g *graph) directNeeds(id string) []string {
	set := map[string]bool{}
	for _, group := range g.outcomes[g.outcome[id]].groups {
		for _, need := range group.ids {
			set[need] = true
		}
	}
	ids := make([]string, 0, len(set))
	for id := range set {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}
func (g *graph) answerID(id string) bool {
	i, ok := g.outcome[id]
	return ok && g.outcomes[i].questionText != nil
}

var actionCells = []string{"listed-offered", "listed-not-offered", "unlisted-offered", "unlisted-not-offered"}
var actionMetrics = []string{"done", "successful", "cost-known", "cost-millionths"}
var responseMetrics = []string{"possible", "listed", "suggested", "offered"}
var observationOperations = []string{"check", "act", "rank", "explain", "suggest", "replay", "compare", "check-version", "aggregate", "add-aggregates", "aggregate-view", "check-export", "check-notes", "migrate"}
var stepSubjectReasons = []string{"unknown-step", "step-not-possible", "not-in-list", "not-best", "removed-step"}
var outcomeSubjectReasons = []string{"unknown-outcome", "cycle", "unfolded-size-exceeded", "question-worth-no-path", "focus-worth-no-path", "state-conflict", "not-an-answer-outcome", "not-a-focus-outcome", "absent-value", "worth-present"}
var eitherSubjectReasons = []string{"duplicate-id", "unknown-table-id", "missing-probability", "outside-range", "still-declared", "missing-entry"}
var plainReasons = []string{"file-too-large", "invalid-json", "unknown-format", "invalid-shape", "invalid-id", "invalid-number", "too-many-items", "work-limit-exceeded", "invalid-request", "unknown-policy", "invalid-receipt", "unknown-rule", "graph-mismatch", "table-mismatch", "list-mismatch", "receipt-complete", "step-expected", "invalid-version", "unnamed-file", "missing-file", "file-mismatch", "invalid-observation", "aggregate-version-mismatch", "invalid-aggregate", "invalid-aggregate-view", "invalid-export", "invalid-date"}

func (g *graph) refusalKey(key []string) bool {
	if len(key) < 4 || !slices.Contains(observationOperations, key[1]) {
		return false
	}
	if slices.Contains(plainReasons, key[2]) {
		return len(key) == 4 && key[3] == "none"
	}
	either := slices.Contains(eitherSubjectReasons, key[2])
	step := either || slices.Contains(stepSubjectReasons, key[2])
	outcome := either || slices.Contains(outcomeSubjectReasons, key[2])
	if !step && !outcome {
		return false
	}
	if key[3] == "withheld" {
		return len(key) == 4
	}
	if len(key) != 6 || key[3] != "declared" {
		return false
	}
	if key[4] == "step" && step {
		_, ok := g.step[key[5]]
		return ok
	}
	if key[4] == "outcome" && outcome {
		_, ok := g.outcome[key[5]]
		return ok
	}
	return false
}

// addRecord validates one closed record and adds its exact contributions (O-1 to O-5).
func (g *graph) addRecord(c counts, key versionKey, v value) *Result {
	kind, _ := v.get("kind")
	names := []string{"vazhi", "rule", "graph", "table", "kind"}
	switch kind.str {
	case "response":
		names = append(names, "possible", "list", "suggested", "offered")
	case "step":
		names = append(names, "step", "position", "offered", "result", "cost?")
	case "end":
		names = append(names, "outcome", "result", "needs")
	case "question":
		names = append(names, "answer")
	case "refusal":
		names = append(names, "operation", "reason", "subject_status", "subject?")
	default:
		return refuse("request", "invalid-observation")
	}
	m, ok := object(v, names...)
	marker := text(m, "vazhi", &ok)
	actual := keyShape(m, &ok)
	if !ok || marker != "observation/1" || kind.kind != kindString {
		return refuse("request", "invalid-observation")
	}
	if actual != key {
		return refuse("request", "aggregate-version-mismatch")
	}
	switch kind.str {
	case "response":
		possible := texts(m["possible"], &ok)
		listed := texts(m["list"], &ok)
		suggested := texts(m["suggested"], &ok)
		offered := texts(m["offered"], &ok)
		ok = ok && declared(possible, g.step, true) && declared(listed, g.step, false) && declared(offered, g.step, true) && len(suggested) <= 1 && subset(listed, possible) && subset(offered, possible) && subset(suggested, listed)
		if ok {
			c.inc("version", "responses")
			if len(listed) == 0 {
				c.inc("version", "empty-lists")
			}
			for _, id := range possible {
				c.inc("step", id, "possible")
			}
			for i, id := range listed {
				c.inc("step", id, "listed")
				c.inc("position", id, big.NewInt(int64(i+1)).String())
			}
			for _, id := range suggested {
				c.inc("step", id, "suggested")
			}
			for _, id := range offered {
				c.inc("step", id, "offered")
			}
		}
	case "step":
		id := text(m, "step", &ok)
		position := text(m, "position", &ok)
		offered := text(m, "offered", &ok)
		result := text(m, "result", &ok)
		cost := optional(m, "cost", &ok)
		_, known := g.step[id]
		ok = ok && known && (position == "unlisted" || isPosition(position)) && (offered == "yes" || offered == "no") && metResult(result)
		var millionths *big.Int
		if cost != nil {
			d, valid := decimal(*cost, &zero, false)
			ok = ok && valid
			if valid {
				millionths = new(big.Int).Mul(d.n, pow10(6-d.scale))
			}
		}
		if ok {
			cell := "listed"
			if position == "unlisted" {
				cell = "unlisted"
			}
			if offered == "yes" {
				cell += "-offered"
			} else {
				cell += "-not-offered"
			}
			add := func(metric string, n *big.Int) { c.add(n, "step", id, metric); c.add(n, "action", id, cell, metric) }
			add("done", one.n)
			if result == "met" {
				add("successful", one.n)
			}
			if cost != nil {
				add("cost-known", one.n)
				add("cost-millionths", millionths)
			}
		}
	case "end":
		id := text(m, "outcome", &ok)
		result := text(m, "result", &ok)
		_, known := g.outcome[id]
		ok = ok && known && metResult(result) && m["needs"].kind == kindArray
		if ok {
			want := g.directNeeds(id)
			got := m["needs"].items
			ok = len(want) == len(got)
			met := map[string]bool{}
			for i, need := range got {
				fields, shape := object(need, "outcome", "result")
				nid := text(fields, "outcome", &shape)
				nr := text(fields, "result", &shape)
				ok = ok && shape && i < len(want) && nid == want[i] && metResult(nr)
				if nr == "met" {
					met[nid] = true
				}
			}
			if ok {
				c.inc("outcome", id, "ended")
				if result == "met" {
					c.inc("outcome", id, "met")
				}
				all := true
				for _, group := range g.outcomes[g.outcome[id]].groups {
					satisfied := !group.any
					for _, need := range group.ids {
						if group.any {
							satisfied = satisfied || met[need]
						} else {
							satisfied = satisfied && met[need]
						}
					}
					all = all && satisfied
				}
				if all {
					c.inc("outcome", id, "all-needs-met")
				}
				for need := range met {
					c.inc("need-met", id, need)
				}
			}
		}
	case "question":
		answer := texts(m["answer"], &ok)
		ok = ok && len(answer) <= 1 && (len(answer) == 0 || g.answerID(answer[0]))
		if ok {
			c.inc(append([]string{"question"}, answer...)...)
		}
	case "refusal":
		parts := []string{"refusal", text(m, "operation", &ok), text(m, "reason", &ok), text(m, "subject_status", &ok)}
		if subject, present := m["subject"]; present {
			fields, shape := object(subject, "kind", "id")
			parts = append(parts, text(fields, "kind", &shape), text(fields, "id", &shape))
			ok = ok && shape
		}
		ok = ok && g.refusalKey(parts)
		if ok {
			c.inc(parts...)
		}
	}
	if !ok {
		return refuse("request", "invalid-observation")
	}
	return nil
}

// Aggregate counts a batch of permitted synthetic or caller-supplied observations (O-1 to O-6).
func Aggregate(graph, table, request []byte) Result {
	g, refusal := readPair(graph, table)
	if refusal != nil {
		return *refusal
	}
	top, refusal := readFile(request, "request", "observations/1")
	if refusal != nil {
		return *refusal
	}
	m, ok := object(top, "vazhi", "rule", "graph", "table", "records")
	key := keyShape(m, &ok)
	if !ok || m["records"].kind != kindArray {
		return *refuse("request", "invalid-observation")
	}
	if refusal := key.check(graph, table); refusal != nil {
		return *refusal
	}
	c := counts{}
	for _, record := range m["records"].items {
		if refusal := g.addRecord(c, key, record); refusal != nil {
			return *refusal
		}
	}
	return g.aggregateResult(key, c)
}

func (g *graph) aggregateResult(key versionKey, c counts) Result {
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	rows := make([]countRow, 0, len(keys))
	for _, k := range keys {
		rows = append(rows, countRow{strings.Split(k, "\x00"), c[k].String()})
	}
	result := g.ok()
	result.Aggregate = &ObservationAggregate{key, rows}
	if len(result.JSON()) > maxBytes {
		return *refuse("request", "file-too-large")
	}
	return result
}

// validCountKey checks the closed key grammar, including graph IDs (O-6).
func (g *graph) validCountKey(k []string) bool {
	if len(k) == 0 {
		return false
	}
	switch k[0] {
	case "version":
		return len(k) == 2 && (k[1] == "responses" || k[1] == "empty-lists")
	case "step", "position", "action":
		if len(k) < 3 {
			return false
		}
		if _, ok := g.step[k[1]]; !ok {
			return false
		}
		switch k[0] {
		case "step":
			return len(k) == 3 && (slices.Contains(responseMetrics, k[2]) || slices.Contains(actionMetrics, k[2]))
		case "position":
			return len(k) == 3 && isPosition(k[2])
		case "action":
			return len(k) == 4 && slices.Contains(actionCells, k[2]) && slices.Contains(actionMetrics, k[3])
		}
	case "outcome", "need-met":
		if len(k) != 3 {
			return false
		}
		if _, ok := g.outcome[k[1]]; !ok {
			return false
		}
		if k[0] == "outcome" {
			return slices.Contains([]string{"ended", "met", "all-needs-met"}, k[2])
		}
		return slices.Contains(g.directNeeds(k[1]), k[2])
	case "question":
		return len(k) == 1 || (len(k) == 2 && g.answerID(k[1]))
	case "refusal":
		return g.refusalKey(k)
	}
	return false
}

func (g *graph) readAggregate(v value, graph, table []byte) (versionKey, counts, *Result) {
	m, ok := object(v, "vazhi", "rule", "graph", "table", "counts")
	marker := text(m, "vazhi", &ok)
	key := keyShape(m, &ok)
	if !ok || marker != "aggregate/1" || m["counts"].kind != kindArray {
		return key, nil, refuse("request", "invalid-aggregate")
	}
	if refusal := key.check(graph, table); refusal != nil {
		return key, nil, refusal
	}
	c := counts{}
	previous := ""
	for _, row := range m["counts"].items {
		fields, shape := object(row, "key", "count")
		parts := texts(fields["key"], &shape)
		n, valid := parseCount(text(fields, "count", &shape))
		joined := countKey(parts...)
		if !shape || !valid || n.Sign() == 0 || joined <= previous || !g.validCountKey(parts) {
			return key, nil, refuse("request", "invalid-aggregate")
		}
		previous = joined
		c[joined] = n
	}
	if !g.validTotals(c) {
		return key, nil, refuse("request", "invalid-aggregate")
	}
	return key, c, nil
}

func (g *graph) validTotals(c counts) bool {
	le := func(a, b *big.Int) bool { return a.Cmp(b) <= 0 }
	responses := c.get("version", "responses")
	if !le(c.get("version", "empty-lists"), responses) {
		return false
	}
	positions := counts{}
	for key, n := range c {
		p := strings.Split(key, "\x00")
		if p[0] == "position" {
			positions.add(n, p[1])
		}
	}
	for _, s := range g.steps {
		id := s.id
		possible := c.get("step", id, "possible")
		listed := c.get("step", id, "listed")
		if !le(possible, responses) || !le(listed, possible) || !le(c.get("step", id, "suggested"), listed) || !le(c.get("step", id, "offered"), possible) || positions.get(id).Cmp(listed) != 0 {
			return false
		}
		for _, metric := range actionMetrics {
			total := new(big.Int)
			for _, cell := range actionCells {
				total.Add(total, c.get("action", id, cell, metric))
			}
			if total.Cmp(c.get("step", id, metric)) != 0 {
				return false
			}
		}
		for _, cell := range actionCells {
			done := c.get("action", id, cell, "done")
			known := c.get("action", id, cell, "cost-known")
			if !le(c.get("action", id, cell, "successful"), done) || !le(known, done) || !le(c.get("action", id, cell, "cost-millionths"), new(big.Int).Mul(known, big.NewInt(999999999999999))) {
				return false
			}
		}
	}
	for _, o := range g.outcomes {
		ended := c.get("outcome", o.id, "ended")
		if !le(c.get("outcome", o.id, "met"), ended) || !le(c.get("outcome", o.id, "all-needs-met"), ended) {
			return false
		}
		for _, need := range g.directNeeds(o.id) {
			if !le(c.get("need-met", o.id, need), ended) {
				return false
			}
		}
	}
	return true
}

// AddAggregates adds full counts of one version; views cannot enter a sum (O-7).
func AddAggregates(graph, table, request []byte) Result {
	g, refusal := readPair(graph, table)
	if refusal != nil {
		return *refusal
	}
	top, refusal := readInput(request, "request")
	if refusal != nil {
		return *refusal
	}
	m, ok := object(top, "a", "b")
	if !ok {
		return *refuse("request", "invalid-aggregate")
	}
	key, a, refusal := g.readAggregate(m["a"], graph, table)
	if refusal != nil {
		return *refusal
	}
	other, b, refusal := g.readAggregate(m["b"], graph, table)
	if refusal != nil {
		return *refusal
	}
	if key != other {
		return *refuse("request", "aggregate-version-mismatch")
	}
	for k, n := range b {
		a.add(n, strings.Split(k, "\x00")...)
	}
	return g.aggregateResult(key, a)
}

func eventCount(c counts, step, breakdown, cell string) *big.Int {
	if breakdown == "step-by-result" {
		successful := c.get("step", step, "successful")
		if cell == "met" {
			return successful
		}
		return new(big.Int).Sub(c.get("step", step, "done"), successful)
	}
	if cell == "offered" {
		return new(big.Int).Add(c.get("action", step, "listed-offered", "done"), c.get("action", step, "unlisted-offered", "done"))
	}
	return new(big.Int).Add(c.get("action", step, "listed-not-offered", "done"), c.get("action", step, "unlisted-not-offered", "done"))
}

// AggregateView suppresses cells when either supplied distinct count or event count is small (O-8).
func AggregateView(graph, table, request []byte) Result {
	g, refusal := readPair(graph, table)
	if refusal != nil {
		return *refusal
	}
	top, refusal := readInput(request, "request")
	if refusal != nil {
		return *refusal
	}
	m, ok := object(top, "aggregate", "breakdown", "minimum_release", "distinct")
	breakdown := text(m, "breakdown", &ok)
	minimum, valid := parseCount(text(m, "minimum_release", &ok))
	ok = ok && valid && minimum.Sign() > 0 && m["distinct"].kind == kindArray && (breakdown == "step-by-offer" || breakdown == "step-by-result")
	if !ok {
		return *refuse("request", "invalid-aggregate-view")
	}
	key, c, refusal := g.readAggregate(m["aggregate"], graph, table)
	if refusal != nil {
		return *refusal
	}
	cells := []string{"not-offered", "offered"}
	if breakdown == "step-by-result" {
		cells = []string{"met", "not-met"}
	}
	distinct := map[string]*big.Int{}
	for _, row := range m["distinct"].items {
		fields, shape := object(row, "step", "cell", "count")
		step := text(fields, "step", &shape)
		cell := text(fields, "cell", &shape)
		n, valid := parseCount(text(fields, "count", &shape))
		_, known := g.step[step]
		k := countKey(step, cell)
		if !shape || !valid || !known || !slices.Contains(cells, cell) || distinct[k] != nil || n.Cmp(eventCount(c, step, breakdown, cell)) > 0 {
			return *refuse("request", "invalid-aggregate-view")
		}
		distinct[k] = n
	}
	if len(distinct) != 2*len(g.steps) {
		return *refuse("request", "invalid-aggregate-view")
	}
	steps := make([]string, 0, len(g.steps))
	for _, s := range g.steps {
		steps = append(steps, s.id)
	}
	slices.Sort(steps)
	view := &ObservationView{Key: key, Breakdown: breakdown, Cells: []viewCell{}}
	for _, step := range steps {
		for _, cell := range cells {
			count := eventCount(c, step, breakdown, cell)
			shown := "small"
			if count.Cmp(minimum) >= 0 && distinct[countKey(step, cell)].Cmp(minimum) >= 0 {
				shown = count.String()
			}
			view.Cells = append(view.Cells, viewCell{step, cell, shown})
		}
	}
	result := g.ok()
	result.View = view
	return result
}
