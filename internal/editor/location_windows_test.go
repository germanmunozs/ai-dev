package editor

import "os"

// mkfifo is nil: Windows has no FIFO in the file system.
var mkfifo func(string) error

func absoluteSystemFile() string { return os.Getenv("SystemRoot") + `\win.ini` }
