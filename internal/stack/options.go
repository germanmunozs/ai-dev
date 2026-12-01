package stack

// OptionsSchema is the schema of `ai-dev new options --format json`.
const OptionsSchema = "ai-dev.new-options/v1"

type optionsFramework struct {
	ID              string   `json:"id"`
	Versions        []string `json:"versions"`
	BuildTools      []string `json:"build_tools"`
	Dependencies    []string `json:"dependencies"`
	Source          string   `json:"source"`
	VersionVerified string   `json:"version_verified"`
	VerifiedOn      string   `json:"verified_on"`
}

type optionsLanguage struct {
	ID              string             `json:"id"`
	Versions        []string           `json:"versions"`
	DefaultVersion  string             `json:"default_version"`
	Frameworks      []optionsFramework `json:"frameworks"`
	Source          string             `json:"source"`
	VersionVerified string             `json:"version_verified"`
	VerifiedOn      string             `json:"verified_on"`
}

type optionsWhen struct {
	Language  string `json:"language,omitempty"`
	Framework string `json:"framework,omitempty"`
	Build     string `json:"build,omitempty"`
}

type optionsRequires struct {
	LanguageVersionMin  string   `json:"language_version_min,omitempty"`
	BuildTools          []string `json:"build_tools,omitempty"`
	FrameworkBuildTools bool     `json:"framework_build_tools,omitempty"`
}

type optionsRule struct {
	ID       string          `json:"id"`
	When     optionsWhen     `json:"when"`
	Requires optionsRequires `json:"requires"`
}

type optionsGenerator struct {
	Language         string `json:"language"`
	Framework        string `json:"framework"`
	Build            string `json:"build"`
	Component        string `json:"component"`
	Program          string `json:"program"`
	Network          bool   `json:"network"`
	ThirdPartyCode   bool   `json:"third_party_code"`
	AutoAccept       string `json:"auto_accept"`
	InstallReference string `json:"install_reference"`
}

type optionsTool struct {
	Name            string `json:"name"`
	Version         string `json:"version"`
	Source          string `json:"source"`
	VersionVerified string `json:"version_verified"`
	VerifiedOn      string `json:"verified_on"`
}

// Options is the ai-dev.new-options/v1 document (contracts/new.md).
type Options struct {
	SchemaVersion  string             `json:"schema_version"`
	CatalogVersion string             `json:"catalog_version"`
	Languages      []optionsLanguage  `json:"languages"`
	Rules          []optionsRule      `json:"rules"`
	Components     []string           `json:"components"`
	Generators     []optionsGenerator `json:"generators"`
	Tools          []optionsTool      `json:"tools"`
}

// OptionsOf builds the options document of a catalog. It holds no time, so
// it is the same for the same catalog.
func (c Catalog) OptionsOf() Options {
	o := Options{SchemaVersion: OptionsSchema, CatalogVersion: c.Version, Components: c.Components}
	for _, l := range c.Languages {
		lang := optionsLanguage{ID: l.ID, Versions: l.Versions, DefaultVersion: l.Default,
			Source: l.Source.URL, VersionVerified: l.Source.VersionVerified, VerifiedOn: l.Source.VerifiedOn}
		for _, f := range l.Frameworks {
			lang.Frameworks = append(lang.Frameworks, optionsFramework{ID: f.ID, Versions: nonNil(f.Versions), BuildTools: f.BuildTools,
				Dependencies: nonNil(f.Dependencies), Source: f.Source.URL, VersionVerified: f.Source.VersionVerified, VerifiedOn: f.Source.VerifiedOn})
			for _, build := range f.BuildTools {
				o.Generators = append(o.Generators, c.optionsGenerator(l.ID, f.ID, build, "", f.Generators[build]))
			}
		}
		o.Languages = append(o.Languages, lang)
	}
	o.Generators = append(o.Generators, c.optionsGenerator("", "", "", "speckit-constitution", c.SpecKit))
	for _, r := range c.Rules {
		o.Rules = append(o.Rules, optionsRule{ID: r.ID,
			When:     optionsWhen{Language: r.When.Language, Framework: r.When.Framework, Build: r.When.Build},
			Requires: optionsRequires{LanguageVersionMin: r.Requires.LanguageVersionMin, BuildTools: r.Requires.BuildTools, FrameworkBuildTools: r.Requires.FrameworkBuildTools}})
	}
	for _, t := range c.Tools {
		o.Tools = append(o.Tools, optionsTool{t.Name, t.Version, t.Source.URL, t.Source.VersionVerified, t.Source.VerifiedOn})
	}
	return o
}

// optionsGenerator summarises a generator: its first program, whether any
// step uses the network or third-party code, and its automatic acceptance.
func (c Catalog) optionsGenerator(language, framework, build, component string, g Generator) optionsGenerator {
	out := optionsGenerator{Language: language, Framework: framework, Build: build, Component: component, Program: g.Steps[0].Program}
	out.InstallReference, _ = c.InstallReference(out.Program)
	for _, s := range g.Steps {
		out.Network = out.Network || s.Network
		out.ThirdPartyCode = out.ThirdPartyCode || s.ThirdPartyCode
		if out.AutoAccept == "" {
			out.AutoAccept = s.AutoAccept
		}
	}
	return out
}

// OptionsDocument is the canonical encoding of the built-in catalog's
// options document.
func OptionsDocument() []byte { return canonical(Builtin().OptionsOf()) }

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
