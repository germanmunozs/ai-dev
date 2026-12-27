package gitprocess

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"golang.org/x/sys/windows"
)

// G-05.3–4: a ref held open by another program without delete sharing (an
// antivirus scanner, an indexer) makes Git's update-ref fail at once, with
// standard input closed and no "Should I try again?" prompt; for 008 that
// is an ordinary Git failure (a non-zero exit, no runner error), and the
// ref is unchanged.
func TestUpdateRefOverAHeldRefIsAnOrdinaryGitFailure(t *testing.T) {
	f := newHostileFixture(t)
	head := gitmanager.ObjectOID(rawGit(t, f.git, f.project, nil, "rev-parse", "HEAD"))
	ref := gitPath(f.project, ".git", "refs", "heads", "held")
	if result := f.run(t, OpUpdateRef, Parameters{RefName: []byte("refs/heads/held"), ObjectOID: head}); result.ExitCode != 0 {
		t.Fatalf("create the ref: exit %d %q", result.ExitCode, result.Stderr)
	}
	before, err := os.ReadFile(filepath.FromSlash(ref))
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(windows.StringToUTF16Ptr(filepath.FromSlash(ref)), windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(h)
	// Any other commit: the parent of a new empty commit is HEAD.
	tree := gitmanager.ObjectOID(rawGit(t, f.git, f.project, nil, "rev-parse", "HEAD^{tree}"))
	next := gitmanager.ObjectOID(rawGit(t, f.git, f.project, nil, "commit-tree", string(tree), "-p", string(head), "-m", "next"))
	invocation, err := Build(OpUpdateRef, f.ctx, Parameters{RefName: []byte("refs/heads/held"), ObjectOID: next, ExpectedOldOID: head})
	if err != nil {
		t.Fatal(err)
	}
	result, err := Runner{}.Run(context.Background(), invocation)
	if err != nil {
		t.Fatalf("a held ref is a runner error, not a Git failure: %v", err)
	}
	if result.ExitCode == 0 || strings.Contains(string(result.Stderr), "try again") {
		t.Fatalf("update-ref over a held ref: exit %d stderr %q", result.ExitCode, result.Stderr)
	}
	windows.CloseHandle(h)
	if after, err := os.ReadFile(filepath.FromSlash(ref)); err != nil || string(after) != string(before) {
		t.Fatalf("the held ref changed: %q %v", after, err)
	}
}
