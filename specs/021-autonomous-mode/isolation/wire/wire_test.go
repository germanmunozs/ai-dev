package wire

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestFrames(t *testing.T) {
	var b bytes.Buffer
	w := NewWriter(&b)
	big := bytes.Repeat([]byte("x"), MaxPayload+10)
	if _, err := w.Stream(Seed).Write(big); err != nil {
		t.Fatal(err)
	}
	if err := w.Write(Seed, nil); err != nil {
		t.Fatal(err)
	}
	if err := w.Write(Seed, big); err == nil {
		t.Fatal("an oversized frame was written")
	}
	var got []byte
	for {
		k, p, err := Read(&b)
		if err != nil || k != Seed {
			t.Fatal(k, err)
		}
		if len(p) == 0 {
			break
		}
		got = append(got, p...)
	}
	if !bytes.Equal(got, big) {
		t.Fatal("the stream changed")
	}
	if _, _, err := Read(&b); err != io.EOF {
		t.Fatal(err)
	}
	if _, _, err := Read(bytes.NewReader([]byte{'S', 0, 0, 0, 9, 1})); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
	if _, _, err := Read(bytes.NewReader([]byte{'S', 0xff, 0, 0, 0})); err == nil {
		t.Fatal("an oversized frame was read")
	}
}
