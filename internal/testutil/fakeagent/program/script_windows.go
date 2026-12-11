package main

import (
	"os/exec"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// prepareScript makes sh's process tree end with this one and passes the
// arguments with every one quoted: Go quotes only an argument with a
// space, tab or quote, and the MSYS runtime splits an unquoted one at a
// line break. The fake puts itself in a Job Object that kills its
// processes when its last handle closes, at this process's end; sh and
// everything it starts inherit the job, so no child escapes it.
func prepareScript(cmd *exec.Cmd) {
	if job, err := windows.CreateJobObject(nil, nil); err == nil {
		info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
		info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
		if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
			uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err == nil {
			_ = windows.AssignProcessToJobObject(job, windows.CurrentProcess())
		}
	}
	quoted := make([]string, len(cmd.Args))
	for i, a := range cmd.Args {
		quoted[i] = quote(a)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: strings.Join(quoted, " ")}
}

// quote quotes one argument for the MSYS runtime, which reads its command
// line itself: inside double quotes a backslash is literal and a double
// quote is written twice (not the Microsoft C runtime's \").
func quote(arg string) string {
	return `"` + strings.ReplaceAll(arg, `"`, `""`) + `"`
}
