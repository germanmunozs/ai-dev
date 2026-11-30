// Package advise is Feature 016's agent extension advisor: the capability
// matrix, the project signals, the extension inventory, the rules and their
// templates, and the deterministic report. It reads only, through an fs.FS
// the caller opens, and starts nothing; the caller passes in the Git remotes
// and the target agents (F016-FR-015, F016-FR-028, research R-12).
package advise

// Kind is an extension kind (F016-FR-001).
type Kind string

const (
	Hook         Kind = "hook"
	Subagent     Kind = "subagent"
	Skill        Kind = "skill"
	MCPServer    Kind = "mcp-server"
	Instructions Kind = "instructions"
)

// Kinds are the five kinds in kind order, which is the sort order of
// F016-FR-014.
var Kinds = []Kind{Hook, Subagent, Skill, MCPServer, Instructions}

// ParseKind returns the kind named s.
func ParseKind(s string) (Kind, bool) {
	for _, k := range Kinds {
		if string(k) == s {
			return k, true
		}
	}
	return "", false
}

func kindIndex(k Kind) int {
	for i, candidate := range Kinds {
		if candidate == k {
			return i
		}
	}
	return len(Kinds)
}

// The matrix statuses (F016-FR-002).
const (
	Supported   = "supported"
	Unsupported = "unsupported"
	Unverified  = "unverified"
)

// MatrixEntry is one agent and kind of the capability matrix.
type MatrixEntry struct {
	Agent           string   `json:"agent"`
	Kind            Kind     `json:"kind"`
	Status          string   `json:"status"`
	Locations       []string `json:"locations"`
	Format          string   `json:"format"`
	Readable        bool     `json:"readable"`
	Sources         []string `json:"sources"`
	VersionVerified string   `json:"version_verified"`
	VerifiedOn      string   `json:"verified_on"`
	TrustRequired   bool     `json:"trust_required"`
}

// Signal is a fact observed in the project. It never holds file content or
// a URL (data-model Project Signal).
type Signal struct {
	ID     string `json:"id"`
	File   string `json:"file,omitempty"`
	Line   int    `json:"line,omitempty"`
	Value  string `json:"value,omitempty"`
	Remote string `json:"remote,omitempty"`
}

// The target sources (F016-FR-013).
const (
	SourceProjectConfiguration = "project_configuration"
	SourceBuiltinAssignment    = "builtin_assignment"
	SourceAgentOption          = "agent_option"
	SourceConfigurationInvalid = "configuration_invalid"
)

// Targets are the agents recommendations are for, and where they come from.
type Targets struct {
	Source  string         `json:"source"`
	Agents  []string       `json:"agents"`
	Reasons []TargetReason `json:"reasons"`
}

// TargetReason is one 011 configuration reason; Value is untrusted.
type TargetReason struct {
	Code  string `json:"code"`
	Value string `json:"value,omitempty"`
}

// Filters are the --kind and --agent options; nil means not given.
type Filters struct {
	Kind  *Kind   `json:"kind"`
	Agent *string `json:"agent"`
}

// Remote is one Git remote as read by the caller. Its URL never leaves this
// package: only the hosting is derived from it (research R-07).
type Remote struct {
	Name string
	URL  string
}

// The inventory statuses (data-model Existing Extension).
const (
	StatusReadable   = "readable"
	StatusUnreadable = "unreadable"
	StatusUnknown    = "unknown"
)

// Existing is an extension found in the project for one agent.
type Existing struct {
	Agent    string    `json:"agent"`
	Kind     Kind      `json:"kind"`
	Path     string    `json:"path"`
	Name     string    `json:"name,omitempty"`
	Status   string    `json:"status"`
	Reason   *string   `json:"reason"`
	Findings []Finding `json:"findings"`

	doc   *node             // the decoded JSON, when readable JSON
	front map[string]string // the frontmatter, when readable Markdown
}

// Finding is an existing setting that relaxes an agent's approvals,
// permissions, trust or sandbox (F016-FR-008). Member names the setting, as
// a JSON pointer or a frontmatter key; the value is never reported.
type Finding struct {
	Check  string `json:"check"`
	Path   string `json:"path"`
	Member string `json:"member"`
}

// The recommendation statuses (F016-FR-012).
const (
	Missing = "missing"
	Present = "present"
	Unknown = "unknown"
)

// Recommendation is one rule for one target agent.
type Recommendation struct {
	ID         string   `json:"id"`
	Rule       string   `json:"rule"`
	Kind       Kind     `json:"kind"`
	Action     string   `json:"action"`
	Agent      string   `json:"agent"`
	Priority   string   `json:"priority"`
	Status     string   `json:"status"`
	Reason     *string  `json:"reason"`
	Selectable bool     `json:"selectable"`
	Evidence   []Signal `json:"evidence"`
	Rationale  string   `json:"rationale"`
	Warnings   []string `json:"warnings"`

	parts []Part // the template, when the agent has one
}

// NotOffered is a target agent's kind whose matrix status is not supported.
type NotOffered struct {
	Agent  string `json:"agent"`
	Kind   Kind   `json:"kind"`
	Status string `json:"status"`
}

// Report is the ai-dev.advise/v1 document.
type Report struct {
	SchemaVersion   string           `json:"schema_version"`
	Outcome         string           `json:"outcome"`
	RulesVersion    string           `json:"rules_version"`
	Targets         Targets          `json:"targets"`
	Filters         Filters          `json:"filters"`
	Signals         []Signal         `json:"signals"`
	Recommendations []Recommendation `json:"recommendations"`
	NotOffered      []NotOffered     `json:"not_offered"`
	Inventory       []Existing       `json:"inventory"`
}

// ReportSchema names the report schema.
const ReportSchema = "ai-dev.advise/v1"

func strPtr(s string) *string { return &s }
