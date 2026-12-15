//go:build (darwin && !ios) || (linux && !android)

package gatestore

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/gate"
	"github.com/germanmunozs/ai-dev/internal/workflow"
)

// File modes and the umask are POSIX; on Windows the record inherits its
// directory's DACL.

func TestPOSIXStorePreservesRecordMode(t *testing.T) {
	repo := makeStoreRepo(t, `{"state":"draft"}`)
	// syscall.Umask changes process-wide state; this test must not run in parallel.
	oldUmask := syscall.Umask(0o077)
	t.Cleanup(func() { syscall.Umask(oldUmask) })
	status, _ := New(repo).Commit("f", workflow.Draft, testEvidence(workflow.Draft, workflow.Specified, "", false))
	if status != gate.Committed {
		t.Fatalf("status=%v", status)
	}
	info, err := os.Stat(filepath.Join(repo, "specs", "f", workflow.RecordFileName))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("mode=%o", info.Mode().Perm())
	}
}

func TestPOSIXStoreNewRecordModeIgnoresRestrictiveUmask(t *testing.T) {
	repo := makeStoreRepo(t, "")
	// syscall.Umask changes process-wide state; this test must not run in parallel.
	oldUmask := syscall.Umask(0o077)
	t.Cleanup(func() { syscall.Umask(oldUmask) })
	status, _ := New(repo).Commit("f", workflow.Draft, testEvidence(workflow.Draft, workflow.Specified, "", false))
	if status != gate.Committed {
		t.Fatalf("status=%v", status)
	}
	info, err := os.Stat(filepath.Join(repo, "specs", "f", workflow.RecordFileName))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode=%o", info.Mode().Perm())
	}
}
