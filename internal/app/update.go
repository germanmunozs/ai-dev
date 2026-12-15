package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/germanmunozs/ai-dev/internal/update"
)

const updateUsage = "Usage: ai-dev update [--check] [--format text|json]"

// lookupTimeout bounds the latest-release lookup of update and update
// --check (research R-04).
const lookupTimeout = 15 * time.Second

// updateReport is the JSON report ai-dev.update/v1 (research R-12).
type updateReport struct {
	SchemaVersion   string              `json:"schema_version"`
	Installed       string              `json:"installed"`
	Latest          string              `json:"latest,omitempty"`
	UpdateAvailable *bool               `json:"update_available,omitempty"`
	Outcome         string              `json:"outcome"`
	Verification    *updateVerification `json:"verification,omitempty"`
	Path            string              `json:"path,omitempty"`
	Reason          string              `json:"reason,omitempty"`
	Detail          string              `json:"detail,omitempty"`
}

type updateVerification struct {
	Checksum    string `json:"checksum"`
	Attestation string `json:"attestation"`
}

// RunUpdate implements "ai-dev update [--check]" (Feature 019): it finds the
// latest release and, without --check, installs it in place of the running
// build once verified.
func RunUpdate(ctx context.Context, args []string, deps UpdateDependencies, stdout, stderr io.Writer) int {
	flags := newFlagSet("update")
	check := flags.Bool("check", false, "only report whether a newer release exists")
	format := flags.String("format", "text", "output format: text or json")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || (*format != "text" && *format != "json") {
		fmt.Fprintln(stderr, updateUsage)
		return 2
	}
	if deps.Source == nil {
		fmt.Fprintln(stderr, "ai-dev: internal error: update source unavailable")
		return 2
	}
	out := updateOutput{json: *format == "json", stdout: stdout, stderr: stderr}
	report := updateReport{SchemaVersion: "ai-dev.update/v1", Installed: update.Clean(deps.Version())}

	installed, err := updatable(deps, report.Installed)
	if err != nil {
		return out.stop(report, err)
	}
	latest, err := lookupLatest(ctx, deps)
	if err != nil {
		return out.stop(report, err)
	}
	report.Latest = latest.String()
	available := latest.Compare(installed) > 0
	report.UpdateAvailable = &available
	if !available {
		report.Outcome = "up_to_date"
		if latest.Compare(installed) == 0 {
			return out.done(report, fmt.Sprintf("ai-dev %s is the latest release; nothing to update.", report.Installed))
		}
		return out.done(report, fmt.Sprintf("ai-dev %s is newer than the latest release, %s; nothing to update.", report.Installed, report.Latest))
	}
	if *check {
		report.Outcome = "update_available"
		return out.done(report, fmt.Sprintf("Installed: %s. Latest release: %s. Run \"ai-dev update\" to install it.", report.Installed, report.Latest))
	}
	out.line(fmt.Sprintf("Installed: %s. Latest release: %s.", report.Installed, report.Latest))
	return installLatest(ctx, deps, latest, report, out)
}

// installLatest replaces the running build with latest. SIGINT, SIGTERM and
// SIGHUP cancel it, so its cleanup runs and the installed file is left as
// it was (F019-FR-007, research R-05).
func installLatest(ctx context.Context, deps UpdateDependencies, latest update.Version, report updateReport, out updateOutput) int {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	target, err := installedFile(deps)
	if err != nil {
		return out.stop(report, err)
	}
	result, err := update.Install(ctx, deps.Source, deps.Executor, target, latest, deps.GOOS, deps.GOARCH, out.line)
	if err != nil {
		return out.stop(report, err)
	}
	report.Outcome, report.Path = "updated", result.Path
	report.Verification = &updateVerification{Checksum: "verified", Attestation: result.Attestation}
	return out.done(report, fmt.Sprintf("Updated %s to %s.", result.Path, report.Latest))
}

// installedFile is the file the running ai-dev was started from, after
// resolving symbolic links: the link is kept and its target replaced.
func installedFile(deps UpdateDependencies) (string, error) {
	path, err := deps.Executable()
	if err == nil {
		path, err = filepath.EvalSymlinks(path)
	}
	if err != nil {
		return "", &update.Error{Reason: update.ReplaceFailed, Detail: "cannot find the running ai-dev: " + update.Clean(err.Error())}
	}
	return path, nil
}

// updatable refuses, before any request, a build that is not a release or
// runs on a platform without release archives (F019-FR-009, FR-010).
func updatable(deps UpdateDependencies, installed string) (update.Version, error) {
	if !supportedPlatform(deps.GOOS, deps.GOARCH) {
		return update.Version{}, &update.Error{Reason: update.PlatformUnsupported, Detail: fmt.Sprintf(
			"%s/%s is not supported; releases exist for macOS, Linux and Windows on amd64 and arm64",
			update.Clean(deps.GOOS), update.Clean(deps.GOARCH))}
	}
	v, ok := update.Parse(installed)
	if !ok {
		return update.Version{}, &update.Error{Reason: update.NotARelease, Detail: installed +
			" is not a release build; install a release with " + installScript(deps.GOOS)}
	}
	return v, nil
}

func supportedPlatform(goos, goarch string) bool {
	return (goos == "darwin" || goos == "linux" || goos == "windows") && (goarch == "amd64" || goarch == "arm64")
}

// installScript is the release installer for goos.
func installScript(goos string) string {
	if goos == "windows" {
		return "scripts/install.ps1"
	}
	return "scripts/install.sh"
}

// lookupLatest finds the latest release and records the attempt in the
// update-check cache, successful or not; an attempt the person cancelled
// is not recorded, so it does not silence the daily notice (review R3).
func lookupLatest(ctx context.Context, deps UpdateDependencies) (update.Version, error) {
	lookupCtx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	latest, err := update.Latest(lookupCtx, deps.Source)
	if dir, ok := updateStateDir(deps); ok && ctx.Err() == nil {
		var seen *update.Version
		if err == nil {
			seen = &latest
		}
		_ = update.Record(dir, deps.Now(), seen)
	}
	return latest, err
}

// updateOutput writes the progress and the end of one update, in text or
// in JSON.
type updateOutput struct {
	json           bool
	stdout, stderr io.Writer
}

// line writes a progress line; JSON mode writes only the final report.
func (o updateOutput) line(text string) {
	if !o.json {
		fmt.Fprintln(o.stdout, text)
	}
}

// done ends with a positive outcome (exit 0).
func (o updateOutput) done(report updateReport, text string) int {
	if o.json {
		return o.writeJSON(report, 0)
	}
	fmt.Fprintln(o.stdout, text)
	return 0
}

// stop ends with a refusal or a failure (exit 1).
func (o updateOutput) stop(report updateReport, err error) int {
	var e *update.Error
	if !errors.As(err, &e) {
		e = &update.Error{Reason: update.ReplaceFailed, Detail: update.Clean(err.Error())}
	}
	report.Outcome, report.Reason, report.Detail = "failed", string(e.Reason), e.Detail
	if e.Refused() {
		report.Outcome = "refused"
	}
	if o.json {
		return o.writeJSON(report, 1)
	}
	fmt.Fprintf(o.stderr, "ai-dev: update: %s: %s: %s\n", report.Outcome, e.Reason, e.Detail)
	return 1
}

func (o updateOutput) writeJSON(report updateReport, code int) int {
	if err := json.NewEncoder(o.stdout).Encode(report); err != nil {
		fmt.Fprintf(o.stderr, "write update report: %v\n", err)
		return 2
	}
	return code
}
