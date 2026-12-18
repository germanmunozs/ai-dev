package gitstore

import (
	"errors"
	"go/build"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
)

// TestPlatformSelection proves which files each target compiles: the POSIX
// primitives exactly on (darwin && !ios) || (linux && !android), the
// Windows ones on windows (Feature 020), the shared implementation on both,
// and the fail-closed fallback everywhere else (F008-FR-133–136, AC-019). It
// evaluates build constraints in process with go/build, because Feature 008
// tests may not start processes outside gitprocess.
func TestPlatformSelection(t *testing.T) {
	posix := []string{"filesystem_posix.go", "record_posix.go", "store_posix.go", "lock_posix.go"}
	windows := []string{"filesystem_windows.go", "record_windows.go", "store_windows.go", "lock_windows.go"}
	native := []string{"authorization.go", "audit.go", "lock_native.go", "record_native.go", "store_native.go"}
	for _, tc := range []struct {
		goos, goarch string
		supported    bool
		osFile       string
	}{
		{"darwin", "arm64", true, "filesystem_darwin.go"},
		{"linux", "amd64", true, "filesystem_linux.go"},
		{"linux", "arm64", true, "filesystem_linux.go"},
		{"ios", "arm64", false, ""},
		{"android", "arm64", false, ""},
		{"windows", "amd64", false, ""},
		{"windows", "arm64", false, ""},
		{"freebsd", "amd64", false, ""},
	} {
		t.Run(tc.goos+"/"+tc.goarch, func(t *testing.T) {
			context := build.Default
			context.GOOS, context.GOARCH, context.CgoEnabled = tc.goos, tc.goarch, false
			pkg, err := context.ImportDir(".", 0)
			if err != nil {
				t.Fatalf("import for %s/%s: %v", tc.goos, tc.goarch, err)
			}
			files := pkg.GoFiles
			onWindows := tc.goos == "windows"
			for _, group := range []struct {
				names []string
				want  bool
			}{{posix, tc.supported}, {windows, onWindows}, {native, tc.supported || onWindows}} {
				for _, name := range group.names {
					if contains(files, name) != group.want {
						t.Errorf("%s selected=%t, want %t (files %v)", name, contains(files, name), group.want, files)
					}
				}
			}
			if fallback := !tc.supported && !onWindows; contains(files, "unsupported_other.go") != fallback {
				t.Errorf("fallback selected=%t, want %t", !fallback, fallback)
			}
			if tc.osFile != "" && !contains(files, tc.osFile) {
				t.Errorf("%s not selected", tc.osFile)
			}
			for _, name := range []string{"filesystem_darwin.go", "filesystem_linux.go"} {
				if name != tc.osFile && contains(files, name) {
					t.Errorf("%s selected for %s", name, tc.goos)
				}
			}
			for _, name := range []string{"unsupported.go", "store.go", "record.go"} {
				if !contains(files, name) {
					t.Errorf("shared file %s not selected", name)
				}
			}
		})
	}
}

// The fallback implementations are compiled on every platform, so their
// fail-closed behavior is tested here even on a supported host.
func TestUnsupportedPlatformFailsClosed(t *testing.T) {
	var platformErr *PlatformError
	if _, err := unsupportedObserveFilesystem("/tmp"); !errors.As(err, &platformErr) || platformErr.Reason != gitmanager.ReasonPlatformUnsupported {
		t.Errorf("observe: %v", err)
	}
	if _, err := unsupportedProbePrimitives("/tmp"); !errors.As(err, &platformErr) || platformErr.Reason != gitmanager.ReasonPlatformUnsupported {
		t.Errorf("probe: %v", err)
	}
	if _, err := unsupportedOpen(gitmanager.NewObservedPath([]byte("/tmp/state"))); !errors.As(err, &platformErr) || platformErr.Reason != gitmanager.ReasonPlatformUnsupported {
		t.Errorf("open: %v", err)
	}
	// F020-FR-020: only the detail differs on Windows.
	for goos, want := range map[string]string{
		"windows": gitmanager.WindowsDeferral,
		"freebsd": "durable Git state is supported only on macOS and Linux",
	} {
		if err := unsupportedErrorOn(goos); !errors.As(err, &platformErr) || platformErr.Reason != gitmanager.ReasonPlatformUnsupported || platformErr.Detail != want {
			t.Errorf("%s: %v, want %q", goos, err, want)
		}
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
