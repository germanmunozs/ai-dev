//go:build !windows

package update

import "os"

// mkdirState creates the per-person state directory, private to the person.
func mkdirState(dir string) error { return os.MkdirAll(dir, 0o700) }

// checkState accepts an existing state directory; the file modes Save set
// keep it private on POSIX systems.
func checkState(string) error { return nil }

func openCache(path string) (*os.File, error) { return os.Open(path) }

func replaceCache(tmp, target string) error { return os.Rename(tmp, target) }
