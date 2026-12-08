package app

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/germanmunozs/ai-dev/internal/update"
)

const (
	// noticeLookupTimeout bounds the daily lookup (research R-04).
	noticeLookupTimeout = 5 * time.Second
	// noticeWait is the most a command's end waits for a lookup still
	// running (F019-FR-014).
	noticeWait = time.Second
)

// noticeTerminal decides whether a writer is a terminal; tests replace it.
var noticeTerminal = writerIsTerminal

// noticeExempt are the commands that never look up nor show the notice:
// version never contacts the network (F009-FR-001), help and completion
// write what a person or a shell reads as a whole, update reports by
// itself, and tui shows it in its own bottom line (F019-FR-016, FR-017).
var noticeExempt = map[string]bool{
	"version": true, "--version": true, "help": true, "--help": true, "-h": true,
	"completion": true, "update": true, "--update": true, "tui": true,
}

// eligible applies F019-FR-016 to one invocation (data-model "Notice
// Eligibility").
func eligible(args []string, deps Dependencies, isTerminal func(io.Writer) bool) bool {
	if len(args) == 0 || noticeExempt[args[0]] {
		return false
	}
	// RunWithDependencies answers help requests before routing; the check
	// keeps eligible the whole of FR-016 on its own, as its tests use it.
	if _, ok := helpRequest(args); ok {
		return false
	}
	// The flag package accepts one dash as well as two.
	for i, arg := range args {
		switch arg {
		case "--format=json", "-format=json":
			return false
		case "--format", "-format":
			if i+1 < len(args) && args[i+1] == "json" {
				return false
			}
		}
	}
	return isTerminal(deps.Stdout) && isTerminal(deps.Stderr) && noticeAllowed(deps.Update)
}

// noticeAllowed holds the rules that do not depend on the command: a
// source, no opt-out, a release build on a supported platform. The cockpit
// uses them alone (F019-FR-017).
func noticeAllowed(u UpdateDependencies) bool {
	if u.Source == nil || u.LookupEnv == nil || u.Version == nil || u.Now == nil {
		return false
	}
	for _, name := range []string{"AI_DEV_NO_UPDATE_CHECK", "CI"} {
		if v, _ := u.LookupEnv(name); v != "" {
			return false
		}
	}
	return supportedPlatform(u.GOOS, u.GOARCH) && update.IsRelease(u.Version())
}

// pendingNotice is the notice of one invocation: the cache it reads and,
// when one was due, the lookup running alongside the command.
type pendingNotice struct {
	deps      UpdateDependencies
	dir       string
	installed update.Version
	lookup    chan struct{} // closed when the lookup ends; nil when none
}

// startNotice starts the daily lookup when the cache says it is due. The
// attempt is recorded before the lookup starts, keeping the release seen
// before, so a lookup still running when the process ends (a command waits
// at most noticeWait) still counts as the day's attempt (review R1). The
// lookup outlives an interrupted command's context, bounded by its own
// time limit.
func startNotice(ctx context.Context, deps UpdateDependencies) *pendingNotice {
	dir, ok := updateStateDir(deps)
	if !ok {
		return nil
	}
	installed, _ := update.Parse(deps.Version())
	n := &pendingNotice{deps: deps, dir: dir, installed: installed}
	now := deps.Now()
	if check, ok := update.Load(dir, now); update.Due(check, ok, now) {
		_ = update.Record(dir, now, nil)
		n.lookup = make(chan struct{})
		go func() {
			defer close(n.lookup)
			ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), noticeLookupTimeout)
			defer cancel()
			if latest, err := update.Latest(ctx, deps.Source); err == nil {
				_ = update.Record(dir, now, &latest)
			}
		}()
	}
	return n
}

// finish waits at most noticeWait for a running lookup, then writes the
// notice when the cache names a newer release. Failures write nothing
// (F019-FR-015).
func (n *pendingNotice) finish(stderr io.Writer) {
	if n.lookup != nil {
		select {
		case <-n.lookup:
		case <-time.After(noticeWait):
		}
	}
	if latest, ok := n.newer(); ok {
		fmt.Fprintln(stderr, noticeLine(n.installed, latest))
	}
}

// newer is the cached latest release when it is newer than this build.
func (n *pendingNotice) newer() (update.Version, bool) {
	check, ok := update.Load(n.dir, n.deps.Now())
	if !ok || check.Latest == nil || check.Latest.Compare(n.installed) <= 0 {
		return update.Version{}, false
	}
	return *check.Latest, true
}

// noticeLine is the contract's one line. Both versions are parsed values,
// so nothing from a response reaches the terminal.
func noticeLine(installed, latest update.Version) string {
	return fmt.Sprintf("ai-dev: %s is available (this is %s); run: ai-dev update", latest, installed)
}
