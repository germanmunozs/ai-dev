package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/testutil/access"
)

const (
	newBinary   = "#!/bin/sh\necho new build\n"
	installedOK = "old build\n"
)

// fakeExec stands in for system.Executor: gh is found when ghPath is set;
// every Run is recorded with its argument vector.
type fakeExec struct {
	mu        sync.Mutex
	ghPath    string
	ghErr     error
	reports   string // what the staged binary prints for version --format json
	calls     [][]string
	beforeRun func(name string)
}

func (f *fakeExec) LookPath(file string) (string, error) {
	if file == "gh" && f.ghPath != "" {
		return f.ghPath, nil
	}
	return "", errors.New("not found")
}

func (f *fakeExec) Run(_ context.Context, name string, args ...string) (string, error) {
	f.mu.Lock()
	f.calls = append(f.calls, append([]string{name}, args...))
	f.mu.Unlock()
	if f.beforeRun != nil {
		f.beforeRun(name)
	}
	if name == f.ghPath {
		return "", f.ghErr
	}
	return f.reports, nil
}

// release is one release fixture served by a TLS stand-in.
type release struct {
	tag      string
	archive  []byte
	sums     string
	missing  bool // serve no archive
	stall    chan struct{}
	midBody  bool // with stall: send headers and part of the body first
	requests atomic.Int32
}

func tarGz(t *testing.T, entries ...*tar.Header) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, h := range entries {
		body := ""
		if h.Typeflag == tar.TypeReg {
			body = newBinary
			h.Size = int64(len(body))
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if body != "" {
			tw.Write([]byte(body))
		}
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func goodRelease(t *testing.T, tag string) *release {
	r := &release{tag: tag}
	r.archive = tarGz(t,
		&tar.Header{Name: "LICENSE", Typeflag: tar.TypeReg, Mode: 0o644},
		&tar.Header{Name: "ai-dev", Typeflag: tar.TypeReg, Mode: 0o755})
	r.sums = sumLine(r.archive, assetName(tag)) + sumLine([]byte("x"), "SHA256SUMS.other")
	return r
}

func assetName(tag string) string { return "ai-dev_" + tag + "_linux_amd64.tar.gz" }

func sumLine(data []byte, name string) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]) + "  " + name + "\n"
}

func serve(t *testing.T, r *release) (*Source, *httptest.Server) {
	t.Helper()
	return serveNamed(t, r, assetName(r.tag))
}

// serveAsset serves r's archive as asset and returns its request counter.
func serveAsset(t *testing.T, r *release, asset string) (*Source, *atomic.Int32) {
	t.Helper()
	src, _ := serveNamed(t, r, asset)
	return src, &r.requests
}

func serveNamed(t *testing.T, r *release, asset string) (*Source, *httptest.Server) {
	t.Helper()
	mux := http.NewServeMux()
	server := httptest.NewTLSServer(mux)
	t.Cleanup(server.Close)
	base := "/owner/repo/releases/download/" + r.tag + "/"
	mux.HandleFunc(base+asset, func(w http.ResponseWriter, req *http.Request) {
		r.requests.Add(1)
		if r.stall != nil {
			if r.midBody {
				w.Header().Set("Content-Length", fmt.Sprint(len(r.archive)))
				w.Write(r.archive[:len(r.archive)/2])
				w.(http.Flusher).Flush()
			}
			close(r.stall)
			<-req.Context().Done()
			return
		}
		if r.missing {
			http.NotFound(w, req)
			return
		}
		// Through a redirect, as GitHub serves assets.
		http.Redirect(w, req, "/assets/archive", http.StatusFound)
	})
	mux.HandleFunc("/assets/archive", func(w http.ResponseWriter, _ *http.Request) { w.Write(r.archive) })
	mux.HandleFunc(base+"SHA256SUMS", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, r.sums) })
	return testSource(t, server), server
}

// installed creates dir/ai-dev and a symbolic link to it, as the running
// executable's path, and returns the resolved target and the link.
func installed(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	target := filepath.Join(dir, "ai-dev")
	if err := os.WriteFile(target, []byte(installedOK), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "ai-dev")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	return target, link
}

func versionJSON(tag string) string {
	return `{"schema_version":"ai-dev.version/v1","version":"` + tag + `","platform":"linux/amd64"}` + "\n"
}

func install(t *testing.T, src *Source, exec *fakeExec, target string, ctx context.Context) (Result, error) {
	t.Helper()
	var lines []string
	res, err := Install(ctx, src, exec, target, Version{0, 7, 0}, "linux", "amd64", func(s string) { lines = append(lines, s) })
	return res, err
}

// assertUnchanged proves SC-002: the installed file is the old one and no
// staged file remains next to it.
func assertUnchanged(t *testing.T, target string) {
	t.Helper()
	if data, err := os.ReadFile(target); err != nil || string(data) != installedOK {
		t.Errorf("installed file changed: %q, %v", data, err)
	}
	entries, _ := os.ReadDir(filepath.Dir(target))
	if len(entries) != 1 {
		t.Errorf("leftovers next to the installed file: %v", entries)
	}
}

// TestInstall proves F019-FR-004–FR-007 and research R-05: a verified
// release replaces the resolved file, not the link.
func TestInstall(t *testing.T) {
	for _, gh := range []bool{true, false} {
		r := goodRelease(t, "v0.7.0")
		src, _ := serve(t, r)
		target, link := installed(t)
		stale := filepath.Join(filepath.Dir(target), ".ai-dev.update-123")
		os.WriteFile(stale, []byte("stale"), 0o600)
		old := time.Now().Add(-2 * time.Hour)
		os.Chtimes(stale, old, old)
		recent := filepath.Join(filepath.Dir(target), ".ai-dev.update-456")
		os.WriteFile(recent, []byte("a concurrent update"), 0o600)
		exec := &fakeExec{reports: versionJSON("v0.7.0")}
		if gh {
			exec.ghPath = "/usr/bin/gh"
		}
		var lines []string
		res, err := Install(context.Background(), src, exec, target, Version{0, 7, 0}, "linux", "amd64", func(s string) { lines = append(lines, s) })
		if err != nil {
			t.Fatalf("gh=%v: %v", gh, err)
		}
		data, _ := os.ReadFile(target)
		info, _ := os.Stat(target)
		// Windows files have no execute bit to keep.
		if string(data) != newBinary || (info.Mode().Perm() != 0o755 && runtime.GOOS != "windows") || res.Path != target {
			t.Fatalf("gh=%v: installed %q mode %v, result %+v", gh, data, info.Mode().Perm(), res)
		}
		if l, err := os.Lstat(link); err != nil || l.Mode()&os.ModeSymlink == 0 {
			t.Errorf("the link was replaced")
		}
		entries, _ := os.ReadDir(filepath.Dir(target))
		if len(entries) != 2 || entries[0].Name() != ".ai-dev.update-456" {
			t.Errorf("the stale file was kept or the recent one removed: %v", entries)
		}
		os.Remove(recent)
		want := []string{"Downloading ai-dev v0.7.0 for linux/amd64...", "Checksum verified."}
		if gh {
			want = append(want, "Provenance attestation verified.")
			if res.Attestation != "verified" {
				t.Errorf("attestation %q", res.Attestation)
			}
		} else {
			want = append(want, "Note: the GitHub CLI (gh) is not installed, so only the checksum was verified, not the signed provenance.")
			if res.Attestation != "skipped_no_gh" {
				t.Errorf("attestation %q", res.Attestation)
			}
		}
		if !slices.Equal(lines, want) {
			t.Errorf("gh=%v: progress %q", gh, lines)
		}
		// Exact argument vectors (no shell).
		if len(exec.calls) != map[bool]int{true: 2, false: 1}[gh] {
			t.Fatalf("calls %q", exec.calls)
		}
		staged := exec.calls[len(exec.calls)-1]
		if !strings.HasPrefix(filepath.Base(staged[0]), ".ai-dev.update-") || filepath.Dir(staged[0]) != filepath.Dir(target) ||
			!slices.Equal(staged[1:], []string{"version", "--format", "json"}) {
			t.Errorf("staged run %q", staged)
		}
		if gh {
			call := exec.calls[0]
			if len(call) != 6 || call[0] != "/usr/bin/gh" || !slices.Equal(call[1:3], []string{"attestation", "verify"}) ||
				filepath.Base(call[3]) != assetName("v0.7.0") || !slices.Equal(call[4:], []string{"--repo", "owner/repo"}) {
				t.Errorf("gh call %q", call)
			}
		}
	}
}

// TestInstallFailures proves SC-002: every failure leaves the installed
// file unchanged and nothing behind.
func TestInstallFailures(t *testing.T) {
	cases := []struct {
		name   string
		change func(r *release, e *fakeExec)
		reason Reason
	}{
		{"archive missing", func(r *release, _ *fakeExec) { r.missing = true }, DownloadFailed},
		{"no entry in SHA256SUMS", func(r *release, _ *fakeExec) { r.sums = sumLine(r.archive, "other.tar.gz") }, ChecksumMissing},
		{"wrong hash", func(r *release, _ *fakeExec) { r.sums = sumLine([]byte("x"), assetName(r.tag)) }, ChecksumMismatch},
		{"attestation fails", func(_ *release, e *fakeExec) { e.ghPath, e.ghErr = "/usr/bin/gh", errors.New("exit 1") }, AttestationFailed},
		{"no ai-dev", func(r *release, _ *fakeExec) {
			r.archive = tarGz(t, &tar.Header{Name: "LICENSE", Typeflag: tar.TypeReg, Mode: 0o644})
			r.sums = sumLine(r.archive, assetName(r.tag))
		}, ArchiveInvalid},
		{"ai-dev is a directory", func(r *release, _ *fakeExec) {
			r.archive = tarGz(t, &tar.Header{Name: "ai-dev", Typeflag: tar.TypeDir, Mode: 0o755})
			r.sums = sumLine(r.archive, assetName(r.tag))
		}, ArchiveInvalid},
		{"ai-dev is a link", func(r *release, _ *fakeExec) {
			r.archive = tarGz(t, &tar.Header{Name: "ai-dev", Typeflag: tar.TypeSymlink, Linkname: "/bin/sh", Mode: 0o777})
			r.sums = sumLine(r.archive, assetName(r.tag))
		}, ArchiveInvalid},
		{"not gzip", func(r *release, _ *fakeExec) {
			r.archive = []byte("not an archive")
			r.sums = sumLine(r.archive, assetName(r.tag))
		}, ArchiveInvalid},
		{"other version", func(_ *release, e *fakeExec) { e.reports = versionJSON("v0.6.9") }, VersionMismatch},
		{"no version", func(_ *release, e *fakeExec) { e.reports = "garbage" }, VersionMismatch},
	}
	for _, c := range cases {
		r := goodRelease(t, "v0.7.0")
		exec := &fakeExec{reports: versionJSON("v0.7.0")}
		c.change(r, exec)
		src, _ := serve(t, r)
		target, _ := installed(t)
		_, err := install(t, src, exec, target, context.Background())
		var e *Error
		if !errors.As(err, &e) || e.Reason != c.reason {
			t.Errorf("%s: %v", c.name, err)
		}
		assertUnchanged(t, target)
	}
}

// TestInstallSHA256SUMSStarForm accepts the binary-mode line of sha256sum.
func TestInstallSHA256SUMSStarForm(t *testing.T) {
	r := goodRelease(t, "v0.7.0")
	sum := sha256.Sum256(r.archive)
	r.sums = hex.EncodeToString(sum[:]) + " *" + assetName("v0.7.0") + "\n"
	src, _ := serve(t, r)
	target, _ := installed(t)
	if _, err := install(t, src, &fakeExec{reports: versionJSON("v0.7.0")}, target, context.Background()); err != nil {
		t.Fatal(err)
	}
}

// TestInstallNotWritable proves F019-FR-009: an unwritable directory is a
// refusal before any download.
func TestInstallNotWritable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write any directory")
	}
	r := goodRelease(t, "v0.7.0")
	src, _ := serve(t, r)
	target, _ := installed(t)
	dir := filepath.Dir(target)
	defer access.DenyWrite(t, dir)()
	_, err := install(t, src, &fakeExec{reports: versionJSON("v0.7.0")}, target, context.Background())
	var e *Error
	if !errors.As(err, &e) || e.Reason != NotWritable || !e.Refused() || !strings.Contains(e.Detail, dir) {
		t.Fatalf("unwritable: %v", err)
	}
	if r.requests.Load() != 0 {
		t.Error("downloaded before refusing")
	}
	assertUnchanged(t, target)
}

// TestInstallInterrupted proves User Story 1 scenario 5: an interrupt at
// each step leaves the old build and nothing else.
func TestInstallInterrupted(t *testing.T) {
	// During the download.
	r := goodRelease(t, "v0.7.0")
	r.stall = make(chan struct{})
	src, _ := serve(t, r)
	target, _ := installed(t)
	ctx, cancel := context.WithCancel(context.Background())
	go func() { <-r.stall; cancel() }()
	_, err := install(t, src, &fakeExec{reports: versionJSON("v0.7.0")}, target, ctx)
	var e *Error
	if !errors.As(err, &e) || e.Reason != Interrupted {
		t.Errorf("during download: %v", err)
	}
	assertUnchanged(t, target)

	// After the checksum (during gh) and after staging (during the version
	// check).
	for _, step := range []string{"gh", "staged"} {
		r := goodRelease(t, "v0.7.0")
		src, _ := serve(t, r)
		target, _ := installed(t)
		ctx, cancel := context.WithCancel(context.Background())
		exec := &fakeExec{reports: versionJSON("v0.7.0"), ghPath: "/usr/bin/gh"}
		exec.beforeRun = func(name string) {
			if (step == "gh") == (name == "/usr/bin/gh") {
				cancel()
			}
		}
		_, err := install(t, src, exec, target, ctx)
		if !errors.As(err, &e) || e.Reason != Interrupted {
			t.Errorf("%s: %v", step, err)
		}
		assertUnchanged(t, target)
		cancel()
	}
}

// TestInstallConcurrent covers the spec's edge case: two updates at once
// leave one complete build.
func TestInstallConcurrent(t *testing.T) {
	r := goodRelease(t, "v0.7.0")
	src, _ := serve(t, r)
	target, _ := installed(t)
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			if _, err := Install(context.Background(), src, &fakeExec{reports: versionJSON("v0.7.0")}, target, Version{0, 7, 0}, "linux", "amd64", func(string) {}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if data, _ := os.ReadFile(target); string(data) != newBinary {
		t.Fatalf("installed %q", data)
	}
	if entries, _ := os.ReadDir(filepath.Dir(target)); len(entries) != 1 {
		t.Errorf("leftovers: %v", entries)
	}
}

// TestInstallKeepsPermissions: the new build gets the installed file's
// permissions, not wider ones (review R4).
func TestInstallKeepsPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("posix-mechanism: Windows files have no permission bits for an update to keep")
	}
	for _, mode := range []os.FileMode{0o750, 0o700, 0o555} {
		r := goodRelease(t, "v0.7.0")
		src, _ := serve(t, r)
		target, _ := installed(t)
		if err := os.Chmod(target, mode); err != nil {
			t.Fatal(err)
		}
		if _, err := install(t, src, &fakeExec{reports: versionJSON("v0.7.0")}, target, context.Background()); err != nil {
			t.Fatalf("%v: %v", mode, err)
		}
		if info, _ := os.Stat(target); info.Mode().Perm() != mode {
			t.Errorf("mode %v became %v", mode, info.Mode().Perm())
		}
	}
}

// TestInstallDownloadTimeout: a download that stalls ends with its own time
// limit, not only with Ctrl-C (research R-04, review R2).
func TestInstallDownloadTimeout(t *testing.T) {
	saved := archiveTimeout
	archiveTimeout = 300 * time.Millisecond
	defer func() { archiveTimeout = saved }()
	for _, midBody := range []bool{false, true} {
		r := goodRelease(t, "v0.7.0")
		r.stall, r.midBody = make(chan struct{}), midBody
		src, _ := serve(t, r)
		target, _ := installed(t)
		start := time.Now()
		_, err := install(t, src, &fakeExec{reports: versionJSON("v0.7.0")}, target, context.Background())
		var e *Error
		if !errors.As(err, &e) || e.Reason != DownloadFailed || time.Since(start) > 5*time.Second {
			t.Fatalf("stalled download (mid-body %v): %v after %v", midBody, err, time.Since(start))
		}
		assertUnchanged(t, target)
	}
}
