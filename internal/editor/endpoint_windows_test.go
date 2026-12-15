package editor

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// servePipe creates a named pipe owned per sddl ("" for the default) and,
// for each client, answers every request with [1, id, nil, "ok"].
func servePipe(t *testing.T, sddl string) string {
	t.Helper()
	name := fmt.Sprintf(`\\.\pipe\ai-dev-test-%d-%d`, os.Getpid(), time.Now().UnixNano())
	var attrs *windows.SecurityAttributes
	if sddl != "" {
		sd, err := windows.SecurityDescriptorFromString(sddl)
		if err != nil {
			t.Fatal(err)
		}
		attrs = &windows.SecurityAttributes{SecurityDescriptor: sd}
		attrs.Length = uint32(unsafe.Sizeof(*attrs))
	}
	create := func() windows.Handle {
		h, err := windows.CreateNamedPipe(windows.StringToUTF16Ptr(name), windows.PIPE_ACCESS_DUPLEX,
			windows.PIPE_TYPE_BYTE|windows.PIPE_READMODE_BYTE|windows.PIPE_WAIT, windows.PIPE_UNLIMITED_INSTANCES, 4096, 4096, 0, attrs)
		if err != nil {
			t.Fatalf("CreateNamedPipe: %v", err)
		}
		return h
	}
	first := create()
	go func() {
		for h := first; ; h = create() {
			if err := windows.ConnectNamedPipe(h, nil); err != nil && !errors.Is(err, windows.ERROR_PIPE_CONNECTED) {
				windows.CloseHandle(h)
				return
			}
			go func(conn *os.File) {
				defer conn.Close()
				for {
					v, err := decode(conn, maxMessage)
					if err != nil {
						return
					}
					request, _ := v.([]any)
					response, _ := encode([]any{1, request[1], nil, "ok"})
					if _, err := conn.Write(response); err != nil {
						return
					}
				}
			}(os.NewFile(uintptr(h), name))
		}
	}()
	return name
}

// F020-FR-015, research R-16, amendment A5.
func TestCheckEndpointWindows(t *testing.T) {
	pipe := servePipe(t, "")
	if err := CheckEndpoint(pipe); err != nil {
		t.Fatalf("local pipe refused: %v", err)
	}
	for addr, reason := range map[string]string{
		`C:\Users\me\nvim.sock`:       ReasonNotLocalSocket,
		`\\host\pipe\nvim`:            ReasonNotLocalSocket,
		`\\.\pipe\`:                   ReasonNotLocalSocket,
		`/tmp/nvim.sock`:              ReasonNotLocalSocket,
		`127.0.0.1:6666`:              ReasonNotLocalSocket,
		`\\.\pipe\ai-dev-no-such-one`: ReasonNotSocket,
		// Names Windows would normalize to another path (review R1).
		`\\.\pipe\..\UNC\host\pipe\x`: ReasonNotLocalSocket,
		`\\.\pipe\.\nvim`:             ReasonNotLocalSocket,
		`\\.\pipe\a\\b`:               ReasonNotLocalSocket,
		`\\.\pipe\nvim/../x`:          ReasonNotLocalSocket,
		`\\.\pipe\nvim\`:              ReasonNotLocalSocket,
	} {
		var e *EndpointError
		if err := CheckEndpoint(addr); !errors.As(err, &e) || e.Reason != reason {
			t.Errorf("CheckEndpoint(%q) = %v, want %s", addr, err, reason)
		}
	}
}

func TestDialPipeRoundTrip(t *testing.T) {
	pipe := servePipe(t, "")
	client, err := Dial(pipe, time.Now().Add(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	result, err := client.Call("nvim_get_api_info")
	if err != nil || result != "ok" {
		t.Fatalf("Call = %v, %v", result, err)
	}
}

// A pipe owned by another principal is refused, even though this process
// serves it.
func TestDialRefusesAPipeOwnedByAnother(t *testing.T) {
	enableRestore(t)
	pipe := servePipe(t, "O:LSD:(A;;GA;;;WD)") // owner LocalService, anyone may connect
	_, err := Dial(pipe, time.Now().Add(5*time.Second))
	var e *EndpointError
	if !errors.As(err, &e) || e.Reason != ReasonNotOwned {
		t.Fatalf("Dial = %v, want not_owned", err)
	}
}

// enableRestore lets the elevated test process create an object owned by
// another principal.
func enableRestore(t *testing.T) {
	t.Helper()
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &token); err != nil {
		t.Fatal(err)
	}
	defer token.Close()
	var luid windows.LUID
	if err := windows.LookupPrivilegeValue(nil, windows.StringToUTF16Ptr("SeRestorePrivilege"), &luid); err != nil {
		t.Fatal(err)
	}
	privileges := windows.Tokenprivileges{PrivilegeCount: 1}
	privileges.Privileges[0] = windows.LUIDAndAttributes{Luid: luid, Attributes: windows.SE_PRIVILEGE_ENABLED}
	if err := windows.AdjustTokenPrivileges(token, false, &privileges, 0, nil, nil); err != nil || windows.GetLastError() == windows.ERROR_NOT_ALL_ASSIGNED {
		t.Fatalf("enable SeRestorePrivilege: %v (the Windows runners run elevated)", err)
	}
}
