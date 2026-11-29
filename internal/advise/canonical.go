package advise

import (
	"bytes"
	"encoding/json"
)

// canonical encodes v as one compact JSON line with a final newline. The
// member order is the struct field order, and HTML characters are kept
// literal, so equal values always give equal bytes (research R-08, R-11).
// Callers keep slices non-nil, so empty arrays encode as [].
func canonical(v any) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		// Every value encoded here is built from plain structs, strings
		// and slices, which cannot fail to encode.
		panic("advise: canonical encoding failed: " + err.Error())
	}
	return buf.Bytes()
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
