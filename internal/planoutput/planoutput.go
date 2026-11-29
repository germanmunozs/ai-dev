// Package planoutput writes a plan file outside the project under the
// location rules of `ai-dev init plan --output` (F008-FR-182). It was
// extracted unchanged from gitmanager so that Feature 016's `advise plan`
// reuses the same check (016 research R-08, owner decision 2). The 016
// review added a comparison by directory identity, so a destination typed
// in another letter case on a case-insensitive filesystem is refused too.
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

// Rejection is a refused write: the reason, a stable code for the case,
// and a sentence describing it.
type Rejection struct {
	Reason string
	Code   string
	Detail string
}

func reject(reason, code, detail string) *Rejection {
	return &Rejection{Reason: reason, Code: code, Detail: detail}
}

func insideArea(path, area string) bool {
	return path == area || (len(path) > len(area) && path[:len(area)] == area && (area == "/" || path[len(area)] == '/'))
}
