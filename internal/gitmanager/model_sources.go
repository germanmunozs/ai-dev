package gitmanager

import (
	"strings"
	"unicode/utf8"
)

type SourceReadState string

const (
	SourceReadAbsent      SourceReadState = "absent"
	SourceReadRead        SourceReadState = "read"
	SourceReadUnreadable  SourceReadState = "unreadable"
	SourceReadAmbiguous   SourceReadState = "ambiguous"
	SourceReadUnsupported SourceReadState = "unsupported"
)

func (v SourceReadState) Valid() bool {
	switch v {
	case SourceReadAbsent, SourceReadRead, SourceReadUnreadable, SourceReadAmbiguous, SourceReadUnsupported:
		return true
	default:
		return false
	}
}

// InspectedSourceIdentity is the provenance shared by attribute and ignore
// sources. A read source has a descriptor-verified identity and content
// digest; an absent source has neither fabricated bytes nor digest.
type InspectedSourceIdentity struct {
	Scope                  string
	Path                   ObservedPath
	PhysicalIdentityDigest ContentDigest
	ContentDigest          ContentDigest
	ReadState              SourceReadState
	ObservedSizeDecimal    string
	Precedence             uint64
}

func (v InspectedSourceIdentity) Validate() error {
	if !v.ReadState.Valid() {
		return invalid("source read state")
	}
	if err := firstError(validateOpaque("source scope", v.Scope), validateOptionalPath(v.Path)); err != nil {
		return err
	}
	switch v.ReadState {
	case SourceReadRead:
		if v.Path.IsZero() || v.PhysicalIdentityDigest == "" || v.ContentDigest == "" {
			return invalid("read source identity")
		}
	case SourceReadAbsent:
		if v.PhysicalIdentityDigest != "" || v.ContentDigest != "" || v.ObservedSizeDecimal != "" {
			return invalid("absent source identity")
		}
	}
	if v.PhysicalIdentityDigest != "" {
		if err := v.PhysicalIdentityDigest.Validate(); err != nil {
			return err
		}
	}
	if v.ContentDigest != "" {
		if err := v.ContentDigest.Validate(); err != nil {
			return err
		}
	}
	if v.ObservedSizeDecimal != "" {
		return ValidateDecimalIdentity(v.ObservedSizeDecimal)
	}
	return nil
}

type RedactionState string

const (
	RedactionNotNeeded RedactionState = "not_needed"
	RedactionRedacted  RedactionState = "redacted"
	RedactionOpaque    RedactionState = "opaque"
)

func (v RedactionState) Valid() bool {
	return v == RedactionNotNeeded || v == RedactionRedacted || v == RedactionOpaque
}

// OpaqueMarker is the only value stored for a URL or configuration value
// that cannot be redacted with demonstrable safety.
const OpaqueMarker = "<opaque>"

// RedactedRemoteURL never holds an original URL, credentials, userinfo, or
// tokens: the inspector redacts before constructing it.
type RedactedRemoteURL struct {
	Ordinal                    uint64
	DisplayRedacted            string
	CredentialMaterialDetected bool
	RedactionState             RedactionState
	OriginalDigest             ContentDigest
}

// IsZero reports whether v is the unset URL used for optional members.
func (v RedactedRemoteURL) IsZero() bool { return v == RedactedRemoteURL{} }

func (v RedactedRemoteURL) Validate() error {
	if !v.RedactionState.Valid() || validateOpaque("redacted URL", v.DisplayRedacted) != nil {
		return invalid("redacted remote URL")
	}
	if (v.RedactionState == RedactionOpaque) != (v.DisplayRedacted == OpaqueMarker) {
		return invalid("opaque remote URL marker")
	}
	if v.RedactionState == RedactionNotNeeded && v.CredentialMaterialDetected {
		return invalid("unredacted credential material")
	}
	if v.OriginalDigest != "" {
		return v.OriginalDigest.Validate()
	}
	return nil
}

type RemoteRedacted struct {
	Name             string
	SourceScope      string
	SourceDigest     ContentDigest
	ObservationState ObservationState
	fetchURLs        []RedactedRemoteURL
	pushURLs         []RedactedRemoteURL
}

type RemoteRedactedInput struct {
	Name             string
	FetchURLs        []RedactedRemoteURL
	PushURLs         []RedactedRemoteURL
	SourceScope      string
	SourceDigest     ContentDigest
	ObservationState ObservationState
}

func NewRemoteRedacted(in RemoteRedactedInput) (RemoteRedacted, error) {
	v := RemoteRedacted{
		Name:             in.Name,
		SourceScope:      in.SourceScope,
		SourceDigest:     in.SourceDigest,
		ObservationState: in.ObservationState,
		fetchURLs:        cloneSlice(in.FetchURLs),
		pushURLs:         cloneSlice(in.PushURLs),
	}
	return v, v.Validate()
}

func (v RemoteRedacted) Validate() error {
	if err := firstError(
		validateOpaque("remote name", v.Name),
		validateOpaque("remote source scope", v.SourceScope),
		v.SourceDigest.Validate(),
	); err != nil {
		return err
	}
	urls := len(v.fetchURLs) + len(v.pushURLs)
	switch v.ObservationState {
	case ObservationObserved:
		if urls == 0 {
			return invalid("observed remote without URLs")
		}
	case ObservationObservedEmpty, ObservationError:
		if urls != 0 {
			return invalid("remote observation state")
		}
	default:
		return invalid("remote observation state")
	}
	for _, list := range [][]RedactedRemoteURL{v.fetchURLs, v.pushURLs} {
		for i, url := range list {
			if url.Ordinal != uint64(i) {
				return invalid("remote URL order")
			}
			if err := url.Validate(); err != nil {
				return err
			}
		}
	}
	return nil
}

func (v RemoteRedacted) FetchURLs() []RedactedRemoteURL { return cloneSlice(v.fetchURLs) }
func (v RemoteRedacted) PushURLs() []RedactedRemoteURL  { return cloneSlice(v.pushURLs) }

type GitFlowClassification string

const (
	GitFlowAbsent              GitFlowClassification = "absent"
	GitFlowCompleteAVH         GitFlowClassification = "complete_avh"
	GitFlowCompleteGitFlowNext GitFlowClassification = "complete_git_flow_next"
	GitFlowPartial             GitFlowClassification = "partial"
	GitFlowMixed               GitFlowClassification = "mixed"
	GitFlowContradictory       GitFlowClassification = "contradictory"
	GitFlowUnrecognized        GitFlowClassification = "unrecognized"
	GitFlowUnobservable        GitFlowClassification = "unobservable"
)

func (v GitFlowClassification) Valid() bool {
	switch v {
	case GitFlowAbsent, GitFlowCompleteAVH, GitFlowCompleteGitFlowNext, GitFlowPartial, GitFlowMixed,
		GitFlowContradictory, GitFlowUnrecognized, GitFlowUnobservable:
		return true
	default:
		return false
	}
}

// GitFlowEntry is one safely parsed gitflow.* key/value with its provenance.
type GitFlowEntry struct {
	Key          string
	Value        string
	Origin       string
	SourceDigest ContentDigest
}

func (v GitFlowEntry) Validate() error {
	if !strings.HasPrefix(v.Key, "gitflow.") || validateOpaque("Git Flow key", v.Key) != nil ||
		validateOpaque("Git Flow origin", v.Origin) != nil || !utf8.ValidString(v.Value) {
		return invalid("Git Flow entry")
	}
	return v.SourceDigest.Validate()
}

// GitFlowEvidence is observed profile evidence. It selects no strategy and
// grants no authorization. Equality of a complete classification with its
// normative profile is established by the inspector that builds the value.
type GitFlowEvidence struct {
	ObservationState  ObservationState
	Classification    GitFlowClassification
	Dialect           GitFlowDialect
	ProductionBranch  string
	DevelopmentBranch string
	entries           []GitFlowEntry
	prefixes          []GitFlowEntry
	instanceBases     []GitFlowEntry
	sourceDigests     []ContentDigest
	issues            []string
}

type GitFlowEvidenceInput struct {
	ObservationState  ObservationState
	Classification    GitFlowClassification
	Dialect           GitFlowDialect
	Entries           []GitFlowEntry
	ProductionBranch  string
	DevelopmentBranch string
	Prefixes          []GitFlowEntry
	InstanceBases     []GitFlowEntry
	SourceDigests     []ContentDigest
	Issues            []string
}

func NewGitFlowEvidence(in GitFlowEvidenceInput) (GitFlowEvidence, error) {
	v := GitFlowEvidence{
		ObservationState:  in.ObservationState,
		Classification:    in.Classification,
		Dialect:           in.Dialect,
		ProductionBranch:  in.ProductionBranch,
		DevelopmentBranch: in.DevelopmentBranch,
		entries:           cloneSlice(in.Entries),
		prefixes:          cloneSlice(in.Prefixes),
		instanceBases:     cloneSlice(in.InstanceBases),
		sourceDigests:     cloneSlice(in.SourceDigests),
		issues:            cloneSlice(in.Issues),
	}
	return v, v.Validate()
}

func (v GitFlowEvidence) Validate() error {
	if !v.ObservationState.Valid() || !v.Classification.Valid() {
		return invalid("Git Flow evidence")
	}
	observedData := len(v.entries) + len(v.prefixes) + len(v.instanceBases)
	switch v.Classification {
	case GitFlowAbsent:
		if (v.ObservationState != ObservationObservedEmpty && v.ObservationState != ObservationAbsent) ||
			observedData != 0 || v.Dialect != "" || v.ProductionBranch != "" || v.DevelopmentBranch != "" {
			return invalid("absent Git Flow evidence")
		}
	case GitFlowUnobservable:
		if !v.ObservationState.unreliable() || observedData != 0 || len(v.issues) == 0 || v.Dialect != "" {
			return invalid("unobservable Git Flow evidence")
		}
	case GitFlowCompleteAVH, GitFlowCompleteGitFlowNext:
		want := GitFlowDialectAVH
		if v.Classification == GitFlowCompleteGitFlowNext {
			want = GitFlowDialectNext
		}
		if v.ObservationState != ObservationObserved || v.Dialect != want || len(v.entries) == 0 || len(v.prefixes) == 0 ||
			validateOpaque("production branch", v.ProductionBranch) != nil ||
			validateOpaque("development branch", v.DevelopmentBranch) != nil {
			return invalid("complete Git Flow evidence")
		}
	default: // partial, mixed, contradictory, unrecognized
		if v.ObservationState != ObservationObserved || observedData == 0 || len(v.sourceDigests) == 0 {
			return invalid("incomplete Git Flow evidence")
		}
		if v.Dialect != "" && (v.Classification != GitFlowPartial || !v.Dialect.Valid()) {
			return invalid("Git Flow evidence dialect")
		}
	}
	for _, list := range [][]GitFlowEntry{v.entries, v.prefixes, v.instanceBases} {
		for i, entry := range list {
			if err := entry.Validate(); err != nil {
				return err
			}
			if i > 0 && !gitFlowEntryLess(list[i-1], entry) {
				return invalid("Git Flow entry order")
			}
		}
	}
	return firstError(validateEach(v.sourceDigests), validateLabels("Git Flow issue", v.issues))
}

func gitFlowEntryLess(a, b GitFlowEntry) bool {
	if a.Key != b.Key {
		return a.Key < b.Key
	}
	return a.Origin < b.Origin
}

func (v GitFlowEvidence) Entries() []GitFlowEntry        { return cloneSlice(v.entries) }
func (v GitFlowEvidence) Prefixes() []GitFlowEntry       { return cloneSlice(v.prefixes) }
func (v GitFlowEvidence) InstanceBases() []GitFlowEntry  { return cloneSlice(v.instanceBases) }
func (v GitFlowEvidence) SourceDigests() []ContentDigest { return cloneSlice(v.sourceDigests) }
func (v GitFlowEvidence) Issues() []string               { return cloneSlice(v.issues) }

type AttributeSourceKind string

const (
	AttributeSourceSystem         AttributeSourceKind = "system_attributes"
	AttributeSourceGlobalExplicit AttributeSourceKind = "global_attributes_explicit"
	AttributeSourceGlobalDefault  AttributeSourceKind = "global_attributes_default"
	AttributeSourceRepository     AttributeSourceKind = "repository_gitattributes"
	AttributeSourceInfo           AttributeSourceKind = "info_attributes"
	AttributeSourcePostInitIntent AttributeSourceKind = "post_init_intent"
)

func (v AttributeSourceKind) Valid() bool {
	switch v {
	case AttributeSourceSystem, AttributeSourceGlobalExplicit, AttributeSourceGlobalDefault,
		AttributeSourceRepository, AttributeSourceInfo, AttributeSourcePostInitIntent:
		return true
	default:
		return false
	}
}

// AttributeSource is nominally distinct from IgnoreSource: their catalogues
// and precedence rules are not interchangeable.
type AttributeSource struct {
	Identity InspectedSourceIdentity
	Kind     AttributeSourceKind
}

func (v AttributeSource) Validate() error {
	if !v.Kind.Valid() {
		return invalid("attribute source kind")
	}
	if v.Kind == AttributeSourceRepository && v.Identity.Path.IsZero() {
		return invalid("repository attribute source path")
	}
	// Known post-init intent never fabricates an observed filesystem source.
	if v.Kind == AttributeSourcePostInitIntent && v.Identity.PhysicalIdentityDigest != "" {
		return invalid("post-init attribute source identity")
	}
	return v.Identity.Validate()
}

type IgnoreSourceKind string

const (
	IgnoreSourceCoreExcludesFile IgnoreSourceKind = "core_excludes_file"
	IgnoreSourceInfoExclude      IgnoreSourceKind = "info_exclude"
	IgnoreSourceRepository       IgnoreSourceKind = "repository_gitignore"
	IgnoreSourcePostInitIntent   IgnoreSourceKind = "post_init_intent"
)

func (v IgnoreSourceKind) Valid() bool {
	switch v {
	case IgnoreSourceCoreExcludesFile, IgnoreSourceInfoExclude, IgnoreSourceRepository, IgnoreSourcePostInitIntent:
		return true
	default:
		return false
	}
}

type IgnoreSource struct {
	Identity          InspectedSourceIdentity
	Kind              IgnoreSourceKind
	BaseDirectory     ObservedPath
	DirectoryDepth    uint64
	HasDirectoryDepth bool
}

func (v IgnoreSource) Validate() error {
	if !v.Kind.Valid() {
		return invalid("ignore source kind")
	}
	if v.Kind == IgnoreSourceRepository && (v.BaseDirectory.IsZero() || !v.HasDirectoryDepth || v.Identity.Path.IsZero()) {
		return invalid("repository ignore source location")
	}
	if !v.HasDirectoryDepth && v.DirectoryDepth != 0 {
		return invalid("ignore source directory depth")
	}
	if v.Kind == IgnoreSourcePostInitIntent && v.Identity.PhysicalIdentityDigest != "" {
		return invalid("post-init ignore source identity")
	}
	return firstError(validateOptionalPath(v.BaseDirectory), v.Identity.Validate())
}

// IgnoreEvaluation links one candidate to the ordered ignore sources that
// decided it and, when ignored, to its winning source.
type IgnoreEvaluation struct {
	Path                  ObservedPath
	Ignored               bool
	WinningRuleSource     ContentDigest
	EquivalenceProven     bool
	IncompatibilityReason Reason
	orderedSourceDigests  []ContentDigest
	matchedRules          []string
}

type IgnoreEvaluationInput struct {
	Path                  ObservedPath
	OrderedSourceDigests  []ContentDigest
	MatchedRules          []string
	Ignored               bool
	WinningRuleSource     ContentDigest
	EquivalenceProven     bool
	IncompatibilityReason Reason
}

func NewIgnoreEvaluation(in IgnoreEvaluationInput) (IgnoreEvaluation, error) {
	v := IgnoreEvaluation{
		Path:                  in.Path,
		Ignored:               in.Ignored,
		WinningRuleSource:     in.WinningRuleSource,
		EquivalenceProven:     in.EquivalenceProven,
		IncompatibilityReason: in.IncompatibilityReason,
		orderedSourceDigests:  cloneSlice(in.OrderedSourceDigests),
		matchedRules:          cloneSlice(in.MatchedRules),
	}
	return v, v.Validate()
}

func (v IgnoreEvaluation) Validate() error {
	if err := firstError(v.Path.Validate(), validateEach(v.orderedSourceDigests)); err != nil {
		return err
	}
	if v.Ignored && v.WinningRuleSource == "" {
		return invalid("ignored evaluation winning source")
	}
	if v.WinningRuleSource != "" && !containsValue(v.orderedSourceDigests, v.WinningRuleSource) {
		return invalid("ignore evaluation winning source")
	}
	if v.IncompatibilityReason != "" && (v.IncompatibilityReason != ReasonAttributesIncompatible || v.EquivalenceProven) {
		return invalid("ignore evaluation incompatibility")
	}
	for _, rule := range v.matchedRules {
		if rule == "" || !utf8.ValidString(rule) {
			return invalid("ignore evaluation matched rule")
		}
	}
	return nil
}

func (v IgnoreEvaluation) OrderedSourceDigests() []ContentDigest {
	return cloneSlice(v.orderedSourceDigests)
}
func (v IgnoreEvaluation) MatchedRules() []string { return cloneSlice(v.matchedRules) }
