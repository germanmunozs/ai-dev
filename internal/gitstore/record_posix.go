//go:build (darwin && !ios) || (linux && !android)

package gitstore

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"syscall"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
)

func defaultRecordOps() recordOps {
	return recordOps{
		// Blocking: the critical section is one read, write and sync.
		lock: func(f *os.File) error { return syscall.Flock(int(f.Fd()), syscall.LOCK_EX) },
		read: readBounded,
		openTemporary: func(root *os.Root, name string) (*os.File, error) {
			return root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0o600)
		},
		write:         func(f *os.File, data []byte) error { _, err := f.Write(data); return err },
		syncFile:      func(f *os.File) error { return f.Sync() }, // F_FULLFSYNC on Darwin
		closeFile:     func(f *os.File) error { return f.Close() },
		link:          func(root *os.Root, oldname, newname string) error { return root.Link(oldname, newname) },
		rename:        func(root *os.Root, oldname, newname string) error { return root.Rename(oldname, newname) },
		remove:        func(root *os.Root, name string) error { return root.Remove(name) },
		syncDirectory: func(f *os.File) error { return f.Sync() },
		step:          func(string) {},
	}
}

func readBounded(root *os.Root, name string) ([]byte, error) {
	f, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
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

// ensurePrivateDirectory creates one directory level with mode 0700, or
// accepts an existing one only if it is a real directory, mode 0700, owned
// by the effective user.
func ensurePrivateDirectory(root *os.Root, name string) error {
	created := false
	if err := root.Mkdir(name, 0o700); err == nil {
		created = true
	} else if !errors.Is(err, os.ErrExist) {
		return err
	}
	if created {
		if err := root.Chmod(name, 0o700); err != nil {
			return err
		}
	}
	info, err := root.Lstat(name)
	if err != nil {
		return err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm() != 0o700 || !ok || int(st.Uid) != os.Geteuid() {
		return &PlatformError{Reason: gitmanager.ReasonAuditUnavailable, Detail: name + " is not a private directory owned by this user"}
	}
	return nil
}

// unlockRecordDirectory releases replace's lock on a record directory.
func unlockRecordDirectory(d *os.File) { _ = syscall.Flock(int(d.Fd()), syscall.LOCK_UN) }

// privateRecordFile accepts a record: a regular, non-symlink file with
// mode 0600.
func privateRecordFile(info fs.FileInfo) bool {
	return info.Mode().IsRegular() && info.Mode().Perm() == 0o600
}

// lockReplaceableReads: rename(2) replaces the name atomically.
const lockReplaceableReads = false
