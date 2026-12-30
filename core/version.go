package core

import "slices"

// CheckVersion checks a version record against the exact graph and table bytes (W-1 to W-4).
func CheckVersion(graph, table, record []byte) Result {
	g, refusal := readPair(graph, table)
	if refusal != nil {
		return *refusal
	}
	top, refusal := readFile(record, "request", "version/1")
	if refusal != nil {
		return *refusal
	}
	members, ok := object(top, "vazhi", "rule", "graph", "table", "reason", "evidence", "base?", "author?", "date?", "summary?")
	rule := text(members, "rule", &ok)
	graphDigest := text(members, "graph", &ok)
	tableDigest := text(members, "table", &ok)
	reason := text(members, "reason", &ok)
	base := optional(members, "base", &ok)
	optional(members, "author", &ok)
	optional(members, "date", &ok)
	optional(members, "summary", &ok)
	evidence := members["evidence"]
	ok = ok && validDigest(graphDigest) && validDigest(tableDigest) && (base == nil || validDigest(*base)) &&
		slices.Contains([]string{"research", "observation", "report", "operation", "correction"}, reason) && evidence.kind == kindArray
	for _, item := range evidence.items {
		entry, valid := object(item, "kind", "digest")
		kind := text(entry, "kind", &valid)
		digest := text(entry, "digest", &valid)
		ok = ok && valid && validDigest(digest) && slices.Contains([]string{"survey", "observation", "comparison", "report", "test"}, kind)
	}
	if !ok {
		return *refuse("request", "invalid-version")
	}
	if rule != "1" && rule != "2" {
		return *refuse("request", "unknown-rule")
	}
	if graphDigest != digest(graph) {
		return *refuse("request", "graph-mismatch")
	}
	if tableDigest != digest(table) {
		return *refuse("request", "table-mismatch")
	}
	result := g.ok()
	result.Version = digest(record)
	return result
}
