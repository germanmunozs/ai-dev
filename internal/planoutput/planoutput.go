// Package planoutput writes a plan file outside the project under the
// location rules of `ai-dev init plan --output` (F008-FR-182). It was
// extracted unchanged from gitmanager so that Feature 016's `advise plan`
// reuses the same check (016 research R-08, owner decision 2).
package planoutput

import "os"

// The reasons a write is refused.
const (
	ReasonOutputExists        = "output_exists"
	ReasonUnsafeOutputPath    = "unsafe_output_path"
	ReasonOutputFailed        = "output_failed"
	ReasonPlatformUnsupported = "platform_unsupported"
)

// Request names where a plan is written and what it must avoid.
type Request struct {
	Path       string
	WorkingDir string
	// Prohibited are the physical areas the destination may not be in.
	Prohibited []string
	// CheckPath bounds the final physical path; CheckParent checks the
	// destination directory's filesystem. Both are required, and an error
	// from either is unsafe_output_path.
	CheckPath   func(path []byte) error
	CheckParent func(parent string) error
	// WriteData writes the bytes; nil writes them with one Write. Tests
	// replace it to inject a failure after creation.
	WriteData func(file *os.File, data []byte) error
}

// Rejection is a refused write.
type Rejection struct {
	Reason string
	Detail string
}

func reject(reason, detail string) *Rejection { return &Rejection{Reason: reason, Detail: detail} }

func insideArea(path, area string) bool {
	return path == area || (len(path) > len(area) && path[:len(area)] == area && (area == "/" || path[len(area)] == '/'))
}
