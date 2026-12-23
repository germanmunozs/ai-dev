package sentinel

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A sentinel appends its mechanism to its marker and witness, whatever its
// environment, and responds as its mechanism must.
func TestSentinel(t *testing.T) {
	dir := t.TempDir()
	marker, witness := filepath.Join(dir, "marker 'log'"), filepath.Join(dir, "witness")
	run := func(name, response, stdin string, args ...string) string {
		t.Helper()
		path := Install(t, dir, name, Spec{Mechanism: name, Marker: marker, Witness: witness, Response: response})
		cmd := exec.Command(filepath.FromSlash(path), args...)
		cmd.Env = []string{}
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.Output()
		if response == ResponseFail {
			if err == nil {
				t.Fatalf("%s: exited 0", name)
			}
		} else if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return string(out)
	}
	if out := run("filter", ResponseCat, "data\n"); out != "data\n" {
		t.Fatalf("filter output %q", out)
	}
	if out := run("askpass", ResponseReply, ""); out != "synthetic-response\n" {
		t.Fatalf("askpass output %q", out)
	}
	message := filepath.Join(dir, "COMMIT_EDITMSG")
	run("editor", ResponseEditor, "", message)
	if data, _ := os.ReadFile(message); string(data) != "synthetic commit message\n" {
		t.Fatalf("editor wrote %q", data)
	}
	run("pager", ResponseDiscard, "page\n")
	run("gpg", ResponseFail, "")
	run("pager", ResponseDiscard, "")
	want := "filter\naskpass\neditor\npager\ngpg\npager\n"
	for _, file := range []string{marker, witness} {
		if data, _ := os.ReadFile(file); string(data) != want {
			t.Fatalf("%s holds %q, want %q", file, data, want)
		}
	}
}
