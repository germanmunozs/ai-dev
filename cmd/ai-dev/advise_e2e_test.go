package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/advise"
)

// The end-to-end tests of ai-dev advise run the built binary in a clone of
// this repository, with the real git on a private PATH and no coding agent:
// advise starts only git, and --ask is not run here.

// adviseClone clones this repository into a temporary directory and sets
// origin to remote. It returns the clone and the environment to run in.
func adviseClone(t *testing.T, remote string) (string, []string) {
	t.Helper()
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git is not installed")
	}
	tools := t.TempDir()
	if runtime.GOOS == "windows" {
		// Git for Windows' git.exe finds its installation from its own
		// path, so it runs from there, not through a link: from its
		// launcher in <root>\cmd, which sets up the environment the
		// toolchain's git.exe (found first on the runners) expects.
		tools = filepath.Dir(gitPath)
		for dir := tools; dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
			if _, err := os.Stat(filepath.Join(dir, "cmd", "git.exe")); err == nil {
				tools = filepath.Join(dir, "cmd")
				break
			}
		}
	} else if err := os.Symlink(gitPath, filepath.Join(tools, "git")); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	env := append(slices.DeleteFunc(os.Environ(), func(v string) bool {
		return strings.HasPrefix(v, "PATH=") || strings.HasPrefix(v, "HOME=") || strings.HasPrefix(v, "GIT_")
	}), "PATH="+tools+string(os.PathListSeparator)+systemPath(), "HOME="+home, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+filepath.Join(home, "gitconfig"))
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	clone := filepath.Join(t.TempDir(), "copy")
	setupEnv := env
	if runtime.GOOS == "windows" {
		// Git for Windows' toolchain git.exe, run directly with the
		// private environment, exited with an access violation and no
		// output while cloning on the runners; the fixture is made with
		// the test's own environment, and ai-dev runs with the private
		// one. The version line shows git starts there.
		cmd := exec.Command("git", "version")
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		t.Logf("git version in the private environment: %q %v", out, err)
		setupEnv = os.Environ()
	}
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir, cmd.Env = dir, setupEnv
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	git(repoRoot, "clone", "--quiet", "--no-hardlinks", repoRoot, clone)
	git(clone, "remote", "set-url", "origin", remote)
	return clone, env
}

type adviseReport struct {
	Recommendations []struct {
		ID         string `json:"id"`
		Selectable bool   `json:"selectable"`
		Evidence   []struct {
			ID    string `json:"id"`
			File  string `json:"file"`
			Line  int    `json:"line"`
			Value string `json:"value"`
		} `json:"evidence"`
	} `json:"recommendations"`
}

type adviseResult struct {
	Outcome    string   `json:"outcome"`
	PlanDigest *string  `json:"plan_digest"`
	Output     *string  `json:"output"`
	Written    []string `json:"written"`
	Reason     *string  `json:"reason"`
	Subject    *string  `json:"subject"`
}

func decodeAdvise(t *testing.T, what, stdout string, into any) {
	t.Helper()
	if err := json.Unmarshal([]byte(stdout), into); err != nil {
		t.Fatalf("%s: %v\n%s", what, err, stdout)
	}
}

// treeHash hashes every file of dir, the Git directory included: the path,
// the mode, and the contents or a link's target.
func treeHash(t *testing.T, dir string) string {
	t.Helper()
	h := sha256.New()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		fmt.Fprintf(h, "%s\x00%v\x00", rel, info.Mode())
		switch {
		case info.Mode()&fs.ModeSymlink != 0:
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			h.Write([]byte(target))
		case info.Mode().IsRegular():
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			h.Write(data)
		}
		h.Write([]byte{0})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// SC-001: the advice for this repository names its evidence.
func TestAdviseRecommendsForThisRepository(t *testing.T) {
	bin := buildAIDev(t)
	clone, env := adviseClone(t, "https://github.com/example/ai-dev.git")
	before := treeHash(t, clone)
	stdout, stderr, code := runIn(t, bin, clone, env, "advise", "--format", "json")
	if code != 0 || stderr != "" {
		t.Fatalf("advise: exit %d, stderr %q", code, stderr)
	}
	var report adviseReport
	decodeAdvise(t, "advise", stdout, &report)
	withEvidence := 0
	evidence := map[string][]string{}
	for _, r := range report.Recommendations {
		if len(r.Evidence) > 0 {
			withEvidence++
		}
		for _, e := range r.Evidence {
			evidence[r.ID] = append(evidence[r.ID], fmt.Sprintf("%s %s %d %s", e.ID, e.File, e.Line, e.Value))
		}
	}
	if withEvidence < 5 {
		t.Errorf("%d recommendations with evidence, want at least 5:\n%s", withEvidence, stdout)
	}
	for id, want := range map[string]string{
		"review-subagent/claude-code": "constitution.cross_agent_review .specify/memory/constitution.md 85 ",
		"format-on-edit/claude-code":  "manifest.go go.mod 0 ",
		"hosting-mcp/claude-code":     "git.hosting  0 github",
	} {
		if !slices.Contains(evidence[id], want) {
			t.Errorf("%s evidence %q, want %q", id, evidence[id], want)
		}
	}
	if after := treeHash(t, clone); after != before {
		t.Errorf("advise changed the project")
	}
}

// adviseWritePlan writes the plan of one selection to a new file outside
// the clone and returns the file and its digest.
func adviseWritePlan(t *testing.T, bin, clone string, env []string, id string) (string, string) {
	t.Helper()
	planFile := filepath.Join(t.TempDir(), "plan.json")
	stdout, stderr, code := runIn(t, bin, clone, env, "advise", "plan", "--select", id, "--output", planFile, "--format", "json")
	var result adviseResult
	decodeAdvise(t, "advise plan", stdout, &result)
	if code != 0 || stderr != "" || result.Outcome != "plan_written" || result.PlanDigest == nil {
		t.Fatalf("advise plan: exit %d, stderr %q, stdout %s", code, stderr, stdout)
	}
	return planFile, *result.PlanDigest
}

func readPlan(t *testing.T, planFile string) advise.Plan {
	t.Helper()
	data, err := os.ReadFile(planFile)
	if err != nil {
		t.Fatal(err)
	}
	plan, refusal := advise.ParsePlan(data)
	if refusal != nil {
		t.Fatalf("plan: %+v", refusal)
	}
	return plan
}

// SC-008: advise, plan and apply create the subagent and nothing else, and
// nothing is staged.
func TestAdvisePlanAndApplyCreateOnlyTheSubagent(t *testing.T) {
	bin := buildAIDev(t)
	clone, env := adviseClone(t, "https://github.com/example/ai-dev.git")
	if _, stderr, code := runIn(t, bin, clone, env, "advise"); code != 0 {
		t.Fatalf("advise: exit %d, stderr %q", code, stderr)
	}
	planFile, digest := adviseWritePlan(t, bin, clone, env, "review-subagent/claude-code")
	plan := readPlan(t, planFile)
	if len(plan.Targets) != 1 {
		t.Fatalf("plan targets %+v, want one", plan.Targets)
	}
	target := plan.Targets[0].Path
	stdout, stderr, code := runIn(t, bin, clone, env, "advise", "apply", "--plan", planFile, "--confirm-plan", digest, "--format", "json")
	var result adviseResult
	decodeAdvise(t, "advise apply", stdout, &result)
	if code != 0 || stderr != "" || result.Outcome != "applied" || !slices.Equal(result.Written, []string{target}) {
		t.Fatalf("advise apply: exit %d, stderr %q, stdout %s", code, stderr, stdout)
	}
	data, err := os.ReadFile(filepath.Join(clone, filepath.FromSlash(target)))
	if err != nil || string(data) != plan.Targets[0].Content {
		t.Fatalf("%s: %v, contents differ from the plan", target, err)
	}
	status := exec.Command("git", "status", "--porcelain", "--untracked-files=all")
	status.Dir, status.Env = clone, env
	out, err := status.Output()
	if err != nil || string(out) != "?? "+target+"\n" {
		t.Fatalf("git status: %v\n%q, want only %q untracked", err, out, target)
	}
	// A second apply finds the target already in its planned state.
	stdout, _, code = runIn(t, bin, clone, env, "advise", "apply", "--plan", planFile, "--confirm-plan", digest, "--format", "json")
	decodeAdvise(t, "second apply", stdout, &result)
	if code != 0 || result.Outcome != "already_applied" {
		t.Fatalf("second apply: exit %d, %s", code, stdout)
	}
}

// SC-007: each refusal writes nothing.
func TestAdviseRefusalsChangeNothing(t *testing.T) {
	bin := buildAIDev(t)
	clone, env := adviseClone(t, "https://github.com/example/ai-dev.git")
	planFile, digest := adviseWritePlan(t, bin, clone, env, "review-subagent/claude-code")
	plan := readPlan(t, planFile)
	target := plan.Targets[0].Path
	outside := t.TempDir()

	// rewrite writes a changed plan with a consistent digest.
	rewrite := func(name string, change func(*advise.Plan)) (string, string) {
		changed := readPlan(t, planFile)
		change(&changed)
		path := filepath.Join(outside, name)
		if err := os.WriteFile(path, advise.EncodePlanFile(changed), 0o600); err != nil {
			t.Fatal(err)
		}
		return path, advise.PlanDigest(changed)
	}
	modified := filepath.Join(outside, "modified.json")
	data, err := os.ReadFile(planFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(modified, []byte(strings.Replace(string(data), `"content":"`, `"content":"x`, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	gitPlan, gitDigest := rewrite("git.json", func(p *advise.Plan) { p.Targets[0].Path = ".git/hooks/pre-commit" })
	existing := filepath.Join(outside, "existing.json")
	if err := os.WriteFile(existing, []byte("keep\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name    string
		setup   func()
		args    []string
		outcome string
		exit    int
	}{
		{"wrong digest", nil, []string{"apply", "--plan", planFile, "--confirm-plan", "sha256:" + strings.Repeat("0", 64)}, "digest_mismatch", 1},
		{"modified plan", nil, []string{"apply", "--plan", modified, "--confirm-plan", digest}, "plan_modified", 1},
		{".git target", nil, []string{"apply", "--plan", gitPlan, "--confirm-plan", gitDigest}, "unsafe_target", 1},
		{"unsafe output", nil, []string{"plan", "--select", "review-subagent/claude-code", "--output", filepath.Join(clone, "plan.json")}, "unsafe_output_path", 2},
		{"existing output", nil, []string{"plan", "--select", "review-subagent/claude-code", "--output", existing}, "output_exists", 2},
		{"symbolic link", func() {
			dir := filepath.Join(clone, filepath.FromSlash(filepath.Dir(target)))
			if err := os.RemoveAll(dir); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, dir); err != nil {
				t.Fatal(err)
			}
		}, []string{"apply", "--plan", planFile, "--confirm-plan", digest}, "unsafe_target", 1},
		{"stale target", func() {
			dir := filepath.Join(clone, filepath.FromSlash(filepath.Dir(target)))
			if err := os.Remove(dir); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(clone, filepath.FromSlash(target)), []byte("mine\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, []string{"apply", "--plan", planFile, "--confirm-plan", digest}, "stale", 1},
	} {
		if test.setup != nil {
			test.setup()
		}
		before, outsideBefore := treeHash(t, clone), treeHash(t, outside)
		stdout, stderr, code := runIn(t, bin, clone, env, append(append([]string{"advise"}, test.args...), "--format", "json")...)
		var result adviseResult
		decodeAdvise(t, test.name, stdout, &result)
		if code != test.exit || stderr != "" || result.Outcome != test.outcome {
			t.Errorf("%s: exit %d, stderr %q, stdout %s; want %s with exit %d", test.name, code, stderr, stdout, test.outcome, test.exit)
		}
		if treeHash(t, clone) != before || treeHash(t, outside) != outsideBefore {
			t.Errorf("%s changed the project or the plan files", test.name)
		}
	}
	if contents, _ := os.ReadFile(existing); string(contents) != "keep\n" {
		t.Errorf("output_exists overwrote the file: %q", contents)
	}
}

// SC-011: a credential in a remote URL appears in no output and no plan.
func TestAdviseNeverShowsARemoteCredential(t *testing.T) {
	bin := buildAIDev(t)
	clone, env := adviseClone(t, "https://user:secret123@github.com/x/y.git")
	planFile := filepath.Join(t.TempDir(), "plan.json")
	var all strings.Builder
	for _, args := range [][]string{
		{"advise"},
		{"advise", "--format", "json"},
		{"advise", "capabilities"},
		{"advise", "plan", "--select", "hosting-mcp/claude-code", "--output", planFile},
	} {
		stdout, stderr, code := runIn(t, bin, clone, env, args...)
		if code != 0 {
			t.Errorf("%v: exit %d, stderr %q", args, code, stderr)
		}
		all.WriteString(stdout + stderr)
		if slices.Contains(args, "json") {
			var report adviseReport
			decodeAdvise(t, "advise", stdout, &report)
			found := false
			for _, r := range report.Recommendations {
				for _, e := range r.Evidence {
					found = found || e.ID == "git.hosting" && e.Value == "github"
				}
			}
			if !found {
				t.Errorf("no github hosting evidence:\n%s", stdout)
			}
		}
	}
	data, err := os.ReadFile(planFile)
	if err != nil {
		t.Fatal(err)
	}
	all.Write(data)
	if strings.Contains(all.String(), "secret123") {
		t.Fatalf("the credential appears in the output or the plan")
	}
}
