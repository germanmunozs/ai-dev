//go:build darwin || linux

package app

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/stack"
	"github.com/germanmunozs/ai-dev/internal/stackapply"
	"github.com/germanmunozs/ai-dev/internal/system"
)

// newFakes copies the fake generators of internal/stackapply into a
// private directory, makes it the whole PATH with /usr/bin and /bin, and
// returns the log they append to (SC-007).
func newFakes(t *testing.T) (dir, log string) {
	t.Helper()
	dir = t.TempDir()
	source := filepath.Join("..", "stackapply", "testdata", "fakes")
	entries, err := os.ReadDir(source)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(source, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, e.Name()), data, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	log = filepath.Join(t.TempDir(), "calls.log")
	t.Setenv("PATH", dir+":/usr/bin:/bin")
	t.Setenv("AI_DEV_FAKE_LOG", log)
	t.Setenv("AI_DEV_FAKE_MODE", "")
	return dir, log
}

func physicalDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func newLines(answers ...string) string { return strings.Join(answers, "\n") + "\n" }

type newWizardRun struct {
	code           int
	stdout, stderr string
}

func runNewWizardFor(t *testing.T, args []string, input string, interactive bool) newWizardRun {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := runNewWizard(context.Background(), args, newDeps{
		Launcher:    system.OSLauncher{},
		LookPath:    exec.LookPath,
		GOOS:        "linux",
		Stdin:       strings.NewReader(input),
		Interactive: interactive,
		Stdout:      &stdout,
		Stderr:      &stderr,
		Today:       func() string { return "2026-12-01" },
	})
	return newWizardRun{code, stdout.String(), stderr.String()}
}

func digestOf(t *testing.T, r stack.Request) string {
	t.Helper()
	plan, refusal := stack.BuildPlan(r)
	if refusal != nil {
		t.Fatal(*refusal)
	}
	return stack.PlanDigest(plan)
}

func inOrder(t *testing.T, text string, parts ...string) {
	t.Helper()
	at := 0
	for _, part := range parts {
		i := strings.Index(text[at:], part)
		if i < 0 {
			t.Fatalf("%q missing or out of order in:\n%s", part, text)
		}
		at += i + len(part)
	}
}

var goRequest = func(target string) stack.Request {
	return stack.Request{Target: target, Choice: stack.Choice{Language: "go", LanguageVersion: "1.27", Framework: "none", Build: "go"}}
}

// F017-FR-017, US1 scenarios 1–2, SC-001: the questions in order, the plan
// shown before anything is written, the digest typed, the project created
// with the same digest as `new plan`.
func TestNewWizardCreatesAProject(t *testing.T) {
	_, log := newFakes(t)
	target := filepath.Join(physicalDir(t), "svc")
	digest := digestOf(t, goRequest(target))
	run := runNewWizardFor(t, []string{"--project-dir", target}, newLines("go", "", "", "", "", "", "none", digest), true)
	if run.code != 0 {
		t.Fatalf("exit %d\n%s\n%s", run.code, run.stdout, run.stderr)
	}
	inOrder(t, run.stdout,
		"Language", "1. java", "3. go", "Language version", "1.27", "Framework", "Build tool",
		"name [svc]", "module [svc]", "Harness components",
		"Plan for", `"go" "mod" "init" "svc"`, `"go" "mod" "edit" "-go=1.27"`, "Plan digest: "+digest,
		"Type the plan digest to create the project:", "Created",
	)
	if strings.Contains(run.stdout, "Project directory") {
		t.Error("asked for the target although --project-dir was given")
	}
	if _, err := os.Stat(filepath.Join(target, "go.mod")); err != nil {
		t.Error(err)
	}
	calls, _ := os.ReadFile(log)
	if !strings.Contains(string(calls), "go [mod] [init] [svc]\n") || !strings.Contains(string(calls), "go [mod] [edit] [-go=1.27]\n") {
		t.Errorf("calls:\n%s", calls)
	}
}

// The target is asked first when --project-dir is not given.
func TestNewWizardAsksForTheTarget(t *testing.T) {
	newFakes(t)
	target := filepath.Join(physicalDir(t), "svc")
	digest := digestOf(t, goRequest(target))
	run := runNewWizardFor(t, nil, newLines("", target, "go", "", "", "", "", "", "none", digest), true)
	if run.code != 0 {
		t.Fatalf("exit %d\n%s\n%s", run.code, run.stdout, run.stderr)
	}
	inOrder(t, run.stdout, "Project directory", "Project directory", "Language")
}

// US1 scenario 1: each step offers only compatible options; an unknown
// answer asks again; Spring Boot asks its closed dependency list.
func TestNewWizardOffersCompatibleOptions(t *testing.T) {
	newFakes(t)
	parent := physicalDir(t)
	run := runNewWizardFor(t, []string{"--project-dir", filepath.Join(parent, "k")}, newLines("kotlin", "", "", "q"), true)
	if run.code != 2 {
		t.Fatalf("exit %d", run.code)
	}
	build := run.stdout[strings.LastIndex(run.stdout, "Build tool"):]
	if !strings.Contains(build, "1. gradle") || strings.Contains(build, "maven") {
		t.Errorf("kotlin build options:\n%s", build)
	}
	run = runNewWizardFor(t, []string{"--project-dir", filepath.Join(parent, "j")}, newLines("rust", "java", "21", "spring-boot", "", "", "", "", "", "", "web,2", "q"), true)
	if run.code != 2 {
		t.Fatalf("exit %d\n%s", run.code, run.stdout)
	}
	inOrder(t, run.stdout, "Language", "Language", "Framework", "1. none", "2. spring-boot", "Framework version", "4.2.0",
		"Build tool", "1. gradle", "2. maven", "name", "group [com.example]", "artifact", "package", "Dependencies", "actuator", "webflux", "Harness components")
	goRun := runNewWizardFor(t, []string{"--project-dir", filepath.Join(parent, "g")}, newLines("go", "", "", "", "", "", "q"), true)
	if strings.Contains(goRun.stdout, "Framework version") || strings.Contains(goRun.stdout, "Dependencies") {
		t.Errorf("go asked a framework version or dependencies:\n%s", goRun.stdout)
	}
}

// US1 scenario 3: q at any step, a wrong digest, and the end of input
// cancel; nothing is written and no generator runs.
func TestNewWizardCancelWritesNothing(t *testing.T) {
	_, log := newFakes(t)
	full := []string{"go", "", "", "", "", "", "none"}
	for i := 0; i <= len(full); i++ {
		parent := physicalDir(t)
		target := filepath.Join(parent, "svc")
		answers := append(slices.Clone(full[:i]), "q")
		run := runNewWizardFor(t, []string{"--project-dir", target}, newLines(answers...), true)
		if run.code != 2 || !strings.Contains(run.stdout, "Cancelled. Nothing was created.") {
			t.Errorf("q after %d answers: exit %d\n%s", i, run.code, run.stdout)
		}
		if entries, _ := os.ReadDir(parent); len(entries) != 0 {
			t.Errorf("q after %d answers left %v", i, entries)
		}
	}
	parent := physicalDir(t)
	target := filepath.Join(parent, "svc")
	for _, input := range []string{newLines(append(slices.Clone(full), "sha256:"+strings.Repeat("0", 64))...), newLines(full...)} {
		run := runNewWizardFor(t, []string{"--project-dir", target}, input, true)
		if run.code != 2 || !strings.Contains(run.stdout, "Cancelled. Nothing was created.") {
			t.Errorf("exit %d\n%s", run.code, run.stdout)
		}
	}
	if entries, _ := os.ReadDir(parent); len(entries) != 0 {
		t.Errorf("left %v", entries)
	}
	if calls, _ := os.ReadFile(log); strings.Contains(string(calls), "[mod]") {
		t.Errorf("a generator ran:\n%s", calls)
	}
}

// US1 scenario 4: a non-empty target is refused before any question.
func TestNewWizardRefusesANonEmptyTarget(t *testing.T) {
	newFakes(t)
	target := physicalDir(t)
	os.WriteFile(filepath.Join(target, "README"), nil, 0o644)
	run := runNewWizardFor(t, []string{"--project-dir", target}, newLines("go"), true)
	if run.code != 1 || strings.Contains(run.stdout, "Language") || !strings.Contains(run.stderr, "must be absent or an empty directory") {
		t.Fatalf("exit %d\n%s\n%s", run.code, run.stdout, run.stderr)
	}
}

// US1 scenario 5: a missing generator is named with its installation
// reference, and nothing is created.
func TestNewWizardMissingGenerator(t *testing.T) {
	newFakes(t)
	t.Setenv("PATH", "/usr/bin:/bin")
	target := filepath.Join(physicalDir(t), "svc")
	run := runNewWizardFor(t, []string{"--project-dir", target}, newLines("go", "", "", "", "", "", "none"), true)
	if run.code != 1 || !strings.Contains(run.stderr, `"go"`) || !strings.Contains(run.stderr, "https://go.dev/doc/install") {
		t.Fatalf("exit %d\n%s\n%s", run.code, run.stdout, run.stderr)
	}
	if strings.Contains(run.stdout, "Type the plan digest") {
		t.Error("asked for the digest")
	}
	if _, err := os.Lstat(target); err == nil {
		t.Error("target created")
	}
}

// The warnings of a downloaded generator, and the language notice shown
// with the plan without changing its digest.
func TestNewWizardWarningsAndNotice(t *testing.T) {
	newFakes(t)
	parent := physicalDir(t)
	target := filepath.Join(parent, "web")
	run := runNewWizardFor(t, []string{"--project-dir", target}, newLines("typescript", "", "react", "", "", "", "none", "q"), true)
	inOrder(t, run.stdout, `"npm" "exec" "--yes" "--package=create-vite@9.4.0"`, "uses the network",
		"downloads and runs third-party code", "accepts the package manager's download prompt automatically")

	// The fake go reports 1.27; choosing 1.26 gives the notice.
	r := goRequest(filepath.Join(parent, "old"))
	r.Choice.LanguageVersion = "1.26"
	digest := digestOf(t, r)
	run = runNewWizardFor(t, []string{"--project-dir", r.Target}, newLines("go", "1.26", "", "", "", "", "none", digest), true)
	if run.code != 0 || !strings.Contains(run.stdout, "language_version_missing") {
		t.Fatalf("exit %d\n%s\n%s", run.code, run.stdout, run.stderr)
	}
}

// Without a terminal: exit 2 and nothing asked.
func TestNewWizardNeedsATerminal(t *testing.T) {
	newFakes(t)
	run := runNewWizardFor(t, []string{"--project-dir", filepath.Join(physicalDir(t), "svc")}, newLines("go"), false)
	if run.code != 2 || run.stdout != "" || !strings.Contains(run.stderr, "interactive_terminal_required") {
		t.Fatalf("exit %d\n%s\n%s", run.code, run.stdout, run.stderr)
	}
}

// SC-001, US2: with the defaults, all four harness components and the
// default agents, in one session; the plan has the same digest as
// `new plan` and the project gets every harness file.
func TestNewWizardAllComponents(t *testing.T) {
	newFakes(t)
	target := filepath.Join(physicalDir(t), "svc")
	r := goRequest(target)
	r.Components, r.CreatedOn = stack.Components, "2026-12-01"
	plan, refusal := stack.BuildPlan(r)
	if refusal != nil {
		t.Fatal(*refusal)
	}
	run := runNewWizardFor(t, []string{"--project-dir", target}, newLines("go", "", "", "", "", "", "", "", stack.PlanDigest(plan)), true)
	if run.code != 0 {
		t.Fatalf("exit %d\n%s\n%s", run.code, run.stdout, run.stderr)
	}
	for _, f := range plan.Harness {
		if data, err := os.ReadFile(filepath.Join(target, f.Path)); err != nil || string(data) != f.Content {
			t.Errorf("%s: %v", f.Path, err)
		}
	}
}

// F017-FR-017, US3 Independent Test: for the same target and choices the
// assistant's plan has `new plan`'s digest, and both create the same tree.
func TestNewWizardMatchesNewPlan(t *testing.T) {
	newFakes(t)
	parent := productionDir(t)
	planFile := filepath.Join(productionDir(t), "plan.json")
	target := filepath.Join(parent, "svc")
	run := runNewIn(t, parent, stackapply.Options{}, "plan", "--project-dir", target, "--lang", "go", "--version", "1.27",
		"--build", "go", "--harness", "tests-lint-format", "--harness", "ci-commands", "--output", planFile, "--format", "json")
	digest := *run.result(t).PlanDigest

	wizard := runNewWizardFor(t, []string{"--project-dir", target}, newLines("go", "", "", "", "", "", "tests-lint-format,ci-commands", "q"), true)
	if !strings.Contains(wizard.stdout, "Plan digest: "+digest+"\n") {
		t.Fatalf("the assistant's digest differs:\n%s", wizard.stdout)
	}
	if run := runNewIn(t, parent, stackapply.Options{}, newApplyArgs(planFile, digest)...); run.code != 0 {
		t.Fatalf("apply: %+v", run)
	}
	other := filepath.Join(productionDir(t), "svc")
	r := goRequest(other)
	r.Components = []string{"ci-commands", "tests-lint-format"}
	plan, _ := stack.BuildPlan(r)
	if w := runNewWizardFor(t, []string{"--project-dir", other}, newLines("go", "", "", "", "", "", "1,2", stack.PlanDigest(plan)), true); w.code != 0 {
		t.Fatalf("wizard: %+v", w)
	}
	if a, b := listTree(target), listTree(other); !slices.Equal(a, b) {
		t.Errorf("trees differ:\n%v\n%v", a, b)
	}
}
