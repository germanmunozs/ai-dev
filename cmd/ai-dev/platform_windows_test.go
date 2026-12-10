package main

import (
	"os"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// ownProcessGroup starts cmd in its own console process group, which can be
// sent CTRL_BREAK without reaching the test.
func ownProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
}

// stopSignal is how Windows asks a console program to stop, whatever the
// POSIX signal: CTRL_BREAK, which Go delivers as os.Interrupt.
func stopSignal(p *os.Process, _ syscall.Signal) error {
	return windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(p.Pid))
}

// onProductionFilesystem reports a local NTFS volume of a fixed disk, the
// only one plan outputs accept on Windows.
func onProductionFilesystem(dir string) bool { return winfs.CheckVolume(dir) == nil }

// processMemoryCounters is PROCESS_MEMORY_COUNTERS.
type processMemoryCounters struct {
	cb                         uint32
	pageFaultCount             uint32
	peakWorkingSetSize         uintptr
	workingSetSize             uintptr
	quotaPeakPagedPoolUsage    uintptr
	quotaPagedPoolUsage        uintptr
	quotaPeakNonPagedPoolUsage uintptr
	quotaNonPagedPoolUsage     uintptr
	pagefileUsage              uintptr
	peakPagefileUsage          uintptr
}

var getProcessMemoryInfo = windows.NewLazySystemDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")

// residentKiB is the process's working set, the memory it holds resident,
// in KiB: what ps reports as RSS elsewhere.
func residentKiB(pid int) (int, error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(h)
	var counters processMemoryCounters
	counters.cb = uint32(unsafe.Sizeof(counters))
	if ok, _, err := getProcessMemoryInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&counters)), uintptr(counters.cb)); ok == 0 {
		return 0, err
	}
	return int(counters.workingSetSize / 1024), nil
}
