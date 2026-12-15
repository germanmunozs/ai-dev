package editor

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

// dialEndpoint opens the named pipe at endpoint as a client that only lets
// the server identify it, never act as it (SECURITY_IDENTIFICATION), and
// accepts it only when the process serving it runs as the current user and
// the pipe is owned by that user, or by Administrators when the current
// process is one of them (elevated processes create objects owned so).
// Another user's pipe, even one created first under Neovim's name, is
// not_owned (F020-FR-015, research R-16). The handle is overlapped, so
// deadlines apply to it.
func dialEndpoint(endpoint string, timeout time.Duration) (stream, error) {
	name, err := windows.UTF16PtrFromString(endpoint)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(timeout)
	for {
		h, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING,
			windows.FILE_FLAG_OVERLAPPED|windows.SECURITY_SQOS_PRESENT|windows.SECURITY_IDENTIFICATION, 0)
		if errors.Is(err, windows.ERROR_PIPE_BUSY) && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		if err != nil {
			return nil, err
		}
		if err := checkPipeOwner(h); err != nil {
			windows.CloseHandle(h)
			return nil, err
		}
		return os.NewFile(uintptr(h), endpoint), nil
	}
}

func checkPipeOwner(h windows.Handle) error {
	notOwned := &EndpointError{Reason: ReasonNotOwned}
	self := windows.GetCurrentProcessToken()
	me, err := self.GetTokenUser()
	if err != nil {
		return err
	}
	var pid uint32
	if err := windows.GetNamedPipeServerProcessId(h, &pid); err != nil {
		return notOwned
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return notOwned
	}
	defer windows.CloseHandle(process)
	var token windows.Token
	if err := windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token); err != nil {
		return notOwned
	}
	defer token.Close()
	server, err := token.GetTokenUser()
	if err != nil || !server.User.Sid.Equals(me.User.Sid) {
		return notOwned
	}
	sd, err := windows.GetSecurityInfo(h, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return notOwned
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil {
		return notOwned
	}
	if owner.Equals(me.User.Sid) {
		return nil
	}
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err == nil && owner.Equals(admins) {
		if member, err := self.IsMember(admins); err == nil && member {
			return nil
		}
	}
	return notOwned
}
