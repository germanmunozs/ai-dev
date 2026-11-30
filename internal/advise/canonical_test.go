package advise

import (
	"bytes"
	"testing"
)

func TestCanonical(t *testing.T) {
	type inner struct {
		B string   `json:"b"`
		A []string `json:"a"`
	}
	type outer struct {
		Z     string  `json:"z"`
		Y     inner   `json:"y"`
		Empty []int   `json:"empty"`
		Null  *string `json:"null"`
	}
	v := outer{Z: "<&>\u2028", Y: inner{B: "x", A: nonNil[string](nil)}, Empty: nonNil[int](nil)}
	got := canonical(v)
	// encoding/json always escapes U+2028 and U+2029 (they end lines in
	// JavaScript); the escape is deterministic, so SC-005 holds.
	want := []byte(`{"z":"<&>` + "\\u2028" + `","y":{"b":"x","a":[]},"empty":[],"null":null}` + "\n")
	if !bytes.Equal(got, want) {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
	if !bytes.Equal(canonical(v), got) {
		t.Fatal("repeated encoding differs")
	}
}
