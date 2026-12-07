package stack

import (
	"bytes"
	"embed"
	"slices"
	"strings"
	"text/template"
)

// templates are the built-in harness templates (F017-FR-014, research R-06).
//
//go:embed templates
var templates embed.FS

// render fills a built-in template; templates are fixed and their values
// come from the catalog and the validated choices only.
func render(name string, data any) string {
	text, err := templates.ReadFile("templates/" + name)
	if err != nil {
		panic("stack: no template " + name)
	}
	t := template.Must(template.New(name).Option("missingkey=error").Parse(string(text)))
	var out bytes.Buffer
	if err := t.Execute(&out, data); err != nil {
		panic("stack: template " + name + ": " + err.Error())
	}
	return out.String()
}

func newHarnessFile(path, component, content string) HarnessFile {
	return HarnessFile{Path: path, Component: component, Content: content, ContentDigest: digest(content)}
}

// harness returns the files and steps of the components (a), (b) and (d)
// for the choices: the files ai-dev writes, the manifest edits run after
// the generators, and Spec Kit's steps.
func (c Catalog) harness(ch Choices) (files []HarnessFile, edits, specKit []Step) {
	has := func(component string) bool { return slices.Contains(ch.Components, component) }
	if has("tests-lint-format") {
		files = append(files, c.testsLintFormat(ch)...)
		edits = c.manifestEdits(ch)
	}
	if has("ci-commands") {
		files = append(files,
			newHarnessFile("Makefile", "ci-commands", c.makefile(ch)),
			newHarnessFile(".github/workflows/ci.yml", "ci-commands", c.ciWorkflow(ch)))
	}
	if has("speckit-constitution") {
		f := newHarnessFile(".specify/memory/constitution.md", "speckit-constitution", render("constitution.md", ch))
		f.BeforeGenerators = true
		files = append(files, f)
		specKit = c.specKitSteps(ch)
	}
	return files, edits, specKit
}

func (c Catalog) testsLintFormat(ch Choices) []HarnessFile {
	const component = "tests-lint-format"
	f := func(path, template string) HarnessFile {
		return newHarnessFile(path, component, render(template, c.toolVersions()))
	}
	switch ch.Language {
	case "go":
		return []HarnessFile{f("internal/example/example.go", "go_example.go.tmpl"), f("internal/example/example_test.go", "go_example_test.go.tmpl")}
	case "java":
		files := []HarnessFile{f("config/checkstyle/checkstyle.xml", "checkstyle.xml")}
		if ch.Build == "gradle" {
			files = append(files, f("gradle/ai-dev-quality.init.gradle", "quality-java.init.gradle"))
		}
		// The Maven quickstart archetype writes no .gitignore, unlike
		// `gradle init` and `spring init` (T057).
		if ch.Build == "maven" && ch.Framework == "none" {
			files = append([]HarnessFile{f(".gitignore", "maven.gitignore")}, files...)
		}
		return files
	case "kotlin":
		return []HarnessFile{f("gradle/ai-dev-quality.init.gradle", "quality-kotlin.init.gradle")}
	case "python":
		// The .gitignore of `uv init --vcs git`, which the generator, run
		// with --vcs none, does not write (T055, F2); Django adds its
		// database file.
		gitignore := "python.gitignore"
		if ch.Framework == "django" {
			gitignore = "django.gitignore"
		}
		return []HarnessFile{f(".gitignore", gitignore), f("ruff.toml", "ruff.toml"), f("tests/test_example.py", "test_example.py")}
	case "typescript":
		return []HarnessFile{f(".prettierrc.json", "prettierrc.json"), f("src/example.test.ts", "example.test.ts")}
	}
	return []HarnessFile{f(".prettierrc.json", "prettierrc.json"), f("src/example.test.js", "example.test.js")}
}

// toolVersions are the template values of the pinned tools.
func (c Catalog) toolVersions() map[string]string {
	return map[string]string{
		"Spotless": c.Tool("spotless").Version, "GoogleJavaFormat": c.Tool("google-java-format").Version,
		"Ktlint": c.Tool("ktlint").Version, "Checkstyle": c.Tool("checkstyle").Version,
	}
}

// manifestEdits are the ecosystems' own manifest edits (owner decision 3).
// They set only keys the pinned templates do not define: the React
// templates already have their oxlint lint script.
func (c Catalog) manifestEdits(ch Choices) []Step {
	switch ch.Build {
	case "npm":
		argv := []string{"pkg", "set",
			"devDependencies.vitest=" + c.Tool("vitest").Version, "devDependencies.prettier=" + c.Tool("prettier").Version,
			"scripts.test=vitest run", "scripts.format=prettier --write ."}
		if ch.Framework == "none" {
			argv = append(argv, "devDependencies.oxlint="+c.Tool("oxlint").Version, "scripts.lint=oxlint")
		}
		return []Step{editStep("npm", argv)}
	case "uv":
		return []Step{editStep("uv", []string{"add", "--dev", "--frozen",
			"pytest==" + c.Tool("pytest").Version, "ruff==" + c.Tool("ruff").Version})}
	}
	return nil
}

func editStep(program string, argv []string) Step {
	s := fillStep(step("edit_manifest", program, WorkdirProject), Choices{})
	s.Argv = argv
	s.Network, s.ThirdPartyCode = false, false
	return s
}

// specKitSteps initialise Spec Kit for the first agent, then install the
// integration of each further agent, in agent catalog order.
func (c Catalog) specKitSteps(ch Choices) []Step {
	var steps []Step
	for i, agent := range ch.Agents {
		tmpl := c.SpecKit.Steps[min(i, 1)]
		s := fillStep(tmpl, ch)
		for j, arg := range s.Argv {
			if arg == "{agent}" {
				s.Argv[j] = c.specKitKey(agent)
			}
		}
		steps = append(steps, s)
	}
	return steps
}

func (c Catalog) specKitKey(agent string) string {
	for _, pair := range c.SpecKitKeys {
		if pair[0] == agent {
			return pair[1]
		}
	}
	panic("stack: no Spec Kit key for " + agent)
}

// commands are the Makefile's four targets for one stack (research R-06).
// Lint runs a linter only; format applies the formatter (Phase 4 decision).
type commands struct{ build, test, lint, format string }

func notConfigured(target string) string {
	return `@echo "` + target + `: not configured; choose the tests-lint-format component of ai-dev new"`
}

func (c Catalog) commands(ch Choices) commands {
	withA := slices.Contains(ch.Components, "tests-lint-format")
	pick := func(configured, target string) string {
		if withA {
			return configured
		}
		return notConfigured(target)
	}
	switch ch.Build {
	case "go":
		return commands{"go build ./...", "go test ./...", "go vet ./...", "gofmt -w ."}
	case "gradle":
		quality := "./gradlew --init-script gradle/ai-dev-quality.init.gradle "
		return commands{"./gradlew assemble", "./gradlew test", pick(quality+"aiDevLint", "lint"), pick(quality+"spotlessApply", "format")}
	case "maven":
		mvn := "mvn"
		if ch.Framework == "spring-boot" {
			mvn = "./mvnw"
		}
		return commands{
			mvn + " -B -ntp package -DskipTests",
			mvn + " -B -ntp test",
			pick(mvn+" -B -ntp org.apache.maven.plugins:maven-checkstyle-plugin:"+c.Tool("maven-checkstyle-plugin").Version+
				":check -Dcheckstyle.config.location=config/checkstyle/checkstyle.xml -Dcheckstyle.includeTestSourceDirectory=true", "lint"),
			pick(mvn+" -B -ntp com.spotify.fmt:fmt-maven-plugin:"+c.Tool("fmt-maven-plugin").Version+":format", "format"),
		}
	case "uv":
		test := pick("uv run pytest", "test")
		if !withA && ch.Framework == "django" {
			test = "uv run python manage.py test"
		}
		return commands{`uv run python -m compileall -q -x '\.venv' .`, test, pick("uv run ruff check .", "lint"), pick("uv run ruff format .", "format")}
	}
	lint := pick("npm run lint", "lint")
	if ch.Framework == "react" {
		lint = "npm run lint"
	}
	return commands{"npm run build", pick("npm test", "test"), lint, pick("npm run format", "format")}
}

func (c Catalog) makefile(ch Choices) string {
	cmd := c.commands(ch)
	var b strings.Builder
	b.WriteString("# Standard commands of this project, added by ai-dev new (Feature 017).\n")
	b.WriteString("# CI runs build, test and lint; format rewrites the sources.\n")
	b.WriteString(".PHONY: build test lint format\n")
	for _, target := range [][2]string{{"build", cmd.build}, {"test", cmd.test}, {"lint", cmd.lint}, {"format", cmd.format}} {
		b.WriteString("\n" + target[0] + ":\n\t" + target[1] + "\n")
	}
	return b.String()
}

func (c Catalog) ciWorkflow(ch Choices) string {
	checkout := c.Tool("actions/checkout")
	data := struct {
		CheckoutSHA, CheckoutTag, Setup, SetupSHA, SetupTag string
		With, Install                                       []string
	}{CheckoutSHA: checkout.Version, CheckoutTag: checkout.Source.VersionVerified}
	quote := func(v string) string { return `"` + v + `"` }
	switch ch.Language {
	case "go":
		data.Setup, data.With = "actions/setup-go", []string{"go-version: " + quote(ch.LanguageVersion)}
	case "java", "kotlin":
		data.Setup, data.With = "actions/setup-java", []string{"distribution: temurin", "java-version: " + quote(ch.LanguageVersion)}
	case "python":
		data.Setup, data.With, data.Install = "astral-sh/setup-uv", []string{"python-version: " + quote(ch.LanguageVersion)}, []string{"uv sync"}
	default:
		data.Setup, data.With, data.Install = "actions/setup-node", []string{"node-version: " + quote(ch.LanguageVersion)}, []string{"npm install"}
	}
	setup := c.Tool(data.Setup)
	data.SetupSHA, data.SetupTag = setup.Version, setup.Source.VersionVerified
	return render("ci.yml", data)
}
