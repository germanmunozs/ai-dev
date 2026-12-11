// Package planoutput writes a plan file outside the project under the
// location rules of `ai-dev init plan --output` (F008-FR-182). It was
// extracted unchanged from gitmanager so that Feature 016's `advise plan`
// reuses the same check (016 research R-08, owner decision 2). The 016
// review added a comparison by directory identity, so a destination typed
// in another letter case on a case-insensitive filesystem is refused too.
package planoutput

import (
	"os"
	"path/filepath"
)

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
	// CheckName applies Windows' name rules to the file name, and is
	// required there (Feature 020); elsewhere it is not used. The caller
	// gives it, so this package keeps to the standard library.
	CheckName func(name string) error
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

// insideByIdentity reports whether parent or one of its ancestors is the
// directory area. On a case-insensitive filesystem the resolved parent
// keeps the letter case that was typed, so comparing bytes alone misses
// /x/PROJ inside /x/Proj (016 review M1). An area that cannot be read is
// left to the byte comparison.
func insideByIdentity(parent, area string) bool {
	areaInfo, err := os.Stat(area)
	if err != nil {
		return false
	}
	for dir := parent; ; dir = filepath.Dir(dir) {
		if info, err := os.Stat(dir); err == nil && os.SameFile(info, areaInfo) {
			return true
		}
		if dir == filepath.Dir(dir) {
			return false
		}
	}
}
