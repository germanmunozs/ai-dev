package gitstore

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// ObserveFilesystem reports the volume holding an existing absolute path,
// with the path's own volume serial number and file ID (Feature 020,
// FR-003). Only a local NTFS volume of a fixed disk is a production
// filesystem; a network share, mapped or substituted, has no volume GUID
// path and is reported as not local.
func ObserveFilesystem(path string) (gitmanager.FilesystemObservation, error) {
	if !filepath.IsAbs(path) {
		return gitmanager.FilesystemObservation{}, fmt.Errorf("observe filesystem: %q is not absolute", path)
	}
	volume, err := winfs.DescribeVolume(filepath.FromSlash(path))
	if err != nil {
		return gitmanager.FilesystemObservation{}, fmt.Errorf("observe filesystem %s: %w", path, err)
	}
	if volume.Serial == "" {
		return gitmanager.FilesystemObservation{}, fmt.Errorf("observe filesystem: %s is on a network share", path)
	}
	identity := volume.Volume
	if identity == "" {
		identity = "volume-serial=" + volume.Serial
	}
	var flags []string
	if volume.Fixed {
		flags = append(flags, "local")
	}
	if volume.ReadOnly {
		flags = append(flags, "read_only")
	}
	return gitmanager.FilesystemObservation{
		GOOS:           "windows",
		FilesystemType: strings.ToLower(volume.Filesystem),
		MountIdentity:  identity,
		DeviceDecimal:  volume.Serial,
		InodeDecimal:   volume.FileID,
		MountFlags:     flags,
		Local:          volume.Fixed,
		ReadOnly:       volume.ReadOnly,
	}, nil
}

// ProbePrimitives proves the durability and exclusion primitives on the
// volume of a private directory by exercising each one on files it creates
// there, then removes exactly those files. LockFileEx is the advisory
// lock, and the rename with POSIX semantics (winfs.Rename) the atomic
// rename and replace. A directory cannot be flushed on Windows; NTFS
// journals its entries, so directory durability is the volume's, as in the
// gate store (research R-04).
func ProbePrimitives(dir string) (gitmanager.FilesystemPrimitives, error) {
	if err := requirePrivateDirectory(dir); err != nil {
		return gitmanager.FilesystemPrimitives{}, err
	}
	token := make([]byte, 8)
	if _, err := rand.Read(token); err != nil {
		return gitmanager.FilesystemPrimitives{}, err
	}
	name := func(suffix string) string { return filepath.Join(dir, ".probe-"+hex.EncodeToString(token)+"-"+suffix) }
	var created []string
	defer func() {
		for _, path := range created {
			_ = os.Remove(path)
		}
	}()
	var p gitmanager.FilesystemPrimitives

	first := name("a")
	file, err := winfs.CreateExclusive(first)
	if err != nil {
		return p, fmt.Errorf("probe exclusive create: %w", err)
	}
	created = append(created, first)
	defer file.Close()
	if again, err := winfs.CreateExclusive(first); err == nil {
		again.Close()
	} else {
		p.ExclusiveCreate = errors.Is(err, os.ErrExist)
	}
	if _, err := file.Write([]byte("probe\n")); err != nil {
		return p, err
	}
	p.FileSync = file.Sync() == nil

	opened, err := file.Stat()
	if err != nil {
		return p, err
	}
	named, err := os.Lstat(first)
	p.StableIdentity = err == nil && os.SameFile(opened, named)

	// An exclusive lock on one handle must make a second, immediate attempt
	// on another handle fail.
	if unlock, err := winfs.LockFile(file); err == nil {
		other, err := os.Open(first)
		if err != nil {
			_ = unlock()
			return p, err
		}
		_, contended := winfs.LockFile(other)
		other.Close()
		p.AdvisoryLock = errors.Is(contended, winfs.ErrLockHeld)
		_ = unlock()
	}

	renamed := name("b")
	if err := winfs.Rename(first, renamed); err == nil {
		created = append(created, renamed)
		moved, err := os.Lstat(renamed)
		p.AtomicSameFilesystemRename = err == nil && os.SameFile(opened, moved)
	}
	target := name("c")
	if err := os.WriteFile(target, []byte("target\n"), 0o600); err != nil {
		return p, err
	}
	created = append(created, target)
	if err := winfs.Rename(renamed, target); err == nil {
		replaced, err := os.Lstat(target)
		p.AtomicReplace = err == nil && os.SameFile(opened, replaced)
	}
	// No-replace publication relies on link failing over an existing name.
	linked := name("d")
	if err := os.Link(target, linked); err == nil {
		created = append(created, linked)
		p.AtomicReplace = p.AtomicReplace && errors.Is(os.Link(target, linked), os.ErrExist)
	} else {
		p.AtomicReplace = false
	}
	volume, err := winfs.DescribeVolume(dir)
	p.DirectorySync = err == nil && volume.Filesystem == "NTFS" && volume.Fixed

	evidence := fmt.Sprintf("%s|%s|exclusive_create=%t|advisory_lock=%t|file_sync=%t|directory_sync=%t|rename=%t|replace=%t|stable_identity=%t",
		gitmanager.FilesystemProfileVersion, "windows", p.ExclusiveCreate, p.AdvisoryLock, p.FileSync, p.DirectorySync,
		p.AtomicSameFilesystemRename, p.AtomicReplace, p.StableIdentity)
	p.EvidenceDigest = gitmanager.ContentDigest(fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(evidence))))
	return p, nil
}

// requirePrivateDirectory accepts only an owner-only directory (not a
// reparse point, owned by the user, SYSTEM or Administrators, with a
// protected DACL naming only them; research R-06) on a local NTFS volume of
// a fixed disk.
func requirePrivateDirectory(dir string) error {
	refuse := func(detail string) error {
		return &PlatformError{Reason: gitmanager.ReasonAuditUnavailable, Detail: dir + " " + detail}
	}
	if !filepath.IsAbs(dir) || strings.ContainsRune(dir, 0) {
		return refuse("is not an absolute path")
	}
	if err := winfs.ValidateOwnerOnly(filepath.FromSlash(dir)); err != nil {
		return refuse("is not an owner-only directory: " + err.Error())
	}
	if err := winfs.CheckVolume(filepath.FromSlash(dir)); err != nil {
		return refuse("is not on a local NTFS volume: " + err.Error())
	}
	return nil
}
