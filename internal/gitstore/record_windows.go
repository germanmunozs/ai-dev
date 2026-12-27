package gitstore

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// defaultRecordOps on Windows (Feature 020; research R-04, R-05, R-07):
// replacements hold the directory through winfs.LockDirectory; renames
// replace with POSIX semantics and wait briefly for a program holding the
// target without delete sharing; a directory cannot be flushed, and NTFS
// journals its entries, so the rename is the commit.
func defaultRecordOps() recordOps {
	return recordOps{
		lock: lockRecordDirectory,
		read: readBounded,
		openTemporary: func(root *os.Root, name string) (*os.File, error) {
			return root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		},
		write:     func(f *os.File, data []byte) error { _, err := f.Write(data); return err },
		syncFile:  func(f *os.File) error { return f.Sync() },
		closeFile: func(f *os.File) error { return f.Close() },
		link:      func(root *os.Root, oldname, newname string) error { return root.Link(oldname, newname) },
		rename: func(root *os.Root, oldname, newname string) error {
			return winfs.RenameRetry(func() error {
				return winfs.Rename(filepath.Join(root.Name(), oldname), filepath.Join(root.Name(), newname))
			})
		},
		remove:        func(root *os.Root, name string) error { return root.Remove(name) },
		syncDirectory: func(*os.File) error { return nil },
		step:          func(string) {},
	}
}

// recordLockWait bounds how long a replacement waits for another process
// to finish its own: one read, write and flush.
const recordLockWait = 30 * time.Second

// recordLocks are the held directory locks, by the directory's handle.
var recordLocks sync.Map

// lockRecordDirectory holds d exclusively, waiting for another holder; on
// POSIX flock(2) blocks, and LockDirectory fails at once instead.
func lockRecordDirectory(d *os.File) error {
	deadline := time.Now().Add(recordLockWait)
	for {
		unlock, err := winfs.LockDirectory(d)
		if err == nil {
			recordLocks.Store(d, unlock)
			return nil
		}
		if !errors.Is(err, winfs.ErrLockHeld) || time.Now().After(deadline) {
			return err
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// unlockRecordDirectory releases replace's lock on a record directory.
func unlockRecordDirectory(d *os.File) {
	if unlock, ok := recordLocks.LoadAndDelete(d); ok {
		unlock.(func())()
	}
}

func readBounded(root *os.Root, name string) ([]byte, error) {
	f, err := root.OpenFile(name, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxRecordBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxRecordBytes {
		return nil, fmt.Errorf("record %s exceeds %d bytes", name, maxRecordBytes)
	}
	return data, nil
}

// privateRecordFile accepts a record: a regular file, not a reparse point.
// File modes have no meaning on Windows; a record is private through the
// owner-only DACL it inherits from the state root, which Open validates.
func privateRecordFile(info fs.FileInfo) bool { return info.Mode().IsRegular() }

// ensurePrivateDirectory creates one directory level, which inherits the
// state root's owner-only DACL, or accepts an existing one only if it is a
// real directory, not a reparse point, owned by this user (or by
// Administrators for an elevated one).
func ensurePrivateDirectory(root *os.Root, name string) error {
	refuse := func() error {
		return &PlatformError{Reason: gitmanager.ReasonAuditUnavailable, Detail: name + " is not a private directory owned by this user"}
	}
	if err := root.Mkdir(name, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	info, err := root.Lstat(name)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return refuse()
	}
	entry, err := winfs.OpenEntry(filepath.Join(root.Name(), name))
	if err != nil {
		return err
	}
	defer entry.Close()
	owner, err := winfs.Owner(entry)
	if err != nil {
		return err
	}
	owners, err := winfs.CurrentOwners()
	if err != nil || !slices.Contains(owners, owner) {
		return refuse()
	}
	return nil
}

// lockReplaceableReads: on NTFS a replace with POSIX semantics can leave
// the record's name absent for tens of milliseconds (measured on GitHub's
// runners, T117 follow-up), so reads of replaceable records hold the
// directory lock.
const lockReplaceableReads = true
