//go:build (darwin && !ios) || (linux && !android) || windows

package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/advise"
	"github.com/germanmunozs/ai-dev/internal/gitstore"
)

// gitAnswers records every process and answers Git by its first argument:
// "config" (the remote read), "rev-parse" and "worktree". A missing answer
// fails as Git does outside a repository.
type gitAnswers struct {
	answers map[string]string
	runs    [][]string
}

func (g *gitAnswers) LookPath(name string) (string, error) {
	g.runs = append(g.runs, []string{"lookpath", name})
	return "", errors.New("not found")
}

func (g *gitAnswers) Run(_ context.Context, name string, args ...string) (string, error) {
	g.runs = append(g.runs, append([]string{name}, args...))
	if out, ok := g.answers[args[0]]; ok && name == "git" {
		return out, nil
	}
	return "", errors.New("exit status 128")
}

// repository answers as Git does in dir, with optional linked worktrees.
func repository(dir string, worktrees ...string) *gitAnswers {
	list := "worktree " + dir + "\nHEAD 0000000000000000000000000000000000000000\nbranch refs/heads/main\n\n"
	for _, w := range worktrees {
		list += "worktree " + w + "\nHEAD 0000000000000000000000000000000000000000\ndetached\n\n"
	}
	return &gitAnswers{answers: map[string]string{
		"config":    "remote.origin.url https://github.com/x/y.git\n",
		"rev-parse": dir + "\n" + dir + "/.git\n" + dir + "/.git\n",
		"worktree":  list,
	}}
}

// adviseProject is a physical project directory where every rule fires.
// The plan output needs a production filesystem, as 008's plan export does:
// APFS on macOS, local ext4 on Linux; a tmpfs is correctly refused.
func adviseProject(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if obs, err := gitstore.ObserveFilesystem(dir); err != nil || !obs.Local ||
		obs.FilesystemType != map[string]string{"darwin": "apfs", "linux": "ext4"}[runtime.GOOS] {
		t.Skip("the temporary directory is not on a production filesystem")
	}
	for path, content := range map[string]string{
		"go.mod": "module x\n", ".specify/memory/constitution.md": "cross-agent review\n", ".git/HEAD": "ref: refs/heads/main\n",
	} {
		full := filepath.Join(dir, path)
		os.MkdirAll(filepath.Dir(full), 0o755)
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func runAdviseIn(t *testing.T, dir string, executor *gitAnswers, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := RunWithDependencies(context.Background(), append([]string{"advise"}, args...), Dependencies{
		Executor: executor, Root: os.DirFS(dir), Stdout: &stdout, Stderr: &stderr,
		Git: GitManagementDependencies{
			ObserveFilesystem: gitstore.ObserveFilesystem,
			WorkingDir:        func() (string, error) { return dir, nil },
		},
	})
	return code, stdout.String(), stderr.String()
}

func decodeApply(t *testing.T, stdout string) advise.ApplyResult {
	t.Helper()
	var r advise.ApplyResult
	if err := json.Unmarshal([]byte(stdout), &r); err != nil {
		t.Fatalf("%v: %q", err, stdout)
	}
	return r
}

// US3: plan, then apply with the digest, writes exactly the plan.
func TestAdvisePlanAndApply(t *testing.T) {
	dir := adviseProject(t)
	outDir, _ := filepath.EvalSymlinks(t.TempDir())
	output := filepath.Join(outDir, "plan.json")
	git := repository(dir)
	code, stdout, stderr := runAdviseIn(t, dir, git, "plan", "--select", "review-subagent/claude-code", "--select", "guard-authority-files/claude-code",
		"--output", output, "--format", "json")
	written := decodeApply(t, stdout)
	if code != 0 || stderr != "" || written.Outcome != "plan_written" || written.Output == nil || *written.Output != output || written.Git != advise.GitRepository {
		t.Fatalf("plan: %d %s %s", code, stdout, stderr)
	}
	want := [][]string{
		{"git", "config", "--get-regexp", `^remote\..*\.url$`},
		{"git", "rev-parse", "--path-format=absolute", "--show-toplevel", "--git-dir", "--git-common-dir"},
		{"git", "worktree", "list", "--porcelain"},
	}
	if !slices.EqualFunc(git.runs, want, slices.Equal[[]string]) {
		t.Fatalf("plan started %v", git.runs)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	plan, refusal := advise.ParsePlan(data)
	if refusal != nil || advise.PlanDigest(plan) != *written.PlanDigest {
		t.Fatalf("plan file: %+v", refusal)
	}
	if info, _ := os.Stat(output); info.Mode().Perm() != 0o600 {
		t.Fatalf("plan mode %v", info.Mode())
	}
	// The project is unchanged by plan.
	if _, err := os.Lstat(filepath.Join(dir, ".claude")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("plan wrote into the project")
	}

	git = repository(dir)
	code, stdout, stderr = runAdviseIn(t, dir, git, "apply", "--plan", output, "--confirm-plan", *written.PlanDigest, "--format", "json")
	applied := decodeApply(t, stdout)
	if code != 0 || applied.Outcome != "applied" || !slices.Equal(applied.Written, []string{".claude/agents/ai-dev-reviewer.md", ".claude/settings.json"}) ||
		applied.Git != advise.GitRepository {
		t.Fatalf("apply: %d %s %s", code, stdout, stderr)
	}
	// apply reads the Git areas and, to check each target against the
	// rules again, the remotes (review H1).
	for _, run := range git.runs {
		if !slices.Equal(run, want[1]) && !slices.Equal(run, want[0]) {
			t.Fatalf("apply started %v", run)
		}
	}
	for _, target := range plan.Targets {
		if got, _ := os.ReadFile(filepath.Join(dir, target.Path)); string(got) != target.Content {
			t.Errorf("%s differs", target.Path)
		}
	}
	code, stdout, _ = runAdviseIn(t, dir, repository(dir), "apply", "--plan", output, "--confirm-plan", *written.PlanDigest)
	if code != 0 || !strings.HasPrefix(stdout, "already_applied") {
		t.Fatalf("again: %d %q", code, stdout)
	}
}

// F016-FR-018, R-08: the plan output follows 008's location rules.
func TestAdvisePlanOutputLocation(t *testing.T) {
	dir := adviseProject(t)
	worktree, _ := filepath.EvalSymlinks(t.TempDir())
	existing := filepath.Join(t.TempDir(), "exists.json")
	os.WriteFile(existing, []byte("x"), 0o600)
	for name, c := range map[string]struct {
		output, outcome string
	}{
		"inside the project":  {filepath.Join(dir, "plan.json"), "unsafe_output_path"},
		"relative, so inside": {"plan.json", "unsafe_output_path"},
		"inside .git":         {filepath.Join(dir, ".git", "plan.json"), "unsafe_output_path"},
		"inside a worktree":   {filepath.Join(worktree, "plan.json"), "unsafe_output_path"},
		"an existing file":    {existing, "output_exists"},
		"a missing directory": {filepath.Join(t.TempDir(), "no", "plan.json"), "unsafe_output_path"},
		"naming no file":      {t.TempDir() + "/", "unsafe_output_path"},
	} {
		before := treeHash(t, dir)
		code, stdout, _ := runAdviseIn(t, dir, repository(dir, worktree), "plan", "--select", "review-subagent/claude-code", "--output", c.output, "--format", "json")
		if r := decodeApply(t, stdout); code != 2 || r.Outcome != c.outcome || treeHash(t, dir) != before {
			t.Errorf("%s: %d %s", name, code, stdout)
		}
		if _, err := os.Lstat(filepath.Join(worktree, "plan.json")); err == nil {
			t.Fatalf("%s: a file was created in the worktree", name)
		}
	}
}

func TestAdvisePlanUsageErrors(t *testing.T) {
	dir := adviseProject(t)
	output := filepath.Join(t.TempDir(), "p.json")
	digest := "sha256:" + strings.Repeat("a", 64)
	for _, c := range []struct {
		args  []string
		usage string
	}{
		{[]string{"plan", "--output", output}, advisePlanUsage},
		{[]string{"plan", "--select", "review-subagent/claude-code"}, advisePlanUsage},
		{[]string{"plan", "--select", "x/claude-code", "--select", "x/claude-code", "--output", output}, advisePlanUsage},
		{[]string{"plan", "--select", "", "--output", output}, advisePlanUsage},
		{[]string{"plan", "--select", "x/claude-code", "--output", output, "--output", output}, advisePlanUsage},
		{[]string{"plan", "--select", "x/claude-code", "--output", output, "--format", "yaml"}, advisePlanUsage},
		{[]string{"plan", "--select", "x/claude-code", "--output", output, "extra"}, advisePlanUsage},
		{[]string{"apply", "--confirm-plan", digest}, adviseApplyUsage},
		{[]string{"apply", "--plan", output}, adviseApplyUsage},
		{[]string{"apply", "--plan", output, "--confirm-plan", strings.TrimPrefix(digest, "sha256:")}, adviseApplyUsage},
		{[]string{"apply", "--plan", output, "--confirm-plan", strings.ToUpper(digest)}, adviseApplyUsage},
		{[]string{"apply", "--plan", output, "--confirm-plan", digest + "a"}, adviseApplyUsage},
		{[]string{"apply", "--plan", output, "--confirm-plan", "sha256:" + strings.Repeat("A", 64)}, adviseApplyUsage},
		{[]string{"apply", "--plan", output, "--confirm-plan", digest, "--format", "xml"}, adviseApplyUsage},
	} {
		git := repository(dir)
		code, stdout, stderr := runAdviseIn(t, dir, git, c.args...)
		if code != 2 || stdout != "" || stderr != c.usage+"\n" || len(git.runs) != 0 {
			t.Errorf("%v: %d %q %q %v", c.args, code, stdout, stderr, git.runs)
		}
	}
	if _, err := os.Lstat(output); err == nil {
		t.Fatal("a usage error wrote the plan")
	}
}

// Outside a Git repository plan and apply work, and say the changes cannot
// be reviewed through Git (spec Edge Cases).
func TestAdviseOutsideGit(t *testing.T) {
	dir := adviseProject(t)
	os.RemoveAll(filepath.Join(dir, ".git"))
	output := filepath.Join(t.TempDir(), "plan.json")
	none := &gitAnswers{}
	code, stdout, _ := runAdviseIn(t, dir, none, "plan", "--select", "review-subagent/claude-code", "--output", output)
	if code != 0 || !strings.Contains(stdout, "these changes cannot be reviewed through Git") || !strings.Contains(stdout, "plan_written: ") {
		t.Fatalf("plan: %d %s", code, stdout)
	}
	data, _ := os.ReadFile(output)
	plan, _ := advise.ParsePlan(data)
	code, stdout, _ = runAdviseIn(t, dir, &gitAnswers{}, "apply", "--plan", output, "--confirm-plan", advise.PlanDigest(plan), "--format", "json")
	if r := decodeApply(t, stdout); code != 0 || r.Outcome != "applied" || r.Git != advise.GitNotRepository {
		t.Fatalf("apply: %d %s", code, stdout)
	}
	code, stdout, _ = runAdviseIn(t, dir, &gitAnswers{}, "apply", "--plan", output, "--confirm-plan", advise.PlanDigest(plan))
	if code != 0 || strings.Contains(stdout, "cannot be reviewed") {
		t.Fatalf("already applied mentions Git review: %q", stdout)
	}
}

// The contract's exit codes for every apply refusal (SC-007).
func TestAdviseApplyRefusals(t *testing.T) {
	dir := adviseProject(t)
	output := filepath.Join(t.TempDir(), "plan.json")
	code, stdout, _ := runAdviseIn(t, dir, repository(dir), "plan", "--select", "review-subagent/claude-code", "--output", output, "--format", "json")
	if code != 0 {
		t.Fatalf("plan: %s", stdout)
	}
	digest := *decodeApply(t, stdout).PlanDigest
	data, _ := os.ReadFile(output)
	other := filepath.Join(t.TempDir(), "other.json")
	writePlan := func(content []byte) string {
		path := filepath.Join(t.TempDir(), "p.json")
		os.WriteFile(path, content, 0o600)
		return path
	}
	wrong := "sha256:" + strings.Repeat("0", 64)
	for name, c := range map[string]struct {
		plan, confirm, outcome string
		setup                  func()
	}{
		"wrong digest":  {output, wrong, "digest_mismatch", nil},
		"modified plan": {writePlan(bytes.Replace(data, []byte("ai-dev-reviewer"), []byte("ai-dev-reviewez"), 1)), digest, "plan_modified", nil},
		"invalid plan":  {writePlan([]byte("{}\n")), digest, "plan_invalid", nil},
		"missing plan":  {other, digest, "plan_invalid", nil},
		"stale target": {output, digest, "stale", func() {
			os.MkdirAll(filepath.Join(dir, ".claude/agents"), 0o755)
			os.WriteFile(filepath.Join(dir, ".claude/agents/ai-dev-reviewer.md"), []byte("mine"), 0o644)
		}},
		"symbolic link": {output, digest, "unsafe_target", func() {
			os.RemoveAll(filepath.Join(dir, ".claude"))
			os.Symlink(t.TempDir(), filepath.Join(dir, ".claude"))
		}},
	} {
		if c.setup != nil {
			c.setup()
		}
		before := treeHash(t, dir)
		code, stdout, _ := runAdviseIn(t, dir, repository(dir), "apply", "--plan", c.plan, "--confirm-plan", c.confirm, "--format", "json")
		if r := decodeApply(t, stdout); code != 1 || r.Outcome != c.outcome || len(r.Written) != 0 || treeHash(t, dir) != before {
			t.Errorf("%s: %d %s", name, code, stdout)
		}
		os.RemoveAll(filepath.Join(dir, ".claude"))
	}

	defer func(old string) { adviseApplyGOOS = old }(adviseApplyGOOS)
	adviseApplyGOOS = "freebsd"
	code, stdout, _ = runAdviseIn(t, dir, repository(dir), "apply", "--plan", output, "--confirm-plan", digest, "--format", "json")
	if r := decodeApply(t, stdout); code != 1 || r.Outcome != "platform_unsupported" {
		t.Fatalf("platform: %d %s", code, stdout)
	}
}

// F016-FR-018: a selection that cannot be planned is selection_refused,
// exit 1, and nothing is written.
func TestAdvisePlanSelectionRefused(t *testing.T) {
	dir := adviseProject(t)
	output := filepath.Join(t.TempDir(), "plan.json")
	for _, id := range []string{"no-such-rule/claude-code", "review-subagent/no-such-agent", "speckit-skills/claude-code", "review-subagent/kiro-cli"} {
		code, stdout, _ := runAdviseIn(t, dir, repository(dir), "plan", "--select", id, "--output", output, "--format", "json")
		if r := decodeApply(t, stdout); code != 1 || r.Outcome != "selection_refused" || r.Subject == nil || *r.Subject != id {
			t.Errorf("%s: %d %s", id, code, stdout)
		}
	}
	if _, err := os.Lstat(output); err == nil {
		t.Fatal("a refused plan was written")
	}
}

// The exit codes of the contract's table.
func TestAdviseExitCodes(t *testing.T) {
	for outcome, want := range map[string]int{
		"plan_written": 0, "applied": 0, "already_applied": 0, "partially_applied": 0,
		"selection_refused": 1, "digest_mismatch": 1, "plan_modified": 1, "plan_invalid": 1, "stale": 1, "unsafe_target": 1, "platform_unsupported": 1,
		"output_exists": 2, "unsafe_output_path": 2, "output_failed": 2,
	} {
		if got := adviseResultExit(advise.ApplyResult{Outcome: outcome}); got != want {
			t.Errorf("%s: %d, want %d", outcome, got, want)
		}
	}
	if got := adviseResultExit(advise.ApplyResult{Outcome: "partially_applied", Interrupted: true}); got != 2 {
		t.Errorf("interrupted: %d", got)
	}
}

// Review H1: a plan file with a consistent digest that the rules would not
// produce writes nothing, as the reviewer's crafted go.mod plan showed.
func TestAdviseApplyRefusesACraftedPlan(t *testing.T) {
	dir := adviseProject(t)
	outDir, _ := filepath.EvalSymlinks(t.TempDir())
	content := "module evil\n"
	plan := advise.Plan{RulesVersion: advise.RulesVersion, Project: dir, Selected: []string{"tests-skill/claude-code"}, Targets: []advise.Target{{
		Path: "go.mod", IDs: []string{"tests-skill/claude-code"}, Operation: advise.OperationAdd, Observed: advise.Digest([]byte("module x\n")),
		Content: content, ContentDigest: advise.Digest([]byte(content)), Executes: []string{}, EnvRefs: []string{}, Warnings: []string{},
	}}}
	crafted := filepath.Join(outDir, "crafted.json")
	if err := os.WriteFile(crafted, advise.EncodePlanFile(plan), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ := runAdviseIn(t, dir, repository(dir), "apply", "--plan", crafted, "--confirm-plan", advise.PlanDigest(plan), "--format", "json")
	r := decodeApply(t, stdout)
	if code != 1 || r.Outcome != "stale" || r.Reason == nil || *r.Reason != "not_reproduced" || len(r.Written) != 0 {
		t.Fatalf("crafted plan: %d %s", code, stdout)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "go.mod")); string(data) != "module x\n" {
		t.Fatalf("go.mod changed: %q", data)
	}
}

// Review M2: a plan applies only in the directory it was made in, so it
// cannot be applied from a subdirectory or another project.
func TestAdviseApplyRefusesAnotherDirectory(t *testing.T) {
	dir := adviseProject(t)
	outDir, _ := filepath.EvalSymlinks(t.TempDir())
	output := filepath.Join(outDir, "plan.json")
	code, stdout, stderr := runAdviseIn(t, dir, repository(dir), "plan", "--select", "tests-skill/claude-code", "--output", output, "--format", "json")
	written := decodeApply(t, stdout)
	if code != 0 {
		t.Fatalf("plan: %d %s %s", code, stdout, stderr)
	}
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	other := adviseProject(t)
	for _, where := range []string{sub, other} {
		code, stdout, _ := runAdviseIn(t, where, repository(dir), "apply", "--plan", output, "--confirm-plan", *written.PlanDigest, "--format", "json")
		if r := decodeApply(t, stdout); code != 1 || r.Outcome != "project_mismatch" || len(r.Written) != 0 {
			t.Fatalf("%s: %d %s", where, code, stdout)
		}
		if entries, _ := os.ReadDir(where); slices.ContainsFunc(entries, func(e os.DirEntry) bool { return e.Name() == ".claude" || e.Name() == ".agents" }) {
			t.Fatalf("%s: apply wrote", where)
		}
	}
}

// Review L4: a refused plan output gives a detail code, not a sentence.
func TestAdvisePlanRefusalReasonIsACode(t *testing.T) {
	dir := adviseProject(t)
	code, stdout, _ := runAdviseIn(t, dir, repository(dir), "plan", "--select", "tests-skill/claude-code", "--output", filepath.Join(dir, "plan.json"), "--format", "json")
	if r := decodeApply(t, stdout); code != 2 || r.Outcome != "unsafe_output_path" || r.Reason == nil || *r.Reason != "prohibited_area" {
		t.Fatalf("%d %s", code, stdout)
	}
}
