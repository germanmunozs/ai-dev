package app

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/update"
)

// terminalWriter is a writer the notice tests treat as a terminal.
type terminalWriter struct{ bytes.Buffer }

func fakeTerminal(w io.Writer) bool {
	_, ok := w.(*terminalWriter)
	return ok
}

// noticeDeps are eligible Dependencies: release v0.6.0 on Linux, terminals,
// no opt-out, a source.
func noticeDeps(t *testing.T, s *releaseStandIn) (Dependencies, *updateEnv, *terminalWriter, *terminalWriter) {
	t.Helper()
	e := newUpdateEnv(t, s, "v0.6.0")
	stdout, stderr := &terminalWriter{}, &terminalWriter{}
	return Dependencies{Update: e.deps, Stdin: bytes.NewReader(nil), Stdout: stdout, Stderr: stderr}, e, stdout, stderr
}

// TestNoticeEligibility proves F019-FR-016 rule by rule (data-model "Notice
// Eligibility", SC-004).
func TestNoticeEligibility(t *testing.T) {
	s := newReleaseStandIn(t, "v0.7.0")
	base, _, _, _ := noticeDeps(t, s)
	for _, args := range [][]string{
		{"version"}, {"--version"}, {"help"}, {"-h"}, {"--help"}, {"completion", "zsh"}, {"update"}, {"--update"},
		{"tui"}, {"doctor", "--help"}, {"help", "doctor"}, {"workflow", "state", "-h"},
		{"doctor", "--format", "json"}, {"doctor", "--format=json"}, {"workflow", "state", "001", "--format", "json"},
		{"doctor", "-format", "json"}, {"doctor", "-format=json"},
	} {
		if eligible(args, base, fakeTerminal) {
			t.Errorf("%v is eligible", args)
		}
	}
	for _, args := range [][]string{{"doctor"}, {"agents"}, {"workflow", "state", "001"}, {"doctor", "--format", "text"}} {
		if !eligible(args, base, fakeTerminal) {
			t.Errorf("%v is not eligible", args)
		}
	}

	type change func(*Dependencies)
	env := func(k, v string) change {
		return func(d *Dependencies) {
			lookup := d.Update.LookupEnv
			d.Update.LookupEnv = func(name string) (string, bool) {
				if name == k {
					return v, true
				}
				return lookup(name)
			}
		}
	}
	for name, c := range map[string]change{
		"stdout not a terminal":    func(d *Dependencies) { d.Stdout = &bytes.Buffer{} },
		"stderr not a terminal":    func(d *Dependencies) { d.Stderr = &bytes.Buffer{} },
		"AI_DEV_NO_UPDATE_CHECK=1": env("AI_DEV_NO_UPDATE_CHECK", "1"),
		"AI_DEV_NO_UPDATE_CHECK=x": env("AI_DEV_NO_UPDATE_CHECK", "x"),
		"CI=true":                  env("CI", "true"),
		"dev build":                func(d *Dependencies) { d.Update.Version = func() string { return "v0.6.1-dev+abc" } },
		"unknown build":            func(d *Dependencies) { d.Update.Version = func() string { return "unknown" } },
		"windows":                  func(d *Dependencies) { d.Update.GOOS = "windows" },
		"no source":                func(d *Dependencies) { d.Update.Source = nil },
		"zero update deps":         func(d *Dependencies) { d.Update = UpdateDependencies{} },
	} {
		d := base
		c(&d)
		if eligible([]string{"doctor"}, d, fakeTerminal) {
			t.Errorf("%s: eligible", name)
		}
	}
	d := base
	env("AI_DEV_NO_UPDATE_CHECK", "")(&d)
	env("CI", "")(&d)
	if !eligible([]string{"doctor"}, d, fakeTerminal) {
		t.Error("empty opt-out variables disable the notice")
	}
}

// runNotice runs args through RunWithDependencies with the notice's
// terminal test replaced.
func runNotice(t *testing.T, args []string, deps Dependencies) int {
	t.Helper()
	saved := noticeTerminal
	noticeTerminal = fakeTerminal
	defer func() { noticeTerminal = saved }()
	return RunWithDependencies(context.Background(), args, deps)
}

// validate is an eligible command that needs no other dependency.
var validate = []string{"git", "commit", "validate", "--message", "feat: add x"}

const noticeV07 = "ai-dev: v0.7.0 is available (this is v0.6.0); run: ai-dev update\n"

// TestNoticeFlow proves F019-FR-014, FR-015, SC-003, SC-004 and User Story
// 3 scenarios 1–4.
func TestNoticeFlow(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("not-yet: T080: ai-dev update refuses on Windows until phase 7")
	}
	t.Run("fresh cache names a newer release", func(t *testing.T) {
		s := newReleaseStandIn(t, "v0.7.0")
		deps, e, stdout, stderr := noticeDeps(t, s)
		v := update.Version{Minor: 7}
		update.Save(e.stateDir(), update.Check{CheckedAt: e.deps.Now().Add(-time.Hour), Latest: &v})
		if code := runNotice(t, validate, deps); code != 0 || stderr.String() != noticeV07 || stdout.Len() == 0 {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
		}
		if s.requests.Load() != 0 {
			t.Error("a fresh cache made a request")
		}
	})
	t.Run("fresh cache names this release", func(t *testing.T) {
		s := newReleaseStandIn(t, "v0.6.0")
		deps, e, _, stderr := noticeDeps(t, s)
		v := update.Version{Minor: 6}
		update.Save(e.stateDir(), update.Check{CheckedAt: e.deps.Now(), Latest: &v})
		if runNotice(t, validate, deps); stderr.Len() != 0 {
			t.Fatalf("stderr %q", stderr.String())
		}
	})
	t.Run("due cache and a newer release", func(t *testing.T) {
		s := newReleaseStandIn(t, "v0.7.0")
		deps, e, _, stderr := noticeDeps(t, s)
		if code := runNotice(t, validate, deps); code != 0 || stderr.String() != noticeV07 {
			t.Fatalf("exit %d, stderr %q", code, stderr.String())
		}
		if c, ok := update.Load(e.stateDir(), e.deps.Now()); !ok || c.Latest == nil || c.Latest.String() != "v0.7.0" {
			t.Errorf("cache %+v, %v", c, ok)
		}
		// 50 more runs within 24 hours make no request.
		for range 50 {
			stderr.Reset()
			runNotice(t, validate, deps)
			if stderr.String() != noticeV07 {
				t.Fatalf("stderr %q", stderr.String())
			}
		}
		if n := s.requests.Load(); n != 1 {
			t.Errorf("%d requests in 51 runs", n)
		}
	})
	t.Run("server never answers", func(t *testing.T) {
		block := make(chan struct{})
		stall := httptest.NewTLSServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			select {
			case <-block:
			case <-r.Context().Done():
			}
		}))
		defer stall.Close()
		deps, e, stdout, stderr := noticeDeps(t, nil)
		u, _ := url.Parse(stall.URL)
		deps.Update.Source = update.NewSource(stall.URL+"/owner/repo", []string{u.Host}, stall.Client())
		var plainOut, plainErr bytes.Buffer
		wantCode := RunWithDependencies(context.Background(), validate, Dependencies{Stdout: &plainOut, Stderr: &plainErr})
		start := time.Now()
		code := runNotice(t, validate, deps)
		if elapsed := time.Since(start); elapsed > 1200*time.Millisecond {
			t.Errorf("took %v", elapsed)
		}
		if code != wantCode || stdout.String() != plainOut.String() || stderr.Len() != 0 {
			t.Errorf("exit %d (want %d), stdout %q (want %q), stderr %q", code, wantCode, stdout.String(), plainOut.String(), stderr.String())
		}
		// The lookup outlives the command (a real process would exit). Let
		// it end and record its attempt before the temporary directory is
		// removed.
		close(block)
		deadline := time.Now().Add(10 * time.Second)
		for {
			if c, ok := update.Load(e.stateDir(), e.deps.Now()); ok && c.Latest == nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("the lookup never recorded its attempt")
			}
			time.Sleep(20 * time.Millisecond)
		}
	})
	t.Run("hostile release", func(t *testing.T) {
		s := newReleaseStandIn(t, "v0.7.0\x1b[31m")
		deps, e, _, stderr := noticeDeps(t, s)
		v := update.Version{Minor: 6}
		update.Save(e.stateDir(), update.Check{CheckedAt: e.deps.Now().Add(-48 * time.Hour), Latest: &v})
		runNotice(t, validate, deps)
		if stderr.Len() != 0 {
			t.Fatalf("stderr %q", stderr.String())
		}
		if c, ok := update.Load(e.stateDir(), e.deps.Now()); !ok || c.Latest == nil || *c.Latest != v || !c.CheckedAt.Equal(e.deps.Now()) {
			t.Errorf("cache %+v, %v", c, ok)
		}
	})
	t.Run("usage error", func(t *testing.T) {
		s := newReleaseStandIn(t, "v0.7.0")
		deps, e, _, stderr := noticeDeps(t, s)
		v := update.Version{Minor: 7}
		update.Save(e.stateDir(), update.Check{CheckedAt: e.deps.Now(), Latest: &v})
		if code := runNotice(t, []string{"doctor", "extra"}, deps); code != 2 || strings.Contains(stderr.String(), "available") {
			t.Fatalf("exit %d, stderr %q", code, stderr.String())
		}
	})
	t.Run("ineligible command", func(t *testing.T) {
		s := newReleaseStandIn(t, "v0.7.0")
		deps, e, stdout, stderr := noticeDeps(t, s)
		if code := runNotice(t, []string{"version"}, deps); code != 0 || stderr.Len() != 0 || !strings.HasPrefix(stdout.String(), "ai-dev ") {
			t.Fatalf("exit %d, stderr %q", code, stderr.String())
		}
		if s.requests.Load() != 0 {
			t.Error("version reached the network")
		}
		if _, err := os.Stat(e.stateDir()); err == nil {
			t.Error("version wrote the cache")
		}
	})
}

// TestNoticeSlowLookupCountsOnce: a lookup slower than the command's wait
// still counts as the day's attempt, so the next command neither looks up
// again nor waits (F019-FR-014, review R1).
func TestNoticeSlowLookupCountsOnce(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("not-yet: T080: ai-dev update refuses on Windows until phase 7")
	}
	block := make(chan struct{})
	var requests atomic.Int32
	slow := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		select {
		case <-block:
		case <-r.Context().Done():
			return
		}
		http.Redirect(w, r, "https://"+r.Host+"/owner/repo/releases/tag/v0.7.0", http.StatusFound)
	}))
	defer slow.Close()
	deps, e, _, stderr := noticeDeps(t, nil)
	u, _ := url.Parse(slow.URL)
	deps.Update.Source = update.NewSource(slow.URL+"/owner/repo", []string{u.Host}, slow.Client())

	runNotice(t, validate, deps) // waits a second, then ends
	start := time.Now()
	runNotice(t, validate, deps)
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Errorf("the second command waited %v", elapsed)
	}
	if n := requests.Load(); n != 1 {
		t.Errorf("%d lookups", n)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr %q", stderr.String())
	}
	// Let the first lookup finish and record the release before the
	// temporary directory is removed.
	close(block)
	deadline := time.Now().Add(10 * time.Second)
	for {
		if c, ok := update.Load(e.stateDir(), e.deps.Now()); ok && c.Latest != nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the lookup never recorded the release")
		}
		time.Sleep(20 * time.Millisecond)
	}
}
