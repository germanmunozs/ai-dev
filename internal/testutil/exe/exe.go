// Package exe names executables the way the platform finds them. It is
// imported only from test files (Feature 020, research R-20).
package exe

import "runtime"

// Name is base with the ".exe" suffix Windows needs to run a file.
func Name(base string) string {
	if runtime.GOOS == "windows" {
		return base + ".exe"
	}
	return base
}
