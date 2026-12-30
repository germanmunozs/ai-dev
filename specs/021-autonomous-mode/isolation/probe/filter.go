//go:build linux

package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	prSetSeccomp      = 22
	seccompModeFilter = 2
	cloneThree        = 435 // clone3, the same on amd64 and arm64
	foreignABI        = 0x40000000

	retKill  = 0x80000000
	retErrno = 0x00050000
	retAllow = 0x7fff0000
)

// filter adds a seccomp filter to the calling thread, on top of the
// runtime's: no new user namespace and no POSIX message queue. The agent
// inherits it and cannot remove it. clone3 passes its flags in memory, which
// a filter cannot read, so it answers ENOSYS and libraries fall back to
// clone. It needs no_new_privs, and no capability.
func filter() error {
	arch := map[string]uint32{"amd64": 0xc000003e, "arm64": 0xc00000b7}[runtime.GOARCH]
	if arch == 0 {
		return fmt.Errorf("no filter for %s", runtime.GOARCH)
	}
	const (
		load = syscall.BPF_LD | syscall.BPF_W | syscall.BPF_ABS
		jeq  = syscall.BPF_JMP | syscall.BPF_JEQ | syscall.BPF_K
		jge  = syscall.BPF_JMP | syscall.BPF_JGE | syscall.BPF_K
		jset = syscall.BPF_JMP | syscall.BPF_JSET | syscall.BPF_K
		ret  = syscall.BPF_RET | syscall.BPF_K
	)
	// Offsets in struct seccomp_data: the number 0, the architecture 4, the
	// low half of the first argument 16.
	code := []syscall.SockFilter{
		{Code: load, K: 4},
		{Code: jeq, Jt: 1, K: arch},
		{Code: ret, K: retKill},
		{Code: load, K: 0},
		{Code: jge, Jf: 1, K: foreignABI}, // x32
		{Code: ret, K: retErrno | uint32(syscall.EPERM)},
		{Code: jeq, Jf: 1, K: cloneThree},
		{Code: ret, K: retErrno | uint32(syscall.ENOSYS)},
		{Code: jeq, Jf: 1, K: syscall.SYS_MQ_OPEN},
		{Code: ret, K: retErrno | uint32(syscall.EPERM)},
		{Code: jeq, Jt: 2, K: syscall.SYS_CLONE},
		{Code: jeq, Jt: 1, K: syscall.SYS_UNSHARE},
		{Code: ret, K: retAllow},
		{Code: load, K: 16},
		{Code: jset, Jf: 1, K: syscall.CLONE_NEWUSER},
		{Code: ret, K: retErrno | uint32(syscall.EPERM)},
		{Code: ret, K: retAllow},
	}
	prog := syscall.SockFprog{Len: uint16(len(code)), Filter: &code[0]}
	_, _, e := syscall.RawSyscall(syscall.SYS_PRCTL, prSetSeccomp, seccompModeFilter, uintptr(unsafe.Pointer(&prog)))
	runtime.KeepAlive(code)
	if e != 0 {
		return fmt.Errorf("seccomp: %w", e)
	}
	return nil
}
