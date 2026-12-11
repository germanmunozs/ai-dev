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

// quote quotes one argument by the Microsoft C runtime's rules, which the
// MSYS runtime follows: backslashes are literal except before a quote.
func quote(arg string) string {
	var b strings.Builder
	b.WriteByte('"')
	backslashes := 0
	for i := 0; i < len(arg); i++ {
		switch c := arg[i]; c {
		case '\\':
			backslashes++
		case '"':
			b.WriteString(strings.Repeat(`\`, 2*backslashes+1))
			b.WriteByte('"')
			backslashes = 0
		default:
			b.WriteString(strings.Repeat(`\`, backslashes))
			b.WriteByte(c)
			backslashes = 0
		}
	}
	b.WriteString(strings.Repeat(`\`, 2*backslashes))
	b.WriteByte('"')
	return b.String()
}
