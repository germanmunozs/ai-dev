//go:build (darwin && !ios) || (linux && !android)

package gitmanager

import (
	"io"
	"os"
	"syscall"
)

var osFiles = fileOps{
	openFile: os.OpenFile,
	fstat:    descriptorStat,
	chmod:    func(f *os.File, mode os.FileMode) error { return f.Chmod(mode) },
	write:    func(f *os.File, data []byte) (int, error) { return f.Write(data) },
	sync:     func(f *os.File) error { return f.Sync() },
	readFile: readNoFollow,
	mkdir:    os.Mkdir,
	rename:   os.Rename,
	link:     os.Link,
	remove:   os.Remove,
	syncDir:  syncDirectory,
}

func readNoFollow(path string) ([]byte, syscall.Stat_t, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, syscall.Stat_t{}, err
	}
	defer file.Close()
	identity, err := descriptorStat(file)
	if err != nil {
		return nil, syscall.Stat_t{}, err
	}
	data, err := io.ReadAll(file)
	return data, identity, err
}

func syncDirectory(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

// fileStat is a descriptor's identity and metadata.
type fileStat = syscall.Stat_t

// Open flags of the dispatcher's steps: never follow a final symlink, never
// leak the descriptor, and never block on a FIFO when reading.
const (
	noFollowFlags          = syscall.O_NOFOLLOW | syscall.O_CLOEXEC
	readNoFollowFlags      = syscall.O_NOFOLLOW | syscall.O_CLOEXEC | syscall.O_NONBLOCK
	directoryNoFollowFlags = syscall.O_DIRECTORY | syscall.O_NOFOLLOW | syscall.O_CLOEXEC
)

// lstatFile is the identity of path itself.
func lstatFile(path string) (fileStat, error) {
	var st syscall.Stat_t
	err := syscall.Lstat(path, &st)
	return st, err
}

func regularStat(st fileStat) bool { return st.Mode&syscall.S_IFMT == syscall.S_IFREG }

func sameInode(a, b syscall.Stat_t) bool {
	return deviceNumber(&a) == deviceNumber(&b) && a.Ino == b.Ino
}

// planOutputNameCheck is not used off Windows.
var planOutputNameCheck func(string) error
