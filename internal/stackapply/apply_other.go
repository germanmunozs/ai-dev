//go:build !darwin && !linux && !windows

package stackapply

// Apply is refused with platform_unsupported here (F017-FR-016).
const platformSupported = false

func targetNotEmpty(error) bool { return false }

func renameOnto(string, string) error { return nil }

// validName: the Windows name rules apply on Windows only.
func validName(string) bool { return true }
