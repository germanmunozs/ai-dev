package gitmanager

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// fileStat is a handle's identity and metadata on NTFS: the volume serial
// number and file ID, with the type, size and last write time.
type fileStat struct {
	Volume, ID string
	Mode       fs.FileMode
	Size       int64
	ModTime    time.Time
	// Links and ChangeTime are read from an open handle only
	// (descriptorStat), for the literal-file barrier.
	Links      uint32
	ChangeTime int64
}

// Open flags carry nothing on Windows: openFile itself never follows a
// final reparse point and never leaks a handle to a child.
const (
	noFollowFlags          = 0
	readNoFollowFlags      = 0
	directoryNoFollowFlags = 0
)

// osFiles on Windows (Feature 020, research-git.md G-05; R-04, R-07):
// exclusive creation keeps delete sharing so this attempt can rename or
// remove what it holds open; reads refuse a reparse point; renames replace
// with POSIX semantics and wait briefly for a program holding the target
// without delete sharing. File modes have no meaning, and a directory
// cannot be flushed: the rename, journaled by NTFS, is the commit.
var osFiles = fileOps{
	openFile: openWindowsFile,
	fstat:    descriptorStat,
	chmod:    func(*os.File, os.FileMode) error { return nil },
	write:    func(f *os.File, data []byte) (int, error) { return f.Write(data) },
	sync:     syncWindowsFile,
	readFile: readNoFollow,
	mkdir:    func(path string, perm os.FileMode) error { return os.Mkdir(filepath.FromSlash(path), perm) },
	rename: func(oldpath, newpath string) error {
		return winfs.RenameRetry(func() error { return winfs.Rename(filepath.FromSlash(oldpath), filepath.FromSlash(newpath)) })
	},
	link: func(oldpath, newpath string) error {
		return os.Link(filepath.FromSlash(oldpath), filepath.FromSlash(newpath))
	},
	remove:  func(path string) error { return os.Remove(filepath.FromSlash(path)) },
	syncDir: func(string) error { return nil },
}

// syncWindowsFile flushes a file (FlushFileBuffers); a directory cannot be
// flushed, and its entries are journaled by NTFS.
func syncWindowsFile(f *os.File) error {
	if info, err := f.Stat(); err == nil && info.IsDir() {
		return nil
	}
	return f.Sync()
}

var errNotExclusive = errors.New("a file is created only exclusively")

// openWindowsFile creates path exclusively (os.O_CREATE with os.O_EXCL) or
// opens it, a file or directory, for reading without following a final
// reparse point.
func openWindowsFile(path string, flag int, _ os.FileMode) (*os.File, error) {
	path = filepath.FromSlash(path)
	switch {
	case flag&os.O_CREATE == 0:
		return winfs.OpenShared(path)
	case flag&os.O_EXCL == 0:
		return nil, errNotExclusive
	}
	return winfs.CreateExclusive(path)
}

// descriptorStat is the identity and metadata of an open handle.
func descriptorStat(file *os.File) (fileStat, error) {
	volume, id, err := winfs.FileIdentity(file)
	if err != nil {
		return fileStat{}, err
	}
	info, err := file.Stat()
	if err != nil {
		return fileStat{}, err
	}
	links, err := winfs.LinkCount(file)
	if err != nil {
		return fileStat{}, err
	}
	change, err := winfs.ChangeTime(file)
	if err != nil {
		return fileStat{}, err
	}
	return fileStat{Volume: volume, ID: id, Mode: info.Mode(), Size: info.Size(), ModTime: info.ModTime(), Links: links, ChangeTime: change}, nil
}

// lstatFile is the identity of path itself, never of a reparse point's
// target.
func lstatFile(path string) (fileStat, error) {
	entry, err := winfs.OpenEntry(filepath.FromSlash(path))
	if err != nil {
		return fileStat{}, err
	}
	defer entry.Close()
	volume, id, err := winfs.FileIdentity(entry)
	if err != nil {
		return fileStat{}, err
	}
	info, err := os.Lstat(filepath.FromSlash(path))
	if err != nil {
		return fileStat{}, err
	}
	return fileStat{Volume: volume, ID: id, Mode: info.Mode(), Size: info.Size(), ModTime: info.ModTime()}, nil
}

func regularStat(st fileStat) bool { return st.Mode.IsRegular() }

func sameInode(a, b fileStat) bool { return a.Volume == b.Volume && a.ID == b.ID }

// readNoFollow reads a regular file without following a final reparse
// point and returns the identity of what it read.
func readNoFollow(path string) ([]byte, fileStat, error) {
	file, err := winfs.OpenShared(filepath.FromSlash(path))
	if err != nil {
		return nil, fileStat{}, err
	}
	defer file.Close()
	identity, err := descriptorStat(file)
	if err != nil {
		return nil, fileStat{}, err
	}
	data, err := io.ReadAll(file)
	return data, identity, err
}

// planOutputNameCheck is Windows' name rule for a plan file's name: one
// Windows stores and lists exactly as given (research R-08).
var planOutputNameCheck = winfs.ValidName
