package system

import (
	"fmt"
	"os/exec"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// processStopGracePeriod is shorter than on Unix: Windows ends a process
// about five seconds after its console is closed, and the tree must be
// stopped before that (research R-11).
const processStopGracePeriod = 2 * time.Second

// prepare starts every process suspended, so afterStart can put it in a
// Job Object before it runs any instruction, and with ProcessGroup in a new
// console process group, which can be sent CTRL_BREAK (F020-FR-009). A
// process without ProcessGroup stays in ai-dev's console group, so the
// person's Ctrl-C reaches an interactive agent directly.
func prepare(cmd *exec.Cmd, group bool) bool {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.CreationFlags |= windows.CREATE_SUSPENDED
	if group {
		cmd.SysProcAttr.CreationFlags |= windows.CREATE_NEW_PROCESS_GROUP
	}
	return group
}

// afterStart puts the suspended process in a Job Object, then resumes it.
// Children inherit the job, so the whole tree belongs to it. With
// ProcessGroup the job kills every process in it when its last handle is
// closed, so nothing outlives the launch; without it, the tree is ended only
// on cancellation, and a process the child leaves running when it exits on
// its own keeps running, as on POSIX (review Q1).
func afterStart(h *osHandle) error {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return fmt.Errorf("create job object: %w", err)
	}
	if h.group {
		info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
		info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
		if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
			uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
			windows.CloseHandle(job)
			return fmt.Errorf("configure job object: %w", err)
		}
	}
	pid := uint32(h.cmd.Process.Pid)
	process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, pid)
	if err != nil {
		windows.CloseHandle(job)
		return fmt.Errorf("open process: %w", err)
	}
	defer windows.CloseHandle(process)
	if err := windows.AssignProcessToJobObject(job, process); err != nil {
		windows.CloseHandle(job)
		return fmt.Errorf("assign process to job object: %w", err)
	}
	h.job = uintptr(job)
	if err := resumeThreads(pid); err != nil {
		h.canceled.Store(true) // end the suspended process with its job
		release(h)
		return err
	}
	return nil
}

// resumeThreads resumes the threads of a process started suspended; Go
// does not keep the primary thread's handle.
func resumeThreads(pid uint32) error {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPTHREAD, 0)
	if err != nil {
		return fmt.Errorf("thread snapshot: %w", err)
	}
	defer windows.CloseHandle(snapshot)
	entry := windows.ThreadEntry32{Size: uint32(unsafe.Sizeof(windows.ThreadEntry32{}))}
	resumed := 0
	for err = windows.Thread32First(snapshot, &entry); err == nil; err = windows.Thread32Next(snapshot, &entry) {
		if entry.OwnerProcessID != pid {
			continue
		}
		thread, err := windows.OpenThread(windows.THREAD_SUSPEND_RESUME, false, entry.ThreadID)
		if err != nil {
			return fmt.Errorf("open thread: %w", err)
		}
		_, err = windows.ResumeThread(thread)
		windows.CloseHandle(thread)
		if err != nil {
			return fmt.Errorf("resume thread: %w", err)
		}
		resumed++
	}
	if resumed == 0 {
		return fmt.Errorf("no thread of process %d to resume", pid)
	}
	return nil
}

// interrupt sends CTRL_BREAK to the process group of a ProcessGroup
// launch. A process in ai-dev's own group already received the person's
// Ctrl-C from the console. Either way, the grace period and the job end the
// tree, so a failure to send is not an error.
func interrupt(h *osHandle) error {
	if h.group {
		_ = windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(h.cmd.Process.Pid))
	}
	return nil
}

// release ends whatever is left in the job of a ProcessGroup or cancelled
// launch, and closes the job. TerminateJobObject does not wait for the
// processes to end, and one that has not still holds its working
// directory and open files: release waits, up to releaseWait, until the
// job has none, so a caller removing the directory the tree ran in after
// Wait finds it free (new apply's staging, Feature 020).
func release(h *osHandle) {
	if h.job == 0 {
		return
	}
	job := windows.Handle(h.job)
	h.job = 0
	if h.group || h.canceled.Load() {
		_ = windows.TerminateJobObject(job, 1)
		for deadline := time.Now().Add(releaseWait); activeProcesses(job) > 0 && time.Now().Before(deadline); {
			time.Sleep(10 * time.Millisecond)
		}
	}
	windows.CloseHandle(job)
}

const releaseWait = 5 * time.Second

// jobAccounting is JOBOBJECT_BASIC_ACCOUNTING_INFORMATION, which x/sys
// does not define.
type jobAccounting struct {
	TotalUserTime             int64
	TotalKernelTime           int64
	ThisPeriodTotalUserTime   int64
	ThisPeriodTotalKernelTime int64
	TotalPageFaultCount       uint32
	TotalProcesses            uint32
	ActiveProcesses           uint32
	TotalTerminatedProcesses  uint32
}

// activeProcesses is the number of processes still in the job; 0 when it
// cannot be read.
func activeProcesses(job windows.Handle) uint32 {
	var info jobAccounting
	if err := windows.QueryInformationJobObject(job, windows.JobObjectBasicAccountingInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)), nil); err != nil {
		return 0
	}
	return info.ActiveProcesses
}
