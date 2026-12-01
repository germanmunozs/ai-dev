package stack

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// F017-FR-018, US3 scenario 3, contracts/new.md: the options document
// lists the whole catalog with its rules, canonical and without time.
func TestOptionsDocument(t *testing.T) {
	data := OptionsDocument()
	if !bytes.Equal(data, OptionsDocument()) || bytes.Count(data, []byte("\n")) != 1 || !bytes.HasSuffix(data, []byte("}\n")) {
		t.Fatal("not one deterministic canonical line")
	}
	got := string(data)
	order := []string{
		`{"schema_version":"ai-dev.new-options/v1","catalog_version":"stack-catalog/1","languages":[{"id":"java","versions":["21","25"],"default_version":"25",`,
		`"frameworks":[{"id":"none","versions":[],"build_tools":["gradle","maven"],"dependencies":[],`,
		`{"id":"spring-boot","versions":["4.2.0"],"build_tools":["gradle","maven"],"dependencies":["actuator","data-jpa","devtools","security","validation","web","webflux"],`,
		`"source":"https://start.spring.io/metadata/client","version_verified":"4.2.0","verified_on":"2026-11-30"}]`,
		`"rules":[{"id":"spring-boot-java","when":{"framework":"spring-boot"},"requires":{"language_version_min":"17"}},`,
		`{"id":"kotlin-gradle-only","when":{"language":"kotlin"},"requires":{"build_tools":["gradle"]}},`,
		`{"id":"framework-build","when":{},"requires":{"framework_build_tools":true}},`,
		`"components":["tests-lint-format","ci-commands","agent-harness","speckit-constitution"],`,
		`"generators":[{"language":"java","framework":"none","build":"gradle","component":"","program":"gradle","network":true,"third_party_code":false,"auto_accept":"","install_reference":"https://gradle.org/install/"},`,
		`{"language":"","framework":"","build":"","component":"speckit-constitution","program":"specify","network":false,"third_party_code":false,`,
		`"tools":[{"name":"vitest","version":"5.1.2","source":"https://registry.npmjs.org/vitest/latest","version_verified":"5.1.2","verified_on":"2026-11-30"},`,
	}
	at := 0
	for _, part := range order {
		i := strings.Index(got[at:], part)
		if i < 0 {
			t.Fatalf("missing or out of order %q in\n%s", part, got)
		}
		at += i + len(part)
	}
	var doc struct {
		Languages []struct {
			ID         string `json:"id"`
			Frameworks []struct {
				ID         string   `json:"id"`
				BuildTools []string `json:"build_tools"`
			} `json:"frameworks"`
		} `json:"languages"`
		Rules      []json.RawMessage `json:"rules"`
		Generators []struct {
			Program, AutoAccept string
		} `json:"generators"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	pairs := 0
	for _, l := range doc.Languages {
		for _, f := range l.Frameworks {
			pairs += len(f.BuildTools)
		}
	}
	if len(doc.Languages) != 6 || len(doc.Rules) != 5 || pairs != 13 || len(doc.Generators) != pairs+1 {
		t.Errorf("%d languages, %d rules, %d framework builds, %d generators", len(doc.Languages), len(doc.Rules), pairs, len(doc.Generators))
	}
	for _, word := range []string{"time", "generated_at", "date\""} {
		if strings.Contains(got, `"`+word) {
			t.Errorf("the document holds %s", word)
		}
	}
}
