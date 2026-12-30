// Package wire is the frame protocol of contracts/boundary.md, "Boundary
// helper protocol", as the measurement harness and its probe use it.
package wire

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"sync"
)

// MaxPayload is the contract's bound on one frame.
const MaxPayload = 1 << 20

// Frame types.
const (
	Seed       = 'S'
	Run        = 'R'
	Stop       = 'K'
	Output     = 'O'
	ErrorOut   = 'E'
	Limit      = 'L'
	Terminated = 'T'
	Export     = 'W'
	Failure    = 'X'
	Ready      = 'A' // the socket probe is listening
)

// RunRequest starts the agent.
type RunRequest struct {
	Argv            []string `json:"argv"`
	Env             []string `json:"env"`
	Dir             string   `json:"dir"`
	DeadlineSeconds int      `json:"deadline_seconds"`
	// LeakDescriptor makes the probe open a root-only file without
	// close-on-exec before it starts the agent: the negative test for
	// inherited descriptors.
	LeakDescriptor bool `json:"leak_descriptor"`
}

// Termination is the T frame, with what only the harness needs at its end.
type Termination struct {
	EndedBy        string `json:"ended_by"`
	ExitCode       int    `json:"exit_code"`
	Signal         int    `json:"signal"`
	Confirmed      bool   `json:"confirmed"`
	RemainingPIDs  []int  `json:"remaining_pids"`
	MemoryPeak     int64  `json:"memory_peak"`
	OOMKills       int64  `json:"oom_kills"`
	PIDsPeak       int64  `json:"pids_peak"`
	PIDsMaxEvents  int64  `json:"pids_max_events"`
	CPUUsec        int64  `json:"cpu_usec"`
	WorkspaceBytes int64  `json:"workspace_bytes"`

	KilledPIDs   int               `json:"killed_pids"`
	LeakedFD     int               `json:"leaked_fd"`
	CgroupErrors map[string]string `json:"cgroup_errors,omitempty"`
	CPUThrottled int64             `json:"cpu_throttled"`
	CPUMax       string            `json:"cpu_max"`
}

// Observation is one line of the agent probe's output.
type Observation struct {
	Name   string `json:"name"`
	Result string `json:"result"`
	Detail string `json:"detail,omitempty"`
}

// Writer writes frames; it is safe for concurrent use.
type Writer struct {
	mu sync.Mutex
	w  io.Writer
}

// NewWriter returns a frame writer over w.
func NewWriter(w io.Writer) *Writer { return &Writer{w: w} }

// Write sends one frame.
func (w *Writer) Write(kind byte, payload []byte) error {
	if len(payload) > MaxPayload {
		return fmt.Errorf("frame of %d bytes", len(payload))
	}
	buf := make([]byte, 5+len(payload))
	buf[0] = kind
	binary.BigEndian.PutUint32(buf[1:], uint32(len(payload)))
	copy(buf[5:], payload)
	w.mu.Lock()
	defer w.mu.Unlock()
	_, err := w.w.Write(buf)
	return err
}

// JSON sends v as one frame.
func (w *Writer) JSON(kind byte, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return w.Write(kind, b)
}

// Stream returns a writer that sends what it receives as frames of kind.
func (w *Writer) Stream(kind byte) io.Writer { return stream{w, kind} }

type stream struct {
	w    *Writer
	kind byte
}

func (s stream) Write(p []byte) (int, error) {
	for n := 0; n < len(p); {
		end := min(n+MaxPayload, len(p))
		if err := s.w.Write(s.kind, p[n:end]); err != nil {
			return n, err
		}
		n = end
	}
	return len(p), nil
}

// Read reads one frame. It returns io.EOF only between frames.
func Read(r io.Reader) (byte, []byte, error) {
	var head [5]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return 0, nil, err
	}
	n := binary.BigEndian.Uint32(head[1:])
	if n > MaxPayload {
		return 0, nil, fmt.Errorf("frame %q of %d bytes", head[0], n)
	}
	p := make([]byte, n)
	if _, err := io.ReadFull(r, p); err != nil {
		return 0, nil, io.ErrUnexpectedEOF
	}
	return head[0], p, nil
}
