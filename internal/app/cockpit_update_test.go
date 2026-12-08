package app

import (
	"bytes"
	"context"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/system"
	"github.com/germanmunozs/ai-dev/internal/update"
)

// receive reads the channel until it is closed, failing after a while.
func receive(t *testing.T, ch <-chan string) []string {
	t.Helper()
	var got []string
	timeout := time.After(10 * time.Second)
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return got
			}
			got = append(got, v)
		case <-timeout:
			t.Fatal("the channel was never closed")
		}
	}
}

// TestCockpitUpdateChannel proves F019-FR-017 and research R-10: the
// cockpit receives the newer release, or nothing, from internal/app.
func TestCockpitUpdateChannel(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("not-yet: T080: ai-dev update refuses on Windows until phase 7")
	}
	s := newReleaseStandIn(t, "v0.7.0")
	ctx := context.Background()

	e := newUpdateEnv(t, s, "v0.6.0")
	v7, v6 := update.Version{Minor: 7}, update.Version{Minor: 6}
	update.Save(e.stateDir(), update.Check{CheckedAt: e.deps.Now(), Latest: &v7})
	cfg := cockpitConfig(ctx, Dependencies{Update: e.deps}, "/bin/ai-dev", &signalGate{})
	if got := receive(t, cfg.Update); !slices.Equal(got, []string{"v0.7.0"}) {
		t.Fatalf("fresh cache: %v", got)
	}
	if s.requests.Load() != 0 {
		t.Error("a fresh cache made a request")
	}

	e = newUpdateEnv(t, s, "v0.6.0") // no cache: the lookup runs
	if got := receive(t, cockpitConfig(ctx, Dependencies{Update: e.deps}, "/bin/ai-dev", &signalGate{}).Update); !slices.Equal(got, []string{"v0.7.0"}) {
		t.Fatalf("due cache: %v", got)
	}

	e = newUpdateEnv(t, s, "v0.6.0")
	update.Save(e.stateDir(), update.Check{CheckedAt: e.deps.Now(), Latest: &v6})
	if got := receive(t, cockpitConfig(ctx, Dependencies{Update: e.deps}, "/bin/ai-dev", &signalGate{}).Update); len(got) != 0 {
		t.Fatalf("same release: %v", got)
	}

	for name, change := range map[string]func(*UpdateDependencies){
		"opt-out":   func(d *UpdateDependencies) { d.LookupEnv = envWith(d.LookupEnv, "AI_DEV_NO_UPDATE_CHECK", "1") },
		"CI":        func(d *UpdateDependencies) { d.LookupEnv = envWith(d.LookupEnv, "CI", "true") },
		"dev build": func(d *UpdateDependencies) { d.Version = func() string { return "v0.6.1-dev+abc" } },
		"windows":   func(d *UpdateDependencies) { d.GOOS = "windows" },
		"no source": func(d *UpdateDependencies) { d.Source = nil },
	} {
		e := newUpdateEnv(t, s, "v0.6.0")
		change(&e.deps)
		if cfg := cockpitConfig(ctx, Dependencies{Update: e.deps}, "/bin/ai-dev", &signalGate{}); cfg.Update != nil {
			t.Errorf("%s: a channel was given", name)
		}
	}
}

func envWith(lookup func(string) (string, bool), key, value string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		if name == key {
			return value, true
		}
		return lookup(name)
	}
}

// TestCockpitActionsSkipTheNotice proves research R-10: a command the
// cockpit launches neither looks up again nor prints a notice over the
// hand-over.
func TestCockpitActionsSkipTheNotice(t *testing.T) {
	launcher := &cockpitLauncher{status: system.ExitStatus{Exited: true}}
	runner := cockpitRunnerFor(launcher, strings.NewReader("\n"), &bytes.Buffer{})
	if err := runner.Command([]string{"doctor"}).Run(); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(launcher.spec.Env, "AI_DEV_NO_UPDATE_CHECK=1") {
		t.Fatalf("env %v", launcher.spec.Env)
	}
}
