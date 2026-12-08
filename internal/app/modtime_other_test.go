//go:build !windows

package app

import (
	"os"
	"time"
)

// modTime is the file's own modification time.
func modTime(path string) (time.Time, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return time.Time{}, err
	}
	return info.ModTime(), nil
}
