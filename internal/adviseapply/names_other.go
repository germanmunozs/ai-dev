//go:build !windows

package adviseapply

import "os"

// validNames: the Windows name rules apply on Windows only.
func validNames(string) bool { return true }

// spelledAsGiven: the file systems apply supports elsewhere keep the case
// they are given.
func spelledAsGiven(*os.Root, string) bool { return true }
