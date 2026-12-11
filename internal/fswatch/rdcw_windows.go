package fswatch

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

// ReadDirectoryChangesW reports the events of a directory's entries, so, as
// on Linux, only directories are observed (Feature 020, research R-15). Each
// directory has its own handle, opened for listing only, sharing every
// mode so it never stops the directory from being renamed or deleted, and
// never following a reparse point. Reads are overlapped: Sync issues the
// first before it returns, so no change after Sync is missed, and a
// goroutine per directory waits for each read and issues the next;
// CancelIoEx ends a read on Close or when the directory is no longer
// observed.
const rdcwFilter = windows.FILE_NOTIFY_CHANGE_FILE_NAME | windows.FILE_NOTIFY_CHANGE_DIR_NAME | windows.FILE_NOTIFY_CHANGE_ATTRIBUTES |
	windows.FILE_NOTIFY_CHANGE_SIZE | windows.FILE_NOTIFY_CHANGE_LAST_WRITE | windows.FILE_NOTIFY_CHANGE_CREATION

// rdcwBuffer holds one read's notifications, about 400 short names; a
// burst that does not fit is an Overflow, which watch answers with a
// resync. Each observed directory has one, and the kernel one of the same
// size, so it is kept small: a project with a thousand features observes
// a thousand directories (SC-005's memory bound).
const rdcwBuffer = 16 << 10

type watchedHandle struct {
	handle windows.Handle
	info   os.FileInfo
	ov     windows.Overlapped
	buf    []byte
	ended  chan struct{}
	mu     sync.Mutex
	stop   bool // the read was cancelled on purpose: no Gone
	closed bool // the reader closed handle; it must not be cancelled again
}

// cancel ends the reader's read, retrying until the reader has ended: a
// cancellation that falls between two reads finds nothing to cancel.
func (d *watchedHandle) cancel() {
	for {
		d.mu.Lock()
		if !d.closed {
			_ = windows.CancelIoEx(d.handle, nil)
		}
		d.mu.Unlock()
		select {
		case <-d.ended:
			return
		case <-time.After(20 * time.Millisecond):
		}
	}
}

type rdcwWatcher struct {
	events    chan Change
	done      chan struct{}
	endEvents sync.Once
	readers   sync.WaitGroup

	mu     sync.Mutex
	dirs   map[string]*watchedHandle
	closed bool
}

// New starts a ReadDirectoryChangesW watcher.
func New() (Watcher, error) {
	return &rdcwWatcher{events: make(chan Change, 256), done: make(chan struct{}), dirs: map[string]*watchedHandle{}}, nil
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
		d := &watchedHandle{handle: h, info: info, ended: make(chan struct{}), buf: make([]byte, rdcwBuffer)}
		if d.ov.HEvent, err = windows.CreateEvent(nil, 1, 0, nil); err == nil {
			err = d.issue()
		}
		if err != nil {
			if d.ov.HEvent != 0 {
				windows.CloseHandle(d.ov.HEvent)
			}
			windows.CloseHandle(h)
			continue // not observed, as an unreadable directory
		}
		w.dirs[p] = d
		w.readers.Add(1)
		go w.read(p, d)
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

// forget stops observing p: the reader's read is cancelled and the reader
// closes the handle.
func (w *rdcwWatcher) forget(p string, d *watchedHandle) {
	d.mu.Lock()
	d.stop = true
	d.mu.Unlock()
	delete(w.dirs, p)
	go d.cancel()
}

// issue starts one overlapped read of d's changes.
func (d *watchedHandle) issue() error {
	return windows.ReadDirectoryChanges(d.handle, &d.buf[0], uint32(len(d.buf)), false, rdcwFilter, nil, &d.ov, 0)
}

// read delivers p's notifications until its read is cancelled or fails; a
// failure that was not a cancellation means p is gone. Sync issued the
// first read.
func (w *rdcwWatcher) read(p string, d *watchedHandle) {
	defer w.readers.Done()
	defer close(d.ended)
	defer func() {
		d.mu.Lock()
		d.closed = true
		windows.CloseHandle(d.handle)
		windows.CloseHandle(d.ov.HEvent)
		d.mu.Unlock()
	}()
	for {
		var n uint32
		err := windows.GetOverlappedResult(d.handle, &d.ov, &n, true)
		d.mu.Lock()
		stopped := d.stop
		d.mu.Unlock()
		if stopped {
			return
		}
		switch {
		case errors.Is(err, windows.ERROR_NOTIFY_ENUM_DIR) || (err == nil && n == 0):
			if !w.send(Change{Kind: Overflow}) {
				return
			}
		case err != nil:
			w.gone(p, d)
			return
		default:
			for _, c := range parseNotifications(d.buf[:n], p) {
				if !w.send(c) {
					return
				}
			}
		}
		if err := d.issue(); err != nil {
			w.gone(p, d)
			return
		}
	}
}

// gone reports p gone, after its read failed.
func (w *rdcwWatcher) gone(p string, d *watchedHandle) {
	w.mu.Lock()
	if w.dirs[p] == d {
		delete(w.dirs, p)
	}
	w.mu.Unlock()
	w.send(Change{Path: p, Kind: Gone})
}

func (w *rdcwWatcher) send(c Change) bool {
	select {
	case w.events <- c:
		return true
	case <-w.done:
		return false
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
	w.readers.Wait()
	w.endEvents.Do(func() { close(w.events) })
	return nil
}
