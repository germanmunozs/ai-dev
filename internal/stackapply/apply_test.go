//go:build darwin || linux || windows

package stackapply

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/stack"
	"github.com/germanmunozs/ai-dev/internal/system"
)

var (
	goStack     = choice("go", "1.27", "none", "", "go")
	springStack = choice("java", "25", "spring-boot", "4.2.0", "gradle")
	mavenStack  = choice("java", "25", "none", "", "maven")
)

// setup puts the fakes alone on PATH and returns the parent directory, the
// target inside it and the fakes' log.
func setup(t *testing.T) (parent, target, log string) {
	t.Helper()
	dir, log := fakePATH(t)
	t.Setenv("PATH", pathWith(dir))
	t.Setenv("AI_DEV_FAKE_LOG", log)
	t.Setenv("AI_DEV_FAKE_MODE", "")
	t.Setenv("AI_DEV_FAKE_MODE_ON", "")
	parent = physicalTempDir(t)
	return parent, filepath.Join(parent, "shop"), log
}

func planFor(t *testing.T, target string, ch stack.Choice) stack.Plan {
	t.Helper()
	r := stack.Request{Target: target, Choice: ch}
	if ch.Language == "go" {
		r.Metadata = map[string]string{"module": "example.com/shop"}
	}
	plan, refusal := stack.BuildPlan(r)
	if refusal != nil {
		t.Fatal(*refusal)
	}
	return plan
}

// tree lists every path under root with its type, for before/after
// comparisons (SC-004).
func tree(t *testing.T, root string) []string {
	t.Helper()
	var paths []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		paths = append(paths, rel+" "+d.Type().String())
		return nil
	})
	return paths
}

func readLog(t *testing.T, log string) string {
	t.Helper()
	data, _ := os.ReadFile(log)
	return string(data)
}

func apply(t *testing.T, plan stack.Plan, opts Options) Result {
	t.Helper()
	return Apply(context.Background(), plan, system.OSLauncher{}, opts)
}

// F017-FR-007, F017-FR-016, R-08: the steps run in order in staging, with
// the plan's arguments and environment, and the result reaches the target.
func TestApplyCreates(t *testing.T) {
	for _, existing := range []bool{false, true} {
		parent, target, log := setup(t)
		if existing {
			if err := os.Mkdir(target, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		var stagingMode fs.FileMode
		result := apply(t, planFor(t, target, goStack), Options{BeforeRename: func() {
			entries, _ := filepath.Glob(filepath.Join(parent, ".ai-dev-new-*"))
			if len(entries) == 1 {
				info, _ := os.Stat(entries[0])
				stagingMode = info.Mode().Perm()
			}
		}})
		if result.Outcome != "created" {
			t.Fatalf("existing=%v: %+v", existing, result)
		}
		// On Windows the staging directory inherits the parent's access
		// control list, as any directory created there.
		if stagingMode != 0o700 && runtime.GOOS != "windows" {
			t.Errorf("staging mode %v", stagingMode)
		}
		if got := tree(t, target); !slices.Equal(got, []string{". d---------", "go.mod ----------"}) {
			t.Errorf("target %v", got)
		}
		if got, want := result.Steps, []StepResult{{"go", 0}, {"go", 0}}; !slices.Equal(got, want) {
			t.Errorf("steps %v", got)
		}
		if leftover, _ := filepath.Glob(filepath.Join(parent, ".ai-dev-new-*")); len(leftover) != 0 {
			t.Errorf("staging left: %v", leftover)
		}
		calls := readLog(t, log)
		lines := strings.Split(strings.TrimSuffix(calls, "\n"), "\n")
		if len(lines) != 4 || lines[0] != "go [mod] [init] [example.com/shop]" || lines[2] != "go [mod] [edit] [-go=1.27]" {
			t.Fatalf("log:\n%s", calls)
		}
		for _, line := range []string{lines[1], lines[3]} {
			if !strings.Contains(line, "/.ai-dev-new-") || !strings.Contains(line, "/project NO_COLOR=1 ") {
				t.Errorf("cwd and environment: %s", line)
			}
		}
	}
}

// Steps that create the project directory run in staging; Maven's archetype
// names it after the artifact.
func TestApplyProjectDirectories(t *testing.T) {
	for _, ch := range []stack.Choice{springStack, mavenStack} {
		_, target, log := setup(t)
		result := apply(t, planFor(t, target, ch), Options{})
		if result.Outcome != "created" {
			t.Fatalf("%+v: %+v", ch, result)
		}
		manifest := "build.gradle.kts"
		if ch.Build == "maven" {
			manifest = "pom.xml"
		}
		if _, err := os.Stat(filepath.Join(target, manifest)); err != nil {
			t.Errorf("%+v: %v", ch, err)
		}
		if calls := readLog(t, log); strings.Contains(calls, "/project NO_COLOR") {
			t.Errorf("%+v ran inside the project directory:\n%s", ch, calls)
		}
	}
}

// SC-004: every refusal and failure leaves the parent and the target as
// they were, and no staging directory.
func TestApplyRefusalsLeaveNothing(t *testing.T) {
	cases := []struct {
		name    string
		choice  stack.Choice
		mode    string
		prepare func(t *testing.T, target string)
		opts    Options
		outcome string
		subject string
	}{
		{name: "target filled after planning", choice: goStack, prepare: func(t *testing.T, target string) {
			os.Mkdir(target, 0o755)
			os.WriteFile(filepath.Join(target, "README"), nil, 0o644)
		}, outcome: "target_not_empty"},
		{name: "parent removed", choice: goStack, prepare: func(t *testing.T, target string) {
			os.RemoveAll(filepath.Dir(target))
		}, outcome: "target_parent_missing"},
		{name: "generator missing", choice: goStack, prepare: func(t *testing.T, target string) {
			// An empty PATH, since /usr/bin may hold a real go (SC-007).
			t.Setenv("PATH", t.TempDir())
		}, outcome: "generator_missing", subject: "go"},
		{name: "generator failed", choice: goStack, mode: "exit3", outcome: "generator_failed", subject: "go"},
		{name: "timeout", choice: goStack, mode: "sleep", opts: Options{StepTimeout: 300 * time.Millisecond}, outcome: "generator_timeout", subject: "go"},
		{name: "symbolic link", choice: goStack, mode: "symlink", outcome: "unsafe_output", subject: "link"},
		{name: "nested .git", choice: goStack, mode: "dotgit", outcome: "unsafe_output", subject: "sub/inner/.git"},
		{name: "fifo", choice: goStack, mode: "fifo", outcome: "unsafe_output", subject: "fifo"},
		{name: "too many entries", choice: springStack, opts: Options{MaxEntries: 3}, outcome: "output_too_large"},
		{name: "file too large", choice: goStack, mode: "big", opts: Options{MaxFileBytes: 1024}, outcome: "output_too_large", subject: "big.bin"},
		{name: "total too large", choice: springStack, opts: Options{MaxTotalBytes: 10}, outcome: "output_too_large"},
	}
	if os.Getuid() == 0 {
		t.Log("running as root")
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.mode == "fifo" && runtime.GOOS == "windows" {
				t.Skip("posix-mechanism: Windows has no FIFO in the file system")
			}
			parent, target, _ := setup(t)
			plan := planFor(t, target, c.choice)
			t.Setenv("AI_DEV_FAKE_MODE", c.mode)
			if c.prepare != nil {
				c.prepare(t, target)
			}
			before := tree(t, parent)
			result := apply(t, plan, c.opts)
			if result.Outcome != c.outcome || (c.subject != "" && result.Subject != c.subject) {
				t.Fatalf("%+v, want %s %s", result, c.outcome, c.subject)
			}
			if after := tree(t, parent); !slices.Equal(before, after) {
				t.Errorf("parent changed:\n%v\n%v", before, after)
			}
			if c.outcome == "generator_failed" {
				if !slices.Equal(result.Steps, []StepResult{{"go", 3}}) {
					t.Errorf("steps %v", result.Steps)
				}
			}
		})
	}
}

// R-08 step 6: a target filled between the checks and the rename is
// refused, and the other process's file is left alone.
func TestApplyTargetFilledBeforeRename(t *testing.T) {
	for _, existing := range []bool{false, true} {
		parent, target, _ := setup(t)
		if existing {
			os.Mkdir(target, 0o755)
		}
		result := apply(t, planFor(t, target, goStack), Options{BeforeRename: func() {
			os.MkdirAll(target, 0o755)
			os.WriteFile(filepath.Join(target, "theirs"), []byte("theirs\n"), 0o644)
		}})
		if result.Outcome != "target_not_empty" {
			t.Fatalf("existing=%v: %+v", existing, result)
		}
		if got := tree(t, target); !slices.Equal(got, []string{". d---------", "theirs ----------"}) {
			t.Errorf("target %v", got)
		}
		if data, _ := os.ReadFile(filepath.Join(target, "theirs")); string(data) != "theirs\n" {
			t.Errorf("their file %q", data)
		}
		if leftover, _ := filepath.Glob(filepath.Join(parent, ".ai-dev-new-*")); len(leftover) != 0 {
			t.Errorf("staging left: %v", leftover)
		}
	}
}

// A cancelled context interrupts the running step and removes staging.
func TestApplyCancelled(t *testing.T) {
	parent, target, _ := setup(t)
	t.Setenv("AI_DEV_FAKE_MODE", "sleep")
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(300 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	result := Apply(ctx, planFor(t, target, goStack), system.OSLauncher{}, Options{})
	if result.Outcome != "cancelled" {
		t.Fatalf("%+v", result)
	}
	if time.Since(start) > 30*time.Second {
		t.Errorf("took %v", time.Since(start))
	}
	if got := tree(t, parent); !slices.Equal(got, []string{". d---------"}) {
		t.Errorf("parent %v", got)
	}
}

// Apply re-checks a plan's target: one that no longer resolves to the
// same physical path is refused.
func TestApplyRefusesAMovedTarget(t *testing.T) {
	parent, target, _ := setup(t)
	plan := planFor(t, target, goStack)
	real := filepath.Join(physicalTempDir(t), "elsewhere")
	os.Mkdir(real, 0o755)
	os.RemoveAll(parent)
	if err := os.Symlink(real, parent); err != nil {
		t.Fatal(err)
	}
	if result := apply(t, plan, Options{}); result.Outcome != "target_parent_missing" {
		t.Fatalf("%+v", result)
	}
	if got := tree(t, real); !slices.Equal(got, []string{". d---------"}) {
		t.Errorf("elsewhere %v", got)
	}
}

// Review M1: a process a generator leaves behind does not outlive its
// step, whether the step succeeds or times out, so nothing is written
// after verification or after staging is removed.
func TestApplyLeavesNoGeneratorProcess(t *testing.T) {
	for _, c := range []struct {
		mode    string
		opts    Options
		outcome string
	}{
		{"linger", Options{}, "created"},
		{"lingersleep", Options{StepTimeout: 300 * time.Millisecond}, "generator_timeout"},
	} {
		t.Run(c.mode, func(t *testing.T) {
			parent, target, _ := setup(t)
			late := filepath.Join(t.TempDir(), "late")
			t.Setenv("AI_DEV_FAKE_MODE", c.mode)
			t.Setenv("AI_DEV_FAKE_MODE_ON", "go")
			t.Setenv("AI_DEV_FAKE_LATE", late)
			if result := apply(t, planFor(t, target, goStack), c.opts); result.Outcome != c.outcome {
				t.Fatalf("%+v", result)
			}
			time.Sleep(1500 * time.Millisecond)
			if _, err := os.Stat(late); err == nil {
				t.Error("a generator's background process outlived its step")
			}
			if leftover, _ := filepath.Glob(filepath.Join(parent, ".ai-dev-new-*")); len(leftover) != 0 {
				t.Errorf("staging left: %v", leftover)
			}
		})
	}
}

// Review L2: staging is removed even when a generator left a read-only
// directory in it.
func TestApplyRemovesAReadOnlyStaging(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	parent, target, _ := setup(t)
	t.Setenv("AI_DEV_FAKE_MODE", "readonly")
	result := apply(t, planFor(t, target, goStack), Options{})
	if result.Outcome != "generator_failed" || result.StagingLeft != "" {
		t.Fatalf("%+v", result)
	}
	if leftover, _ := filepath.Glob(filepath.Join(parent, ".ai-dev-new-*")); len(leftover) != 0 {
		t.Errorf("staging left: %v", leftover)
	}
}

// Review L3: a step that runs in the project directory never follows a
// project directory a generator made a link.
func TestApplyRefusesALinkedProjectDirectory(t *testing.T) {
	_, target, log := setup(t)
	elsewhere := t.TempDir()
	t.Setenv("AI_DEV_FAKE_MODE", "linkdir")
	t.Setenv("AI_DEV_FAKE_ESCAPE", elsewhere)
	r := stack.Request{Target: target, Choice: choice("typescript", "24", "none", "", "npm"), Components: []string{"tests-lint-format"}}
	plan, refusal := stack.BuildPlan(r)
	if refusal != nil {
		t.Fatal(*refusal)
	}
	result := apply(t, plan, Options{})
	if result.Outcome != "unsafe_output" || result.Subject != plan.ProjectDir {
		t.Fatalf("%+v", result)
	}
	if calls, _ := os.ReadFile(log); strings.Contains(string(calls), "npm [pkg]") {
		t.Errorf("a step ran through the link:\n%s", calls)
	}
}
