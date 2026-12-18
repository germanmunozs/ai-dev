package gitmanager

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// scriptedReader returns one scripted result for every row.
type scriptedReader struct{ result GitRunResult }

func (r scriptedReader) Read(context.Context, GitReadRequest) (GitRunResult, error) {
	return r.result, nil
}

// G-03.2: a standard error naming a path Git could not open makes the
// status an observation error; other warnings do not.
func TestReportsUnopenedPath(t *testing.T) {
	for stderr, want := range map[string]bool{
		"warning: could not open directory 'a/b/': Filename too long\n": true,
		"error: open(\"a/very/long/path\"): Filename too long\n":        true,
		"warning: unable to access 'a/.gitignore': Filename too long\n": true,
		"error: unable to stat 'x': Permission denied\n":                true,
		"": false,
		"warning: in the working copy of 'x.txt', LF will be replaced by CRLF the next time Git touches it\n": false,
	} {
		if got := reportsUnopenedPath([]byte(stderr)); got != want {
			t.Errorf("%q: %v, want %v", stderr, got, want)
		}
	}
}

// G-03.2: on Windows such a status, though Git exits 0, is never a complete
// observation; the reason names core.longpaths.
func TestReadStatusWindowsRefusesUnopenedPath(t *testing.T) {
	s := &inspection{ctx: context.Background(), req: InspectRequest{User: UserContext{Windows: true}},
		deps: InspectorDependencies{Git: scriptedReader{GitRunResult{Stderr: []byte("warning: could not open directory 'deep/': Filename too long\n")}}}}
	if changes := s.readStatus(GitReadRequest{}, nil); changes != nil || s.obs.WorktreeObservationState != ObservationError {
		t.Fatalf("changes %v, state %s", changes, s.obs.WorktreeObservationState)
	}
	if !hasIncompatibility(s.incompatibilities, ReasonRepositoryStateIncompatible) || !strings.Contains(s.incompatibilities[0].Subject, "core.longpaths") {
		t.Fatalf("incompatibilities %v", s.incompatibilities)
	}
}

// G-03.2: core.longpaths is replayed on Windows from the person's
// configuration, like the other status-changing keys.
func TestReplayWindowsLongPaths(t *testing.T) {
	config := ConfigEvaluation{values: []configRecord{{line: configLine{key: "core.longpaths", value: "true", hasValue: true}, scope: ConfigScopeGlobal}}}
	for _, windows := range []bool{false, true} {
		s := windowsInspection(t, UserContext{Windows: windows, Home: []byte("C:/Users/u")}, "2.56.1")
		found := false
		for _, entry := range s.replay(config) {
			found = found || entry.Key == "core.longpaths" && entry.Value == "true"
		}
		if found != windows {
			t.Errorf("Windows %v: core.longpaths replayed %v", windows, found)
		}
	}
}

// G-03.1: core.autocrlf=true with a CRLF file is the conversion risk 008
// already models; LF content is neutral.
func TestConversionRiskAutoCRLF(t *testing.T) {
	config := configWith(map[string]string{"core.autocrlf": "true"})
	if got := conversionRisk(map[string]attrState{}, config, []byte("a\r\nb\r\n")); got != ConversionRiskMayTransform {
		t.Fatalf("CRLF: %s", got)
	}
	if got := conversionRisk(map[string]attrState{}, config, []byte("a\nb\n")); got != ConversionRiskNeutral {
		t.Fatalf("LF: %s", got)
	}
}

// G-03.2 against real Git: a directory beyond 260 characters, with
// core.longpaths=false, is left out of the status with a warning the rule
// recognizes; with true it is listed and there is no warning.
func TestLongPathStatusRealGit(t *testing.T) {
	for _, host := range hostGits(t) {
		git := filepath.Join(filepath.FromSlash(gitExecPath(t, host)), "git.exe")
		t.Run(filepath.Base(filepath.Dir(host)), func(t *testing.T) {
			repository := t.TempDir()
			if observation := runIsolatedGit(t, git, repository, hostileGitSentinels{}, "", nil, "init", "-q", "--", repository); observation.err != nil {
				t.Fatalf("init: %v: %s", observation.err, observation.output)
			}
			deep := repository
			for len(deep) <= 261 {
				deep = filepath.Join(deep, strings.Repeat("d", 40))
			}
			if err := os.MkdirAll(deep, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(deep, "deep-file.txt"), []byte("x\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			for _, longPaths := range []string{"false", "true"} {
				observation := runIsolatedGit(t, git, repository, hostileGitSentinels{}, "", nil,
					"-c", "core.longpaths="+longPaths, "status", "--porcelain=v2", "-z", "--untracked-files=all")
				if observation.err != nil {
					t.Fatalf("core.longpaths=%s: %v: %s", longPaths, observation.err, observation.output)
				}
				listed := strings.Contains(observation.output, "deep-file.txt")
				if refused := reportsUnopenedPath([]byte(observation.output)); refused == listed || listed != (longPaths == "true") {
					t.Fatalf("core.longpaths=%s: listed %v, rule %v: %q", longPaths, listed, refused, observation.output)
				}
			}
			t.Run("plans", func(t *testing.T) {
				t.Skip("not-yet: T116: init inspect and plan run on Windows only from T116")
			})
		})
	}
}
