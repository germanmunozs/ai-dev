package fswatch

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

// ReadDirectoryChangesW reports the events of a directory's entries, so, as
// on Linux, only directories are observed (Feature 020, research R-15). Each
// directory has its own handle, opened for listing only, sharing every
// mode so it never stops the directory from being renamed or deleted, and
// never following a reparse point. Reads are overlapped and complete on
// one I/O completion port, which one goroutine drains: a goroutine, or a
// thread, per directory would cost a thousand for a thousand features.
// Sync issues each directory's first read before it returns, so no change
// after Sync is missed; CancelIoEx ends a read on Close or when the
// directory is no longer observed, and its handle is closed once the
// cancelled read has completed.
const rdcwFilter = windows.FILE_NOTIFY_CHANGE_FILE_NAME | windows.FILE_NOTIFY_CHANGE_DIR_NAME | windows.FILE_NOTIFY_CHANGE_ATTRIBUTES |
	windows.FILE_NOTIFY_CHANGE_SIZE | windows.FILE_NOTIFY_CHANGE_LAST_WRITE | windows.FILE_NOTIFY_CHANGE_CREATION

// rdcwBuffer holds one read's notifications, about 400 short names; a
// burst that does not fit is an Overflow, which watch answers with a
// resync. Each observed directory has one, and the kernel one of the same
// size, so it is kept small: a project with a thousand features observes
// a thousand directories (SC-005's memory bound).
const rdcwBuffer = 16 << 10

type watchedHandle struct {
	path   string
	handle windows.Handle
	info   os.FileInfo
	ov     windows.Overlapped
	buf    []byte
	stop   bool // no longer observed: its next completion closes it
}

type rdcwWatcher struct {
	events    chan Change
	done      chan struct{}
	ended     chan struct{}
	endEvents sync.Once
	port      windows.Handle

	mu     sync.Mutex
	dirs   map[string]*watchedHandle
	byKey  map[uintptr]*watchedHandle // every open handle, observed or stopping
	next   uintptr
	closed bool
}

// New starts a ReadDirectoryChangesW watcher.
func New() (Watcher, error) {
	port, err := windows.CreateIoCompletionPort(windows.InvalidHandle, 0, 0, 1)
	if err != nil {
		return nil, Unavailable{Reason: "watch_failed", Detail: fmt.Sprintf("no I/O completion port: %v", err)}
	}
	w := &rdcwWatcher{events: make(chan Change, 256), done: make(chan struct{}), ended: make(chan struct{}), port: port,
		dirs: map[string]*watchedHandle{}, byKey: map[uintptr]*watchedHandle{}}
	go w.read()
	return w, nil
}

func (w *rdcwWatcher) Events() <-chan Change { return w.events }

// Sync observes dirs; files are ignored, since a directory's notifications
// name its entries.
func (w *rdcwWatcher) Sync(dirs, _ []string) ([]string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil, errors.New("watcher closed")
	}
	want := map[string]bool{}
	for _, p := range dirs {
		want[p] = true
	}
	for p, d := range w.dirs {
		if !want[p] {
			w.forget(p, d)
		}
	}
	var added []string
	for p := range want {
		info, err := os.Lstat(p)
		if err != nil || !info.IsDir() || info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			if d, ok := w.dirs[p]; ok {
				w.forget(p, d)
			}
			continue // missing, a link, a junction, or not a directory
		}
		if d, ok := w.dirs[p]; ok {
			if os.SameFile(d.info, info) {
				continue
			}
			w.forget(p, d) // replaced: observe the new directory
		}
		h, err := openDirectory(p)
		if errors.Is(err, windows.ERROR_TOO_MANY_OPEN_FILES) || errors.Is(err, windows.ERROR_NO_SYSTEM_RESOURCES) {
			return added, Unavailable{Reason: "open_file_limit", Detail: fmt.Sprintf("the open-handle limit was reached (%v)", err),
				Remedy: "close other programs, or watch a smaller project"}
		}
		if err != nil {
			continue // gone, unreadable or a reparse point: not observed (review F1)
		}
		w.next++
		key := w.next
		d := &watchedHandle{path: p, handle: h, info: info, buf: make([]byte, rdcwBuffer)}
		if _, err = windows.CreateIoCompletionPort(h, w.port, key, 0); err == nil {
			err = d.issue()
		}
		if err != nil {
			windows.CloseHandle(h)
			continue // not observed, as an unreadable directory
		}
		w.dirs[p] = d
		w.byKey[key] = d
		added = append(added, p)
	}
	return added, nil
}

// openDirectory opens p for change notifications, refusing a reparse point.
func openDirectory(p string) (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return windows.InvalidHandle, err
	}
	h, err := windows.CreateFile(name, windows.FILE_LIST_DIRECTORY,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		return windows.InvalidHandle, err
	}
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &info); err != nil ||
		info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 || info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 {
		windows.CloseHandle(h)
		if err == nil {
			err = windows.ERROR_DIRECTORY
		}
		return windows.InvalidHandle, err
	}
	return h, nil
}

// forget stops observing p, under w.mu: a pending read is cancelled, and
// the reader closes the handle when that read completes or, if none is
// pending, instead of issuing the next one.
func (w *rdcwWatcher) forget(p string, d *watchedHandle) {
	d.stop = true
	delete(w.dirs, p)
	_ = windows.CancelIoEx(d.handle, &d.ov)
}

// issue starts one overlapped read of d's changes.
func (d *watchedHandle) issue() error {
	return windows.ReadDirectoryChanges(d.handle, &d.buf[0], uint32(len(d.buf)), false, rdcwFilter, nil, &d.ov, 0)
}

// read drains the completion port until the watcher is closed and every
// handle is: it delivers each directory's notifications and issues its
// next read, reports a directory gone when its read fails, and closes the
// handle of one no longer observed.
func (w *rdcwWatcher) read() {
	defer close(w.ended)
	for {
		var n uint32
		var key uintptr
		var ov *windows.Overlapped
		err := windows.GetQueuedCompletionStatus(w.port, &n, &key, &ov, windows.INFINITE)
		w.mu.Lock()
		if ov == nil { // a wake-up from Close, or the port failed
			finished := w.closed && len(w.byKey) == 0
			w.mu.Unlock()
			if finished || err != nil {
				return
			}
			continue
		}
		d := w.byKey[key]
		if d == nil {
			w.mu.Unlock()
			continue
		}
		if d.stop {
			w.release(key, d)
			finished := w.closed && len(w.byKey) == 0
			w.mu.Unlock()
			if finished {
				return
			}
			continue
		}
		w.mu.Unlock()

		var changes []Change
		switch {
		case errors.Is(err, windows.ERROR_NOTIFY_ENUM_DIR) || (err == nil && n == 0):
			changes = []Change{{Kind: Overflow}}
		case err != nil:
			w.mu.Lock()
			if w.dirs[d.path] == d {
				delete(w.dirs, d.path)
			}
			w.release(key, d)
			w.mu.Unlock()
			w.send(Change{Path: d.path, Kind: Gone})
			continue
		default:
			changes = parseNotifications(d.buf[:n], d.path)
		}
		for _, c := range changes {
			w.send(c)
		}
		w.mu.Lock()
		if d.stop {
			w.release(key, d)
		} else if err := d.issue(); err != nil {
			if w.dirs[d.path] == d {
				delete(w.dirs, d.path)
			}
			w.release(key, d)
			w.mu.Unlock()
			w.send(Change{Path: d.path, Kind: Gone})
			continue
		}
		finished := w.closed && len(w.byKey) == 0
		w.mu.Unlock()
		if finished {
			return
		}
	}
}

// release closes d's handle, under w.mu, once no read of it is pending.
func (w *rdcwWatcher) release(key uintptr, d *watchedHandle) {
	windows.CloseHandle(d.handle)
	delete(w.byKey, key)
}

// send delivers c unless the watcher is closed.
func (w *rdcwWatcher) send(c Change) {
	select {
	case w.events <- c:
	case <-w.done:
	}
}

// parseNotifications turns FILE_NOTIFY_INFORMATION records into changes,
// each naming the entry of dir it is about (review F12).
func parseNotifications(buf []byte, dir string) []Change {
	var changes []Change
	for len(buf) >= 12 {
		next := binary.LittleEndian.Uint32(buf[0:4])
		length := int(binary.LittleEndian.Uint32(buf[8:12]))
		if 12+length > len(buf) || length%2 != 0 {
			break
		}
		units := make([]uint16, length/2)
		for i := range units {
			units[i] = binary.LittleEndian.Uint16(buf[12+2*i:])
		}
		changes = append(changes, Change{Path: filepath.Join(dir, string(utf16.Decode(units))), Kind: Changed})
		if next == 0 || int(next) > len(buf) {
			break
		}
		buf = buf[next:]
	}
	return changes
}

func (w *rdcwWatcher) Close() error {
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()
		return nil
	}
	w.closed = true
	for p, d := range w.dirs {
		w.forget(p, d)
	}
	w.mu.Unlock()
	close(w.done)
	_ = windows.PostQueuedCompletionStatus(w.port, 0, 0, nil)
	<-w.ended
	windows.CloseHandle(w.port)
	w.endEvents.Do(func() { close(w.events) })
	return nil
}
