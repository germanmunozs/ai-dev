package stack

import (
	"slices"
	"strings"
	"testing"
)

var (
	springGradle = Choice{"java", "25", "spring-boot", "4.2.0", "gradle"}
	kotlinNone   = Choice{"kotlin", "25", "none", "", "gradle"}
	goNone       = Choice{"go", "1.27", "none", "", "go"}
	pythonNone   = Choice{"python", "3.15", "none", "", "uv"}
	djangoUV     = Choice{"python", "3.15", "django", "6.1.3", "uv"}
	reactNPM     = Choice{"typescript", "24", "react", "9.4.0", "npm"}
)

// hostile are values no metadata field may take (F017-FR-005, SC-003).
var hostile = []string{
	"", "-rf", "--help", "-", "a b", "a'b", `a"b`, "a=b", `a\b`, "a$b", "$(id)", "a`id`", "a..b", "..",
	"a\x00b", "a\nb", "a\tb", "a\x7fb", "café", "A", "a;b", "a|b", "a&b", "a*b", "~a",
}

// F017-FR-005 and research R-04: each pattern refuses hostile values and
// accepts its examples, per field.
func TestMetadataPatterns(t *testing.T) {
	valid := map[string][]string{
		"name":           {"shop", "my-app", "a", "a1-b2", "a" + strings.Repeat("b", 62)},
		"group":          {"com.example", "io.github.ana", "org.a1.b2"},
		"artifact":       {"shop", "my-app"},
		"package":        {"com.example.shop", "com", "a_b.c_d"},
		"python_package": {"shop", "my_app", "a1"},
		"module":         {"shop", "example.com/shop", "github.com/ana/my-app", "example.com/a/b.c_d-e"},
	}
	invalid := map[string][]string{
		"name":           {"1shop", "my_app", "a" + strings.Repeat("b", 63), "a/b", "a."},
		"group":          {"com", "com.", ".com", "com.Example", "com.1a", "com-example.a"},
		"artifact":       {"my_app", "1a"},
		"package":        {"com.", "com.1a", "com-a", "com.a.b.c.d.e.f.g.h"},
		"python_package": {"my-app", "my.app", "_a"},
		"module":         {"-shop", "example.com/", "example.com//a", "Example.com", "a/" + strings.Repeat("b", 199), "/a"},
	}
	for field, values := range valid {
		for _, v := range values {
			if !validField(field, v) {
				t.Errorf("%s refuses %q", field, v)
			}
		}
	}
	for field := range valid {
		for _, v := range append(slices.Clone(hostile), invalid[field]...) {
			if validField(field, v) {
				t.Errorf("%s accepts %q", field, v)
			}
		}
	}
}

func TestMetadataFields(t *testing.T) {
	cases := []struct {
		choice Choice
		want   []string
	}{
		{springGradle, []string{"name", "group", "artifact", "package"}},
		{kotlinNone, []string{"name", "group", "artifact", "package"}},
		{goNone, []string{"name", "module"}},
		{pythonNone, []string{"name"}},
		{djangoUV, []string{"name", "package"}},
		{reactNPM, []string{"name"}},
	}
	for _, c := range cases {
		if got := MetadataFields(c.choice); !slices.Equal(got, c.want) {
			t.Errorf("%+v: %v", c.choice, got)
		}
	}
}

// Research R-04: defaults, and the refusals of a missing name, a hostile
// value and a field the stack does not use.
func TestResolveMetadata(t *testing.T) {
	cases := []struct {
		choice Choice
		base   string
		given  map[string]string
		want   Metadata
		refuse string
	}{
		{springGradle, "shop", nil, Metadata{Name: "shop", Group: "com.example", Artifact: "shop", Package: "com.example.shop"}, ""},
		{springGradle, "my-shop", map[string]string{"group": "io.ana"}, Metadata{Name: "my-shop", Group: "io.ana", Artifact: "my-shop", Package: "io.ana.myshop"}, ""},
		{springGradle, "x", map[string]string{"name": "shop", "artifact": "store", "package": "io.store"}, Metadata{Name: "shop", Group: "com.example", Artifact: "store", Package: "io.store"}, ""},
		{goNone, "svc", nil, Metadata{Name: "svc", Module: "svc"}, ""},
		{goNone, "svc", map[string]string{"module": "example.com/svc"}, Metadata{Name: "svc", Module: "example.com/svc"}, ""},
		{djangoUV, "my-site", nil, Metadata{Name: "my-site", Package: "my_site"}, ""},
		{pythonNone, "tool", nil, Metadata{Name: "tool"}, ""},
		{reactNPM, "web", nil, Metadata{Name: "web"}, ""},

		{reactNPM, "My Web", nil, Metadata{}, "usage:name_required"},
		{reactNPM, "-rf", nil, Metadata{}, "usage:name_required"},
		{reactNPM, "x", map[string]string{"name": "-rf"}, Metadata{}, "usage:invalid_metadata"},
		{springGradle, "shop", map[string]string{"group": "com example"}, Metadata{}, "usage:invalid_metadata"},
		{springGradle, "shop", map[string]string{"package": "$(id)"}, Metadata{}, "usage:invalid_metadata"},
		{reactNPM, "web", map[string]string{"group": "com.example"}, Metadata{}, "usage:unused_metadata"},
		{goNone, "svc", map[string]string{"package": "svc"}, Metadata{}, "usage:unused_metadata"},
		{pythonNone, "tool", map[string]string{"package": "tool"}, Metadata{}, "usage:unused_metadata"},
		{springGradle, "shop", map[string]string{"module": "x"}, Metadata{}, "usage:unused_metadata"},
		{springGradle, "shop", map[string]string{"color": "x"}, Metadata{}, "usage:unused_metadata"},
	}
	for _, c := range cases {
		got, refusal := ResolveMetadata(c.choice, c.base, c.given)
		if refusalOf(refusal) != c.refuse {
			t.Errorf("%+v %q %v: refusal %q, want %q", c.choice, c.base, c.given, refusalOf(refusal), c.refuse)
			continue
		}
		if refusal == nil && got != c.want {
			t.Errorf("%+v %q %v: %+v, want %+v", c.choice, c.base, c.given, got, c.want)
		}
		if refusal != nil && refusal.Reason != "name_required" && refusal.Subject == "" {
			t.Errorf("%+v: refusal names no field", c.choice)
		}
	}
	for _, v := range hostile {
		if _, refusal := ResolveMetadata(goNone, "svc", map[string]string{"module": v}); refusalOf(refusal) != "usage:invalid_metadata" {
			t.Errorf("module %q: %q", v, refusalOf(refusal))
		}
	}
}
