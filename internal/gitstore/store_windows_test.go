package gitstore

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
)

// Open on Windows creates the state root owner-only with its layout, and
// refuses a state root that is not owner-only, one named with another
// spelling than the stored one, and a relative or UNC one.
func TestOpenWindows(t *testing.T) {
	root, path := stateRootPath(t)
	store, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"attempts", "environment", "locks", "prepared", "projects"} {
		if info, err := os.Lstat(filepath.FromSlash(path + "/" + dir)); err != nil || !info.IsDir() {
			t.Fatalf("%s: %v %v", dir, info, err)
		}
	}
	store.Close()
	if store, err := Open(root); err != nil {
		t.Fatalf("reopen: %v", err)
	} else {
		store.Close()
	}

	refused := func(name, path string) {
		t.Helper()
		store, err := Open(gitmanager.NewObservedPath([]byte(path)))
		var platformErr *PlatformError
		if err == nil {
			store.Close()
		}
		if !errors.As(err, &platformErr) || platformErr.Reason != gitmanager.ReasonAuditUnavailable {
			t.Errorf("%s: %v", name, err)
		}
	}
	shared := filepath.ToSlash(t.TempDir()) + "/shared"
	if err := os.Mkdir(filepath.FromSlash(shared), 0o700); err != nil {
		t.Fatal(err)
	}
	refused("not owner-only", shared)
	refused("case variant", strings.ToUpper(path))
	refused("backslashes", filepath.FromSlash(path))
	refused("relative", "state/git")
	refused("UNC", "//localhost/C$/state")
}
