package core

import "slices"

// maxNotesFiles is the limit of the notes files of a version record (W-6).
const maxNotesFiles = 16

// VersionFiles has the optional inputs of check-version (W-7). Notes has the bytes of each notes file by its role. Each
// other member is nil when the call does not have the file.
type VersionFiles struct {
	Notes                           map[string][]byte
	Scenarios, Base, BaseGraph, Map []byte
}

// VersionFile is a file that a version record names: the name of its input, and its digest (W-8). Role is empty for a
// file that is not a notes file.
type VersionFile struct {
	Input, Role, Digest string
}

// versionRecord is a version record with a correct shape (W-1, W-2, W-6). base, scenarios and changes are nil when the
// record does not have the member.
type versionRecord struct {
	rule, graph, table       string
	base, scenarios, changes *string
	notes                    map[string]string // The digest of each role.
}

// CheckVersion does the operation check-version (W-3, W-8).
func CheckVersion(graph, table, record []byte, files VersionFiles) Result {
	g, refusal := readPair(graph, table)
	if refusal != nil {
		return *refusal
	}
	r, refusal := readRecord(record, "request")
	if refusal != nil {
		return *refusal
	}
	if r.rule != "1" && r.rule != "2" {
		return *refuse("request", "unknown-rule")
	}
	if r.graph != digest(graph) {
		return *refuse("request", "graph-mismatch")
	}
	if r.table != digest(table) {
		return *refuse("request", "table-mismatch")
	}
	if refusal := g.checkVersionFiles(r, files); refusal != nil {
		return *refusal
	}
	result := g.ok()
	result.Version = digest(record)
	result.Absent = r.absent(files)
	return result
}

// readRecord does the checks of W-3 on a record, without the rule and the digests of the pair.
func readRecord(data []byte, input string) (*versionRecord, *Result) {
	top, refusal := readFile(data, input, "version/1")
	if refusal != nil {
		return nil, refusal
	}
	members, ok := object(top, "vazhi", "rule", "graph", "table", "reason", "evidence", "base?", "author?", "date?", "summary?",
		"notes?", "scenarios?", "map?")
	r := &versionRecord{rule: text(members, "rule", &ok), graph: text(members, "graph", &ok), table: text(members, "table", &ok),
		base: optional(members, "base", &ok), scenarios: optional(members, "scenarios", &ok), changes: optional(members, "map", &ok),
		notes: map[string]string{}}
	reason := text(members, "reason", &ok)
	optional(members, "author", &ok)
	optional(members, "date", &ok)
	optional(members, "summary", &ok)
	evidence := members["evidence"]
	ok = ok && validDigest(r.graph) && validDigest(r.table) &&
		slices.Contains([]string{"research", "observation", "report", "operation", "correction"}, reason) && evidence.kind == kindArray
	for _, d := range []*string{r.base, r.scenarios, r.changes} {
		ok = ok && (d == nil || validDigest(*d))
	}
	ok = ok && (r.changes == nil || r.base != nil)
	for _, item := range evidence.items {
		entry, valid := object(item, "kind", "digest")
		kind := text(entry, "kind", &valid)
		digest := text(entry, "digest", &valid)
		ok = ok && valid && validDigest(digest) && slices.Contains([]string{"survey", "observation", "comparison", "report", "test"}, kind)
	}
	if notes, has := members["notes"]; has {
		ok = ok && notes.kind == kindArray && len(notes.items) <= maxNotesFiles
		for _, item := range notes.items {
			entry, valid := object(item, "role", "digest")
			role, digest := text(entry, "role", &valid), text(entry, "digest", &valid)
			_, twice := r.notes[role]
			ok = ok && valid && validID(role) && validDigest(digest) && !twice
			r.notes[role] = digest
		}
	}
	if !ok {
		return nil, refuse(input, "invalid-version")
	}
	return r, nil
}

// checkVersionFiles does the checks of W-8 on the given files. g is the graph of the pair.
func (g *graph) checkVersionFiles(r *versionRecord, files VersionFiles) *Result {
	for _, role := range sortedKeys(files.Notes) {
		if refusal := g.checkNotesFile(r, role, files.Notes[role]); refusal != nil {
			refusal.Input = "notes_files"
			if validID(role) {
				refusal.Role = role
			}
			return refusal
		}
	}
	if files.Scenarios != nil {
		if refusal := matches("scenarios", files.Scenarios, r.scenarios); refusal != nil {
			return refusal
		}
		if _, refusal := readScenarios(files.Scenarios); refusal != nil {
			return refusal
		}
	}
	var base *versionRecord
	if files.Base != nil {
		refusal := matches("base", files.Base, r.base)
		if refusal == nil {
			base, refusal = readRecord(files.Base, "base")
		}
		if refusal != nil {
			return refusal
		}
	}
	old := &graph{}
	if files.BaseGraph != nil {
		if base == nil {
			return refuse("base_graph", "missing-file")
		}
		if refusal := matches("base_graph", files.BaseGraph, &base.graph); refusal != nil {
			return refusal
		}
		if refusal := old.readGraph(files.BaseGraph); refusal != nil {
			refusal.Input = "base_graph"
			return refusal
		}
	}
	if files.Map == nil {
		return nil
	}
	if r.changes != nil && (base == nil || files.BaseGraph == nil) {
		return refuse("map", "missing-file")
	}
	if refusal := matches("map", files.Map, r.changes); refusal != nil {
		return refusal
	}
	_, refusal := readMap(files.Map, old, g, base.graph, r.graph)
	return refusal
}

func (g *graph) checkNotesFile(r *versionRecord, role string, data []byte) *Result {
	var want *string
	if d, has := r.notes[role]; has {
		want = &d
	}
	if refusal := matches("notes_files", data, want); refusal != nil {
		return refusal
	}
	_, refusal := g.readNotes(data)
	return refusal
}

// matches tells if a record names the file of an input, and if the file has the digest of the record (W-8).
func matches(input string, data []byte, want *string) *Result {
	if want == nil {
		return refuse(input, "unnamed-file")
	}
	if digest(data) != *want {
		return refuse(input, "file-mismatch")
	}
	return nil
}

// absent gives the files that the record names and that the call does not have, in the order of W-8.
func (r *versionRecord) absent(files VersionFiles) []VersionFile {
	out := []VersionFile{}
	for _, role := range sortedKeys(r.notes) {
		if _, has := files.Notes[role]; !has {
			out = append(out, VersionFile{"notes_files", role, r.notes[role]})
		}
	}
	for _, f := range []struct {
		input  string
		digest *string
		data   []byte
	}{{"scenarios", r.scenarios, files.Scenarios}, {"base", r.base, files.Base}, {"map", r.changes, files.Map}} {
		if f.digest != nil && f.data == nil {
			out = append(out, VersionFile{f.input, "", *f.digest})
		}
	}
	return out
}

// sortedKeys gives the keys of a map in byte order. The order of a Go map is random.
func sortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
