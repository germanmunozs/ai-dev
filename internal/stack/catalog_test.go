package stack

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

var datePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// eachStep calls f for every step template of the catalog, generators and
// Spec Kit alike, with a name for messages.
func eachStep(c Catalog, f func(name string, step StepTemplate)) {
	for _, lang := range c.Languages {
		for _, fw := range lang.Frameworks {
			for _, build := range fw.BuildTools {
				for i, step := range fw.Generators[build].Steps {
					f(lang.ID+"/"+fw.ID+"/"+build+"/"+step.Program+"#"+string(rune('0'+i)), step)
				}
			}
		}
	}
	for _, step := range c.SpecKit.Steps {
		f("speckit/"+strings.Join(step.Argv[:2], " "), step)
	}
}

// F017-FR-001, F017-FR-002 and research R-02: the languages, versions,
// defaults and frameworks of stack-catalog/1.
func TestCatalogLanguages(t *testing.T) {
	c := Builtin()
	if c.Version != "stack-catalog/1" {
		t.Fatalf("version %q", c.Version)
	}
	want := []struct {
		id, def    string
		versions   []string
		frameworks []string
	}{
		{"java", "25", []string{"21", "25"}, []string{"none", "spring-boot"}},
		{"kotlin", "25", []string{"21", "25"}, []string{"none", "spring-boot"}},
		{"go", "1.27", []string{"1.26", "1.27"}, []string{"none"}},
		{"python", "3.15", []string{"3.14", "3.15"}, []string{"none", "django"}},
		{"typescript", "24", []string{"22", "24", "26"}, []string{"none", "react"}},
		{"javascript", "24", []string{"22", "24", "26"}, []string{"none", "react"}},
	}
	if len(c.Languages) != len(want) {
		t.Fatalf("%d languages", len(c.Languages))
	}
	for i, w := range want {
		lang := c.Languages[i]
		var ids []string
		for _, fw := range lang.Frameworks {
			ids = append(ids, fw.ID)
		}
		if lang.ID != w.id || lang.Default != w.def || !slices.Equal(lang.Versions, w.versions) || !slices.Equal(ids, w.frameworks) {
			t.Errorf("language %d = %s %v default %s frameworks %v", i, lang.ID, lang.Versions, lang.Default, ids)
		}
	}
	versions := map[string][]string{"spring-boot": {"4.2.0"}, "django": {"6.1.3"}, "react": {"9.4.0"}, "none": nil}
	for _, lang := range c.Languages {
		for _, fw := range lang.Frameworks {
			if !slices.Equal(fw.Versions, versions[fw.ID]) {
				t.Errorf("%s/%s versions %v", lang.ID, fw.ID, fw.Versions)
			}
		}
	}
	builds := map[string][]string{
		"java/none": {"gradle", "maven"}, "java/spring-boot": {"gradle", "maven"},
		"kotlin/none": {"gradle"}, "kotlin/spring-boot": {"gradle"},
		"go/none": {"go"}, "python/none": {"uv"}, "python/django": {"uv"},
		"typescript/none": {"npm"}, "typescript/react": {"npm"}, "javascript/none": {"npm"}, "javascript/react": {"npm"},
	}
	for _, lang := range c.Languages {
		for _, fw := range lang.Frameworks {
			if got := fw.BuildTools; !slices.Equal(got, builds[lang.ID+"/"+fw.ID]) {
				t.Errorf("%s/%s build tools %v", lang.ID, fw.ID, got)
			}
		}
	}
	if !slices.Equal(c.Components, []string{"tests-lint-format", "ci-commands", "agent-harness", "speckit-constitution"}) {
		t.Errorf("components %v", c.Components)
	}
}

// F017-FR-001 and F017-FR-004: every entry records its official source,
// the version verified and the date; every generator is admitted with
// nothing it does unavoidably.
func TestCatalogSources(t *testing.T) {
	c := Builtin()
	check := func(name string, s Source) {
		if !strings.HasPrefix(s.URL, "https://") || s.VersionVerified == "" || !datePattern.MatchString(s.VerifiedOn) {
			t.Errorf("%s source %+v", name, s)
		}
	}
	for _, lang := range c.Languages {
		check(lang.ID, lang.Source)
		for _, fw := range lang.Frameworks {
			check(lang.ID+"/"+fw.ID, fw.Source)
			for _, build := range fw.BuildTools {
				g, ok := fw.Generators[build]
				name := lang.ID + "/" + fw.ID + "/" + build
				if !ok || len(g.Steps) == 0 {
					t.Errorf("%s: no generator", name)
					continue
				}
				check(name, g.Source)
				if len(g.Unavoidable) != 0 {
					t.Errorf("%s unavoidable %v", name, g.Unavoidable)
				}
			}
			if len(fw.Generators) != len(fw.BuildTools) {
				t.Errorf("%s/%s: generators for %d build tools, %d listed", lang.ID, fw.ID, len(fw.Generators), len(fw.BuildTools))
			}
		}
	}
	check("speckit", c.SpecKit.Source)
	eachStep(c, func(name string, step StepTemplate) {
		ref, ok := c.InstallReference(step.Program)
		if !ok || !strings.HasPrefix(ref, "https://") {
			t.Errorf("%s: install reference of %s: %q", name, step.Program, ref)
		}
	})
}

// Research R-03: Spring Boot's closed dependency list, and no other
// framework takes dependencies.
func TestCatalogDependencies(t *testing.T) {
	want := []string{"actuator", "data-jpa", "devtools", "security", "validation", "web", "webflux"}
	for _, lang := range Builtin().Languages {
		for _, fw := range lang.Frameworks {
			if fw.ID == "spring-boot" {
				if !slices.Equal(fw.Dependencies, want) {
					t.Errorf("%s spring-boot dependencies %v", lang.ID, fw.Dependencies)
				}
			} else if len(fw.Dependencies) != 0 {
				t.Errorf("%s/%s dependencies %v", lang.ID, fw.ID, fw.Dependencies)
			}
		}
	}
}

// F017-FR-007 and research R-05: the fixed environment of each step.
func TestCatalogEnvironment(t *testing.T) {
	want := map[string][]string{
		"uv":  {"NO_COLOR=1", "UV_NO_PROGRESS=1", "UV_PYTHON_DOWNLOADS=never"},
		"uvx": {"NO_COLOR=1", "UV_NO_PROGRESS=1", "UV_PYTHON_DOWNLOADS=never"},
		"npm": {"NO_COLOR=1", "npm_config_audit=false", "npm_config_fund=false", "npm_config_update_notifier=false"},
	}
	eachStep(Builtin(), func(name string, step StepTemplate) {
		w, ok := want[step.Program]
		if !ok {
			w = []string{"NO_COLOR=1"}
		}
		if !slices.Equal(step.Env, w) {
			t.Errorf("%s env %v, want %v", name, step.Env, w)
		}
	})
}

// F017-FR-004 and F017-FR-022: one automatic acceptance, npm's download
// prompt for the pinned create-vite; the only prompt-disabling options are
// the four admitted ones, each on its own program; every program downloaded
// at run time is pinned.
func TestCatalogAcceptanceAndPins(t *testing.T) {
	accepting := []string{"--yes", "-y", "--assume-yes", "--force", "-f"}
	isSpecKitInit := func(step StepTemplate) bool {
		return step.Program == "specify" && len(step.Argv) > 0 && step.Argv[0] == "init"
	}
	disabling := map[string]string{"--non-interactive": "specify", "--no-interactive": "npm", "-B": "mvn", "--use-defaults": "gradle"}
	autoAccepts := 0
	seen := map[string]bool{}
	eachStep(Builtin(), func(name string, step StepTemplate) {
		isCreateVite := step.Program == "npm" && slices.Contains(step.Argv, "--package=create-vite@9.4.0")
		if step.AutoAccept != "" {
			autoAccepts++
			if isSpecKitInit(step) {
				if step.AutoAccept != "specify init --force: skip the not-empty confirmation of the staging folder that holds only the base constitution" || step.Workdir != WorkdirSpecKit {
					t.Errorf("%s auto_accept %q in %s", name, step.AutoAccept, step.Workdir)
				}
			} else if !isCreateVite || step.AutoAccept != "npm exec --yes: download create-vite@9.4.0" {
				t.Errorf("%s auto_accept %q", name, step.AutoAccept)
			}
		}
		for _, arg := range step.Argv {
			if slices.Contains(accepting, arg) && !(isCreateVite && arg == "--yes") && !(isSpecKitInit(step) && arg == "--force") {
				t.Errorf("%s passes %s", name, arg)
			}
			if program, ok := disabling[arg]; ok {
				seen[arg] = true
				if program != step.Program {
					t.Errorf("%s: %s on %s", name, arg, step.Program)
				}
			}
		}
		if isCreateVite && !slices.Equal(step.Argv[:3], []string{"exec", "--yes", "--package=create-vite@9.4.0"}) {
			t.Errorf("%s argv %v", name, step.Argv)
		}
		joined := strings.Join(step.Argv, " ")
		switch {
		case step.Program == "uvx" && !strings.Contains(joined, "--from django=={framework_version}"):
			t.Errorf("%s: uvx without a pinned Django", name)
		case step.Program == "mvn" && (!strings.Contains(joined, "maven-archetype-plugin:3.4.1:generate") || !strings.Contains(joined, "-DarchetypeVersion=1.5")):
			t.Errorf("%s: Maven plugin or archetype not pinned", name)
		}
	})
	if autoAccepts != 5 { // TypeScript and JavaScript, none and React; specify init
		t.Errorf("%d steps accept automatically, want the 4 create-vite steps and specify init", autoAccepts)
	}
	for arg := range disabling {
		if !seen[arg] {
			t.Errorf("%s never used", arg)
		}
	}
}

// Research R-03 and the second analysis (A2): whether each generator is
// itself pinned, which gives the plan warning generator_unpinned.
func TestCatalogGeneratorPinned(t *testing.T) {
	eachStep(Builtin(), func(name string, step StepTemplate) {
		joined := strings.Join(step.Argv, " ")
		want := false
		switch {
		case step.Program == "npm" && strings.Contains(joined, "create-vite@9.4.0"),
			step.Program == "uvx",
			step.Program == "mvn":
			want = true
		case step.Program == "uv" && step.Argv[0] == "add":
			// uv add --frozen edits the manifest with a pinned version; uv init
			// before it is what the warning concerns.
			want = true
		}
		if step.GeneratorPinned != want {
			t.Errorf("%s generator_pinned %v", name, step.GeneratorPinned)
		}
	})
}

// Research R-03: the create-vite templates are the documented ones, since
// create-vite falls back silently on an unknown name.
func TestCatalogViteTemplates(t *testing.T) {
	documented := []string{"vanilla", "vanilla-ts", "react", "react-ts"}
	var used []string
	eachStep(Builtin(), func(name string, step StepTemplate) {
		if i := slices.Index(step.Argv, "--template"); i >= 0 {
			used = append(used, step.Argv[i+1])
		}
	})
	slices.Sort(used)
	want := slices.Clone(documented)
	slices.Sort(want)
	if !slices.Equal(used, want) {
		t.Errorf("templates %v, want %v", used, want)
	}
}

// Owner decision 10 and research R-03: network and third-party code.
func TestCatalogNetworkFlags(t *testing.T) {
	eachStep(Builtin(), func(name string, step StepTemplate) {
		var network, thirdParty bool
		switch step.Program {
		case "spring", "gradle":
			network = true
		case "mvn", "uvx":
			network, thirdParty = true, true
		case "npm":
			network, thirdParty = true, true
		}
		if step.Network != network || step.ThirdPartyCode != thirdParty {
			t.Errorf("%s network %v third-party %v", name, step.Network, step.ThirdPartyCode)
		}
	})
}

// Placeholders are only the closed set of research R-03.
func TestCatalogPlaceholders(t *testing.T) {
	placeholder := regexp.MustCompile(`\{[^}]*\}`)
	allowed := []string{"{name}", "{group}", "{artifact}", "{package}", "{module}", "{version}", "{framework_version}", "{dir}", "{deps}", "{agent}"}
	eachStep(Builtin(), func(name string, step StepTemplate) {
		for _, arg := range step.Argv {
			for _, p := range placeholder.FindAllString(arg, -1) {
				if !slices.Contains(allowed, p) {
					t.Errorf("%s: placeholder %s", name, p)
				}
			}
		}
	})
}

// Research R-03: Spec Kit's integration keys for the catalog agents, in
// the agent catalog's order.
func TestCatalogSpecKitKeys(t *testing.T) {
	c := Builtin()
	want := [][2]string{
		{"claude-code", "claude"}, {"codex-cli", "codex"}, {"factory-droid", "droid"}, {"gemini-cli", "gemini"},
		{"kiro-cli", "kiro-cli"}, {"mistral-vibe", "vibe"}, {"opencode", "opencode"}, {"qwen-code", "qwen"},
	}
	if len(c.SpecKitKeys) != len(want) {
		t.Fatalf("%d keys", len(c.SpecKitKeys))
	}
	for i, w := range want {
		if c.SpecKitKeys[i] != w {
			t.Errorf("key %d = %v, want %v", i, c.SpecKitKeys[i], w)
		}
	}
	if len(c.SpecKit.Steps) != 2 || c.SpecKit.Steps[0].Kind != "speckit" || c.SpecKit.Steps[1].Kind != "speckit" {
		t.Errorf("speckit steps %+v", c.SpecKit.Steps)
	}
	want0 := []string{"init", "--here", "--force", "--non-interactive", "--integration", "{agent}", "--script", "sh", "--ignore-agent-tools"}
	want1 := []string{"integration", "install", "{agent}", "--script", "sh"}
	if !slices.Equal(c.SpecKit.Steps[0].Argv, want0) || !slices.Equal(c.SpecKit.Steps[1].Argv, want1) {
		t.Errorf("speckit argv %q %q", c.SpecKit.Steps[0].Argv, c.SpecKit.Steps[1].Argv)
	}
	for _, step := range c.SpecKit.Steps {
		if step.Workdir != WorkdirSpecKit || step.Network || step.ThirdPartyCode {
			t.Errorf("speckit step %+v", step)
		}
	}
}

// The language's read-only version command, per operating system (second
// analysis, U4): never the macOS /usr/bin/java stub.
func TestCatalogVersionCommands(t *testing.T) {
	want := map[string]map[string][]string{
		"java":       {"darwin": {"/usr/libexec/java_home", "-v", "{version}"}, "linux": {"java", "-version"}, "windows": {"java", "-version"}},
		"kotlin":     {"darwin": {"/usr/libexec/java_home", "-v", "{version}"}, "linux": {"java", "-version"}, "windows": {"java", "-version"}},
		"go":         {"darwin": {"go", "version"}, "linux": {"go", "version"}, "windows": {"go", "version"}},
		"python":     {"darwin": {"uv", "python", "find", "{version}"}, "linux": {"uv", "python", "find", "{version}"}, "windows": {"uv", "python", "find", "{version}"}},
		"typescript": {"darwin": {"node", "--version"}, "linux": {"node", "--version"}, "windows": {"node", "--version"}},
		"javascript": {"darwin": {"node", "--version"}, "linux": {"node", "--version"}, "windows": {"node", "--version"}},
	}
	for _, lang := range Builtin().Languages {
		for goos, argv := range want[lang.ID] {
			if !slices.Equal(lang.VersionCommand[goos], argv) {
				t.Errorf("%s %s: %v", lang.ID, goos, lang.VersionCommand[goos])
			}
		}
		if len(lang.VersionCommand) != 3 {
			t.Errorf("%s: %d operating systems", lang.ID, len(lang.VersionCommand))
		}
	}
}

// T025: every pinned harness tool records its source, version and date.
func TestCatalogTools(t *testing.T) {
	c := Builtin()
	want := map[string]string{
		"vitest": "5.1.2", "prettier": "3.10.1", "oxlint": "1.96.0", "pytest": "9.2.0", "ruff": "0.17.6",
		"spotless": "8.12.0", "google-java-format": "2.0.0", "ktlint": "1.8.0", "fmt-maven-plugin": "2.29",
		"maven-checkstyle-plugin": "3.6.0", "checkstyle": "14.5.0",
		"actions/checkout": "3d3c42e5aac5ba805825da76410c181273ba90b1", "actions/setup-java": "d1374f8ac74474200d16ef8ecee22c7ae7a51880",
		"actions/setup-go": "d8cbb8045d7f43706b9177cceb36c1f91a6644d5", "astral-sh/setup-uv": "1db35dd8eee11c5894872e0b383ae6c406cf738d",
		"actions/setup-node": "949feb2413d6458794dcd2491c4babbbce0c15c1",
	}
	if len(c.Tools) != len(want) {
		t.Errorf("%d tools", len(c.Tools))
	}
	for _, tool := range c.Tools {
		if want[tool.Name] != tool.Version || !strings.HasPrefix(tool.Source.URL, "https://") || tool.Source.VersionVerified == "" || tool.Source.VerifiedOn != VerifiedOn {
			t.Errorf("tool %+v", tool)
		}
	}
}
