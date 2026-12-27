//go:build (darwin && !ios) || (linux && !android) || windows

package gitmanager

// The dispatcher's filesystem steps, shared by macOS, Linux and Windows;
// fileops_posix.go and fileops_windows.go hold the primitives.

import (
	"errors"
	"os"
)

// fileOps are the filesystem steps of the dispatcher's own mutations: the
// index.lock protocol, the prepared index and the project configuration.
// Tests substitute single steps to inject faults; production uses osFiles.
type fileOps struct {
	openFile func(path string, flag int, perm os.FileMode) (*os.File, error)
	fstat    func(*os.File) (fileStat, error)
	chmod    func(*os.File, os.FileMode) error
	write    func(*os.File, []byte) (int, error)
	sync     func(*os.File) error
	// readFile reads a regular file without following a symlink and
	// returns the identity of what it read.
	readFile func(path string) ([]byte, fileStat, error)
	mkdir    func(path string, perm os.FileMode) error
	rename   func(oldpath, newpath string) error
	link     func(oldpath, newpath string) error
	remove   func(path string) error
	syncDir  func(path string) error
}

// files returns the dispatcher's filesystem steps.
func (d *OperationDispatcher) files() fileOps {
	if d.fileOps == nil {
		return osFiles
	}
	return *d.fileOps
}

// errCreatedUnverified reports an effect this attempt may have made but
// cannot prove: an exclusively created entry whose identity could then not
// be read, or a publication that reported failure after it may have
// happened. Nothing unproven is removed, and the operation is
// indeterminate rather than failed.
var errCreatedUnverified = errors.New("an exclusively created entry could not be identified")
