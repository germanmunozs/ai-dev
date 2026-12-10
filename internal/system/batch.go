package system

import (
	"bytes"
	"strings"
)

// BatchPolicy decides whether a program found as a .cmd or .bat file may
// run, on Windows (F020-FR-008, research R-10). Windows runs a batch file
// through cmd.exe, whose parsing no quoting can make safe for arbitrary
// text. Elsewhere it has no effect.
type BatchPolicy int

const (
	// BatchNever, the zero value, never lets cmd.exe parse the arguments:
	// an npm launcher (cmd-shim) is bypassed to the node script it starts;
	// any other batch file is refused. For a person's instruction.
	BatchNever BatchPolicy = iota
	// BatchCatalogArgs also allows a batch file when every argument is in
	// a set of characters cmd.exe gives no meaning. For arguments ai-dev
	// wrote from its catalog and validated metadata (stack generators).
	BatchCatalogArgs
)

// UnsafeLauncherError refuses a batch file before anything starts.
type UnsafeLauncherError struct {
	Path   string
	Reason string
}

func (e *UnsafeLauncherError) Error() string {
	return "unsafe_launcher: " + e.Path + " " + e.Reason
}

// InertArgs reports whether every argument is inert to cmd.exe, as
// BatchCatalogArgs requires of a batch program's arguments.
func InertArgs(args []string) bool {
	for _, arg := range args {
		if !inertArg(arg) {
			return false
		}
	}
	return true
}

// inertArg reports whether cmd.exe gives no character of arg a meaning:
// letters, digits and . _ : / \ = @ + - , only.
func inertArg(arg string) bool {
	if arg == "" {
		return false
	}
	for _, r := range arg {
		switch {
		case 'a' <= r && r <= 'z', 'A' <= r && r <= 'Z', '0' <= r && r <= '9':
		case strings.ContainsRune(`._:/\=@+-,`, r):
		default:
			return false
		}
	}
	return true
}

// cmdShim is the launcher npm's cmd-shim (npm 7 and later) writes for a
// package bin that starts with "#!/usr/bin/env node", up to the script.
const cmdShimHead = "@ECHO off\r\n" +
	"GOTO start\r\n" +
	":find_dp0\r\n" +
	"SET dp0=%~dp0\r\n" +
	"EXIT /b\r\n" +
	":start\r\n" +
	"SETLOCAL\r\n" +
	"CALL :find_dp0\r\n" +
	"\r\n" +
	"IF EXIST \"%dp0%\\node.exe\" (\r\n" +
	"  SET \"_prog=%dp0%\\node.exe\"\r\n" +
	") ELSE (\r\n" +
	"  SET \"_prog=node\"\r\n" +
	"  SET PATHEXT=%PATHEXT:;.JS;=;%\r\n" +
	")\r\n" +
	"\r\n" +
	"endLocal & goto #_undefined_# 2>NUL || title %COMSPEC% & \"%_prog%\"  \"%dp0%\\"

const cmdShimTail = "\" %*\r\n"

// parseCmdShim returns the script path, relative to the shim's directory
// and with backslashes, when content is exactly a cmd-shim launcher. The
// path may hold no character cmd.exe or a path could make special.
func parseCmdShim(content []byte) (string, bool) {
	if !bytes.HasPrefix(content, []byte(cmdShimHead)) || !bytes.HasSuffix(content, []byte(cmdShimTail)) ||
		len(content) <= len(cmdShimHead)+len(cmdShimTail) {
		return "", false
	}
	rel := string(content[len(cmdShimHead) : len(content)-len(cmdShimTail)])
	for _, r := range rel {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`"%!^&|<>:*?`, r) {
			return "", false
		}
	}
	return rel, true
}

// CheckLauncher reports, without starting anything, whether the program at
// path would be refused under BatchNever: an *UnsafeLauncherError, or nil.
func CheckLauncher(path string) error {
	_, _, err := resolveProgram(Spec{Name: path})
	return err
}
