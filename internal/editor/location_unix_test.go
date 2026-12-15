//go:build darwin || linux

package editor

import "syscall"

// mkfifo makes a FIFO, which Windows has no file-system form of.
var mkfifo = func(path string) error { return syscall.Mkfifo(path, 0o644) }

func absoluteSystemFile() string { return "/etc/hosts" }
