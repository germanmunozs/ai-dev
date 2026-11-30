package advise

// AskInstruction is the fixed instruction of advise --ask (research R-10).
// It contains no project text, so nothing in the project can change what
// the agent is asked.
const AskInstruction = "Suggest project-level extensions for this repository, as a list. " +
	"For each, give its kind (a hook, a subagent, a skill, an MCP server or an instruction file), what it would do, and why this project would benefit. " +
	"These are suggestions only. Do not change, install or run anything: do not edit, create or delete files, and do not run commands."

// AskHeader is the fixed line printed between the report and the agent's
// output.
func AskHeader(label string) string {
	return "Agent opinion (" + label + "): suggestions only, not evidence; ai-dev does not check what the agent does.\n"
}
