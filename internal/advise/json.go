package advise

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode/utf16"
)

// node is a decoded JSON value that keeps object members in file order, so
// an addition can preserve every existing member (research R-09).
type node struct {
	kind  byte // 'o' object, 'a' array, 's' string, 'n' number, 'b' bool, 'z' null
	keys  []string
	vals  []*node
	items []*node
	str   string
	num   json.Number
	b     bool
}

const maxJSONDepth = 64

var (
	errInvalidJSON     = errors.New("invalid_json")
	errDuplicateMember = errors.New("duplicate_member")
)

// decodeStrict decodes one JSON document. A member repeated, or repeated
// with another letter case, is duplicate_member; anything else that is not a
// single valid document is invalid_json (research R-02).
//
// A \u escape of a lone UTF-16 surrogate is invalid_json too: Go would
// decode it to U+FFFD, so re-encoding the file would change that string's
// meaning (review L1).
func decodeStrict(data []byte) (*node, error) {
	if loneSurrogate(data) {
		return nil, errInvalidJSON
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	n, err := decodeValue(dec, 0)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errInvalidJSON
	}
	return n, nil
}

// loneSurrogate reports a \u escape of a high surrogate not followed by an
// escaped low surrogate, or of a low surrogate on its own. Escapes occur
// only inside strings, and an escaped backslash is skipped whole.
func loneSurrogate(data []byte) bool {
	escape := func(i int) (rune, bool) {
		if i+6 > len(data) || data[i] != '\\' || data[i+1] != 'u' {
			return 0, false
		}
		v, err := strconv.ParseUint(string(data[i+2:i+6]), 16, 16)
		return rune(v), err == nil
	}
	for i := 0; i < len(data); i++ {
		if data[i] != '\\' {
			continue
		}
		c, ok := escape(i)
		switch {
		case !ok:
			i++ // a two-character escape such as \\ or \n
		case utf16.IsSurrogate(c) && c < 0xdc00:
			low, ok := escape(i + 6)
			if !ok || !utf16.IsSurrogate(low) || low < 0xdc00 {
				return true
			}
			i += 11
		case utf16.IsSurrogate(c):
			return true
		default:
			i += 5
		}
	}
	return false
}

func decodeValue(dec *json.Decoder, depth int) (*node, error) {
	if depth > maxJSONDepth {
		return nil, errInvalidJSON
	}
	tok, err := dec.Token()
	if err != nil {
		return nil, errInvalidJSON
	}
	switch v := tok.(type) {
	case json.Delim:
		switch v {
		case '{':
			n := &node{kind: 'o'}
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return nil, errInvalidJSON
				}
				key, ok := keyTok.(string)
				if !ok {
					return nil, errInvalidJSON
				}
				for _, existing := range n.keys {
					if strings.EqualFold(existing, key) {
						return nil, errDuplicateMember
					}
				}
				val, err := decodeValue(dec, depth+1)
				if err != nil {
					return nil, err
				}
				n.keys = append(n.keys, key)
				n.vals = append(n.vals, val)
			}
			if _, err := dec.Token(); err != nil {
				return nil, errInvalidJSON
			}
			return n, nil
		case '[':
			n := &node{kind: 'a'}
			for dec.More() {
				item, err := decodeValue(dec, depth+1)
				if err != nil {
					return nil, err
				}
				n.items = append(n.items, item)
			}
			if _, err := dec.Token(); err != nil {
				return nil, errInvalidJSON
			}
			return n, nil
		}
		return nil, errInvalidJSON
	case string:
		return &node{kind: 's', str: v}, nil
	case json.Number:
		return &node{kind: 'n', num: v}, nil
	case bool:
		return &node{kind: 'b', b: v}, nil
	case nil:
		return &node{kind: 'z'}, nil
	}
	return nil, errInvalidJSON
}

// member returns the value of the object member named key, exactly.
func (n *node) member(key string) *node {
	if n == nil || n.kind != 'o' {
		return nil
	}
	for i, k := range n.keys {
		if k == key {
			return n.vals[i]
		}
	}
	return nil
}

func (n *node) isTrue() bool           { return n != nil && n.kind == 'b' && n.b }
func (n *node) isString(s string) bool { return n != nil && n.kind == 's' && n.str == s }

// pointer builds a JSON pointer (RFC 6901) from member names and indexes.
func pointer(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		b.WriteByte('/')
		b.WriteString(strings.NewReplacer("~", "~0", "/", "~1").Replace(p))
	}
	return b.String()
}
