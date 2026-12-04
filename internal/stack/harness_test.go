package stack

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"io"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/germanmunozs/ai-dev/internal/checks"
	"github.com/germanmunozs/ai-dev/internal/doctor"
)

const createdOn = "2026-12-01"

var (
	javaGradle   = Choice{"java", "25", "none", "", "gradle"}
	javaMaven    = Choice{"java", "21", "none", "", "maven"}
	springMaven  = Choice{"java", "25", "spring-boot", "4.2.0", "maven"}
	kotlinSpring = Choice{"kotlin", "25", "spring-boot", "4.2.0", "gradle"}
	tsVanilla    = Choice{"typescript", "24", "none", "", "npm"}
	jsReact      = Choice{"javascript", "22", "react", "9.4.0", "npm"}
)

// representative are one choice per generator shape.
var representative = []Choice{goNone, javaGradle, javaMaven, springGradle, springMaven, kotlinNone, kotlinSpring, pythonNone, djangoUV, tsVanilla, reactNPM, jsReact}

func harnessPlan(t *testing.T, ch Choice, components ...string) Plan {
	t.Helper()
	r := request(ch)
	r.Components = components
	if slices.Contains(components, "speckit-constitution") {
		r.CreatedOn = createdOn
	}
	plan, refusal := BuildPlan(r)
	if refusal != nil {
		t.Fatalf("%+v %v: %+v", ch, components, *refusal)
	}
	return plan
}

func harnessFile(plan Plan, path string) (HarnessFile, bool) {
	for _, f := range plan.Harness {
		if f.Path == path {
			return f, true
		}
	}
	return HarnessFile{}, false
}

// testsLintFormatFiles are research R-06's files of component (a).
func testsLintFormatFiles(ch Choice) []string {
	switch {
	case ch.Language == "go":
		return []string{"internal/example/example.go", "internal/example/example_test.go"}
	case ch.Language == "java" && ch.Build == "gradle":
		return []string{"config/checkstyle/checkstyle.xml", "gradle/ai-dev-quality.init.gradle"}
	case ch.Language == "java" && ch.Framework == "none":
		return []string{".gitignore", "config/checkstyle/checkstyle.xml"}
	case ch.Language == "java":
		return []string{"config/checkstyle/checkstyle.xml"}
	case ch.Language == "kotlin":
		return []string{"gradle/ai-dev-quality.init.gradle"}
	case ch.Language == "python":
		return []string{".gitignore", "ruff.toml", "tests/test_example.py"}
	case ch.Language == "typescript":
		return []string{".prettierrc.json", "src/example.test.ts"}
	}
	return []string{".prettierrc.json", "src/example.test.js"}
}

// F017-FR-009, FR-010, FR-011, FR-013, US2 scenarios 1, 2, 4, 5: each
// component adds exactly its files, sorted by path.
func TestHarnessFiles(t *testing.T) {
	subsets := [][]string{
		{}, {"tests-lint-format"}, {"ci-commands"}, {"speckit-constitution"},
		{"tests-lint-format", "ci-commands", "speckit-constitution"},
	}
	for _, ch := range representative {
		for _, components := range subsets {
			plan := harnessPlan(t, ch, components...)
			want := map[string]string{}
			if slices.Contains(components, "tests-lint-format") {
				for _, p := range testsLintFormatFiles(ch) {
					want[p] = "tests-lint-format"
				}
			}
			if slices.Contains(components, "ci-commands") {
				want["Makefile"], want[".github/workflows/ci.yml"] = "ci-commands", "ci-commands"
			}
			if slices.Contains(components, "speckit-constitution") {
				want[".specify/memory/constitution.md"] = "speckit-constitution"
			}
			var paths []string
			for _, f := range plan.Harness {
				paths = append(paths, f.Path)
				if want[f.Path] != f.Component {
					t.Errorf("%+v %v: %s component %q, want %q", ch, components, f.Path, f.Component, want[f.Path])
				}
				if f.ContentDigest != digest(f.Content) || f.Content == "" || !strings.HasSuffix(f.Content, "\n") {
					t.Errorf("%+v %s: digest or content", ch, f.Path)
				}
				if f.BeforeGenerators != (f.Path == ".specify/memory/constitution.md") {
					t.Errorf("%+v %s: before_generators %v", ch, f.Path, f.BeforeGenerators)
				}
			}
			if len(paths) != len(want) || !slices.IsSorted(paths) {
				t.Errorf("%+v %v: paths %v, want %v", ch, components, paths, want)
			}
		}
	}
}

// F017-FR-011 and the lint decision (research R-06): the Makefile has the
// four targets with each stack's commands; lint never checks formatting.
func TestMakefile(t *testing.T) {
	notConfigured := "@echo \"%s: not configured; choose the tests-lint-format component of ai-dev new\""
	gradleLint := "./gradlew --init-script gradle/ai-dev-quality.init.gradle aiDevLint"
	gradleFormat := "./gradlew --init-script gradle/ai-dev-quality.init.gradle spotlessApply"
	mvnLint := " -B -ntp org.apache.maven.plugins:maven-checkstyle-plugin:3.6.0:check -Dcheckstyle.config.location=config/checkstyle/checkstyle.xml -Dcheckstyle.includeTestSourceDirectory=true"
	mvnFormat := " -B -ntp com.spotify.fmt:fmt-maven-plugin:2.29:format"
	cases := []struct {
		ch          Choice
		withA       bool
		build, test string
		lint, form  string
	}{
		{goNone, false, "go build ./...", "go test ./...", "go vet ./...", "gofmt -w ."},
		{javaGradle, true, "./gradlew assemble", "./gradlew test", gradleLint, gradleFormat},
		{kotlinSpring, true, "./gradlew assemble", "./gradlew test", gradleLint, gradleFormat},
		{javaGradle, false, "./gradlew assemble", "./gradlew test", "lint", "format"},
		{javaMaven, true, "mvn -B -ntp package -DskipTests", "mvn -B -ntp test", "mvn" + mvnLint, "mvn" + mvnFormat},
		{springMaven, true, "./mvnw -B -ntp package -DskipTests", "./mvnw -B -ntp test", "./mvnw" + mvnLint, "./mvnw" + mvnFormat},
		{pythonNone, true, `uv run python -m compileall -q -x '\.venv' .`, "uv run pytest", "uv run ruff check .", "uv run ruff format ."},
		{pythonNone, false, `uv run python -m compileall -q -x '\.venv' .`, "test", "lint", "format"},
		{djangoUV, false, `uv run python -m compileall -q -x '\.venv' .`, "uv run python manage.py test", "lint", "format"},
		{tsVanilla, true, "npm run build", "npm test", "npm run lint", "npm run format"},
		{tsVanilla, false, "npm run build", "test", "lint", "format"},
		{reactNPM, false, "npm run build", "test", "npm run lint", "format"},
	}
	for _, c := range cases {
		components := []string{"ci-commands"}
		if c.withA {
			components = append(components, "tests-lint-format")
		}
		f, _ := harnessFile(harnessPlan(t, c.ch, components...), "Makefile")
		for target, command := range map[string]string{"build": c.build, "test": c.test, "lint": c.lint, "format": c.form} {
			if !strings.Contains(command, " ") && command == target {
				command = strings.Replace(notConfigured, "%s", target, 1)
			}
			if !strings.Contains(f.Content, "\n"+target+":\n\t"+command+"\n") {
				t.Errorf("%+v a=%v: target %s is not %q:\n%s", c.ch, c.withA, target, command, f.Content)
			}
		}
		if !strings.Contains(f.Content, ".PHONY: build test lint format\n") {
			t.Errorf("%+v: no .PHONY", c.ch)
		}
		for _, line := range strings.Split(f.Content, "\n") {
			if strings.HasPrefix(line, " ") {
				t.Errorf("%+v: recipe line not indented with a tab: %q", c.ch, line)
			}
		}
		for _, check := range []string{"spotlessCheck", "--check", "format --check", "fmt:check"} {
			if strings.Contains(f.Content, check) {
				t.Errorf("%+v: the Makefile checks formatting (%s)", c.ch, check)
			}
		}
	}
}

var shaUse = regexp.MustCompile(`uses: ([a-z-]+/[a-z-]+)@([0-9a-f]{40}) # v\d+\.\d+\.\d+\n`)

// F017-FR-011: one job on ubuntu-latest that installs the chosen version
// with the official setup action pinned to a commit, installs the
// dependencies where the stack has them, and runs build, test and lint.
func TestCIWorkflow(t *testing.T) {
	cases := []struct {
		ch      Choice
		setup   string
		with    string
		install string
	}{
		{goNone, "actions/setup-go", "go-version: \"1.27\"", ""},
		{javaGradle, "actions/setup-java", "distribution: temurin\n          java-version: \"25\"", ""},
		{kotlinSpring, "actions/setup-java", "java-version: \"25\"", ""},
		{djangoUV, "astral-sh/setup-uv", "python-version: \"3.15\"", "      - run: uv sync\n"},
		{jsReact, "actions/setup-node", "node-version: \"22\"", "      - run: npm install\n"},
	}
	for _, c := range cases {
		f, _ := harnessFile(harnessPlan(t, c.ch, "ci-commands"), ".github/workflows/ci.yml")
		uses := shaUse.FindAllStringSubmatch(f.Content, -1)
		if len(uses) != 2 || uses[0][1] != "actions/checkout" || uses[1][1] != c.setup {
			t.Errorf("%+v uses %v:\n%s", c.ch, uses, f.Content)
		}
		for _, part := range []string{"runs-on: ubuntu-latest\n", "permissions:\n  contents: read\n", "persist-credentials: false\n", c.with,
			c.install + "      - run: make build\n      - run: make test\n      - run: make lint\n"} {
			if !strings.Contains(f.Content, part) {
				t.Errorf("%+v: missing %q in\n%s", c.ch, part, f.Content)
			}
		}
		if strings.Contains(f.Content, "\t") || strings.Contains(f.Content, "make format") {
			t.Errorf("%+v: a tab or a format step", c.ch)
		}
	}
}

// Owner decision 3 and research R-06: the manifest edits are the
// ecosystems' own commands, after every generate step, only with (a).
func TestEditManifestSteps(t *testing.T) {
	npmSet := []string{"pkg", "set", "devDependencies.vitest=5.1.2", "devDependencies.prettier=3.10.1",
		"scripts.test=vitest run", "scripts.format=prettier --write ."}
	cases := []struct {
		ch   Choice
		want []string
	}{
		{tsVanilla, append(slices.Clone(npmSet), "devDependencies.oxlint=1.96.0", "scripts.lint=oxlint")},
		{reactNPM, npmSet},
		{jsReact, npmSet},
		{pythonNone, []string{"add", "--dev", "--frozen", "pytest==9.2.0", "ruff==0.17.6"}},
		{djangoUV, []string{"add", "--dev", "--frozen", "pytest==9.2.0", "ruff==0.17.6"}},
		{goNone, nil},
		{javaGradle, nil},
	}
	for _, c := range cases {
		plan := harnessPlan(t, c.ch, "tests-lint-format")
		var edits []Step
		for i, s := range plan.Steps {
			if s.Kind == "edit_manifest" {
				edits = append(edits, s)
				for _, later := range plan.Steps[i:] {
					if later.Kind == "generate" {
						t.Errorf("%+v: a generate step after an edit", c.ch)
					}
				}
			}
		}
		if c.want == nil {
			if len(edits) != 0 {
				t.Errorf("%+v: edits %+v", c.ch, edits)
			}
			continue
		}
		if len(edits) != 1 || !slices.Equal(edits[0].Argv, c.want) || edits[0].Workdir != WorkdirProject || edits[0].Network || edits[0].AutoAccept != "" {
			t.Errorf("%+v: edits %+v", c.ch, edits)
		}
		if plain := harnessPlan(t, c.ch); len(plain.Steps) != len(plan.Steps)-1 {
			t.Errorf("%+v: edit steps without tests-lint-format", c.ch)
		}
	}
}

// F017-FR-013, owner decision of Phase 4: Spec Kit runs in its own staging
// folder, init for the first agent, then an integration per further agent.
func TestSpecKitSteps(t *testing.T) {
	r := request(goNone)
	r.Components, r.Agents, r.CreatedOn = []string{"speckit-constitution"}, []string{"qwen-code", "claude-code", "codex-cli"}, createdOn
	plan, refusal := BuildPlan(r)
	if refusal != nil {
		t.Fatal(*refusal)
	}
	var got [][]string
	for _, s := range plan.Steps {
		if s.Kind == "speckit" {
			if s.Program != "specify" || s.Workdir != WorkdirSpecKit {
				t.Errorf("step %+v", s)
			}
			got = append(got, s.Argv)
		}
	}
	want := [][]string{
		{"init", "--here", "--force", "--non-interactive", "--integration", "claude", "--script", "sh", "--ignore-agent-tools"},
		{"integration", "install", "codex", "--script", "sh"},
		{"integration", "install", "qwen", "--script", "sh"},
	}
	if len(got) != len(want) {
		t.Fatalf("speckit steps %q", got)
	}
	for i := range want {
		if !slices.Equal(got[i], want[i]) {
			t.Errorf("step %d %q, want %q", i, got[i], want[i])
		}
	}
	if plan.Steps[len(plan.Steps)-3].Kind != "speckit" || !slices.Contains(plan.Warnings, "auto_accept") {
		t.Errorf("order or warnings: %+v", plan)
	}
}

// F017-FR-013 and decision 11: the base constitution passes the doctor's
// constitution check and names cross-agent review; its date is a choice.
func TestBaseConstitution(t *testing.T) {
	plan := harnessPlan(t, goNone, "speckit-constitution")
	f, ok := harnessFile(plan, ".specify/memory/constitution.md")
	if !ok {
		t.Fatal("no constitution")
	}
	result := checks.NewConstitutionCheck(fstest.MapFS{".specify/memory/constitution.md": {Data: []byte(f.Content)}}).Run(context.Background())
	if result.Status != doctor.Pass {
		t.Errorf("doctor: %+v", result)
	}
	for _, part := range []string{"# shop Constitution\n", "cross-agent review", "**Version**: 1.0.0 | **Ratified**: " + createdOn} {
		if !strings.Contains(f.Content, part) {
			t.Errorf("constitution lacks %q", part)
		}
	}
	if plan.Choices.CreatedOn != createdOn {
		t.Errorf("created_on %q", plan.Choices.CreatedOn)
	}
	r := request(goNone)
	r.Components = []string{"speckit-constitution"}
	for _, bad := range []string{"", "2026-13-01", "01/12/2026", "2026-12-1"} {
		r.CreatedOn = bad
		if _, refusal := BuildPlan(r); refusalOf(refusal) != "usage:invalid_created_on" {
			t.Errorf("created_on %q: %q", bad, refusalOf(refusal))
		}
	}
	r = request(goNone)
	r.CreatedOn = createdOn
	if _, refusal := BuildPlan(r); refusalOf(refusal) != "usage:unused_created_on" {
		t.Errorf("created_on without Spec Kit: %q", refusalOf(refusal))
	}
}

// Every template is valid for its format.
func TestHarnessFormats(t *testing.T) {
	for _, ch := range representative {
		plan := harnessPlan(t, ch, "tests-lint-format", "ci-commands", "speckit-constitution")
		for _, f := range plan.Harness {
			switch {
			case strings.HasSuffix(f.Path, ".json"):
				if !json.Valid([]byte(f.Content)) {
					t.Errorf("%+v %s: invalid JSON", ch, f.Path)
				}
			case strings.HasSuffix(f.Path, ".xml"):
				dec := xml.NewDecoder(strings.NewReader(f.Content))
				for {
					if _, err := dec.Token(); err == io.EOF {
						break
					} else if err != nil {
						t.Errorf("%+v %s: %v", ch, f.Path, err)
						break
					}
				}
			case strings.HasSuffix(f.Path, ".yml"):
				if strings.Contains(f.Content, "\t") {
					t.Errorf("%+v %s: tab in YAML", ch, f.Path)
				}
			}
		}
	}
}
