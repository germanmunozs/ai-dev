package advise

import (
	"bytes"
	"io/fs"
	"slices"
	"strings"
)

// ConstitutionPath is where the cross-agent review signal is read (R-06).
const ConstitutionPath = ".specify/memory/constitution.md"

// fileSignals are the regular files whose presence is a signal; their
// content is never read (research R-04). Makefile is read by no rule.
var fileSignals = []struct{ file, id string }{
	{"go.mod", "manifest.go"},
	{"Cargo.toml", "manifest.rust"},
	{"package.json", "manifest.node"},
	{"pyproject.toml", "manifest.python"},
	{"ruff.toml", "config.ruff"},
	{".ruff.toml", "config.ruff"},
	{".prettierrc", "config.prettier"},
	{".prettierrc.json", "config.prettier"},
	{"prettier.config.js", "config.prettier"},
	{".gitlab-ci.yml", "ci.gitlab"},
}

var dirSignals = []struct{ dir, id string }{
	{".github/workflows", "ci.github"},
	{".specify", "speckit"},
}

// Signals returns the project signals of research R-04, R-06 and R-07,
// sorted.
func Signals(root fs.FS, remotes []Remote) []Signal {
	return collectSignals(newReader(root), remotes)
}

func collectSignals(r *reader, remotes []Remote) []Signal {
	var signals []Signal
	for _, s := range fileSignals {
		if r.exists(s.file, false) {
			signals = append(signals, Signal{ID: s.id, File: s.file})
		}
	}
	for _, s := range dirSignals {
		if r.exists(s.dir, true) {
			signals = append(signals, Signal{ID: s.id, File: s.dir})
		}
	}
	// A .git directory, or a worktree's .git file; never a link.
	if r.exists(".git", true) || r.exists(".git", false) {
		signals = append(signals, Signal{ID: "git.repository"})
	}
	if data, reason := r.read(ConstitutionPath, MaxJSONFile, false); reason == "" {
		if line, ok := crossAgentReviewLine(data); ok {
			signals = append(signals, Signal{ID: "constitution.cross_agent_review", File: ConstitutionPath, Line: line})
		}
	}
	signals = append(signals, Hosting(remotes)...)
	sortSignals(signals)
	return nonNil(signals)
}

// crossAgentReviewLine finds "cross-agent review" with ASCII letters
// lower-cased and one space, and returns its 1-based line (R-06).
func crossAgentReviewLine(data []byte) (int, bool) {
	lower := make([]byte, len(data))
	for i, c := range data {
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		lower[i] = c
	}
	at := bytes.Index(lower, []byte("cross-agent review"))
	if at < 0 {
		return 0, false
	}
	return bytes.Count(lower[:at], []byte("\n")) + 1, true
}

func sortSignals(signals []Signal) {
	slices.SortFunc(signals, compareSignals)
}

func compareSignals(a, b Signal) int {
	for _, c := range []int{strings.Compare(a.ID, b.ID), strings.Compare(a.File, b.File),
		strings.Compare(a.Value, b.Value), strings.Compare(a.Remote, b.Remote), a.Line - b.Line} {
		if c != 0 {
			return c
		}
	}
	return 0
}

// ParseRemotes reads the output of `git config --get-regexp
// ^remote\..*\.url$`: one "remote.<name>.url <url>" per line.
func ParseRemotes(output string) []Remote {
	var remotes []Remote
	for _, line := range strings.Split(output, "\n") {
		key, url, ok := strings.Cut(strings.TrimRight(line, "\r"), " ")
		if !ok || !strings.HasPrefix(key, "remote.") || !strings.HasSuffix(key, ".url") || len(key) <= len("remote..url") {
			continue
		}
		remotes = append(remotes, Remote{Name: key[len("remote.") : len(key)-len(".url")], URL: url})
	}
	return remotes
}

// Hosting derives only each remote's hosting, and the remote's name when
// it is a safe name; the URL is dropped here (F016-FR-005, research R-07).
func Hosting(remotes []Remote) []Signal {
	var signals []Signal
	for _, remote := range remotes {
		s := Signal{ID: "git.hosting", Value: hostingOf(remote.URL)}
		if safeName(remote.Name) {
			s.Remote = remote.Name
		}
		if !slices.Contains(signals, s) {
			signals = append(signals, s)
		}
	}
	sortSignals(signals)
	return signals
}

func hostingOf(url string) string {
	host := ""
	if scheme, rest, ok := strings.Cut(url, "://"); ok && scheme != "" && scheme != "file" {
		authority, _, _ := strings.Cut(rest, "/")
		if at := strings.LastIndex(authority, "@"); at >= 0 {
			authority = authority[at+1:]
		}
		host = authority
		if colon := strings.LastIndex(host, ":"); colon >= 0 && !strings.Contains(host, "]") {
			host = host[:colon]
		}
	} else if before, _, ok := strings.Cut(url, ":"); ok && !strings.Contains(before, "/") && !strings.Contains(url, "://") {
		// The scp-like form [user@]host:path.
		host = before
		if at := strings.LastIndex(host, "@"); at >= 0 {
			host = host[at+1:]
		}
	}
	switch strings.ToLower(host) {
	case "github.com":
		return "github"
	case "gitlab.com":
		return "gitlab"
	case "bitbucket.org":
		return "bitbucket"
	}
	return "other"
}

// safeName accepts a name of at most 64 bytes of [A-Za-z0-9._-].
func safeName(name string) bool {
	if name == "" || len(name) > 64 {
		return false
	}
	for _, c := range name {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}
