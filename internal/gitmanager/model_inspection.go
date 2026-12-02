package gitmanager

import (
	"bytes"
	"time"
)

// Incompatibility is one fail-closed finding that prevents safe planning.
type Incompatibility struct {
	Reason  Reason
	Subject string
}

func (v Incompatibility) Validate() error {
	if !v.Reason.Valid() {
		return invalid("incompatibility reason")
	}
	if v.Subject != "" {
		return validateOpaque("incompatibility subject", v.Subject)
	}
	return nil
}

// RepositoryObservation is everything an inspection observes about the
// project that a precondition snapshot freezes. Remotes, the toolchain, and
// inspection metadata are deliberately outside it.
type RepositoryObservation struct {
	RepositoryKind                         RepositoryKind
	GitDir                                 ObservedPath
	CommonDir                              ObservedPath
	ObjectFormat                           ObjectFormat
	RefFormat                              RefFormat
	SequencerState                         SequencerState
	Head                                   HeadObservation
	RefsObservationState                   ObservationState
	Index                                  IndexObservation
	ConfigLockState                        LockFileState
	WorktreeObservationState               ObservationState
	ConfigurationObservationState          ObservationState
	ProjectConfig                          ProjectConfigObservation
	GitFlowEvidence                        GitFlowEvidence
	AttributeSourcesObservationState       ObservationState
	IgnoreSourcesObservationState          ObservationState
	IgnoreEvaluationsObservationState      ObservationState
	ConversionSettings                     ConversionSettings
	LinkedWorktreesObservationState        ObservationState
	SubmodulesObservationState             ObservationState
	FilesystemCapabilitiesObservationState ObservationState
	refs                                   []RefObservation
	worktreeChanges                        []WorktreeChange
	worktreePathIdentities                 []WorktreePathIdentity
	effectiveConfiguration                 []ConfigEntry
	attributeSources                       []AttributeSource
	ignoreSources                          []IgnoreSource
	ignoreEvaluations                      []IgnoreEvaluation
	linkedWorktrees                        []LinkedWorktree
	submodules                             []Submodule
	filesystemCapabilities                 []FilesystemCapabilityProfile
}

type RepositoryObservationInput struct {
	RepositoryKind                         RepositoryKind
	GitDir                                 ObservedPath
	CommonDir                              ObservedPath
	ObjectFormat                           ObjectFormat
	RefFormat                              RefFormat
	SequencerState                         SequencerState
	Head                                   HeadObservation
	RefsObservationState                   ObservationState
	Refs                                   []RefObservation
	Index                                  IndexObservation
	ConfigLockState                        LockFileState
	WorktreeObservationState               ObservationState
	WorktreeChanges                        []WorktreeChange
	WorktreePathIdentities                 []WorktreePathIdentity
	ConfigurationObservationState          ObservationState
	EffectiveConfiguration                 []ConfigEntry
	ProjectConfig                          ProjectConfigObservation
	GitFlowEvidence                        GitFlowEvidence
	AttributeSourcesObservationState       ObservationState
	AttributeSources                       []AttributeSource
	IgnoreSourcesObservationState          ObservationState
	IgnoreSources                          []IgnoreSource
	IgnoreEvaluationsObservationState      ObservationState
	IgnoreEvaluations                      []IgnoreEvaluation
	ConversionSettings                     ConversionSettings
	LinkedWorktreesObservationState        ObservationState
	LinkedWorktrees                        []LinkedWorktree
	SubmodulesObservationState             ObservationState
	Submodules                             []Submodule
	FilesystemCapabilitiesObservationState ObservationState
	FilesystemCapabilities                 []FilesystemCapabilityProfile
}

func NewRepositoryObservation(in RepositoryObservationInput) (RepositoryObservation, error) {
	v := RepositoryObservation{
		RepositoryKind:                         in.RepositoryKind,
		GitDir:                                 in.GitDir,
		CommonDir:                              in.CommonDir,
		ObjectFormat:                           in.ObjectFormat,
		RefFormat:                              in.RefFormat,
		SequencerState:                         in.SequencerState,
		Head:                                   in.Head,
		RefsObservationState:                   in.RefsObservationState,
		Index:                                  in.Index,
		ConfigLockState:                        in.ConfigLockState,
		WorktreeObservationState:               in.WorktreeObservationState,
		ConfigurationObservationState:          in.ConfigurationObservationState,
		ProjectConfig:                          in.ProjectConfig,
		GitFlowEvidence:                        in.GitFlowEvidence,
		AttributeSourcesObservationState:       in.AttributeSourcesObservationState,
		IgnoreSourcesObservationState:          in.IgnoreSourcesObservationState,
		IgnoreEvaluationsObservationState:      in.IgnoreEvaluationsObservationState,
		ConversionSettings:                     in.ConversionSettings,
		LinkedWorktreesObservationState:        in.LinkedWorktreesObservationState,
		SubmodulesObservationState:             in.SubmodulesObservationState,
		FilesystemCapabilitiesObservationState: in.FilesystemCapabilitiesObservationState,
		refs:                                   cloneSlice(in.Refs),
		worktreeChanges:                        cloneSlice(in.WorktreeChanges),
		worktreePathIdentities:                 cloneSlice(in.WorktreePathIdentities),
		effectiveConfiguration:                 cloneSlice(in.EffectiveConfiguration),
		attributeSources:                       cloneSlice(in.AttributeSources),
		ignoreSources:                          cloneSlice(in.IgnoreSources),
		ignoreEvaluations:                      cloneSlice(in.IgnoreEvaluations),
		linkedWorktrees:                        cloneSlice(in.LinkedWorktrees),
		submodules:                             cloneSlice(in.Submodules),
		filesystemCapabilities:                 cloneSlice(in.FilesystemCapabilities),
	}
	return v, v.Validate()
}

func (v RepositoryObservation) Validate() error {
	if !v.RepositoryKind.Valid() || !v.SequencerState.Valid() || !v.ConfigLockState.Valid() {
		return invalid("repository observation")
	}
	if (v.ObjectFormat != "" && !v.ObjectFormat.Valid()) || (v.RefFormat != "" && !v.RefFormat.Valid()) {
		return invalid("repository formats")
	}
	if err := firstError(validateOptionalPath(v.GitDir), validateOptionalPath(v.CommonDir), v.Head.Validate()); err != nil {
		return err
	}
	located := !v.GitDir.IsZero() && !v.CommonDir.IsZero() && v.ObjectFormat != "" && v.RefFormat != ""
	unlocated := v.GitDir.IsZero() && v.CommonDir.IsZero() && v.ObjectFormat == "" && v.RefFormat == ""
	switch v.RepositoryKind {
	case RepositoryKindAbsent:
		if !unlocated || v.SequencerState != SequencerNone || v.Head != (HeadObservation{State: HeadStateUnborn}) ||
			v.RefsObservationState != ObservationNotApplicable || v.Index.Presence != IndexAbsent ||
			v.ConfigLockState != LockFileAbsent {
			return invalid("absent repository observation")
		}
	case RepositoryKindNormal:
		if !located {
			return invalid("normal repository observation")
		}
	}
	if err := firstError(
		validateObservedGroup("refs", v.RefsObservationState, len(v.refs)),
		validateObservedGroup("worktree changes", v.WorktreeObservationState, len(v.worktreeChanges)),
		validateObservedGroup("effective configuration", v.ConfigurationObservationState, len(v.effectiveConfiguration)),
		validateObservedGroup("attribute sources", v.AttributeSourcesObservationState, len(v.attributeSources)),
		validateObservedGroup("ignore sources", v.IgnoreSourcesObservationState, len(v.ignoreSources)),
		validateObservedGroup("ignore evaluations", v.IgnoreEvaluationsObservationState, len(v.ignoreEvaluations)),
		validateObservedGroup("linked worktrees", v.LinkedWorktreesObservationState, len(v.linkedWorktrees)),
		validateObservedGroup("submodules", v.SubmodulesObservationState, len(v.submodules)),
		validateObservedGroup("filesystem capabilities", v.FilesystemCapabilitiesObservationState, len(v.filesystemCapabilities)),
		v.Index.Validate(),
		v.ProjectConfig.Validate(),
		v.GitFlowEvidence.Validate(),
		v.ConversionSettings.Validate(),
		validateEach(v.refs),
		validateEach(v.worktreeChanges),
		validateEach(v.worktreePathIdentities),
		validateEach(v.effectiveConfiguration),
		validateEach(v.attributeSources),
		validateEach(v.ignoreSources),
		validateEach(v.ignoreEvaluations),
		validateEach(v.linkedWorktrees),
		validateEach(v.submodules),
		validateEach(v.filesystemCapabilities),
	); err != nil {
		return err
	}
	if v.ObjectFormat != "" {
		for _, ref := range v.refs {
			if ref.TargetOID.ValidateFor(v.ObjectFormat) != nil || (ref.PeeledOID != "" && ref.PeeledOID.ValidateFor(v.ObjectFormat) != nil) {
				return invalid("ref object format")
			}
		}
	}
	for i := 1; i < len(v.refs); i++ {
		if bytes.Compare(v.refs[i-1].Name.Bytes(), v.refs[i].Name.Bytes()) >= 0 {
			return invalid("ref order")
		}
	}
	for i := 1; i < len(v.worktreeChanges); i++ {
		a, b := v.worktreeChanges[i-1], v.worktreeChanges[i]
		if !pathKindLess(a.Path, string(a.Kind), b.Path, string(b.Kind)) {
			return invalid("worktree change order")
		}
	}
	identities := make(map[string]bool, len(v.worktreePathIdentities))
	for i, identity := range v.worktreePathIdentities {
		if i > 0 && bytes.Compare(v.worktreePathIdentities[i-1].Path.Bytes(), identity.Path.Bytes()) >= 0 {
			return invalid("worktree path identity order")
		}
		identities[identity.Path.ReversiblePathBytesBase64URL] = true
	}
	// Every changed path is frozen so its preservation can be verified.
	for _, change := range v.worktreeChanges {
		if !identities[change.Path.ReversiblePathBytesBase64URL] {
			return invalid("worktree change without path identity")
		}
	}
	for i, entry := range v.effectiveConfiguration {
		if entry.Ordinal != uint64(i) {
			return invalid("configuration order")
		}
	}
	// An evaluation may cite only sources this observation actually holds.
	sources := make(map[ContentDigest]bool, len(v.ignoreSources))
	for _, source := range v.ignoreSources {
		sources[source.Identity.ContentDigest] = true
	}
	for _, evaluation := range v.ignoreEvaluations {
		for _, digest := range evaluation.orderedSourceDigests {
			if !sources[digest] {
				return invalid("ignore evaluation source")
			}
		}
	}
	roles := make(map[FilesystemRole]bool, len(v.filesystemCapabilities))
	for _, profile := range v.filesystemCapabilities {
		if roles[profile.Role] {
			return invalid("duplicate filesystem profile role")
		}
		roles[profile.Role] = true
	}
	return nil
}

// unreliableGroups names every member that planning cannot rely on.
func (v RepositoryObservation) unreliableGroups() []string {
	var names []string
	for _, group := range []struct {
		name  string
		state ObservationState
	}{
		{"refs", v.RefsObservationState}, {"worktree", v.WorktreeObservationState},
		{"configuration", v.ConfigurationObservationState}, {"git_flow_evidence", v.GitFlowEvidence.ObservationState},
		{"attribute_sources", v.AttributeSourcesObservationState}, {"ignore_sources", v.IgnoreSourcesObservationState},
		{"ignore_evaluations", v.IgnoreEvaluationsObservationState}, {"conversion_settings", v.ConversionSettings.ObservationState},
		{"linked_worktrees", v.LinkedWorktreesObservationState}, {"submodules", v.SubmodulesObservationState},
		{"filesystem_capabilities", v.FilesystemCapabilitiesObservationState},
	} {
		if group.state.unreliable() {
			names = append(names, group.name)
		}
	}
	if v.Index.Presence == IndexUnreadable || v.Index.LockState == LockFileUnobservable {
		names = append(names, "index")
	}
	if v.ConfigLockState == LockFileUnobservable {
		names = append(names, "config_lock")
	}
	if v.ProjectConfig.State == ProjectConfigUnreadable {
		names = append(names, "project_config")
	}
	return names
}

func (v RepositoryObservation) Refs() []RefObservation { return cloneSlice(v.refs) }
func (v RepositoryObservation) WorktreeChanges() []WorktreeChange {
	return cloneSlice(v.worktreeChanges)
}
func (v RepositoryObservation) WorktreePathIdentities() []WorktreePathIdentity {
	return cloneSlice(v.worktreePathIdentities)
}
func (v RepositoryObservation) EffectiveConfiguration() []ConfigEntry {
	return cloneSlice(v.effectiveConfiguration)
}
func (v RepositoryObservation) AttributeSources() []AttributeSource {
	return cloneSlice(v.attributeSources)
}
func (v RepositoryObservation) IgnoreSources() []IgnoreSource { return cloneSlice(v.ignoreSources) }
func (v RepositoryObservation) IgnoreEvaluations() []IgnoreEvaluation {
	return cloneSlice(v.ignoreEvaluations)
}
func (v RepositoryObservation) LinkedWorktrees() []LinkedWorktree {
	return cloneSlice(v.linkedWorktrees)
}
func (v RepositoryObservation) Submodules() []Submodule { return cloneSlice(v.submodules) }
func (v RepositoryObservation) FilesystemCapabilities() []FilesystemCapabilityProfile {
	return cloneSlice(v.filesystemCapabilities)
}

// GitInspection is one complete read-only observation. It never grants
// mutation authority.
type GitInspection struct {
	SchemaVersion           string
	InspectionID            InspectionID
	InspectedAt             time.Time
	ProjectIdentity         PhysicalProjectIdentity
	Observation             RepositoryObservation
	RemotesObservationState ObservationState
	ToolIdentity            GitToolIdentity
	remotes                 []RemoteRedacted
	warnings                []string
	incompatibilities       []Incompatibility
}

type GitInspectionInput struct {
	SchemaVersion           string
	InspectionID            InspectionID
	InspectedAt             time.Time
	ProjectIdentity         PhysicalProjectIdentity
	Observation             RepositoryObservation
	RemotesObservationState ObservationState
	RemotesRedacted         []RemoteRedacted
	ToolIdentity            GitToolIdentity
	Warnings                []string
	Incompatibilities       []Incompatibility
}

func NewGitInspection(in GitInspectionInput) (GitInspection, error) {
	v := GitInspection{
		SchemaVersion:           in.SchemaVersion,
		InspectionID:            in.InspectionID,
		InspectedAt:             in.InspectedAt,
		ProjectIdentity:         in.ProjectIdentity,
		Observation:             in.Observation,
		RemotesObservationState: in.RemotesObservationState,
		ToolIdentity:            in.ToolIdentity,
		remotes:                 cloneSlice(in.RemotesRedacted),
		warnings:                cloneSlice(in.Warnings),
		incompatibilities:       cloneSlice(in.Incompatibilities),
	}
	return v, v.Validate()
}

func (v GitInspection) Validate() error {
	if v.SchemaVersion == "" || v.InspectedAt.IsZero() {
		return invalid("Git inspection")
	}
	if err := firstError(
		v.InspectionID.Validate(),
		v.ProjectIdentity.Validate(),
		v.ToolIdentity.Validate(),
		v.Observation.Validate(),
		validateObservedGroup("remotes", v.RemotesObservationState, len(v.remotes)),
		validateEach(v.remotes),
		validateLabels("inspection warning", v.warnings),
		validateEach(v.incompatibilities),
	); err != nil {
		return err
	}
	names := make(map[string]bool, len(v.remotes))
	for _, remote := range v.remotes {
		if names[remote.Name] {
			return invalid("duplicate remote")
		}
		names[remote.Name] = true
	}
	// Missing filesystem profiles are explicit incompatibilities, and any
	// unreliable group must be explained rather than read as empty success.
	if v.Observation.FilesystemCapabilitiesObservationState != ObservationObserved && len(v.incompatibilities) == 0 {
		return invalid("unexplained missing filesystem capabilities")
	}
	unreliable := len(v.Observation.unreliableGroups()) > 0 || v.RemotesObservationState.unreliable()
	if unreliable && len(v.warnings)+len(v.incompatibilities) == 0 {
		return invalid("unexplained unreliable observation")
	}
	return nil
}

func (v GitInspection) RemotesRedacted() []RemoteRedacted { return cloneSlice(v.remotes) }
func (v GitInspection) Warnings() []string                { return cloneSlice(v.warnings) }
func (v GitInspection) Incompatibilities() []Incompatibility {
	return cloneSlice(v.incompatibilities)
}
