package app

import (
	"strings"
	"testing"
)

// The screen model itself, on sequences ConPTY writes.
func TestVTScreen(t *testing.T) {
	s := newVTScreen(20, 4)
	s.write([]byte("\x1b[2J\x1b[Hhello\x1b[2;3Hworld\x1b]0;title\x07\x1b[38;5;2m!\x1b[0m"))
	s.write([]byte("\x1b[4;1Habc\x1b[1D\x1b[K"))
	want := "hello\n  world!\n\nab"
	if got := s.text(); got != want {
		t.Fatalf("screen %q, want %q", got, want)
	}
	s.write([]byte("\r\n1\r\n2"))
	if got := s.text(); !strings.HasSuffix(got, "ab\n1\n2") || strings.HasPrefix(got, "hello") {
		t.Fatalf("after scrolling %q", got)
	}
	// A sequence split across reads, and a split UTF-8 character.
	s = newVTScreen(10, 1)
	s.write([]byte("\x1b[1"))
	s.write([]byte(";3Hx\xc3"))
	s.write([]byte("\xb1"))
	if got := s.text(); got != "  xñ" {
		t.Fatalf("split input %q", got)
	}
}
