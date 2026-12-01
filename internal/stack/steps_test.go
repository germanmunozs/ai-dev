package stack

import (
	"slices"
	"strings"
	"testing"
)

const target = "/work/shop"

// request is a plan request for ch with the metadata the stack uses.
func request(ch Choice) Request {
	r := Request{Target: target, Choice: ch}
	if ch.Language == "go" {
		r.Metadata = map[string]string{"module": "example.com/shop"}
	}
	return r
}

// wantSteps is the golden table of research R-03: the program, the
// working directory and the filled argument vector of every step, for
// version v and framework version fv.
func wantSteps(ch Choice, deps string) [][]string {
	v, fv := ch.LanguageVersion, ch.FrameworkVersion
	springArgs := func(lang, typ string) []string {
		args := []string{"spring", "staging", "init", "--boot-version=" + fv, "--java-version=" + v, "--language=" + lang, "--type=" + typ,
			"--group-id=com.example", "--artifact-id=shop", "--name=shop", "--package-name=com.example.shop"}
		if deps != "" {
			args = append(args, "--dependencies="+deps)
		}
		return append(args, "--extract", "project")
	}
	gradle := func(typ string) []string {
		return []string{"gradle", "project", "init", "--type", typ, "--dsl", "kotlin", "--test-framework", "junit-jupiter",
			"--project-name", "shop", "--package", "com.example.shop", "--java-version", v,
			"--no-split-project", "--no-incubating", "--use-defaults", "--console=plain"}
	}
	uvInit := func(kind string) []string {
		return []string{"uv", "project", "init", kind, "--name", "shop", "--vcs", "none", "--no-workspace", "--author-from", "none", "--python", v}
	}
	vite := func(template string) []string {
		return []string{"npm", "staging", "exec", "--yes", "--package=create-vite@9.4.0", "--", "create-vite", "shop",
			"--template", template, "--no-interactive", "--no-immediate"}
	}
	key := ch.Language + "/" + ch.Framework + "/" + ch.Build
	switch key {
	case "java/spring-boot/gradle":
		return [][]string{springArgs("java", "gradle-project-kotlin")}
	case "java/spring-boot/maven":
		return [][]string{springArgs("java", "maven-project")}
	case "kotlin/spring-boot/gradle":
		return [][]string{springArgs("kotlin", "gradle-project-kotlin")}
	case "java/none/gradle":
		return [][]string{gradle("java-application")}
	case "kotlin/none/gradle":
		return [][]string{gradle("kotlin-application")}
	case "java/none/maven":
		return [][]string{{"mvn", "staging", "-B", "-ntp", "org.apache.maven.plugins:maven-archetype-plugin:3.4.1:generate",
			"-DarchetypeGroupId=org.apache.maven.archetypes", "-DarchetypeArtifactId=maven-archetype-quickstart",
			"-DarchetypeVersion=1.5", "-DgroupId=com.example", "-DartifactId=shop", "-Dpackage=com.example.shop",
			"-Dversion=0.1.0-SNAPSHOT", "-DjavaCompilerVersion=" + v}}
	case "go/none/go":
		return [][]string{{"go", "project", "mod", "init", "example.com/shop"}, {"go", "project", "mod", "edit", "-go=" + v}}
	case "python/none/uv":
		return [][]string{uvInit("--app")}
	case "python/django/uv":
		return [][]string{uvInit("--bare"),
			{"uvx", "project", "--from", "django==" + fv, "django-admin", "startproject", "shop", "."},
			{"uv", "project", "add", "--frozen", "django==" + fv}}
	case "typescript/none/npm":
		return [][]string{vite("vanilla-ts")}
	case "typescript/react/npm":
		return [][]string{vite("react-ts")}
	case "javascript/none/npm":
		return [][]string{vite("vanilla")}
	case "javascript/react/npm":
		return [][]string{vite("react")}
	}
	return nil
}

// SC-003, F017-FR-005, F017-FR-007, F017-FR-022: for every combination of
// the catalog, the filled steps equal research R-03 byte for byte.
func TestStepsForEveryCombination(t *testing.T) {
	combinations := Builtin().Combinations()
	if len(combinations) != 30 {
		t.Fatalf("%d combinations", len(combinations))
	}
	for _, ch := range combinations {
		plan, refusal := BuildPlan(request(ch))
		if refusal != nil {
			t.Fatalf("%+v: %+v", ch, *refusal)
		}
		want := wantSteps(ch, "")
		if len(plan.Steps) != len(want) {
			t.Fatalf("%+v: %d steps, want %d", ch, len(plan.Steps), len(want))
		}
		for i, step := range plan.Steps {
			got := append([]string{step.Program, step.Workdir}, step.Argv...)
			if !slices.Equal(got, want[i]) {
				t.Errorf("%+v step %d:\n got %q\nwant %q", ch, i, got, want[i])
			}
			if step.Kind != "generate" || len(step.Env) == 0 || step.Env[0] != "NO_COLOR=1" {
				t.Errorf("%+v step %d: kind %s env %v", ch, i, step.Kind, step.Env)
			}
			if (step.AutoAccept != "") != (step.Program == "npm") {
				t.Errorf("%+v step %d: auto_accept %q", ch, i, step.AutoAccept)
			}
		}
		// Maven's archetype and create-vite name the directory they create
		// after the artifact or the project name, which create-vite also
		// writes into package.json (review M4).
		wantDir := "project"
		if (ch.Build == "maven" && ch.Framework == "none") || ch.Build == "npm" {
			wantDir = "shop"
		}
		if plan.ProjectDir != wantDir {
			t.Errorf("%+v: project dir %q", ch, plan.ProjectDir)
		}
	}
}

// Spring Boot's dependencies are sorted, unique and comma-joined; the
// option is omitted without them.
func TestSpringDependencies(t *testing.T) {
	ch := Choice{"java", "25", "spring-boot", "4.2.0", "gradle"}
	r := request(ch)
	r.Dependencies = []string{"web", "actuator", "web"}
	plan, refusal := BuildPlan(r)
	if refusal != nil {
		t.Fatal(*refusal)
	}
	if got := append([]string{plan.Steps[0].Program, plan.Steps[0].Workdir}, plan.Steps[0].Argv...); !slices.Equal(got, wantSteps(ch, "actuator,web")[0]) {
		t.Errorf("argv %q", got)
	}
	if !slices.Equal(plan.Choices.Dependencies, []string{"actuator", "web"}) {
		t.Errorf("dependencies %v", plan.Choices.Dependencies)
	}
	for _, deps := range [][]string{{"lombok"}, {"-rf"}, {"web,security"}} {
		r.Dependencies = deps
		if _, refusal := BuildPlan(r); refusalOf(refusal) != "usage:unknown_dependency" {
			t.Errorf("%v: %q", deps, refusalOf(refusal))
		}
	}
	r = request(Choice{"go", "1.27", "none", "", "go"})
	r.Dependencies = []string{"web"}
	if _, refusal := BuildPlan(r); refusalOf(refusal) != "usage:unused_dependency" {
		t.Errorf("go dependency: %q", refusalOf(refusal))
	}
}

// SC-003: a metadata value is never an argument of its own that starts
// with "-", and every value reaches the generator as one argument.
func TestMetadataNeverReadAsAnOption(t *testing.T) {
	for _, ch := range Builtin().Combinations() {
		plan, _ := BuildPlan(request(ch))
		for _, step := range plan.Steps {
			for i, arg := range step.Argv {
				for _, value := range []string{"shop", "com.example", "com.example.shop", "example.com/shop"} {
					if arg == value && i > 0 && !strings.HasPrefix(step.Argv[i-1], "-") &&
						!slices.Contains([]string{"startproject", "init", "create-vite"}, step.Argv[i-1]) {
						t.Errorf("%+v: %q is a positional value after %q", ch, value, step.Argv[i-1])
					}
				}
			}
		}
	}
	r := request(Choice{"python", "3.15", "none", "", "uv"})
	for _, name := range []string{"-rf", "--help", "a b", "$(id)"} {
		r.Metadata = map[string]string{"name": name}
		if _, refusal := BuildPlan(r); refusalOf(refusal) != "usage:invalid_metadata" {
			t.Errorf("name %q: %q", name, refusalOf(refusal))
		}
	}
}
