package advise

import (
	"bytes"
	"fmt"
	"strings"
)

// CapabilitiesSchema names the capability report schema.
const CapabilitiesSchema = "ai-dev.advise-capabilities/v1"

// Capabilities returns the matrix entries that pass the filters, in matrix
// order (F016-FR-003).
func Capabilities(filters Filters) []MatrixEntry {
	var out []MatrixEntry
	for _, e := range Matrix() {
		if filters.Agent != nil && e.Agent != *filters.Agent {
			continue
		}
		if filters.Kind != nil && e.Kind != *filters.Kind {
			continue
		}
		out = append(out, e)
	}
	return nonNil(out)
}

// EncodeCapabilitiesJSON encodes ai-dev.advise-capabilities/v1.
func EncodeCapabilitiesJSON(entries []MatrixEntry) []byte {
	return canonical(struct {
		SchemaVersion string        `json:"schema_version"`
		Matrix        []MatrixEntry `json:"matrix"`
	}{CapabilitiesSchema, nonNil(entries)})
}

// RenderCapabilitiesText renders one block per agent, with each kind's
// status, locations, format and sources. Every value is built into ai-dev,
// none read from the project, so nothing needs quoting.
func RenderCapabilitiesText(entries []MatrixEntry) []byte {
	var b bytes.Buffer
	last := ""
	for _, e := range entries {
		if e.Agent != last {
			if last != "" {
				b.WriteByte('\n')
			}
			fmt.Fprintf(&b, "%s\n", e.Agent)
			last = e.Agent
		}
		if e.Status != Supported {
			fmt.Fprintf(&b, "  %s  %s  reason: %s\n", e.Kind, e.Status, strings.Join(e.Sources, "; "))
			continue
		}
		fmt.Fprintf(&b, "  %s  %s  %s  %s  source: %s  verified %s on %s\n",
			e.Kind, e.Status, strings.Join(e.Locations, " "), e.Format, strings.Join(e.Sources, " "), e.VersionVerified, e.VerifiedOn)
		if e.TrustRequired {
			b.WriteString("    note: takes effect after the agent trusts this project\n")
		}
	}
	return b.Bytes()
}
