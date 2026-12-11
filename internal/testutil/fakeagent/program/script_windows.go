package main

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// prepareScript makes sh's process tree end with this one and passes the
// arguments without a command line: the MSYS runtime reads sh's command
// line by its own rules, under which no quoting keeps a double quote and
// a line break both intact. Each argument goes in $AI_DEV_FAKE_ARG_<i>,
// and sh runs a prelude that rebuilds "$@" from them and executes the
// script; between MSYS processes the arguments pass exactly. The fake
// puts itself in a Job Object that kills its processes when its last
// handle closes, at this process's end; sh and everything it starts
// inherit the job. It returns a function removing the prelude.
func prepareScript(cmd *exec.Cmd) func() {
	if job, err := windows.CreateJobObject(nil, nil); err == nil {
		info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
		info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
		if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
			uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err == nil {
			_ = windows.AssignProcessToJobObject(job, windows.CurrentProcess())
		}
	}
	sh, script, args := cmd.Args[0], cmd.Args[1], cmd.Args[2:]
	prelude, err := os.CreateTemp("", "fakeagent-*.sh")
	if err != nil {
		fail(err)
	}
	_, err = prelude.WriteString(preludeScript)
	if cerr := prelude.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		fail(err)
	}
	cmd.Env = append(cmd.Env, "AI_DEV_FAKE_SCRIPT="+script, "AI_DEV_FAKE_ARGC="+strconv.Itoa(len(args)))
	for i, a := range args {
		cmd.Env = append(cmd.Env, "AI_DEV_FAKE_ARG_"+strconv.Itoa(i)+"="+a)
	}
	cmd.Args = []string{sh, prelude.Name()}
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `"` + sh + `" "` + prelude.Name() + `"`}
	return func() { os.Remove(prelude.Name()) }
}

// preludeScript rebuilds the arguments and runs the script with them in
// the same shell, as "sh <script> <arguments>" would: one sh start per
// call, not two. $0 is the prelude, so the script's name is in
// $AI_DEV_FAKE_SCRIPT.
const preludeScript = `set --
i=0
while [ "$i" -lt "$AI_DEV_FAKE_ARGC" ]; do
	eval "set -- \"\$@\" \"\$AI_DEV_FAKE_ARG_$i\""
	i=$((i + 1))
done
. "$AI_DEV_FAKE_SCRIPT"
`
