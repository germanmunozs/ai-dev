//go:build (darwin && !ios) || (linux && !android) || windows

package gitmanager_test

import "path"

// The integration fixtures build paths in Git's form, as testpath_test.go
// does for the package's own tests.

func testPath(elem ...string) string { return path.Join(elem...) }
func testParent(p string) string     { return path.Dir(p) }
