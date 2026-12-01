package stack

import (
	"slices"
	"testing"
)

func refusalOf(r *Refusal) string {
	if r == nil {
		return ""
	}
	return r.Outcome + ":" + r.Reason
}

// F017-FR-003 and US3 scenario 1: each rule of research R-02 refuses with
// its identifier; unknown values are usage refusals.
func TestCheck(t *testing.T) {
	cases := []struct {
		choice Choice
		want   string
	}{
		{Choice{"java", "25", "spring-boot", "4.2.0", "gradle"}, ""},
		{Choice{"java", "21", "spring-boot", "4.2.0", "maven"}, ""},
		{Choice{"java", "25", "none", "", "maven"}, ""},
		{Choice{"kotlin", "25", "spring-boot", "4.2.0", "gradle"}, ""},
		{Choice{"go", "1.27", "none", "", "go"}, ""},
		{Choice{"python", "3.14", "django", "6.1.3", "uv"}, ""},
		{Choice{"typescript", "22", "react", "9.4.0", "npm"}, ""},
		{Choice{"javascript", "26", "none", "", "npm"}, ""},

		{Choice{"kotlin", "25", "none", "", "maven"}, "incompatible:kotlin-gradle-only"},
		{Choice{"kotlin", "21", "spring-boot", "4.2.0", "maven"}, "incompatible:kotlin-gradle-only"},
		{Choice{"python", "3.15", "django", "6.1.3", "npm"}, "incompatible:framework-build"},
		{Choice{"go", "1.27", "none", "", "gradle"}, "incompatible:framework-build"},
		{Choice{"java", "25", "none", "", "npm"}, "incompatible:framework-build"},

		{Choice{"rust", "1", "none", "", "cargo"}, "usage:unknown_language"},
		{Choice{"java", "17", "none", "", "gradle"}, "usage:unknown_language_version"},
		{Choice{"python", "3.15", "fastapi", "", "uv"}, "usage:unknown_framework"},
		{Choice{"python", "3.15", "react", "9.4.0", "uv"}, "usage:unknown_framework"},
		{Choice{"java", "25", "spring-boot", "", "gradle"}, "usage:framework_version_required"},
		{Choice{"java", "25", "spring-boot", "3.5.0", "gradle"}, "usage:unknown_framework_version"},
		{Choice{"go", "1.27", "none", "1", "go"}, "usage:unknown_framework_version"},
		{Choice{"java", "25", "none", "", "ant"}, "usage:unknown_build_tool"},
		{Choice{"java", "25", "none", "", ""}, "usage:unknown_build_tool"},
	}
	for _, c := range cases {
		if got := refusalOf(Builtin().Check(c.choice)); got != c.want {
			t.Errorf("%+v: %q, want %q", c.choice, got, c.want)
		}
	}
}

// Each version rule refuses a version below its minimum. The catalog offers
// no such version, so the rules are checked directly.
func TestVersionRules(t *testing.T) {
	cases := []struct {
		rule   string
		choice Choice
		ok     bool
	}{
		{"spring-boot-java", Choice{"java", "17", "spring-boot", "4.2.0", "gradle"}, true},
		{"spring-boot-java", Choice{"java", "11", "spring-boot", "4.2.0", "gradle"}, false},
		{"spring-boot-java", Choice{"java", "11", "none", "", "gradle"}, true},
		{"django-python", Choice{"python", "3.12", "django", "6.1.3", "uv"}, true},
		{"django-python", Choice{"python", "3.9", "django", "6.1.3", "uv"}, false},
		{"django-python", Choice{"python", "3.11", "django", "6.1.3", "uv"}, false},
		{"vite-node", Choice{"typescript", "22", "none", "", "npm"}, true},
		{"vite-node", Choice{"typescript", "20", "react", "9.4.0", "npm"}, false},
		{"kotlin-gradle-only", Choice{"kotlin", "25", "none", "", "gradle"}, true},
		{"kotlin-gradle-only", Choice{"java", "25", "none", "", "maven"}, true},
	}
	for _, c := range cases {
		rule, ok := Builtin().Rule(c.rule)
		if !ok {
			t.Fatalf("no rule %s", c.rule)
		}
		if got := rule.Allows(Builtin(), c.choice); got != c.ok {
			t.Errorf("%s %+v: %v", c.rule, c.choice, got)
		}
	}
	var ids []string
	for _, r := range Builtin().Rules {
		ids = append(ids, r.ID)
	}
	if !slices.Equal(ids, []string{"spring-boot-java", "kotlin-gradle-only", "django-python", "framework-build", "vite-node"}) {
		t.Errorf("rules %v", ids)
	}
}

func TestCompareVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{{"3.12", "3.9", 1}, {"3.9", "3.12", -1}, {"21", "21", 0}, {"1.27", "1.26", 1}, {"22", "22.0", 0}, {"4.2.0", "4.10.0", -1}} {
		if got := compareVersions(c.a, c.b); got != c.want {
			t.Errorf("compare %s %s = %d", c.a, c.b, got)
		}
	}
}

// US1 scenario 1: each step offers only the options some complete,
// compatible combination accepts, in catalog order.
func TestCompatible(t *testing.T) {
	c := Builtin()
	cases := []struct {
		field   Field
		partial Choice
		want    []string
	}{
		{FieldLanguage, Choice{}, []string{"java", "kotlin", "go", "python", "typescript", "javascript"}},
		{FieldLanguageVersion, Choice{Language: "python"}, []string{"3.14", "3.15"}},
		{FieldFramework, Choice{Language: "java", LanguageVersion: "21"}, []string{"none", "spring-boot"}},
		{FieldFramework, Choice{Language: "go", LanguageVersion: "1.27"}, []string{"none"}},
		{FieldFrameworkVersion, Choice{Language: "java", LanguageVersion: "25", Framework: "spring-boot"}, []string{"4.2.0"}},
		{FieldFrameworkVersion, Choice{Language: "java", LanguageVersion: "25", Framework: "none"}, nil},
		{FieldBuild, Choice{Language: "kotlin", LanguageVersion: "25", Framework: "none"}, []string{"gradle"}},
		{FieldBuild, Choice{Language: "java", LanguageVersion: "25", Framework: "none"}, []string{"gradle", "maven"}},
		{FieldBuild, Choice{Language: "typescript", LanguageVersion: "24", Framework: "react", FrameworkVersion: "9.4.0"}, []string{"npm"}},
		{FieldBuild, Choice{Language: "go", LanguageVersion: "1.20", Framework: "none"}, nil},
	}
	for _, tc := range cases {
		if got := c.Compatible(tc.partial, tc.field); !slices.Equal(got, tc.want) {
			t.Errorf("%v after %+v: %v, want %v", tc.field, tc.partial, got, tc.want)
		}
	}
}
