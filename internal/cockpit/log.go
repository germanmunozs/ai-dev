package cockpit

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// LogEntry is one command the cockpit ran in this session (F018-FR-011): the
// time it ended, the command as its review showed it, and its own outcome.
// The log lives in memory only and is empty at each start (F012-FR-017).
type LogEntry struct {
	Ended            time.Time
	Command, Outcome Text
}

// logCap is the number of entries kept; older ones are counted, not shown.
const logCap = 200

// classify is the one reading of a command's end: the status line and the
// log entry (R-07, review F8).
func classify(err error) (status, outcome string) {
	var exit CommandExit
	switch {
	case err == nil:
		return "The command exited with code 0.", "exit 0"
	case errors.As(err, &exit) && exit.Signaled:
		return "The command was terminated by a signal.", "terminated by a signal"
	case errors.As(err, &exit):
		return fmt.Sprintf("The command exited with code %d.", exit.Code), fmt.Sprintf("exit %d", exit.Code)
	}
	return "The command could not be run: " + err.Error(), "could not be launched"
}

// appendLog records the command in flight with its outcome and scrolls to
// it.
func (m *Model) appendLog(outcome string) {
	m.log = append(m.log, LogEntry{Ended: m.cfg.Now(), Command: m.running, Outcome: Sanitize(outcome)})
	if len(m.log) > logCap {
		m.logDropped += len(m.log) - logCap
		m.log = append([]LogEntry(nil), m.log[len(m.log)-logCap:]...)
	}
	m.running = Text{}
	m.logScroll = 2*len(m.log) + 1 // past the end: drawn at the newest
}

// logContent draws the entries oldest first, newest at the bottom, and
// keeps logScroll within the content.
func (m Model) logContent(h int) panelContent {
	if len(m.log) == 0 {
		return plain([]string{"No command has run in this session."})
	}
	var out []string
	if m.logDropped > 0 {
		out = append(out, fmt.Sprintf("(%d older entries dropped)", m.logDropped))
	}
	for _, e := range m.log {
		out = append(out, e.Ended.Format("15:04:05")+"  "+e.Command.String(), strings.Repeat(" ", 10)+e.Outcome.String())
	}
	c := plain(out)
	c.offset = max(0, min(m.logScroll, len(out)-h))
	return c
}
