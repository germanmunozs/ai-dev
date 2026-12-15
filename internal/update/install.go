package update

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/germanmunozs/ai-dev/internal/system"
)

// stagedPrefix names the file staged next to the installed one; a stale
// one, left by a killed update, is removed by the next.
const stagedPrefix = ".ai-dev.update-"

// versionCheckTimeout bounds the run of the staged binary.
const versionCheckTimeout = 10 * time.Second

// Download time limits (research R-04); variables so tests can shorten
// them.
var (
	archiveTimeout = 5 * time.Minute
	sumsTimeout    = 15 * time.Second
)

// Result is what an installation verified and replaced.
type Result struct {
	Path        string
	Attestation string // "verified" or "skipped_no_gh"
}

// Install replaces target, the resolved file of the running ai-dev, with the
// release tag for goos/goarch, in scripts/install.sh's order: download,
// checksum, attestation when gh is installed, extraction of the regular
// ai-dev file, a version check of the staged binary, then an atomic rename
// (research R-05), or on Windows the swap of replaceExecutable (Feature 020,
// research R-17). On any error or cancellation, target is unchanged and
// nothing is left behind. progress receives the text lines of each step.
func Install(ctx context.Context, src *Source, exec system.Executor, target string, tag Version, goos, goarch string, progress func(string)) (Result, error) {
	info, err := os.Stat(target)
	if err != nil || !info.Mode().IsRegular() {
		return Result{}, &Error{ReplaceFailed, target + " is not a regular file"}
	}
	dir := filepath.Dir(target)
	removeOlder(dir, stagedPrefix+"*")

	// Creating the staged file is the writability test, before any
	// download (research R-06).
	// On Windows the staged binary is run for its version, so it needs
	// the .exe extension.
	staged, err := os.CreateTemp(dir, stagedPrefix+"*"+exeSuffix(goos))
	if err != nil {
		reinstall := "scripts/install.sh --prefix <a directory you can write>"
		if goos == "windows" {
			reinstall = "scripts/install.ps1 -Prefix <a directory you can write>"
		}
		return Result{}, &Error{NotWritable, "cannot write " + dir + "; reinstall with " + reinstall}
	}
	stagedPath := staged.Name()
	renamed := false
	defer func() {
		staged.Close()
		if !renamed {
			os.Remove(stagedPath)
		}
	}()

	work, err := os.MkdirTemp("", "ai-dev-update-")
	if err != nil {
		return Result{}, &Error{DownloadFailed, "cannot create a temporary directory: " + Clean(err.Error())}
	}
	defer os.RemoveAll(work)

	asset := AssetName(tag, goos, goarch)
	base := src.RepoURL + "/releases/download/" + tag.String() + "/"
	progress(fmt.Sprintf("Downloading ai-dev %s for %s/%s...", tag, goos, goarch))
	archive := filepath.Join(work, asset)
	if err := downloadTo(ctx, src, base+asset, archive, archiveTimeout); err != nil {
		return Result{}, stepError(ctx, DownloadFailed, "cannot download "+asset, err)
	}
	sums, err := fetchWithin(ctx, src, base+"SHA256SUMS", sumsTimeout)
	if err != nil {
		return Result{}, stepError(ctx, DownloadFailed, "cannot download SHA256SUMS", err)
	}
	if err := verifyChecksum(archive, asset, sums); err != nil {
		return Result{}, err
	}
	progress("Checksum verified.")

	res := Result{Path: target, Attestation: "skipped_no_gh"}
	gh, err := exec.LookPath("gh")
	if err == nil && goos == "windows" && !strings.EqualFold(filepath.Ext(gh), ".exe") {
		// A batch gh would run through cmd.exe (F020-FR-008): it is not run.
		progress("Note: the GitHub CLI (gh) found is not an .exe, so it was not run; only the checksum was verified, not the signed provenance.")
	} else if err == nil {
		_, err := exec.Run(ctx, gh, "attestation", "verify", archive, "--repo", repoSlug(src.RepoURL))
		if ctx.Err() != nil {
			return Result{}, interrupted()
		}
		if err != nil {
			return Result{}, &Error{AttestationFailed, "the provenance attestation of " + asset + " does not verify; nothing was changed"}
		}
		res.Attestation = "verified"
		progress("Provenance attestation verified.")
	} else {
		progress("Note: the GitHub CLI (gh) is not installed, so only the checksum was verified, not the signed provenance.")
	}

	extract := extractBinary
	if goos == "windows" {
		extract = extractZipBinary
	}
	if err := extract(archive, staged); err != nil {
		return Result{}, err
	}
	// The installed file's permissions, owner-executable at least: an
	// update never widens access (review R4).
	if err := staged.Chmod(info.Mode().Perm() | 0o100); err != nil {
		return Result{}, &Error{ReplaceFailed, Clean(err.Error())}
	}
	if err := staged.Sync(); err != nil {
		return Result{}, &Error{ReplaceFailed, Clean(err.Error())}
	}
	if err := staged.Close(); err != nil {
		return Result{}, &Error{ReplaceFailed, Clean(err.Error())}
	}
	if err := checkVersion(ctx, exec, stagedPath, tag); err != nil {
		return Result{}, err
	}
	if ctx.Err() != nil {
		return Result{}, interrupted()
	}
	if err := replaceExecutable(stagedPath, target); err != nil {
		return Result{}, &Error{ReplaceFailed, "cannot replace " + target + ": " + Clean(err.Error())}
	}
	renamed = true
	return res, nil
}

// AssetName is the release archive for goos/goarch: a .zip on Windows, a
// .tar.gz elsewhere (Feature 020, research R-14).
func AssetName(tag Version, goos, goarch string) string {
	if goos == "windows" {
		return fmt.Sprintf("ai-dev_%s_windows_%s.zip", tag, goarch)
	}
	return fmt.Sprintf("ai-dev_%s_%s_%s.tar.gz", tag, goos, goarch)
}

func exeSuffix(goos string) string {
	if goos == "windows" {
		return ".exe"
	}
	return ""
}

// staleAge is how old a leftover file must be to belong to a process that
// ended rather than to a concurrent one still at work.
const staleAge = time.Hour

// removeOlder removes the files of dir matching pattern that are older than
// staleAge: staged binaries of a killed update, temporary cache files of a
// save cut short.
func removeOlder(dir, pattern string) {
	matches, _ := filepath.Glob(filepath.Join(dir, pattern))
	for _, m := range matches {
		if info, err := os.Lstat(m); err == nil && time.Since(info.ModTime()) > staleAge {
			os.Remove(m)
		}
	}
}

func fetchWithin(ctx context.Context, src *Source, rawURL string, limit time.Duration) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	return src.fetch(ctx, rawURL, sumsLimit)
}

func downloadTo(ctx context.Context, src *Source, rawURL, path string, limit time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := src.download(ctx, rawURL, f, archiveLimit); err != nil {
		return err
	}
	return f.Close()
}

// stepError is interrupted when ctx ended, otherwise the reason with a
// cleaned cause.
func stepError(ctx context.Context, reason Reason, what string, err error) error {
	if ctx.Err() != nil {
		return interrupted()
	}
	return &Error{reason, what + ": " + Clean(err.Error()) + "; nothing was changed"}
}

func interrupted() error {
	return &Error{Interrupted, "the update was interrupted; nothing was changed"}
}

// verifyChecksum finds asset in a SHA256SUMS list ("<hex>  <name>" or
// "<hex> *<name>", as install.sh reads it) and compares it with the file.
func verifyChecksum(path, asset string, sums []byte) error {
	var expected string
	scanner := bufio.NewScanner(bytes.NewReader(sums))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 2 && (fields[1] == asset || fields[1] == "*"+asset) {
			expected = strings.ToLower(fields[0])
			break
		}
	}
	if expected == "" {
		return &Error{ChecksumMissing, "SHA256SUMS has no entry for " + asset + "; nothing was changed"}
	}
	f, err := os.Open(path)
	if err != nil {
		return &Error{DownloadFailed, Clean(err.Error())}
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return &Error{DownloadFailed, Clean(err.Error())}
	}
	if hex.EncodeToString(h.Sum(nil)) != expected {
		return &Error{ChecksumMismatch, asset + " does not match SHA256SUMS; nothing was changed"}
	}
	return nil
}

// extractBinary copies the archive's regular file "ai-dev" into dst; any
// other entry is ignored, and a missing, non-regular or oversized ai-dev is
// refused.
func extractBinary(archive string, dst *os.File) error {
	invalid := func(detail string) error {
		return &Error{ArchiveInvalid, detail + "; nothing was changed"}
	}
	f, err := os.Open(archive)
	if err != nil {
		return invalid(Clean(err.Error()))
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return invalid("the archive is not gzip")
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return invalid("the archive has no ai-dev binary")
		}
		if err != nil {
			return invalid("the archive is not a valid tar")
		}
		if h.Name != "ai-dev" {
			continue
		}
		if h.Typeflag != tar.TypeReg || h.Size > archiveLimit {
			return invalid("the archive's ai-dev is not a regular file")
		}
		if _, err := io.CopyN(dst, tr, h.Size); err != nil {
			return invalid("the archive's ai-dev is truncated")
		}
		return nil
	}
}

// extractZipBinary copies the Windows archive's ai-dev.exe into dst. The
// archive must name ai-dev.exe once, as a file within the size limit, and
// hold no entry that climbs out of it (an absolute name, or a ".."
// component with either separator); otherwise it is refused.
func extractZipBinary(archive string, dst *os.File) error {
	invalid := func(detail string) error {
		return &Error{ArchiveInvalid, detail + "; nothing was changed"}
	}
	r, err := zip.OpenReader(archive)
	if err != nil {
		return invalid("the archive is not a valid zip")
	}
	defer r.Close()
	var binary *zip.File
	for _, f := range r.File {
		name := strings.ReplaceAll(f.Name, `\`, "/")
		if strings.HasPrefix(name, "/") || (len(name) > 1 && name[1] == ':') || slices.Contains(strings.Split(name, "/"), "..") {
			return invalid("the archive has an entry outside it")
		}
		if name != "ai-dev.exe" {
			continue
		}
		if binary != nil {
			return invalid("the archive names ai-dev.exe twice")
		}
		binary = f
	}
	if binary == nil {
		return invalid("the archive has no ai-dev.exe")
	}
	if !binary.Mode().IsRegular() || binary.UncompressedSize64 > archiveLimit {
		return invalid("the archive's ai-dev.exe is not a regular file")
	}
	rc, err := binary.Open()
	if err != nil {
		return invalid("the archive's ai-dev.exe cannot be read")
	}
	defer rc.Close()
	n, err := io.Copy(dst, io.LimitReader(rc, archiveLimit+1))
	if err != nil || n > archiveLimit || uint64(n) != binary.UncompressedSize64 {
		return invalid("the archive's ai-dev.exe is truncated or oversized")
	}
	return nil
}

// checkVersion runs the staged binary and requires it to report tag, as
// install.sh does.
func checkVersion(ctx context.Context, exec system.Executor, staged string, tag Version) error {
	runCtx, cancel := context.WithTimeout(ctx, versionCheckTimeout)
	defer cancel()
	out, err := exec.Run(runCtx, staged, "version", "--format", "json")
	if ctx.Err() != nil {
		return interrupted()
	}
	var wire struct {
		Version string `json:"version"`
	}
	if err != nil || json.Unmarshal([]byte(out), &wire) != nil || wire.Version != tag.String() {
		return &Error{VersionMismatch, "the downloaded binary does not report " + tag.String() + "; nothing was changed"}
	}
	return nil
}

// repoSlug is "owner/repo" of a repository URL, as gh --repo expects.
func repoSlug(repoURL string) string {
	u, err := url.Parse(repoURL)
	if err != nil {
		return ""
	}
	return strings.Trim(u.Path, "/")
}
