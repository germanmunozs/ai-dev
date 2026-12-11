// Package ntfs tells tests which fixture names the platform can store. It
// is imported only from test files (Feature 020, research R-20).
package ntfs

import (
	"runtime"
	"strings"
)

// CanStore reports whether a slash-separated relative path can exist on
// this platform: always outside Windows; on Windows, when no component
// holds a control character or one of < > : " | ? *, which NTFS refuses,
// or a backslash, which Windows reads as a separator.
func CanStore(rel string) bool {
	if runtime.GOOS != "windows" {
		return true
	}
	for _, r := range rel {
		if r < 0x20 || strings.ContainsRune(`<>:"|?*\`, r) {
			return false
		}
	}
	return true
}
