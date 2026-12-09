package winfs

import (
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/windows"
)

// reserved are the device names Windows reserves in every directory, with
// or without an extension.
var reserved = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"COM¹": true, "COM²": true, "COM³": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
	"LPT¹": true, "LPT²": true, "LPT³": true,
	"COM0": true, "LPT0": true, "CONIN$": true, "CONOUT$": true,
}

// ValidName accepts one path component that Windows stores and lists with
// exactly the given spelling and that names no device (research R-08).
func ValidName(name string) error {
	invalid := &Error{Code: "invalid_name", Path: name}
	if name == "" || name == "." || name == ".." {
		return invalid
	}
	// Windows stores names in UTF-16; invalid UTF-8 would be stored as
	// U+FFFD, another name than the one given (found by FuzzWindowsName).
	if !utf8.ValidString(name) {
		return invalid
	}
	for _, r := range name {
		if r < 0x20 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return invalid
		}
	}
	if last := name[len(name)-1]; last == '.' || last == ' ' {
		return invalid
	}
	base, _, _ := strings.Cut(name, ".")
	if reserved[strings.ToUpper(strings.TrimRight(base, " "))] {
		return invalid
	}
	return nil
}

// IsReparsePoint reports whether path itself is a reparse point.
func IsReparsePoint(path string) (bool, error) {
	h, err := openNoFollow(path, windows.FILE_READ_ATTRIBUTES)
	if err != nil {
		return false, &os.PathError{Op: "open", Path: path, Err: err}
	}
	defer closeHandle(h)
	return isReparseHandle(h)
}

// SameFile reports whether a and b name the same file, whatever their case,
// short (8.3) spelling or hard link: os.SameFile compares the volume serial
// number and the file index on Windows.
func SameFile(a, b string) (bool, error) {
	ia, err := os.Stat(a)
	if err != nil {
		return false, err
	}
	ib, err := os.Stat(b)
	if err != nil {
		return false, err
	}
	return os.SameFile(ia, ib), nil
}

// HasSpelling reports whether the open file f is reached by rel, a
// slash-separated relative path, with every component spelled exactly as
// stored on disk. NTFS opens Specs/F for specs/f; the final path from the
// handle has the stored spelling (F020-FR-005, T096, review R8).
func HasSpelling(f *os.File, rel string) bool {
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n, err := windows.GetFinalPathNameByHandle(windows.Handle(f.Fd()), &buf[0], uint32(len(buf)), 0)
	if err != nil || n == 0 || int(n) >= len(buf) {
		return false
	}
	stored := strings.Split(windows.UTF16ToString(buf[:n]), `\`)
	wanted := strings.Split(rel, "/")
	if len(wanted) > len(stored) {
		return false
	}
	for i, name := range wanted {
		if stored[len(stored)-len(wanted)+i] != name {
			return false
		}
	}
	return true
}
