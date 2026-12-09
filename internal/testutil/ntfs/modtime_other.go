//go:build !windows

package ntfs

import (
	"os"
	"time"
)

// ModTime is the file's own modification time.
func ModTime(path string) (time.Time, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return time.Time{}, err
	}
	return info.ModTime(), nil
}
