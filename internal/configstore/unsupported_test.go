package configstore

import (
	"strings"
	"testing"
)

// Outside macOS, Linux and Windows, writing always fails closed
// (F011-FR-007, F020-FR-001).
func TestUnsupportedStoreAlwaysFails(t *testing.T) {
	written, warnings := unsupportedStore{}.Write([]byte("x"))
	if written || len(warnings) != 1 || !strings.Contains(warnings[0], "macOS, Linux and Windows") {
		t.Fatalf("written=%v warnings=%v", written, warnings)
	}
}
