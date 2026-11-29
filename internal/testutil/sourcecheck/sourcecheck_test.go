package sourcecheck

import "testing"

func TestWriteCallCheckSelf(t *testing.T) {
	bad := map[string]string{
		"remove":     `package p; import "os"; func f() { os.Remove("x") }`,
		"aliased":    `package p; import o "os"; func f() { o.WriteFile("x", nil, 0) }`,
		"flock":      `package p; import "syscall"; func f() { syscall.Flock(0, 0) }`,
		"open write": `package p; import "syscall"; func f() { syscall.Open("x", syscall.O_RDWR|syscall.O_CLOEXEC, 0) }`,
		"open lit":   `package p; import "syscall"; func f() { syscall.Open("x", 2, 0) }`,
		"truncate":   `package p; import "os"; func f() { os.Truncate("x", 0) }`,
		"open var":   `package p; import "syscall"; func f() { flags := syscall.O_RDWR; syscall.Open("x", flags, 0) }`,
		"raw call":   `package p; import "syscall"; func f() { syscall.Syscall(0, 0, 0, 0) }`,
		"method":     `package p; import "os"; func f(file *os.File) { file.Truncate(0) }`,
	}
	for name, src := range bad {
		if len(CheckWriteCalls(name+".go", src)) == 0 {
			t.Errorf("accepted %s", name)
		}
	}
	good := `package p; import ("os"; "syscall"); func f() { os.Lstat("x"); syscall.Open("x", syscall.O_EVTONLY|syscall.O_SYMLINK|(syscall.O_CLOEXEC|syscall.O_NONBLOCK), 0) }`
	if findings := CheckWriteCalls("good.go", good); len(findings) != 0 {
		t.Fatalf("good rejected: %v", findings)
	}
}

type recorder struct{ errors int }

func (r *recorder) Helper()      {}
func (r *recorder) Error(...any) { r.errors++ }
func (r *recorder) Fatal(...any) { r.errors++ }

func TestCheckPackageWritesNothingOnItself(t *testing.T) {
	// This package's own source calls no write function.
	var r recorder
	CheckPackageWritesNothing(&r, ".")
	if r.errors != 0 {
		t.Fatalf("%d findings in sourcecheck itself", r.errors)
	}
}
