package gitmanager

type ConversionRisk string

const (
	ConversionRiskNone         ConversionRisk = "none"
	ConversionRiskNeutral      ConversionRisk = "neutral"
	ConversionRiskMayTransform ConversionRisk = "may_transform"
	ConversionRiskExternalCode ConversionRisk = "external_code"
	ConversionRiskUnknown      ConversionRisk = "unknown"
	ConversionRiskIncompatible ConversionRisk = "incompatible"
)

func (v ConversionRisk) Valid() bool {
	switch v {
	case ConversionRiskNone, ConversionRiskNeutral, ConversionRiskMayTransform,
		ConversionRiskExternalCode, ConversionRiskUnknown, ConversionRiskIncompatible:
		return true
	default:
		return false
	}
}

// EffectiveConversionSetting keeps the configured and effective values of
// one conversion mechanism distinct, together with their origin.
type EffectiveConversionSetting struct {
	Key                     string
	ConfiguredValueRedacted string
	EffectiveValueRedacted  string
	SourceScope             string
	SourceDigest            ContentDigest
	InterpretationState     string
}

func (v EffectiveConversionSetting) Validate() error {
	return firstError(
		validateOpaque("conversion setting key", v.Key),
		validateOpaque("conversion setting scope", v.SourceScope),
		validateOpaque("conversion interpretation state", v.InterpretationState),
		v.SourceDigest.Validate(),
	)
}

// ConversionSettings never results from running a filter or configured
// command; it only records what safe in-process parsing established.
type ConversionSettings struct {
	ObservationState      ObservationState
	ExternalCodeRequired  bool
	ByteIdentityProven    bool
	Risk                  ConversionRisk
	IncompatibilityReason Reason
	settings              []EffectiveConversionSetting
	filterDrivers         []string
	sourceDigests         []ContentDigest
}

type ConversionSettingsInput struct {
	ObservationState      ObservationState
	Settings              []EffectiveConversionSetting
	FilterDrivers         []string
	ExternalCodeRequired  bool
	ByteIdentityProven    bool
	Risk                  ConversionRisk
	SourceDigests         []ContentDigest
	IncompatibilityReason Reason
}

func NewConversionSettings(in ConversionSettingsInput) (ConversionSettings, error) {
	v := ConversionSettings{
		ObservationState:      in.ObservationState,
		ExternalCodeRequired:  in.ExternalCodeRequired,
		ByteIdentityProven:    in.ByteIdentityProven,
		Risk:                  in.Risk,
		IncompatibilityReason: in.IncompatibilityReason,
		settings:              cloneSlice(in.Settings),
		filterDrivers:         cloneSlice(in.FilterDrivers),
		sourceDigests:         cloneSlice(in.SourceDigests),
	}
	return v, v.Validate()
}

func (v ConversionSettings) Validate() error {
	if !v.ObservationState.Valid() || !v.Risk.Valid() {
		return invalid("conversion settings")
	}
	relevant := len(v.settings) + len(v.filterDrivers)
	switch v.Risk {
	case ConversionRiskNone:
		if v.ObservationState != ObservationObservedEmpty || relevant != 0 {
			return invalid("conversion risk none")
		}
	case ConversionRiskNeutral:
		if v.ObservationState != ObservationObserved || relevant == 0 {
			return invalid("conversion risk neutral")
		}
	case ConversionRiskExternalCode:
		if !v.ExternalCodeRequired {
			return invalid("conversion risk external code")
		}
	}
	unproven := v.ExternalCodeRequired || (v.Risk != ConversionRiskNone && v.Risk != ConversionRiskNeutral)
	if v.ByteIdentityProven && unproven {
		return invalid("conversion byte identity proof")
	}
	if v.ObservationState.unreliable() && v.Risk != ConversionRiskUnknown && v.Risk != ConversionRiskIncompatible {
		return invalid("conversion observation state")
	}
	if (v.Risk == ConversionRiskIncompatible) != (v.IncompatibilityReason == ReasonAttributesIncompatible) ||
		(v.IncompatibilityReason != "" && v.IncompatibilityReason != ReasonAttributesIncompatible) {
		return invalid("conversion incompatibility reason")
	}
	return firstError(validateEach(v.settings), validateLabels("filter driver", v.filterDrivers), validateEach(v.sourceDigests))
}

func (v ConversionSettings) Settings() []EffectiveConversionSetting { return cloneSlice(v.settings) }
func (v ConversionSettings) FilterDrivers() []string                { return cloneSlice(v.filterDrivers) }
func (v ConversionSettings) SourceDigests() []ContentDigest         { return cloneSlice(v.sourceDigests) }

// HeadObservation is the HEAD state together with the facts that each state
// requires or prohibits.
type HeadObservation struct {
	State          HeadState
	SymbolicRef    ObservedRef
	CommitOID      ObjectOID
	HistoryPresent bool
}

func (v HeadObservation) Validate() error {
	if !v.State.Valid() {
		return invalid("HEAD state")
	}
	if !v.SymbolicRef.IsZero() {
		if err := v.SymbolicRef.Validate(); err != nil {
			return err
		}
	}
	if v.CommitOID != "" {
		if err := v.CommitOID.Validate(); err != nil {
			return err
		}
	}
	switch v.State {
	case HeadStateAttached:
		if v.SymbolicRef.IsZero() || v.CommitOID == "" || !v.HistoryPresent {
			return invalid("attached HEAD")
		}
	case HeadStateDetached:
		if !v.SymbolicRef.IsZero() || v.CommitOID == "" || !v.HistoryPresent {
			return invalid("detached HEAD")
		}
	case HeadStateUnborn, HeadStateInvalid:
		// An unborn HEAD may name the branch it will create; other refs may
		// still carry history.
		if v.CommitOID != "" {
			return invalid(string(v.State) + " HEAD commit")
		}
	}
	return nil
}

type WorktreeAvailability string

const (
	WorktreeAvailable    WorktreeAvailability = "available"
	WorktreeMissing      WorktreeAvailability = "missing"
	WorktreeLocked       WorktreeAvailability = "locked"
	WorktreeInaccessible WorktreeAvailability = "inaccessible"
	WorktreeAmbiguous    WorktreeAvailability = "ambiguous"
)

func (v WorktreeAvailability) Valid() bool {
	switch v {
	case WorktreeAvailable, WorktreeMissing, WorktreeLocked, WorktreeInaccessible, WorktreeAmbiguous:
		return true
	default:
		return false
	}
}

// LinkedWorktree is a read-only observation. Lock and prunable fields are
// never mutation authority.
type LinkedWorktree struct {
	ObservationState   ObservationState
	WorktreePath       ObservedPath
	GitDirPath         ObservedPath
	CommonDirIdentity  ContentDigest
	Head               HeadObservation
	Availability       WorktreeAvailability
	Locked             bool
	LockReasonRedacted string
	PrunableObserved   bool
	Prunable           bool
}

func (v LinkedWorktree) Validate() error {
	if (v.ObservationState != ObservationObserved && v.ObservationState != ObservationError) || !v.Availability.Valid() {
		return invalid("linked worktree")
	}
	if err := firstError(v.WorktreePath.Validate(), validateOptionalPath(v.GitDirPath), v.Head.Validate()); err != nil {
		return err
	}
	if v.Availability == WorktreeAvailable && (v.ObservationState != ObservationObserved || v.CommonDirIdentity == "") {
		return invalid("available linked worktree association")
	}
	if v.CommonDirIdentity != "" {
		if err := v.CommonDirIdentity.Validate(); err != nil {
			return err
		}
	}
	if (v.Availability == WorktreeLocked && !v.Locked) || (!v.Locked && v.LockReasonRedacted != "") ||
		(!v.PrunableObserved && v.Prunable) {
		return invalid("linked worktree lock observation")
	}
	if v.LockReasonRedacted != "" {
		return validateOpaque("worktree lock reason", v.LockReasonRedacted)
	}
	return nil
}

type SubmoduleInitialization string

const (
	SubmoduleDeclaredUninitialized SubmoduleInitialization = "declared_uninitialized"
	SubmoduleInitializedMatching   SubmoduleInitialization = "initialized_matching"
	SubmoduleInitializedMismatched SubmoduleInitialization = "initialized_mismatched"
	SubmoduleMissing               SubmoduleInitialization = "missing"
	SubmoduleInaccessible          SubmoduleInitialization = "inaccessible"
	SubmoduleAmbiguous             SubmoduleInitialization = "ambiguous"
)

func (v SubmoduleInitialization) Valid() bool {
	switch v {
	case SubmoduleDeclaredUninitialized, SubmoduleInitializedMatching, SubmoduleInitializedMismatched,
		SubmoduleMissing, SubmoduleInaccessible, SubmoduleAmbiguous:
		return true
	default:
		return false
	}
}

// Submodule keeps the superproject declaration distinct from the
// non-recursive filesystem observation.
type Submodule struct {
	ObservationState       ObservationState
	Name                   string
	Path                   ObservedPath
	RecordedCommitOID      ObjectOID
	URLRedacted            RedactedRemoteURL
	DeclarationDigest      ContentDigest
	InitializationState    SubmoduleInitialization
	ObservedPathIdentity   ContentDigest
	ObservedHeadOID        ObjectOID
	ObservedRepositoryKind RepositoryKind
}

func (v Submodule) Validate() error {
	if (v.ObservationState != ObservationObserved && v.ObservationState != ObservationError) || !v.InitializationState.Valid() {
		return invalid("submodule")
	}
	if err := firstError(
		validateOpaque("submodule name", v.Name),
		v.Path.Validate(),
		v.RecordedCommitOID.Validate(),
		v.DeclarationDigest.Validate(),
	); err != nil {
		return err
	}
	if !v.URLRedacted.IsZero() {
		if err := v.URLRedacted.Validate(); err != nil {
			return err
		}
	}
	switch v.InitializationState {
	case SubmoduleInitializedMatching:
		if v.ObservedPathIdentity == "" || v.ObservedHeadOID != v.RecordedCommitOID {
			return invalid("matching submodule observation")
		}
	case SubmoduleInitializedMismatched:
		if v.ObservedHeadOID == "" || v.ObservedHeadOID == v.RecordedCommitOID {
			return invalid("mismatched submodule observation")
		}
	case SubmoduleDeclaredUninitialized:
		if v.ObservedPathIdentity != "" || v.ObservedHeadOID != "" {
			return invalid("uninitialized submodule observation")
		}
	}
	if v.ObservedPathIdentity != "" {
		if err := v.ObservedPathIdentity.Validate(); err != nil {
			return err
		}
	}
	if v.ObservedHeadOID != "" {
		if err := v.ObservedHeadOID.Validate(); err != nil {
			return err
		}
	}
	if v.ObservedRepositoryKind != "" && !v.ObservedRepositoryKind.Valid() {
		return invalid("submodule repository kind")
	}
	return nil
}

// FilesystemRole names the location a capability profile describes.
type FilesystemRole string

const (
	FilesystemRoleProject          FilesystemRole = "project"
	FilesystemRoleStateRoot        FilesystemRole = "state_root"
	FilesystemRolePlanOutputParent FilesystemRole = "plan_output_parent"
	FilesystemRolePreparedIndex    FilesystemRole = "prepared_index"
)

func (v FilesystemRole) Valid() bool {
	return v == FilesystemRoleProject || v == FilesystemRoleStateRoot ||
		v == FilesystemRolePlanOutputParent || v == FilesystemRolePreparedIndex
}

type FilesystemCapabilityProfile struct {
	Role                       FilesystemRole
	GOOS                       string
	FilesystemType             string
	MountIdentity              string
	DeviceDecimal              string
	InodeDecimal               string
	Local                      bool
	ReadOnly                   bool
	ProfileVersion             string
	ExclusiveCreate            bool
	AdvisoryLock               bool
	FileSync                   bool
	DirectorySync              bool
	AtomicSameFilesystemRename bool
	AtomicReplace              bool
	StableIdentity             bool
	ProductionSupported        bool
	ProbeEvidenceDigest        ContentDigest
	mountFlags                 []string
}

type FilesystemCapabilityProfileInput struct {
	Role                       FilesystemRole
	GOOS                       string
	FilesystemType             string
	MountIdentity              string
	DeviceDecimal              string
	InodeDecimal               string
	MountFlags                 []string
	Local                      bool
	ReadOnly                   bool
	ProfileVersion             string
	ExclusiveCreate            bool
	AdvisoryLock               bool
	FileSync                   bool
	DirectorySync              bool
	AtomicSameFilesystemRename bool
	AtomicReplace              bool
	StableIdentity             bool
	ProductionSupported        bool
	ProbeEvidenceDigest        ContentDigest
}

func NewFilesystemCapabilityProfile(in FilesystemCapabilityProfileInput) (FilesystemCapabilityProfile, error) {
	v := FilesystemCapabilityProfile{
		Role:                       in.Role,
		GOOS:                       in.GOOS,
		FilesystemType:             in.FilesystemType,
		MountIdentity:              in.MountIdentity,
		DeviceDecimal:              in.DeviceDecimal,
		InodeDecimal:               in.InodeDecimal,
		Local:                      in.Local,
		ReadOnly:                   in.ReadOnly,
		ProfileVersion:             in.ProfileVersion,
		ExclusiveCreate:            in.ExclusiveCreate,
		AdvisoryLock:               in.AdvisoryLock,
		FileSync:                   in.FileSync,
		DirectorySync:              in.DirectorySync,
		AtomicSameFilesystemRename: in.AtomicSameFilesystemRename,
		AtomicReplace:              in.AtomicReplace,
		StableIdentity:             in.StableIdentity,
		ProductionSupported:        in.ProductionSupported,
		ProbeEvidenceDigest:        in.ProbeEvidenceDigest,
		mountFlags:                 cloneSlice(in.MountFlags),
	}
	return v, v.Validate()
}

func (v FilesystemCapabilityProfile) Validate() error {
	if !v.Role.Valid() {
		return invalid("filesystem capability role")
	}
	if err := firstError(
		validateOpaque("filesystem GOOS", v.GOOS),
		validateOpaque("filesystem type", v.FilesystemType),
		validateOpaque("filesystem mount identity", v.MountIdentity),
		validateOpaque("filesystem profile version", v.ProfileVersion),
		ValidateDecimalIdentity(v.DeviceDecimal),
		ValidateDecimalIdentity(v.InodeDecimal),
		validateLabels("filesystem mount flag", v.mountFlags),
	); err != nil {
		return err
	}
	primitives := v.ExclusiveCreate && v.AdvisoryLock && v.FileSync && v.DirectorySync &&
		v.AtomicSameFilesystemRename && v.AtomicReplace && v.StableIdentity
	if v.ProductionSupported && (!v.Local || v.ReadOnly || !primitives) {
		return invalid("filesystem production support")
	}
	if v.ProbeEvidenceDigest != "" {
		return v.ProbeEvidenceDigest.Validate()
	}
	return nil
}

func (v FilesystemCapabilityProfile) MountFlags() []string { return cloneSlice(v.mountFlags) }

// SequencerState records an interrupted multi-step Git operation observed in
// the Git directory. Any value other than SequencerNone makes every plan
// inapplicable (O-103B-1); the planner, not the model, enforces that.
type SequencerState string

const (
	SequencerNone       SequencerState = "none"
	SequencerMerge      SequencerState = "merge"
	SequencerRebase     SequencerState = "rebase"
	SequencerCherryPick SequencerState = "cherry_pick"
	SequencerRevert     SequencerState = "revert"
	SequencerBisect     SequencerState = "bisect"
	SequencerAm         SequencerState = "am"
	SequencerUnknown    SequencerState = "unknown"
)

func (v SequencerState) Valid() bool {
	switch v {
	case SequencerNone, SequencerMerge, SequencerRebase, SequencerCherryPick, SequencerRevert,
		SequencerBisect, SequencerAm, SequencerUnknown:
		return true
	default:
		return false
	}
}

// RefObservation is one row of the bounded ref snapshot. HEAD is reported by
// HeadObservation, never here.
type RefObservation struct {
	Name      ObservedRef
	TargetOID ObjectOID
	PeeledOID ObjectOID
}

func (v RefObservation) Validate() error {
	if err := firstError(v.Name.Validate(), v.TargetOID.Validate()); err != nil {
		return err
	}
	if v.PeeledOID != "" {
		return v.PeeledOID.Validate()
	}
	return nil
}
