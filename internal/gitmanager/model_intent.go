package gitmanager

import (
	"bytes"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ProjectConfigPath is the mandatory member of every initial-commit allowlist.
const ProjectConfigPath = ".ai-dev/config.json"

type AuthorizedFile struct {
	PathUTF8                     string
	ReversiblePathBytesBase64URL string
	Mode                         string
	ContentSHA256                ContentDigest
	BlobOID                      BlobOID
	Ignored                      bool
	ApprovalKind                 ApprovalKind
	IndividuallyApproved         bool
	ObservedIdentity             FileIdentity
}

func (v AuthorizedFile) Validate() error {
	if !validAuthorizedPath(v.PathUTF8) || (v.Mode != "100644" && v.Mode != "100755") || !v.ApprovalKind.Valid() || !v.IndividuallyApproved {
		return invalid("authorized file")
	}
	path, err := DecodeReversiblePath(v.ReversiblePathBytesBase64URL)
	if err != nil {
		return err
	}
	if !utf8.Valid(path) || string(path) != v.PathUTF8 {
		return invalid("authorized file reversible path")
	}
	if v.Ignored != (v.ApprovalKind == ApprovalKindIgnored) {
		return invalid("authorized file approval kind")
	}
	if !v.ObservedIdentity.Mode.IsRegular() {
		return invalid("authorized file observed type")
	}
	if err := firstError(v.ContentSHA256.Validate(), v.BlobOID.Validate(), v.ObservedIdentity.Validate(), CheckPathBytes(path)); err != nil {
		return err
	}
	return CheckLimit(LimitAuthorizedFileBytes, v.ObservedIdentity.Size)
}

func validAuthorizedPath(value string) bool {
	if value == "" || !utf8.ValidString(value) || strings.HasPrefix(value, "/") || strings.HasSuffix(value, "/") {
		return false
	}
	if len(value) >= 2 && value[1] == ':' {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) || r == '|' || strings.ContainsRune("*?[", r) {
			return false
		}
	}
	for _, part := range strings.Split(value, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

// validateAuthorizedFiles checks the file count before anything else, then
// every file, repeated paths, and the aggregate authorized bytes.
func validateAuthorizedFiles(files []AuthorizedFile) error {
	if err := CheckLimit(LimitAuthorizedFiles, int64(len(files))); err != nil {
		return err
	}
	aggregate, err := NewBudget(LimitAggregateAuthorizedBytes)
	if err != nil {
		return err
	}
	seen := make(map[string]bool, len(files))
	for _, file := range files {
		if err := file.Validate(); err != nil {
			return err
		}
		if seen[file.PathUTF8] {
			return invalid("duplicate authorized file")
		}
		seen[file.PathUTF8] = true
		if err := aggregate.Add(file.ObservedIdentity.Size); err != nil {
			return err
		}
	}
	return nil
}

type GitIdentity struct{ Name, Email string }

func (v GitIdentity) Validate() error {
	if validateOpaque("identity name", v.Name) != nil || validateOpaque("identity email", v.Email) != nil {
		return invalid("Git identity")
	}
	return nil
}

// DevelopmentBase is the F008-FR-046 request to create an absent development
// branch in existing history. A valid base always equals the frozen
// production tip; any other value was refused during planning.
type DevelopmentBase struct {
	BaseOID          ObjectOID
	ObjectFormat     ObjectFormat
	ProductionRef    ObservedRef
	ProductionTipOID ObjectOID
}

func (v DevelopmentBase) IsZero() bool { return v == DevelopmentBase{} }

func (v DevelopmentBase) Validate() error {
	if err := firstError(
		v.BaseOID.ValidateFor(v.ObjectFormat),
		v.ProductionTipOID.ValidateFor(v.ObjectFormat),
		v.ProductionRef.Validate(),
	); err != nil {
		return err
	}
	if v.BaseOID != v.ProductionTipOID {
		return invalid("development base differs from production tip")
	}
	return nil
}

// ImmutableIntent is everything frozen at plan time. Nothing in it is
// inferred or reread from Git configuration during apply.
type ImmutableIntent struct {
	ProjectID                ProjectID
	Strategy                 Strategy
	GitFlowDialect           GitFlowDialect
	DevelopmentBase          DevelopmentBase
	InitializeRepository     bool
	ObjectFormat             ObjectFormat
	RefFormat                RefFormat
	ToolIdentity             GitToolIdentity
	ProjectConfigBytesDigest ContentDigest
	InitialCommit            bool
	Author                   GitIdentity
	Committer                GitIdentity
	AuthorTimestamp          time.Time
	CommitterTimestamp       time.Time
	branchParameters         map[string]string
	prefixParameters         map[string]string
	commitMessageBytes       []byte
	authorizedFiles          []AuthorizedFile
	requiredCapabilities     []string
}

type ImmutableIntentInput struct {
	ProjectID                ProjectID
	Strategy                 Strategy
	GitFlowDialect           GitFlowDialect
	BranchParameters         map[string]string
	DevelopmentBase          DevelopmentBase
	PrefixParameters         map[string]string
	InitializeRepository     bool
	ObjectFormat             ObjectFormat
	RefFormat                RefFormat
	ToolIdentity             GitToolIdentity
	ProjectConfigBytesDigest ContentDigest
	InitialCommit            bool
	Author                   GitIdentity
	Committer                GitIdentity
	AuthorTimestamp          time.Time
	CommitterTimestamp       time.Time
	CommitMessageBytes       []byte
	AuthorizedFiles          []AuthorizedFile
	RequiredCapabilities     []string
}

func NewImmutableIntent(in ImmutableIntentInput) (ImmutableIntent, error) {
	v := ImmutableIntent{
		ProjectID:                in.ProjectID,
		Strategy:                 in.Strategy,
		GitFlowDialect:           in.GitFlowDialect,
		DevelopmentBase:          in.DevelopmentBase,
		InitializeRepository:     in.InitializeRepository,
		ObjectFormat:             in.ObjectFormat,
		RefFormat:                in.RefFormat,
		ToolIdentity:             in.ToolIdentity,
		ProjectConfigBytesDigest: in.ProjectConfigBytesDigest,
		InitialCommit:            in.InitialCommit,
		Author:                   in.Author,
		Committer:                in.Committer,
		AuthorTimestamp:          in.AuthorTimestamp,
		CommitterTimestamp:       in.CommitterTimestamp,
		branchParameters:         cloneMap(in.BranchParameters),
		prefixParameters:         cloneMap(in.PrefixParameters),
		commitMessageBytes:       cloneSlice(in.CommitMessageBytes),
		authorizedFiles:          cloneSlice(in.AuthorizedFiles),
		requiredCapabilities:     cloneSlice(in.RequiredCapabilities),
	}
	return v, v.Validate()
}

func (v ImmutableIntent) Validate() error {
	if !v.Strategy.Valid() || !v.ObjectFormat.Valid() || !v.RefFormat.Valid() || len(v.requiredCapabilities) == 0 {
		return invalid("immutable intent")
	}
	if err := firstError(
		v.ProjectID.Validate(),
		v.ToolIdentity.Validate(),
		v.ProjectConfigBytesDigest.Validate(),
		validateLabels("required capability", v.requiredCapabilities),
		validateAuthorizedFiles(v.authorizedFiles),
	); err != nil {
		return err
	}
	if v.GitFlowDialect != "" && (v.Strategy != StrategyGitFlow || !v.GitFlowDialect.Valid()) {
		return invalid("Git Flow dialect")
	}
	// New repositories freeze sha1, files, and an explicit branch; a new Git
	// Flow configuration also needs its explicit dialect.
	if v.InitializeRepository {
		if v.ObjectFormat != ObjectFormatSHA1 || v.RefFormat != RefFormatFiles || len(v.branchParameters) == 0 ||
			(v.Strategy == StrategyGitFlow && v.GitFlowDialect == "") {
			return invalid("new repository intent")
		}
	}
	for name, value := range v.branchParameters {
		if validateOpaque("branch parameter name", name) != nil || validateOpaque("branch parameter", value) != nil {
			return invalid("branch parameters")
		}
	}
	for name, value := range v.prefixParameters {
		if validateOpaque("prefix parameter name", name) != nil || !utf8.ValidString(value) {
			return invalid("prefix parameters")
		}
	}
	if !v.DevelopmentBase.IsZero() {
		if v.Strategy != StrategyGitFlow || v.InitializeRepository || v.DevelopmentBase.ObjectFormat != v.ObjectFormat {
			return invalid("development base intent")
		}
		if err := v.DevelopmentBase.Validate(); err != nil {
			return err
		}
	}
	if !v.InitialCommit {
		if len(v.authorizedFiles) != 0 || len(v.commitMessageBytes) != 0 || v.Author != (GitIdentity{}) ||
			v.Committer != (GitIdentity{}) || !v.AuthorTimestamp.IsZero() || !v.CommitterTimestamp.IsZero() {
			return invalid("unrequested initial commit intent")
		}
		return nil
	}
	if err := CheckLimit(LimitCommitMessageBytes, int64(len(v.commitMessageBytes))); err != nil {
		return err
	}
	if v.Author.Validate() != nil || v.Committer.Validate() != nil || v.AuthorTimestamp.IsZero() ||
		v.CommitterTimestamp.IsZero() || len(v.commitMessageBytes) == 0 {
		return invalid("initial commit intent")
	}
	config := false
	for _, file := range v.authorizedFiles {
		if file.BlobOID.ValidateFor(v.ObjectFormat) != nil {
			return invalid("authorized file object format")
		}
		if file.PathUTF8 == ProjectConfigPath {
			config = file.Mode == "100644"
		}
	}
	if !config {
		return invalid("initial commit project config")
	}
	return nil
}

func (v ImmutableIntent) BranchParameters() map[string]string { return cloneMap(v.branchParameters) }
func (v ImmutableIntent) PrefixParameters() map[string]string { return cloneMap(v.prefixParameters) }
func (v ImmutableIntent) CommitMessageBytes() []byte          { return cloneSlice(v.commitMessageBytes) }
func (v ImmutableIntent) AuthorizedFiles() []AuthorizedFile   { return cloneSlice(v.authorizedFiles) }
func (v ImmutableIntent) RequiredCapabilities() []string      { return cloneSlice(v.requiredCapabilities) }

// Fixed lookup leaves under the state root that every Git subprocess uses as
// HOME and XDG_CONFIG_HOME. They must never exist.
const (
	EnvironmentHomeLeaf = "environment/nonexistent-home-v1"
	EnvironmentXDGLeaf  = "environment/nonexistent-xdg-v1"
)

// EnvironmentProfile freezes the exact bytes a Git subprocess environment
// uses, so plan, digest, operation IDs, and execution agree.
type EnvironmentProfile struct {
	Version       string
	StateRoot     ObservedPath
	Home          ObservedPath
	XDGConfigHome ObservedPath
}

func (v EnvironmentProfile) Validate() error {
	if err := firstError(
		validateOpaque("environment profile version", v.Version),
		v.StateRoot.Validate(), v.Home.Validate(), v.XDGConfigHome.Validate(),
	); err != nil {
		return err
	}
	root := v.StateRoot.Bytes()
	if !IsAbsolutePath(root) || bytes.HasSuffix(root, []byte("/")) {
		return invalid("environment state root")
	}
	leaf := func(name string) []byte { return append(append(cloneSlice(root), '/'), name...) }
	if !bytes.Equal(v.Home.Bytes(), leaf(EnvironmentHomeLeaf)) || !bytes.Equal(v.XDGConfigHome.Bytes(), leaf(EnvironmentXDGLeaf)) {
		return invalid("environment profile leaves")
	}
	return nil
}

// PreconditionSnapshot is the complete, digest-covered state a plan was
// derived from. Its observation must be reliable throughout.
type PreconditionSnapshot struct {
	ProjectIdentity    PhysicalProjectIdentity
	Observation        RepositoryObservation
	EnvironmentProfile EnvironmentProfile
	DevelopmentBase    DevelopmentBase
	ToolIdentity       GitToolIdentity
}

func (v PreconditionSnapshot) Validate() error {
	if err := firstError(
		v.ProjectIdentity.Validate(),
		v.Observation.Validate(),
		v.EnvironmentProfile.Validate(),
		v.ToolIdentity.Validate(),
	); err != nil {
		return err
	}
	if groups := v.Observation.unreliableGroups(); len(groups) > 0 {
		return invalid("unreliable snapshot observation: " + strings.Join(groups, ", "))
	}
	if v.Observation.FilesystemCapabilitiesObservationState != ObservationObserved {
		return invalid("snapshot filesystem capabilities")
	}
	if !v.DevelopmentBase.IsZero() {
		if err := v.DevelopmentBase.Validate(); err != nil {
			return err
		}
		if v.DevelopmentBase.ObjectFormat != v.Observation.ObjectFormat {
			return invalid("snapshot development base object format")
		}
	}
	return nil
}
