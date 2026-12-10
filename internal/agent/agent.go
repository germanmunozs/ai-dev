// Package agent defines the vendor-neutral supported-agent catalog.
package agent

// ID is the stable canonical identifier used for selection and reporting.
type ID string

const (
	ClaudeCode   ID = "claude-code"
	CodexCLI     ID = "codex-cli"
	FactoryDroid ID = "factory-droid"
	GeminiCLI    ID = "gemini-cli"
	KiroCLI      ID = "kiro-cli"
	MistralVibe  ID = "mistral-vibe"
	OpenCode     ID = "opencode"
	QwenCode     ID = "qwen-code"
)

// Agent describes one supported coding agent without execution semantics.
type Agent struct {
	ID           ID
	DisplayLabel string
	binary       string
}

// Executable is the name looked up on PATH to detect and run the agent.
func (a Agent) Executable() string { return a.binary }

// Availability is a point-in-time local executable discovery result.
type Availability uint8

const (
	Unavailable Availability = iota
	Available
)

func (a Availability) String() string {
	if a == Available {
		return "available"
	}
	return "unavailable"
}

// NoteUnsafeLauncher marks an agent installed only as a batch file ai-dev
// does not run (Feature 020, F020-FR-008).
const NoteUnsafeLauncher = "unsafe_launcher"

// AgentStatus pairs a supported agent with its current availability. Note
// says why an installed agent is unavailable, and Detail explains it.
type AgentStatus struct {
	Agent        Agent
	Availability Availability
	Note         string
	Detail       string
}
