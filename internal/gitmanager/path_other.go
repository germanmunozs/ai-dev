//go:build !((darwin && !ios) || (linux && !android) || windows)

package gitmanager

import (
	"io/fs"
	"runtime"
)

// ResolveProjectRoot fails closed on platforms without the descriptor and
// identity guarantees inspection relies on.
func ResolveProjectRoot(string, string) (ProjectRoot, error) {
	return ProjectRoot{}, inspectFailure(ReasonPlatformUnsupported, "%s", unsupportedDetail("project inspection requires macOS or Linux"))
}

func locateRepository([]byte) repositoryLocation {
	return repositoryLocation{Kind: RepositoryKindInaccessible, Detail: "platform unsupported"}
}

func readSource(scope string, path []byte, precedence uint64, _ *Budget) sourceRead {
	return failedSource(scope, path, precedence, SourceReadUnsupported)
}

func readTreeSource(scope string, path []byte, precedence uint64, _ *Budget) sourceRead {
	return failedSource(scope, path, precedence, SourceReadUnsupported)
}

func currentOwners() []OwnerIdentity                  { return nil }
func pathExists(string) bool                          { return false }
func physicalPath(string) (string, error)             { return "", errUnsupportedPlatform }
func pathModeHolds(fs.FileMode, string) bool          { return false }
func regularFileHasCR(string) (bool, bool)            { return false, false }
func pathPresence(string) (bool, bool)                { return false, false }
func fileOwner(string) (OwnerIdentity, error)         { return "", errUnsupportedPlatform }
func headBranch(string) []byte                        { return nil }
func sequencerState(string) SequencerState            { return SequencerUnknown }
func lockState(string) LockFileState                  { return LockFileUnobservable }
func linkedWorktrees(string) ([]LinkedWorktree, bool) { return nil, false }
func observePathIdentity(string) (WorktreePathIdentity, bool) {
	return WorktreePathIdentity{}, false
}
func readIndex(string, int) (IndexObservationInput, string) {
	return IndexObservationInput{Presence: IndexUnreadable, LockState: LockFileUnobservable}, "platform unsupported"
}

// unsupportedDetail names v0.9.0 and WSL2 on Windows (F020-FR-020).
func unsupportedDetail(elsewhere string) string {
	if runtime.GOOS == "windows" {
		return WindowsDeferral
	}
	return elsewhere
}

var errUnsupportedPlatform = inspectFailure(ReasonPlatformUnsupported, "platform unsupported")

// WritePlanOutput fails closed on unsupported platforms.
func WritePlanOutput(PlanOutputRequest, []byte) (string, *PlanRejection) {
	return "", reject(ReasonPlatformUnsupported, "%s", unsupportedDetail("plan output requires macOS or Linux"))
}

func readLiteralFile([]byte, string, int64) (FileContent, error) {
	return FileContent{}, errUnsupportedPlatform
}
func referenceLocks(string, string) ([]string, bool) { return nil, false }
