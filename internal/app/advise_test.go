package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/germanmunozs/ai-dev/internal/advise"
	"github.com/germanmunozs/ai-dev/internal/agent"
)

// adviseExecutor records every process advise starts and answers the
// remote read with output.
type adviseExecutor struct {
	output string
	err    error
	runs   [][]string
}

func (e *adviseExecutor) LookPath(name string) (string, error) {
	e.runs = append(e.runs, []string{"lookpath", name})
	return "", errors.New("not found")
}

func (e *adviseExecutor) Run(_ context.Context, name string, args ...string) (string, error) {
	e.runs = append(e.runs, append([]string{name}, args...))
	return e.output, e.err
}

func runAdvise(t *testing.T, root fs.FS, executor *adviseExecutor, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := RunWithDependencies(context.Background(), append([]string{"advise"}, args...), Dependencies{
		Executor: executor, Root: root, Stdout: &stdout, Stderr: &stderr,
	})
	return code, stdout.String(), stderr.String()
}

// R-12: the matrix holds exactly the catalog's agents, in catalog order.
// The catalog's code holds no versions, so advise's own test checks them.
func TestAdviseMatrixMatchesCatalog(t *testing.T) {
	var catalog []string
	for _, a := range agent.Catalog() {
		catalog = append(catalog, string(a.ID))
	}
	if !slices.Equal(advise.MatrixAgents(), catalog) {
		t.Fatalf("matrix %v, catalog %v", advise.MatrixAgents(), catalog)
	}
}

func TestAdviseCapabilitiesCommand(t *testing.T) {
	code, stdout, stderr := runAdvise(t, fstest.MapFS{}, &adviseExecutor{}, "capabilities", "--format", "json", "--agent", "opencode")
	agentID := "opencode"
	if want := string(advise.EncodeCapabilitiesJSON(advise.Capabilities(advise.Filters{Agent: &agentID}))); code != 0 || stdout != want || stderr != "" {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
	if code, stdout, _ := runAdvise(t, fstest.MapFS{}, &adviseExecutor{}, "capabilities"); code != 0 || !strings.HasPrefix(stdout, "claude-code\n") {
		t.Fatalf("text: %d %q", code, stdout)
	}
	for _, args := range [][]string{
		{"capabilities", "--bogus"},
		{"capabilities", "--agent", "a", "--agent", "b"},
		{"capabilities", "--agent", "codex-cli", "--agent", "codex-cli"},
		{"capabilities", "--kind", "hook", "--kind", "skill"},
		{"capabilities", "--kind", "plugin"},
		{"capabilities", "--agent", "Claude-Code"},
		{"capabilities", "--format", "yaml"},
		{"capabilities", "extra"},
	} {
		executor := &adviseExecutor{}
		code, stdout, stderr := runAdvise(t, fstest.MapFS{}, executor, args...)
		if code != 2 || stdout != "" || stderr != adviseCapabilitiesUsage+"\n" || len(executor.runs) != 0 {
			t.Errorf("%v: %d %q %q %v", args, code, stdout, stderr, executor.runs)
		}
	}
}

func TestAdviseUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{"--bogus"}, {"--kind", "hook", "--kind", "hook"}, {"--agent", "nope"}, {"--format", "xml"}, {"extra"}, {"--format", "json", "--format", "text"},
	} {
		executor := &adviseExecutor{}
		code, stdout, stderr := runAdvise(t, fstest.MapFS{}, executor, args...)
		if code != 2 || stdout != "" || stderr != adviseUsage+"\n" || len(executor.runs) != 0 {
			t.Errorf("%v: %d %q %q %v", args, code, stdout, stderr, executor.runs)
		}
	}
}

const validConfig = `{"schema_version":"ai-dev.agents/v1","agents":["qwen-code","gemini-cli"],` +
	`"roles":{"specification":"gemini-cli","planning":"gemini-cli","implementation":"qwen-code","review":"gemini-cli","remediation":"qwen-code"}}`

func decodeReport(t *testing.T, stdout string) advise.Report {
	t.Helper()
	var r advise.Report
	if err := json.Unmarshal([]byte(stdout), &r); err != nil {
		t.Fatalf("%v: %q", err, stdout)
	}
	return r
}

// F016-FR-013, US1 scenario 7.
func TestAdviseTargets(t *testing.T) {
	config := func(content string) fstest.MapFS {
		return fstest.MapFS{".ai-dev/agents.json": &fstest.MapFile{Data: []byte(content)}}
	}
	code, stdout, _ := runAdvise(t, config(validConfig), &adviseExecutor{}, "--format", "json")
	if r := decodeReport(t, stdout); code != 0 || r.Targets.Source != advise.SourceProjectConfiguration || !slices.Equal(r.Targets.Agents, []string{"gemini-cli", "qwen-code"}) {
		t.Fatalf("valid: %d %+v", code, r.Targets)
	}
	code, stdout, _ = runAdvise(t, fstest.MapFS{}, &adviseExecutor{}, "--format", "json")
	if r := decodeReport(t, stdout); code != 0 || r.Targets.Source != advise.SourceBuiltinAssignment || !slices.Equal(r.Targets.Agents, []string{"claude-code", "codex-cli"}) {
		t.Fatalf("absent: %d %+v", code, r.Targets)
	}
	code, stdout, _ = runAdvise(t, config("{"), &adviseExecutor{}, "--format", "json")
	r := decodeReport(t, stdout)
	if code != 1 || r.Targets.Source != advise.SourceConfigurationInvalid || len(r.Recommendations) != 0 || len(r.Targets.Reasons) == 0 || r.Outcome != "configuration_invalid" {
		t.Fatalf("invalid: %d %+v", code, r)
	}
	code, stdout, _ = runAdvise(t, config("{"), &adviseExecutor{})
	if code != 1 || !strings.HasPrefix(stdout, "configuration_invalid") {
		t.Fatalf("invalid text: %d %q", code, stdout)
	}
	for name, root := range map[string]fstest.MapFS{"valid": config(validConfig), "absent": {}, "invalid": config("{")} {
		code, stdout, _ := runAdvise(t, root, &adviseExecutor{}, "--format", "json", "--agent", "opencode")
		r := decodeReport(t, stdout)
		if code != 0 || r.Targets.Source != advise.SourceAgentOption || !slices.Equal(r.Targets.Agents, []string{"opencode"}) || len(r.Recommendations) == 0 {
			t.Errorf("%s with --agent: %d %+v", name, code, r.Targets)
		}
	}
}

// F016-FR-015, SC-006: advise starts exactly the remote read, and a
// failing Git still gives a report.
func TestAdviseStartsOnlyTheRemoteRead(t *testing.T) {
	executor := &adviseExecutor{output: "remote.origin.url https://user:secret123@github.com/x/y.git\n"}
	code, stdout, _ := runAdvise(t, fstest.MapFS{}, executor, "--format", "json")
	want := [][]string{{"git", "config", "--get-regexp", `^remote\..*\.url$`}}
	if code != 0 || !slices.EqualFunc(executor.runs, want, slices.Equal[[]string]) {
		t.Fatalf("runs %v", executor.runs)
	}
	if strings.Contains(stdout, "secret123") || !strings.Contains(stdout, `"value":"github"`) {
		t.Fatalf("hosting: %s", stdout)
	}
	failing := &adviseExecutor{err: errors.New("exit status 128: fatal: not a git repository")}
	code, stdout, stderr := runAdvise(t, fstest.MapFS{}, failing, "--format", "json")
	if code != 0 || strings.Contains(stdout, "git.hosting") || strings.Contains(stdout+stderr, "fatal") {
		t.Fatalf("failing git: %d %s %s", code, stdout, stderr)
	}
}

func treeHash(t *testing.T, dir string) string {
	t.Helper()
	h := sha256.New()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		fmt.Fprintf(h, "%s %v %d %v\n", path, info.Mode(), info.Size(), info.ModTime().UnixNano())
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			h.Write(data)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// SC-006: the project tree is byte-identical after advise.
func TestAdviseWritesNothing(t *testing.T) {
	dir := t.TempDir()
	for path, content := range map[string]string{
		"go.mod": "module x", ".claude/settings.json": `{"hooks":{}}`, ".specify/memory/constitution.md": "cross-agent review",
		".ai-dev/agents.json": validConfig,
	} {
		full := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	before := treeHash(t, dir)
	for _, args := range [][]string{{}, {"--format", "json"}, {"capabilities"}, {"--agent", "claude-code"}} {
		runAdvise(t, os.DirFS(dir), &adviseExecutor{}, args...)
	}
	if after := treeHash(t, dir); after != before {
		t.Fatal("advise changed the project tree")
	}
}

// The report over this repository finishes within the time limit, and
// gives at least five recommendations with evidence (SC-001's shape).
func TestAdviseThisRepository(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	code, stdout, _ := runAdvise(t, os.DirFS(root), &adviseExecutor{output: "remote.origin.url git@github.com:x/y.git\n"}, "--format", "json")
	if elapsed := time.Since(start); elapsed > adviseTimeLimit {
		t.Fatalf("took %v, limit %v", elapsed, adviseTimeLimit)
	}
	r := decodeReport(t, stdout)
	withEvidence := 0
	for _, rec := range r.Recommendations {
		if len(rec.Evidence) > 0 {
			withEvidence++
		}
	}
	if code != 0 || len(r.Recommendations) < 5 || withEvidence < 3 {
		t.Fatalf("code %d, %d recommendations, %d with evidence", code, len(r.Recommendations), withEvidence)
	}
}
