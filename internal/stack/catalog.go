// Package stack holds the built-in stack catalog of `ai-dev new` and plans
// a project from it. It is pure: it reads no project, writes nothing and
// starts no process (Feature 017, research R-13).
package stack

// CatalogVersion changes whenever an entry of the catalog changes.
const CatalogVersion = "stack-catalog/1"

// VerifiedOn is the date every entry of stack-catalog/1 was verified on,
// from the sources each names (research R-02, R-03).
const VerifiedOn = "2026-11-30"

// Components are the harness components, in the order they are offered
// (F017-FR-009).
var Components = []string{"tests-lint-format", "ci-commands", "agent-harness", "speckit-constitution"}

// Source records where an entry was verified (F017-FR-001).
type Source struct {
	URL             string
	VersionVerified string
	VerifiedOn      string
}

// Where a step runs: the staging directory, where the generator creates
// the project directory itself, or the project directory.
const (
	WorkdirStaging = "staging"
	WorkdirProject = "project"
)

// StepTemplate is one fixed argument vector with placeholders
// (F017-FR-005, research R-03).
type StepTemplate struct {
	Kind            string // generate, edit_manifest or speckit
	Program         string
	Argv            []string
	Env             []string
	Workdir         string
	Network         bool
	ThirdPartyCode  bool
	AutoAccept      string
	GeneratorPinned bool
}

// Generator is the official generator of one framework and build tool.
type Generator struct {
	Steps []StepTemplate
	// ProjectDir is the directory the steps produce in staging.
	ProjectDir  string
	Pins        []string
	Unavoidable []string
	Source      Source
}

// Framework is a framework of one language, "none" included.
type Framework struct {
	ID           string
	Versions     []string
	BuildTools   []string
	Generators   map[string]Generator
	Dependencies []string
	Source       Source
}

// Language is a language with its versions and frameworks.
type Language struct {
	ID         string
	Versions   []string
	Default    string
	Frameworks []Framework
	// VersionCommand is the read-only command, per operating system, behind
	// the language_version_missing notice.
	VersionCommand map[string][]string
	Source         Source
}

// Program is an executable a step runs, with its official installation
// reference (F017-FR-006).
type Program struct {
	Name             string
	InstallReference string
}

// Catalog is the stack catalog (data-model "Stack Catalog").
type Catalog struct {
	Version    string
	Languages  []Language
	Rules      []Rule
	Components []string
	Programs   []Program
	// SpecKit initialises Spec Kit for the first agent, then installs each
	// further agent's integration (research R-03).
	SpecKit Generator
	// SpecKitKeys maps each catalog agent to its Spec Kit integration key,
	// in the agent catalog's order.
	SpecKitKeys [][2]string
}

// Refusal outcomes.
const (
	OutcomeUsage        = "usage"
	OutcomeIncompatible = "incompatible"
)

// Refusal says why a choice or a plan is refused.
type Refusal struct {
	Outcome string
	Reason  string
	Subject string
}

func refuse(outcome, reason, subject string) *Refusal {
	return &Refusal{Outcome: outcome, Reason: reason, Subject: subject}
}

// Language returns the language with that identifier.
func (c Catalog) Language(id string) (Language, bool) {
	for _, l := range c.Languages {
		if l.ID == id {
			return l, true
		}
	}
	return Language{}, false
}

// Framework returns the framework with that identifier.
func (l Language) Framework(id string) (Framework, bool) {
	for _, f := range l.Frameworks {
		if f.ID == id {
			return f, true
		}
	}
	return Framework{}, false
}

// InstallReference returns the official installation reference of a
// program the catalog runs.
func (c Catalog) InstallReference(program string) (string, bool) {
	for _, p := range c.Programs {
		if p.Name == program {
			return p.InstallReference, true
		}
	}
	return "", false
}

// Builtin returns the built-in catalog. Each call builds a fresh copy.
func Builtin() Catalog {
	return Catalog{
		Version:    CatalogVersion,
		Languages:  []Language{jvm("java"), jvm("kotlin"), golang(), python(), node("typescript"), node("javascript")},
		Rules:      rules(),
		Components: append([]string(nil), Components...),
		Programs: []Program{
			{"spring", "https://docs.spring.io/spring-boot/installing.html"},
			{"gradle", "https://gradle.org/install/"},
			{"mvn", "https://maven.apache.org/install.html"},
			{"go", "https://go.dev/doc/install"},
			{"uv", "https://docs.astral.sh/uv/getting-started/installation/"},
			{"uvx", "https://docs.astral.sh/uv/getting-started/installation/"},
			{"npm", "https://nodejs.org/en/download"},
			{"specify", "https://github.com/github/spec-kit"},
		},
		SpecKit: Generator{
			Steps: []StepTemplate{
				step("speckit", "specify", WorkdirProject, "init", "--here", "--non-interactive", "--integration", "{agent}", "--script", "sh", "--ignore-agent-tools"),
				step("speckit", "specify", WorkdirProject, "integration", "install", "{agent}", "--script", "sh"),
			},
			ProjectDir: "project",
			Source:     verified("https://github.com/github/spec-kit", "1.0.13.dev0"),
		},
		SpecKitKeys: [][2]string{
			{"claude-code", "claude"}, {"codex-cli", "codex"}, {"factory-droid", "droid"}, {"gemini-cli", "gemini"},
			{"kiro-cli", "kiro-cli"}, {"mistral-vibe", "vibe"}, {"opencode", "opencode"}, {"qwen-code", "qwen"},
		},
	}
}

func verified(url, version string) Source {
	return Source{URL: url, VersionVerified: version, VerifiedOn: VerifiedOn}
}

// step builds a step template with the fixed environment of its program
// (research R-05) and the network and third-party-code flags of R-03.
func step(kind, program, workdir string, argv ...string) StepTemplate {
	s := StepTemplate{Kind: kind, Program: program, Argv: argv, Workdir: workdir, Env: []string{"NO_COLOR=1"}}
	switch program {
	case "uv", "uvx":
		s.Env = append(s.Env, "UV_NO_PROGRESS=1", "UV_PYTHON_DOWNLOADS=never")
	case "npm":
		s.Env = append(s.Env, "npm_config_audit=false", "npm_config_fund=false", "npm_config_update_notifier=false")
	}
	switch program {
	case "spring", "gradle":
		s.Network = true
	case "mvn", "uvx", "npm":
		s.Network, s.ThirdPartyCode = true, true
	}
	return s
}

func pinned(s StepTemplate) StepTemplate {
	s.GeneratorPinned = true
	return s
}

const (
	springSource = "https://start.spring.io/metadata/client"
	gradleGuide  = "https://docs.gradle.org/current/userguide/build_init_plugin.html"
)

func jvm(id string) Language {
	jdk := map[string][]string{
		"darwin": {"/usr/libexec/java_home", "-v", "{version}"},
		"linux":  {"java", "-version"},
	}
	spring := func(projectType string) Generator {
		return Generator{
			Steps: []StepTemplate{step("generate", "spring", WorkdirStaging,
				"init", "--boot-version={framework_version}", "--java-version={version}", "--language="+id, "--type="+projectType,
				"--group-id={group}", "--artifact-id={artifact}", "--name={name}", "--package-name={package}",
				"--dependencies={deps}", "--extract", "{dir}")},
			ProjectDir: "project",
			Pins:       []string{"boot-version", "java-version"},
			Source:     verified("https://docs.spring.io/spring-boot/cli/using-the-cli.html", "4.2.0"),
		}
	}
	gradle := Generator{
		Steps: []StepTemplate{step("generate", "gradle", WorkdirProject,
			"init", "--type", id+"-application", "--dsl", "kotlin", "--test-framework", "junit-jupiter",
			"--project-name", "{name}", "--package", "{package}", "--java-version", "{version}",
			"--no-split-project", "--no-incubating", "--use-defaults", "--console=plain")},
		ProjectDir: "project",
		Pins:       []string{"java-version"},
		Source:     verified(gradleGuide, "9.9.3"),
	}
	none := Framework{
		ID:         "none",
		BuildTools: []string{"gradle"},
		Generators: map[string]Generator{"gradle": gradle},
		Source:     verified(gradleGuide, "9.9.3"),
	}
	boot := Framework{
		ID:           "spring-boot",
		Versions:     []string{"4.2.0"},
		BuildTools:   []string{"gradle"},
		Generators:   map[string]Generator{"gradle": spring("gradle-project-kotlin")},
		Dependencies: []string{"actuator", "data-jpa", "devtools", "security", "validation", "web", "webflux"},
		Source:       verified(springSource, "4.2.0"),
	}
	if id == "java" {
		none.BuildTools = append(none.BuildTools, "maven")
		none.Generators["maven"] = Generator{
			Steps: []StepTemplate{pinned(step("generate", "mvn", WorkdirStaging,
				"-B", "-ntp", "org.apache.maven.plugins:maven-archetype-plugin:3.4.1:generate",
				"-DarchetypeGroupId=org.apache.maven.archetypes", "-DarchetypeArtifactId=maven-archetype-quickstart",
				"-DarchetypeVersion=1.5", "-DgroupId={group}", "-DartifactId={artifact}", "-Dpackage={package}",
				"-Dversion=0.1.0-SNAPSHOT", "-DjavaCompilerVersion={version}"))},
			// The archetype creates a directory named after the artifact.
			ProjectDir: "{artifact}",
			Pins:       []string{"maven-archetype-plugin 3.4.1", "maven-archetype-quickstart 1.5", "javaCompilerVersion"},
			Source:     verified("https://maven.apache.org/archetypes/maven-archetype-quickstart/", "1.5"),
		}
		boot.BuildTools = append(boot.BuildTools, "maven")
		boot.Generators["maven"] = spring("maven-project")
	}
	return Language{
		ID:             id,
		Versions:       []string{"21", "25"},
		Default:        "25",
		Frameworks:     []Framework{none, boot},
		VersionCommand: jdk,
		Source:         verified(springSource, "25"),
	}
}

func golang() Language {
	return Language{
		ID:       "go",
		Versions: []string{"1.26", "1.27"},
		Default:  "1.27",
		Frameworks: []Framework{{
			ID:         "none",
			BuildTools: []string{"go"},
			Generators: map[string]Generator{"go": {
				Steps: []StepTemplate{
					step("generate", "go", WorkdirProject, "mod", "init", "{module}"),
					step("generate", "go", WorkdirProject, "mod", "edit", "-go={version}"),
				},
				ProjectDir: "project",
				Pins:       []string{"go"},
				Source:     verified("https://go.dev/ref/mod", "1.27.4"),
			}},
			Source: verified("https://go.dev/ref/mod", "1.27.4"),
		}},
		VersionCommand: map[string][]string{"darwin": {"go", "version"}, "linux": {"go", "version"}},
		Source:         verified("https://go.dev/dl/", "1.27.4"),
	}
}

func python() Language {
	const uvReference = "https://docs.astral.sh/uv/reference/cli/"
	uvInit := func(kind string) StepTemplate {
		return step("generate", "uv", WorkdirProject, "init", kind, "--name", "{name}", "--vcs", "none",
			"--no-workspace", "--author-from", "none", "--python", "{version}")
	}
	find := []string{"uv", "python", "find", "{version}"}
	return Language{
		ID:       "python",
		Versions: []string{"3.14", "3.15"},
		Default:  "3.15",
		Frameworks: []Framework{
			{
				ID:         "none",
				BuildTools: []string{"uv"},
				Generators: map[string]Generator{"uv": {
					Steps:      []StepTemplate{uvInit("--app")},
					ProjectDir: "project",
					Pins:       []string{"python"},
					Source:     verified(uvReference, "0.12.19"),
				}},
				Source: verified(uvReference, "0.12.19"),
			},
			{
				ID:         "django",
				Versions:   []string{"6.1.3"},
				BuildTools: []string{"uv"},
				Generators: map[string]Generator{"uv": {
					Steps: []StepTemplate{
						uvInit("--bare"),
						pinned(step("generate", "uvx", WorkdirProject, "--from", "django=={framework_version}", "django-admin", "startproject", "{package}", ".")),
						pinned(step("generate", "uv", WorkdirProject, "add", "--frozen", "django=={framework_version}")),
					},
					ProjectDir: "project",
					Pins:       []string{"python", "django"},
					Source:     verified("https://docs.djangoproject.com/en/6.1/ref/django-admin/", "6.1.3"),
				}},
				Source: verified("https://www.djangoproject.com/download/", "6.1.3"),
			},
		},
		VersionCommand: map[string][]string{"darwin": find, "linux": find},
		Source:         verified("https://www.python.org/downloads/", "3.15.2"),
	}
}

func node(id string) Language {
	vite := func(template string) Generator {
		s := pinned(step("generate", "npm", WorkdirStaging,
			"exec", "--yes", "--package=create-vite@9.4.0", "--", "create-vite", "{dir}",
			"--template", template, "--no-interactive", "--no-immediate"))
		s.AutoAccept = "npm exec --yes: download create-vite@9.4.0"
		return Generator{
			Steps:      []StepTemplate{s},
			ProjectDir: "project",
			Pins:       []string{"create-vite 9.4.0"},
			Source:     verified("https://vite.dev/guide/", "9.4.0"),
		}
	}
	vanilla, react := "vanilla", "react"
	if id == "typescript" {
		vanilla, react = "vanilla-ts", "react-ts"
	}
	nodeVersion := []string{"node", "--version"}
	return Language{
		ID:       id,
		Versions: []string{"22", "24", "26"},
		Default:  "24",
		Frameworks: []Framework{
			{
				ID:         "none",
				BuildTools: []string{"npm"},
				Generators: map[string]Generator{"npm": vite(vanilla)},
				Source:     verified("https://vite.dev/guide/", "9.4.0"),
			},
			{
				ID:         "react",
				Versions:   []string{"9.4.0"},
				BuildTools: []string{"npm"},
				Generators: map[string]Generator{"npm": vite(react)},
				Source:     verified("https://registry.npmjs.org/create-vite", "9.4.0"),
			},
		},
		VersionCommand: map[string][]string{"darwin": nodeVersion, "linux": nodeVersion},
		Source:         verified("https://nodejs.org/en/about/previous-releases", "24.22.3"),
	}
}
