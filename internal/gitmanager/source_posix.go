//go:build (darwin && !ios) || (linux && !android)

package gitmanager

import (
	"io/fs"
	"os"
	"strconv"
	"syscall"
)

// sourceFileIdentity is the device and inode of an open source.
func sourceFileIdentity(_ *os.File, info fs.FileInfo) (device, inode string, ok bool) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return "", "", false
	}
	return strconv.FormatUint(deviceNumber(st), 10), strconv.FormatUint(uint64(st.Ino), 10), true
}
