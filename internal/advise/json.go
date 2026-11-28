package advise

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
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
func decodeStrict(data []byte) (*node, error) {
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
