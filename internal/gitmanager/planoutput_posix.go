//go:build (darwin && !ios) || (linux && !android) || windows

package gitmanager

import (
	"os"

	"github.com/germanmunozs/ai-dev/internal/planoutput"
)

// planOutputWrite writes the plan bytes; tests replace it to inject a
// failure after creation.
var planOutputWrite = func(file *os.File, data []byte) error {
	_, err := file.Write(data)
	return err
}

// WritePlanOutput exports a plan as an explicit external write (T057,
// inspection contract §5). The destination parent is resolved physically
// and must lie outside every prohibited area on a supported production
// filesystem; an existing destination is output_exists and anything unsafe
// or unverifiable is unsafe_output_path, both before anything is created.
// The file is created exclusively with mode 0600, synced, and its parent
// directory synced. A failure after creation is output_failed, and the
// partial file this call created is removed only if it is still the same
// file. It returns the physical path written. The check itself lives in
// planoutput, shared with Feature 016 (016 research R-08).
func WritePlanOutput(req PlanOutputRequest, data []byte) (string, *PlanRejection) {
	written, rejection := planoutput.Write(planoutput.Request{
		Path:        req.Path,
		WorkingDir:  req.WorkingDir,
		Prohibited:  prohibitedAreas(req.Inspection),
		CheckPath:   CheckPathBytes,
		CheckParent: ProductionParentCheck(req.ObserveFilesystem),
		CheckName:   planOutputNameCheck,
		WriteData:   planOutputWrite,
	}, data)
	if rejection != nil {
		return "", reject(Reason(rejection.Reason), "%s", rejection.Detail)
	}
	return written, nil
}
