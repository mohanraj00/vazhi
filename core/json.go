package core

import (
	"errors"
	"unicode/utf8"
)

const (
	maxBytes = 1 << 20 // C-10: the size of a file, a request or a receipt.
	maxDepth = 8       // C-10, F-4.
)

type kind int

const (
	kindOther  kind = iota // A JSON number, true, false or null (F-3).
	kindString             // The value is the unescaped bytes (N-1).
	kindArray
	kindObject
)

// value is one JSON value. An object keeps the order of its members.
type value struct {
	kind    kind
	str     string
	items   []value
	members []member
}

type member struct {
	name  string
	value value
}

// get gives the member with this name. F-2 makes the name unique.
func (v value) get(name string) (value, bool) {
	for _, m := range v.members {
		if m.name == name {
			return m.value, true
		}
	}
	return value{}, false
}

var errJSON = errors.New("not strict JSON")

type reader struct {
	data []byte
	pos  int
}

// readJSON does check 2 of C-9: strict JSON (F-1), no member name two times (F-2) and the depth limit (F-4).
func readJSON(data []byte) (value, error) {
	// A byte order mark and each byte that is not UTF-8 fail here or at the first token.
	if !utf8.Valid(data) {
		return value{}, errJSON
	}
	r := &reader{data: data}
	v, err := r.value(1)
	if err != nil {
		return value{}, err
	}
	r.space()
	if r.pos != len(r.data) {
		return value{}, errJSON
	}
	return v, nil
}

func (r *reader) space() {
	for r.pos < len(r.data) {
		switch r.data[r.pos] {
		case ' ', '\t', '\n', '\r':
			r.pos++
		default:
			return
		}
	}
}

// peek gives the next byte after the white space, or 0 at the end of the input.
func (r *reader) peek() byte {
	r.space()
	if r.pos < len(r.data) {
		return r.data[r.pos]
	}
	return 0
}

// value reads one value. depth is the depth that an array or an object gets at this position.
func (r *reader) value(depth int) (value, error) {
	switch c := r.peek(); {
	case c == '"':
		s, err := r.string()
		return value{kind: kindString, str: s}, err
	case c == '{' || c == '[':
		// The reader stops at the depth limit, so the input cannot make the call stack deep.
		if depth > maxDepth {
			return value{}, errJSON
		}
		r.pos++
		if c == '{' {
			return r.object(depth)
		}
		return r.array(depth)
	case c == 't':
		return r.literal("true")
	case c == 'f':
		return r.literal("false")
	case c == 'n':
		return r.literal("null")
	default:
		return r.number()
	}
}

func (r *reader) literal(word string) (value, error) {
	if len(r.data)-r.pos < len(word) || string(r.data[r.pos:r.pos+len(word)]) != word {
		return value{}, errJSON
	}
	r.pos += len(word)
	return value{}, nil
}

func (r *reader) digits() int {
	start := r.pos
	for r.pos < len(r.data) && r.data[r.pos] >= '0' && r.data[r.pos] <= '9' {
		r.pos++
	}
	return r.pos - start
}

// number reads the number grammar of RFC 8259. The value is not kept, because F-3 permits no number.
func (r *reader) number() (value, error) {
	if r.pos < len(r.data) && r.data[r.pos] == '-' {
		r.pos++
	}
	start := r.pos
	if n := r.digits(); n == 0 || (n > 1 && r.data[start] == '0') {
		return value{}, errJSON
	}
	if r.pos < len(r.data) && r.data[r.pos] == '.' {
		r.pos++
		if r.digits() == 0 {
			return value{}, errJSON
		}
	}
	if r.pos < len(r.data) && (r.data[r.pos] == 'e' || r.data[r.pos] == 'E') {
		r.pos++
		if r.pos < len(r.data) && (r.data[r.pos] == '+' || r.data[r.pos] == '-') {
			r.pos++
		}
		if r.digits() == 0 {
			return value{}, errJSON
		}
	}
	return value{}, nil
}

func (r *reader) array(depth int) (value, error) {
	v := value{kind: kindArray}
	if r.peek() == ']' {
		r.pos++
		return v, nil
	}
	for {
		item, err := r.value(depth + 1)
		if err != nil {
			return value{}, err
		}
		v.items = append(v.items, item)
		switch r.peek() {
		case ',':
			r.pos++
		case ']':
			r.pos++
			return v, nil
		default:
			return value{}, errJSON
		}
	}
}

func (r *reader) object(depth int) (value, error) {
	v := value{kind: kindObject}
	if r.peek() == '}' {
		r.pos++
		return v, nil
	}
	names := map[string]bool{}
	for {
		if r.peek() != '"' {
			return value{}, errJSON
		}
		name, err := r.string()
		if err != nil || names[name] || r.peek() != ':' {
			return value{}, errJSON
		}
		names[name] = true
		r.pos++
		item, err := r.value(depth + 1)
		if err != nil {
			return value{}, err
		}
		v.members = append(v.members, member{name, item})
		switch r.peek() {
		case ',':
			r.pos++
		case '}':
			r.pos++
			return v, nil
		default:
			return value{}, errJSON
		}
	}
}

// string reads a string from its first quote and gives the unescaped bytes.
func (r *reader) string() (string, error) {
	r.pos++
	var out []byte
	for r.pos < len(r.data) {
		c := r.data[r.pos]
		r.pos++
		switch {
		case c == '"':
			return string(out), nil
		case c < 0x20:
			return "", errJSON
		case c != '\\':
			out = append(out, c)
			continue
		}
		if r.pos == len(r.data) {
			break
		}
		c = r.data[r.pos]
		r.pos++
		switch c {
		case '"', '\\', '/':
			out = append(out, c)
		case 'b':
			out = append(out, '\b')
		case 'f':
			out = append(out, '\f')
		case 'n':
			out = append(out, '\n')
		case 'r':
			out = append(out, '\r')
		case 't':
			out = append(out, '\t')
		case 'u':
			point, ok := r.hex4()
			// F-1: a high surrogate is valid only with a low surrogate immediately after it.
			if ok && point >= 0xD800 && point <= 0xDBFF {
				low, pair := rune(0), false
				if r.pos+1 < len(r.data) && r.data[r.pos] == '\\' && r.data[r.pos+1] == 'u' {
					r.pos += 2
					low, pair = r.hex4()
				}
				ok = pair && low >= 0xDC00 && low <= 0xDFFF
				point = 0x10000 + (point-0xD800)<<10 + (low - 0xDC00)
			} else if point >= 0xDC00 && point <= 0xDFFF {
				ok = false
			}
			if !ok {
				return "", errJSON
			}
			out = utf8.AppendRune(out, point)
		default:
			return "", errJSON
		}
	}
	return "", errJSON
}

func (r *reader) hex4() (rune, bool) {
	if len(r.data)-r.pos < 4 {
		return 0, false
	}
	var point rune
	for _, c := range r.data[r.pos : r.pos+4] {
		switch {
		case c >= '0' && c <= '9':
			point = point<<4 | rune(c-'0')
		case c >= 'a' && c <= 'f':
			point = point<<4 | rune(c-'a'+10)
		case c >= 'A' && c <= 'F':
			point = point<<4 | rune(c-'A'+10)
		default:
			return 0, false
		}
	}
	r.pos += 4
	return point, true
}
