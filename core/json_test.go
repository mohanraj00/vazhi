package core

import (
	"strings"
	"testing"
)

func TestReadJSON(t *testing.T) {
	deep := strings.Repeat("[", maxDepth) + strings.Repeat("]", maxDepth)
	valid := []string{`{}`, ` [ ] `, `"a"`, `-0.5e+10`, `0`, `1E5`, deep, "\t\n\r {\"a\" : [true, false, null, 1]}",
		`{"a":{"a":"\u00e9\n\/\b\f\r\t\"\\\ud83d\ude00"}}`, `"\uD83D\uDE00\u00aF"`}
	for _, text := range valid {
		if _, err := readJSON([]byte(text)); err != nil {
			t.Errorf("readJSON(%q) failed", text)
		}
	}
	invalid := []string{``, ` `, `{} {}`, `{"a":"1","a":"2"}`, `{"a":"1","\u0061":"2"}`, "[" + deep + "]", `01`, `1.`,
		`.5`, `+1`, `1e`, `-`, `[1,]`, `[1 2]`, `{"a"}`, `{"a":"1",}`, `{a:"1"}`, `'a'`, "\"\x01\"", `"\x"`, `"\u12"`,
		`"\u00g0"`, `"\ud83d"`, `"\ude00\ud83d"`, `"\ud83d\u0041"`, `"\ud83d\ud83d"`, "\xef\xbb\xbf{}", "\"\xff\"",
		"\"\xed\xa0\x80\"", "{}\f", "{}\x00", `nul`, `tru`, `"a`, `"a\`, `[`, `{"a":`}
	for _, text := range invalid {
		if _, err := readJSON([]byte(text)); err == nil {
			t.Errorf("readJSON(%q) passed", text)
		}
	}
}

// The value of a string is its bytes after the unescape (N-1), and an object keeps the order of its members.
func TestReadJSONValue(t *testing.T) {
	v, err := readJSON([]byte(`{"b":"\u0041\ud83d\ude00\t","a":["x",1]}`))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := v.get("b")
	a, ok := v.get("a")
	if v.kind != kindObject || v.members[0].name != "b" || b.str != "A\xf0\x9f\x98\x80\t" || !ok || a.kind != kindArray ||
		len(a.items) != 2 || a.items[0].str != "x" || a.items[1].kind != kindOther {
		t.Errorf("readJSON gave %+v", v)
	}
	if _, ok := v.get("c"); ok {
		t.Error("get gave a member that the object does not have")
	}
}
