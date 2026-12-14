package app

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/testutil/access"
	"github.com/germanmunozs/ai-dev/internal/update"
)

// releaseStandIn is a local TLS stand-in for the release host: its
// /releases/latest redirects to latest, and every request is counted.
type releaseStandIn struct {
	server   *httptest.Server
	mux      *http.ServeMux
	latest   string
	requests atomic.Int32
}

func newReleaseStandIn(t *testing.T, latest string) *releaseStandIn {
	t.Helper()
	s := &releaseStandIn{mux: http.NewServeMux(), latest: latest}
	s.server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		s.mux.ServeHTTP(w, r)
	}))
	t.Cleanup(s.server.Close)
	s.mux.HandleFunc("/owner/repo/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, s.server.URL+"/owner/repo/releases/tag/"+s.latest, http.StatusFound)
	})
	return s
}

func (s *releaseStandIn) source(t *testing.T) *update.Source {
	t.Helper()
	u, err := url.Parse(s.server.URL)
	if err != nil {
		t.Fatal(err)
	}
	return update.NewSource(s.server.URL+"/owner/repo", []string{u.Host}, s.server.Client())
}

// testGOOS is the platform the update tests act as: Linux, or Windows on a
// Windows host, where the state directory is under %LOCALAPPDATA% and the
// installed file is ai-dev.exe (Feature 020).
var testGOOS = map[bool]string{true: "windows", false: "linux"}[runtime.GOOS == "windows"]

// updateEnv is an UpdateDependencies on testGOOS/amd64 whose state lives
// in a temporary HOME (and LOCALAPPDATA) and whose installed file is a
// temporary file.
type updateEnv struct {
	deps      UpdateDependencies
	home      string
	installed string
}

func newUpdateEnv(t *testing.T, s *releaseStandIn, installedVersion string) *updateEnv {
	t.Helper()
	e := &updateEnv{home: t.TempDir()}
	bin := t.TempDir()
	e.installed = filepath.Join(bin, map[bool]string{true: "ai-dev.exe", false: "ai-dev"}[testGOOS == "windows"])
	if err := os.WriteFile(e.installed, []byte("old build\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"HOME": e.home, "LOCALAPPDATA": e.home}
	e.deps = UpdateDependencies{
		LookupEnv:  func(k string) (string, bool) { v, ok := env[k]; return v, ok },
		Now:        func() time.Time { return time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC) },
		Executable: func() (string, error) { return e.installed, nil },
		Version:    func() string { return installedVersion },
		GOOS:       testGOOS,
		GOARCH:     "amd64",
		Executor:   &fakeExecutor{},
	}
	if s != nil {
		e.deps.Source = s.source(t)
	}
	return e
}

func (e *updateEnv) run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := RunWithDependencies(context.Background(), append([]string{"update"}, args...), Dependencies{
		Update: e.deps, Stdin: bytes.NewReader(nil), Stdout: &stdout, Stderr: &stderr,
	})
	return code, stdout.String(), stderr.String()
}

// stateDir is where the update-check cache lives: under XDG's state home,
// or %LOCALAPPDATA%\ai-dev\state on Windows.
func (e *updateEnv) stateDir() string {
	if testGOOS == "windows" {
		return filepath.Join(e.home, "ai-dev", "state")
	}
	return filepath.Join(e.home, ".local", "state", "ai-dev")
}

// TestUpdateCatalog proves F019-FR-001 and amendment A1: the command, its
// help and its alias.
func TestUpdateCatalog(t *testing.T) {
	code, stdout, stderr, _, _ := runTopLevel(t, "update", "--help")
	for _, want := range []string{
		"ai-dev update: Update ai-dev to the latest release",
		"Usage: ai-dev update [--check] [--format text|json]",
		"--check", "Only report whether a newer release exists",
		"Changes: the installed ai-dev file",
		"Exit codes: 0 updated, up to date or update available, 1 refused or failed, 2 usage failure.",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("update --help lacks %q:\n%s", want, stdout)
		}
	}
	if code != 0 || stderr != "" {
		t.Fatalf("update --help: exit %d, stderr %q", code, stderr)
	}
	if _, stdout, _, _, _ := runTopLevel(t, "help"); !strings.Contains(stdout, "\n  update ") {
		t.Errorf("help does not list update:\n%s", stdout)
	}
	if !strings.Contains(topLevelUsage, "|new|update|version|") {
		t.Errorf("top-level usage %q", topLevelUsage)
	}
	if routeAliases["--update"] != "update" {
		t.Error("--update is not an alias of update")
	}

	s := newReleaseStandIn(t, "v0.7.0")
	e := newUpdateEnv(t, s, "v0.6.0")
	var outputs []string
	for _, args := range [][]string{{"update", "--check"}, {"--update", "--check"}} {
		var stdout, stderr bytes.Buffer
		code := RunWithDependencies(context.Background(), args, Dependencies{Update: e.deps, Stdout: &stdout, Stderr: &stderr})
		outputs = append(outputs, stdout.String())
		if code != 0 {
			t.Errorf("%v: exit %d, stderr %q", args, code, stderr.String())
		}
	}
	if outputs[0] != outputs[1] {
		t.Errorf("alias differs: %q vs %q", outputs[0], outputs[1])
	}
}

// TestUpdateCheck proves F019-FR-003, FR-009–FR-011 and User Story 2.
func TestUpdateCheck(t *testing.T) {
	s := newReleaseStandIn(t, "v0.7.0")

	e := newUpdateEnv(t, s, "v0.6.0")
	code, stdout, stderr := e.run(t, "--check")
	if code != 0 || stderr != "" || stdout != "Installed: v0.6.0. Latest release: v0.7.0. Run \"ai-dev update\" to install it.\n" {
		t.Fatalf("newer: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	wire := checkJSON(t, e, 0, "--check", "--format", "json")
	if wire["outcome"] != "update_available" || wire["update_available"] != true || wire["installed"] != "v0.6.0" || wire["latest"] != "v0.7.0" ||
		wire["schema_version"] != "ai-dev.update/v1" {
		t.Fatalf("newer JSON: %v", wire)
	}
	entries, _ := os.ReadDir(e.stateDir())
	if len(entries) != 1 || entries[0].Name() != update.CacheFile {
		t.Errorf("state directory holds %v", entries)
	}
	if c, ok := update.Load(e.stateDir(), e.deps.Now()); !ok || c.Latest == nil || c.Latest.String() != "v0.7.0" {
		t.Errorf("cache %+v, %v", c, ok)
	}
	bin, _ := os.ReadDir(filepath.Dir(e.installed))
	if len(bin) != 1 {
		t.Errorf("installed directory holds %v", bin)
	}

	for installed, line := range map[string]string{
		"v0.7.0": "ai-dev v0.7.0 is the latest release; nothing to update.\n",
		"v0.8.0": "ai-dev v0.8.0 is newer than the latest release, v0.7.0; nothing to update.\n",
	} {
		e := newUpdateEnv(t, s, installed)
		if code, stdout, stderr := e.run(t, "--check"); code != 0 || stdout != line || stderr != "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", installed, code, stdout, stderr)
		}
		if wire := checkJSON(t, e, 0, "--check", "--format", "json"); wire["outcome"] != "up_to_date" || wire["update_available"] != false {
			t.Errorf("%s JSON: %v", installed, wire)
		}
	}
}

// TestUpdateRefusals proves F019-FR-009 and FR-010: refusals come before any
// request.
func TestUpdateRefusals(t *testing.T) {
	s := newReleaseStandIn(t, "v0.7.0")
	cases := []struct {
		name, installed, goos, goarch, reason, mentions string
	}{
		{"dev build", "v0.6.1-dev+abc", "linux", "amd64", "not_a_release", "scripts/install.sh"},
		{"unknown", "unknown", "linux", "amd64", "not_a_release", "scripts/install.sh"},
		{"hostile version", "v0.6.0\x1b]52;c;aGk=\x07", "linux", "amd64", "not_a_release", "scripts/install.sh"},
		{"dev build on windows", "v0.6.1-dev+abc", "windows", "amd64", "not_a_release", "scripts/install.ps1"},
		{"windows 386", "v0.6.0", "windows", "386", "platform_unsupported", "amd64 and arm64"},
		{"386", "v0.6.0", "linux", "386", "platform_unsupported", "amd64 and arm64"},
		{"freebsd", "v0.6.0", "freebsd", "amd64", "platform_unsupported", "macOS, Linux and Windows"},
	}
	for _, c := range cases {
		for _, args := range [][]string{{"--check"}, nil} {
			e := newUpdateEnv(t, s, c.installed)
			e.deps.GOOS, e.deps.GOARCH = c.goos, c.goarch
			before := s.requests.Load()
			code, stdout, stderr := e.run(t, args...)
			prefix := "ai-dev: update: refused: " + c.reason + ": "
			if code != 1 || stdout != "" || !strings.HasPrefix(stderr, prefix) || !strings.Contains(stderr, c.mentions) ||
				strings.Count(stderr, "\n") != 1 || strings.ContainsAny(stderr, "\x1b\x07") {
				t.Errorf("%s %v: exit %d, stdout %q, stderr %q", c.name, args, code, stdout, stderr)
			}
			wire := checkJSON(t, e, 1, append(args, "--format", "json")...)
			if wire["outcome"] != "refused" || wire["reason"] != c.reason {
				t.Errorf("%s %v JSON: %v", c.name, args, wire)
			}
			if s.requests.Load() != before {
				t.Errorf("%s %v: a request reached the server", c.name, args)
			}
		}
	}
}

// TestUpdateCheckFailures proves User Story 2 scenario 4 and the usage rules.
func TestUpdateCheckFailures(t *testing.T) {
	s := newReleaseStandIn(t, "v0.7.0")
	e := newUpdateEnv(t, s, "v0.6.0")
	s.server.Close()
	code, stdout, stderr := e.run(t, "--check")
	if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "ai-dev: update: failed: network_failed: ") {
		t.Fatalf("server down: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if wire := checkJSON(t, e, 1, "--check", "--format", "json"); wire["outcome"] != "failed" || wire["reason"] != "network_failed" || wire["latest"] != nil {
		t.Fatalf("server down JSON: %v", wire)
	}
	if c, ok := update.Load(e.stateDir(), e.deps.Now()); !ok || c.Latest != nil {
		t.Errorf("a failed lookup is recorded as an attempt: %+v, %v", c, ok)
	}

	for _, args := range [][]string{{"extra"}, {"--format", "xml"}, {"--check=maybe"}, {"--nope"}} {
		if code, stdout, stderr := e.run(t, args...); code != 2 || stdout != "" || stderr != updateUsage+"\n" {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, stdout, stderr)
		}
	}
	none := newUpdateEnv(t, nil, "v0.6.0")
	if code, _, stderr := none.run(t, "--check"); code != 2 || !strings.Contains(stderr, "internal error") {
		t.Errorf("no source: exit %d, stderr %q", code, stderr)
	}
}

// checkJSON runs the command with JSON output and checks that standard
// error is empty and standard output is one object.
func checkJSON(t *testing.T, e *updateEnv, wantCode int, args ...string) map[string]any {
	t.Helper()
	code, stdout, stderr := e.run(t, args...)
	var wire map[string]any
	if code != wantCode || stderr != "" || strings.Count(stdout, "\n") != 1 || json.Unmarshal([]byte(stdout), &wire) != nil {
		t.Fatalf("%v: exit %d, stdout %q, stderr %q", args, code, stdout, stderr)
	}
	keys := make([]string, 0, len(wire))
	for k := range wire {
		keys = append(keys, k)
	}
	allowed := []string{"schema_version", "installed", "latest", "update_available", "outcome", "verification", "path", "reason", "detail"}
	for _, k := range keys {
		if !slices.Contains(allowed, k) {
			t.Errorf("unexpected field %q", k)
		}
	}
	return wire
}

// serveRelease adds release tag's archive for the test's platform
// (testGOOS/amd64) and SHA256SUMS to the stand-in; the archive holds an
// ai-dev file (ai-dev.exe in a zip on Windows) with content body.
func (s *releaseStandIn) serveRelease(t *testing.T, tag, body string) {
	t.Helper()
	var buf bytes.Buffer
	if testGOOS == "windows" {
		zw := zip.NewWriter(&buf)
		w, _ := zw.Create("ai-dev.exe")
		w.Write([]byte(body))
		zw.Close()
	} else {
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		tw.WriteHeader(&tar.Header{Name: "ai-dev", Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(body))})
		tw.Write([]byte(body))
		tw.Close()
		gz.Close()
	}
	archive := buf.Bytes()
	v, ok := update.Parse(tag)
	if !ok {
		t.Fatalf("tag %q", tag)
	}
	asset := update.AssetName(v, testGOOS, "amd64")
	sum := sha256.Sum256(archive)
	base := "/owner/repo/releases/download/" + tag + "/"
	s.mux.HandleFunc(base+asset, func(w http.ResponseWriter, _ *http.Request) { w.Write(archive) })
	s.mux.HandleFunc(base+"SHA256SUMS", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%s  %s\n", hex.EncodeToString(sum[:]), asset)
	})
}

// TestUpdateInstalls proves User Story 1 scenarios 1–3 and the contract's
// text and JSON output.
func TestUpdateInstalls(t *testing.T) {
	s := newReleaseStandIn(t, "v0.7.0")
	s.serveRelease(t, "v0.7.0", "new build\n")
	report := `{"schema_version":"ai-dev.version/v1","version":"v0.7.0"}`

	e := newUpdateEnv(t, s, "v0.6.0")
	e.deps.Executor = &fakeExecutor{stdout: report}
	code, stdout, stderr := e.run(t)
	want := "Installed: v0.6.0. Latest release: v0.7.0.\n" +
		"Downloading ai-dev v0.7.0 for " + testGOOS + "/amd64...\n" +
		"Checksum verified.\n" +
		"Note: the GitHub CLI (gh) is not installed, so only the checksum was verified, not the signed provenance.\n" +
		"Updated " + resolved(t, e.installed) + " to v0.7.0.\n"
	if code != 0 || stderr != "" || stdout != want {
		t.Fatalf("update: exit %d\nstdout %q\nwant   %q\nstderr %q", code, stdout, want, stderr)
	}
	if data, _ := os.ReadFile(e.installed); string(data) != "new build\n" {
		t.Fatalf("installed %q", data)
	}

	e = newUpdateEnv(t, s, "v0.6.0")
	// On Windows gh runs only as an .exe (review R7).
	gh := map[string]string{"linux": "/usr/bin/gh", "windows": `C:\tools\gh.exe`}[testGOOS]
	e.deps.Executor = &fakeExecutor{stdout: report, paths: map[string]string{"gh": gh}}
	wire := checkJSON(t, e, 0, "--format", "json")
	verification, _ := wire["verification"].(map[string]any)
	if wire["outcome"] != "updated" || wire["path"] != resolved(t, e.installed) || verification["checksum"] != "verified" || verification["attestation"] != "verified" {
		t.Fatalf("update JSON: %v", wire)
	}

	// Up to date: nothing is downloaded.
	before := s.requests.Load()
	e = newUpdateEnv(t, s, "v0.7.0")
	if code, stdout, _ := e.run(t); code != 0 || stdout != "ai-dev v0.7.0 is the latest release; nothing to update.\n" {
		t.Fatalf("up to date: exit %d, stdout %q", code, stdout)
	}
	if s.requests.Load() != before+1 {
		t.Errorf("up to date made %d requests, want only the lookup", s.requests.Load()-before)
	}
	if data, _ := os.ReadFile(e.installed); string(data) != "old build\n" {
		t.Errorf("up to date changed the file")
	}
}

// TestUpdateInstallFailures proves User Story 1 scenario 4 and F019-FR-009.
func TestUpdateInstallFailures(t *testing.T) {
	s := newReleaseStandIn(t, "v0.7.0")
	s.serveRelease(t, "v0.7.0", "new build\n")

	e := newUpdateEnv(t, s, "v0.6.0")
	e.deps.Executor = &fakeExecutor{stdout: `{"version":"v0.6.9"}`}
	code, stdout, stderr := e.run(t)
	if code != 1 || !strings.HasPrefix(stdout, "Installed: v0.6.0. Latest release: v0.7.0.\n") ||
		!strings.HasPrefix(stderr, "ai-dev: update: failed: version_mismatch: ") || strings.Count(stderr, "\n") != 1 {
		t.Fatalf("version mismatch: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if data, _ := os.ReadFile(e.installed); string(data) != "old build\n" {
		t.Errorf("the file changed")
	}

	if os.Geteuid() != 0 {
		e = newUpdateEnv(t, s, "v0.6.0")
		defer access.DenyWrite(t, filepath.Dir(e.installed))()
		code, _, stderr = e.run(t)
		reinstall := map[bool]string{true: "scripts/install.ps1 -Prefix", false: "scripts/install.sh --prefix"}[testGOOS == "windows"]
		if code != 1 || !strings.HasPrefix(stderr, "ai-dev: update: refused: not_writable: ") || !strings.Contains(stderr, reinstall) {
			t.Fatalf("not writable: exit %d, stderr %q", code, stderr)
		}
	}

	e = newUpdateEnv(t, s, "v0.6.0")
	e.deps.Executable = func() (string, error) { return "", errors.New("no executable") }
	if code, _, stderr := e.run(t); code != 1 || !strings.HasPrefix(stderr, "ai-dev: update: failed: replace_failed: ") {
		t.Fatalf("no executable: exit %d, stderr %q", code, stderr)
	}
}

// resolved is path with its symbolic links resolved (on macOS the
// temporary directory is under the /var link).
func resolved(t *testing.T, path string) string {
	t.Helper()
	r, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// TestUpdateCancelledLookupIsNotRecorded: a Ctrl-C during the lookup of
// update is not a failed attempt, so it does not silence the daily notice
// (review R3).
func TestUpdateCancelledLookupIsNotRecorded(t *testing.T) {
	s := newReleaseStandIn(t, "v0.7.0")
	e := newUpdateEnv(t, s, "v0.6.0")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var stdout, stderr bytes.Buffer
	if code := RunWithDependencies(ctx, []string{"update", "--check"}, Dependencies{Update: e.deps, Stdout: &stdout, Stderr: &stderr}); code != 1 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(e.stateDir(), update.CacheFile)); err == nil {
		t.Fatal("a cancelled lookup was recorded")
	}
}
