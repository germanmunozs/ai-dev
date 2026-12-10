package editor

import (
	"errors"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const pipePrefix = `\\.\pipe\`

var waitNamedPipe = windows.NewLazySystemDLL("kernel32.dll").NewProc("WaitNamedPipeW")

// CheckEndpoint accepts addr only when it names a local named pipe that
// exists (F020-FR-015, research R-16): a path, a remote pipe or anything
// else is not_local_socket, a missing pipe not_socket. It does not open the
// pipe, which would take one of Neovim's instances; Dial checks the pipe's
// server and owner when it opens it.
func CheckEndpoint(addr string) error {
	if len(addr) <= len(pipePrefix) || !strings.EqualFold(addr[:len(pipePrefix)], pipePrefix) {
		return &EndpointError{Reason: ReasonNotLocalSocket}
	}
	name, err := windows.UTF16PtrFromString(addr)
	if err != nil {
		return &EndpointError{Reason: ReasonNotLocalSocket}
	}
	// A 1 ms wait: success or a timeout both mean the pipe exists.
	if ok, _, err := waitNamedPipe.Call(uintptr(unsafe.Pointer(name)), 1); ok == 0 &&
		(errors.Is(err, windows.ERROR_FILE_NOT_FOUND) || errors.Is(err, windows.ERROR_PATH_NOT_FOUND) || errors.Is(err, windows.ERROR_BAD_PATHNAME)) {
		return &EndpointError{Reason: ReasonNotSocket}
	}
	return nil
}
