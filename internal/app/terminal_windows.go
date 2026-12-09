package app

import (
	"io"
	"os"

	"golang.org/x/sys/windows"
)

// isTerminal reports whether reader is a console: reading its console mode
// must succeed. A pipe, a file and NUL are not (F020-FR-011, research R-12).
func isTerminal(reader io.Reader) bool {
	file, ok := reader.(*os.File)
	if !ok {
		return false
	}
	var mode uint32
	return windows.GetConsoleMode(windows.Handle(file.Fd()), &mode) == nil
}
