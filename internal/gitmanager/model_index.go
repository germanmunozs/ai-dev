package gitmanager

type IndexPresence string

const (
	IndexAbsent     IndexPresence = "absent"
	IndexPresent    IndexPresence = "present"
	IndexUnreadable IndexPresence = "unreadable"
)

func (v IndexPresence) Valid() bool {
	return v == IndexAbsent || v == IndexPresent || v == IndexUnreadable
}

// LockFileState reports a Git lock file such as index.lock or config.lock.
type LockFileState string

const (
	LockFileAbsent       LockFileState = "absent"
	LockFilePresent      LockFileState = "present"
	LockFileUnobservable LockFileState = "unobservable"
)

func (v LockFileState) Valid() bool {
	return v == LockFileAbsent || v == LockFilePresent || v == LockFileUnobservable
}

type IndexChangeKind string

const (
	IndexChangeStaged      IndexChangeKind = "staged"
	IndexChangeConflicted  IndexChangeKind = "conflicted"
	IndexChangeTypeChanged IndexChangeKind = "type_changed"
	IndexChangeModeChanged IndexChangeKind = "mode_changed"
)

func (v IndexChangeKind) Valid() bool {
	return v == IndexChangeStaged || v == IndexChangeConflicted || v == IndexChangeTypeChanged || v == IndexChangeModeChanged
}

type IndexChange struct {
	Path ObservedPath
	Kind IndexChangeKind
}

func (v IndexChange) Validate() error {
	if !v.Kind.Valid() {
		return invalid("index change kind")
	}
	return v.Path.Validate()
}

// IndexObservation describes the normal index without trusting Git to have
// refreshed it.
type IndexObservation struct {
	Presence          IndexPresence
	Version           uint32
	EntryCountDecimal string
	ContentDigest     ContentDigest
	LockState         LockFileState
	extensions        []string
	changes           []IndexChange
}

type IndexObservationInput struct {
	Presence          IndexPresence
	Version           uint32
	EntryCountDecimal string
	ContentDigest     ContentDigest
	LockState         LockFileState
	Extensions        []string
	Changes           []IndexChange
}

func NewIndexObservation(in IndexObservationInput) (IndexObservation, error) {
	v := IndexObservation{
		Presence:          in.Presence,
		Version:           in.Version,
		EntryCountDecimal: in.EntryCountDecimal,
		ContentDigest:     in.ContentDigest,
		LockState:         in.LockState,
		extensions:        cloneSlice(in.Extensions),
		changes:           cloneSlice(in.Changes),
	}
	return v, v.Validate()
}

func (v IndexObservation) Validate() error {
	if !v.Presence.Valid() || !v.LockState.Valid() {
		return invalid("index observation")
	}
	if v.Presence != IndexPresent {
		if v.Version != 0 || v.EntryCountDecimal != "" || v.ContentDigest != "" || len(v.extensions) != 0 || len(v.changes) != 0 {
			return invalid(string(v.Presence) + " index observation")
		}
		return nil
	}
	if v.Version < 2 || v.Version > 4 {
		return invalid("index version")
	}
	if err := firstError(ValidateDecimalIdentity(v.EntryCountDecimal), v.ContentDigest.Validate(), validateEach(v.changes)); err != nil {
		return err
	}
	for _, signature := range v.extensions {
		if len(signature) != 4 {
			return invalid("index extension signature")
		}
	}
	if v.Empty() && len(v.changes) != 0 {
		return invalid("changes in an empty index")
	}
	for i := 1; i < len(v.changes); i++ {
		if !pathKindLess(v.changes[i-1].Path, string(v.changes[i-1].Kind), v.changes[i].Path, string(v.changes[i].Kind)) {
			return invalid("index change order")
		}
	}
	return nil
}

// Empty reports whether the index holds no entries; an absent index is empty.
func (v IndexObservation) Empty() bool {
	return v.Presence == IndexAbsent || (v.Presence == IndexPresent && v.EntryCountDecimal == "0")
}

func (v IndexObservation) Extensions() []string   { return cloneSlice(v.extensions) }
func (v IndexObservation) Changes() []IndexChange { return cloneSlice(v.changes) }

type WorktreeChangeKind string

const (
	WorktreeChangeUnstaged    WorktreeChangeKind = "unstaged"
	WorktreeChangeUntracked   WorktreeChangeKind = "untracked"
	WorktreeChangeIgnored     WorktreeChangeKind = "ignored"
	WorktreeChangeTypeChanged WorktreeChangeKind = "type_changed"
	WorktreeChangeModeChanged WorktreeChangeKind = "mode_changed"
)

func (v WorktreeChangeKind) Valid() bool {
	switch v {
	case WorktreeChangeUnstaged, WorktreeChangeUntracked, WorktreeChangeIgnored,
		WorktreeChangeTypeChanged, WorktreeChangeModeChanged:
		return true
	default:
		return false
	}
}

type WorktreeChange struct {
	Path ObservedPath
	Kind WorktreeChangeKind
}

func (v WorktreeChange) Validate() error {
	if !v.Kind.Valid() {
		return invalid("worktree change kind")
	}
	return v.Path.Validate()
}

// WorktreePathIdentity freezes one path whose identity a plan relies on or
// must preserve. Regular files also carry their content digest.
type WorktreePathIdentity struct {
	Path          ObservedPath
	Identity      FileIdentity
	ContentDigest ContentDigest
}

func (v WorktreePathIdentity) Validate() error {
	if err := firstError(v.Path.Validate(), v.Identity.Validate()); err != nil {
		return err
	}
	if v.Identity.Mode.IsRegular() != (v.ContentDigest != "") {
		return invalid("worktree path content digest")
	}
	if v.ContentDigest != "" {
		return v.ContentDigest.Validate()
	}
	return nil
}
