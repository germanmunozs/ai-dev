//go:build (darwin && !ios) || (linux && !android) || windows

package gitmanager

import "path"

// The 008 fixtures build paths in Git's form, which the model requires on
// every platform: forward slashes, and on Windows a drive letter (C:/…).
// On macOS and Linux these are filepath.Join, Dir and Base.

func testPath(elem ...string) string { return path.Join(elem...) }
func testParent(p string) string     { return path.Dir(p) }
func testBase(p string) string       { return path.Base(p) }
