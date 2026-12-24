// Package sentinel builds the sentinel program (see program/main.go) that
// stands in for every program Git could run, so the hostile-Git tests of
// Feature 008 run on every platform (Feature 020, T018). It is imported only
// from test files.
package sentinel

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/testutil/exe"
)

// Responses: what a sentinel does after it records that it ran.
const (
	ResponseNone    = ""
	ResponseCat     = "cat"     // copy standard input to standard output (a filter)
	ResponseDiscard = "discard" // read standard input to its end (a pager)
	ResponseReply   = "reply"   // print synthetic-response (askpass, credential)
	ResponseEditor  = "editor"  // write a commit message to the last argument
	ResponseFail    = "fail"    // exit 1
)

// Spec is one installed sentinel: its mechanism, the files it appends the
// mechanism to (Witness may be empty), and its response.
type Spec struct {
	Mechanism, Marker, Witness, Response string
}

var (
	once  sync.Once
	built string
	err   error
)

// Build builds the program once per test binary and returns its path.
func Build(t testing.TB) string {
	t.Helper()
	once.Do(func() {
		var dir string
		if dir, err = os.MkdirTemp("", "ai-dev-sentinel-"); err != nil {
			return
		}
		built = filepath.Join(dir, exe.Name("sentinel"))
		var out []byte
		if out, err = exec.Command("go", "build", "-o", built, "github.com/germanmunozs/ai-dev/internal/testutil/sentinel/program").CombinedOutput(); err != nil {
			err = fmt.Errorf("%w: %s", err, out)
		}
	})
	if err != nil {
		t.Fatalf("build sentinel: %v", err)
	}
	return built
}

// Install copies the program into dir as name (with ".exe" on Windows),
// writes its spec beside it, and returns its path with forward slashes, so
// Git's shell takes it as one word on every platform.
func Install(t testing.TB, dir, name string, spec Spec) string {
	t.Helper()
	data, err := os.ReadFile(Build(t))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, exe.Name(name))
	if err := os.WriteFile(path, data, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{spec.Mechanism, spec.Marker, spec.Witness, spec.Response} {
		if strings.ContainsAny(value, "\r\n") {
			t.Fatalf("sentinel spec value %q spans lines", value)
		}
	}
	lines := fmt.Sprintf("mechanism=%s\nmarker=%s\nwitness=%s\nresponse=%s\n", spec.Mechanism, spec.Marker, spec.Witness, spec.Response)
	if err := os.WriteFile(path+".sentinel", []byte(lines), 0o600); err != nil {
		t.Fatal(err)
	}
	return filepath.ToSlash(path)
}
