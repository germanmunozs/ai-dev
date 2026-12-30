package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-dev-isolation-harness/wire"
)

func TestIDMaps(t *testing.T) {
	for _, c := range []struct {
		list []string
		safe bool
	}{
		{[]string{"0:1:1024"}, true},
		{[]string{"0:0:1"}, false},
		{[]string{"0:1:1000", "1000:0:1", "1001:1001:23"}, false},
		{nil, false},
	} {
		if _, safe, err := parseRanges(c.list); err != nil || safe != c.safe {
			t.Errorf("%v: safe %v, %v", c.list, safe, err)
		}
	}
	for _, bad := range []string{"", "0:1", "a:1:2", "0:-1:5"} {
		if _, err := parseRange(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	m := []idRange{{0, 501, 1}, {1, 100000, 65536}}
	if id, ok := hostID(m, 1025); !ok || id != 101024 {
		t.Error(id, ok)
	}
	if _, ok := hostID(m, 70000); ok {
		t.Error("an id outside the map was translated")
	}
	if !overlap([]idRange{{0, 100, 10}}, []idRange{{0, 109, 10}}) || overlap([]idRange{{0, 100, 10}}, []idRange{{0, 110, 10}}) {
		t.Error("overlap")
	}
}

func TestVersion(t *testing.T) {
	for v, want := range map[string]bool{"5.4.0": true, "5.10.1": true, "6.1.2": true, "5.3.9": false, "4.9.3": false, "x": false} {
		if atLeast(v, 5, 4) != want {
			t.Error(v)
		}
	}
}

func TestMounts(t *testing.T) {
	for body, want := range map[string]int{`{"Mounts":[]}`: 0, `{"Mounts":null}`: 0, `{"Mounts":[{"Source":"/Users","Target":"/Users"}]}`: 1} {
		if got, err := parseMounts([]byte(body)); err != nil || len(got) != want {
			t.Error(body, got, err)
		}
	}
	if _, err := parseMounts([]byte(`{}`)); err == nil {
		t.Error("a configuration without Mounts was taken for an empty list")
	}
	table := "22 1 0:20 / /proc rw - proc proc rw\n" +
		"99 1 0:50 / /Users rw,relatime shared:5 - virtiofs a2a0 rw\n"
	if got := hostMounts(table); len(got) != 1 || !strings.Contains(got[0], "/Users") {
		t.Error(got)
	}
}

// TestCollect plays a step against a fake podman client.
func TestCollect(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell")
	}
	play := func(t *testing.T, frames func(*wire.Writer)) (result, error) {
		dir := t.TempDir()
		var b bytes.Buffer
		frames(wire.NewWriter(&b))
		if err := os.WriteFile(filepath.Join(dir, "frames"), b.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		script := "#!/bin/sh\ncat '" + dir + "/frames'\n"
		if err := os.WriteFile(filepath.Join(dir, "podman"), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
		s, err := podman{}.attach(context.Background(), "x")
		if err != nil {
			t.Fatal(err)
		}
		return s.collect(10*time.Second, nil)
	}
	output := func(w *wire.Writer) {
		_ = w.Write(wire.Output, []byte(`{"name":"a","result":"den`))
		_ = w.Write(wire.Output, []byte(`ied"}`+"\n"))
		_ = w.JSON(wire.Limit, map[string]string{"limit": "memory"})
	}
	t.Run("whole", func(t *testing.T) {
		r, err := play(t, func(w *wire.Writer) {
			output(w)
			_ = w.JSON(wire.Terminated, wire.Termination{EndedBy: "agent", Confirmed: true})
			_ = w.Write(wire.Export, []byte("tar"))
			_ = w.Write(wire.Export, nil)
		})
		if err != nil || r.observations()["a"].Result != "denied" || !slices.Equal(r.limits, []string{"memory"}) || string(r.export) != "tar" || !r.t.Confirmed {
			t.Fatalf("%+v %v", r, err)
		}
	})
	t.Run("lost", func(t *testing.T) {
		if _, err := play(t, output); err == nil {
			t.Fatal("a stream without a T frame and an export was accepted")
		}
	})
	t.Run("export cut", func(t *testing.T) {
		if _, err := play(t, func(w *wire.Writer) {
			_ = w.JSON(wire.Terminated, wire.Termination{})
			_ = w.Write(wire.Export, []byte("tar"))
		}); err == nil {
			t.Fatal("a cut export was accepted")
		}
	})
}

func TestReport(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	r, err := newReport("test", filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	r.Facts["f"] = home + "/f"
	r.check("a", "A | b", false, "x", home+"/x")
	r.add("b", "B", statusInfo, "", "")
	if err := r.save(); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"report.md", "report.json"} {
		b, err := os.ReadFile(filepath.Join(r.dir, f))
		if err != nil || strings.Contains(string(b), home) {
			t.Error(f, "holds the home directory", err)
		}
	}
	if r.bad() != 1 || !strings.Contains(r.markdown(), `A \| b`) {
		t.Error(r.markdown())
	}
}

// A probe that gave no answer fails, also when the expected result is empty.
func TestExpectReportsMissingAnswers(t *testing.T) {
	r := &report{Facts: map[string]string{}}
	l := &lab{r: r}
	l.expect("x", map[string]wire.Observation{"a": {Name: "a", Result: "allowed"}, "c": {Name: "c", Result: "1"}}, map[string]string{"a": "denied", "b": ""})
	if r.bad() != 2 || len(r.Items) != 3 {
		t.Errorf("%+v", r.Items)
	}
}
