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

// appendLog records the command in flight with the outcome err reports, the
// same classification as the status line (R-07), and scrolls to it.
func (m *Model) appendLog(err error) {
	var exit CommandExit
	outcome := "exit 0"
	switch {
	case err == nil:
	case errors.As(err, &exit) && exit.Signaled:
		outcome = "terminated by a signal"
	case errors.As(err, &exit):
		outcome = fmt.Sprintf("exit %d", exit.Code)
	default:
		outcome = "could not be launched"
	}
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
