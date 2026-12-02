package gitmanager

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Model conventions, applied to every entity in model.go and the model_*.go
// files, one per concept (observations, sources, repository, index, config,
// inspection, intent, conditions, plan, authorization, apply) plus
// model_validate.go for the shared validation helpers:
//
//   - one constructor per entity with collections; it copies caller-owned
//     collections and returns the value together with its Validate result;
//   - Validate checks the complete current state of the value, so it holds
//     for every instance regardless of how it was built;
//   - scalar fields are exported; slices and maps are unexported and reached
//     only through accessors that return copies.

var errInvalidModel = errors.New("invalid git management model")

type PlanID string
type PlanDigest string
type InspectionID string
type AuthorizationID string
type ApplyID string
type OperationID string
type ProjectIdentityDigest string
type ContentDigest string
type BlobOID string
type ObjectOID string
type ProjectID string

func (v PlanID) Validate() error       { return validateOpaque("plan ID", string(v)) }
func (v InspectionID) Validate() error { return validateOpaque("inspection ID", string(v)) }
func (v PlanDigest) Validate() error   { return validateSHA256("plan digest", string(v)) }
func (v ProjectIdentityDigest) Validate() error {
	return validateSHA256("project identity digest", string(v))
}
func (v ContentDigest) Validate() error { return validateSHA256("content digest", string(v)) }
func (v AuthorizationID) Validate() error {
	return validateUUIDv4("authorization ID", string(v))
}
func (v ApplyID) Validate() error   { return validateUUIDv4("apply ID", string(v)) }
func (v ProjectID) Validate() error { return validateUUIDv4("project ID", string(v)) }
func (v OperationID) Validate() error {
	parts := strings.Split(string(v), ":")
	if len(parts) != 3 || parts[0] == "" {
		return invalid("operation ID")
	}
	if _, err := strconv.ParseUint(parts[0], 10, 64); err != nil || (len(parts[0]) > 1 && parts[0][0] == '0') {
		return invalid("operation ID ordinal")
	}
	return validateSHA256("operation ID digest", parts[1]+":"+parts[2])
}
func (v BlobOID) Validate() error { return validateOID("blob OID", string(v)) }

// ValidateFor additionally requires the OID to have the frozen object
// format's length. It never resolves the object.
func (v BlobOID) ValidateFor(format ObjectFormat) error {
	return validateOIDFor("blob OID", string(v), format)
}

// ObjectOID identifies commits, trees, gitlinks, and observed HEAD objects.
// It is not interchangeable with BlobOID and proves no object existence.
func (v ObjectOID) Validate() error { return validateOID("object OID", string(v)) }
func (v ObjectOID) ValidateFor(format ObjectFormat) error {
	return validateOIDFor("object OID", string(v), format)
}

type ObjectFormat string

const (
	ObjectFormatSHA1   ObjectFormat = "sha1"
	ObjectFormatSHA256 ObjectFormat = "sha256"
)

func (v ObjectFormat) Valid() bool { return v == ObjectFormatSHA1 || v == ObjectFormatSHA256 }

type RefFormat string

const (
	RefFormatFiles    RefFormat = "files"
	RefFormatReftable RefFormat = "reftable"
)

func (v RefFormat) Valid() bool { return v == RefFormatFiles || v == RefFormatReftable }

type InvocationMode string

const (
	InvocationModeLauncher InvocationMode = "launcher"
	InvocationModeDirect   InvocationMode = "direct"
)

func (v InvocationMode) Valid() bool { return v == InvocationModeLauncher || v == InvocationModeDirect }

type RepositoryKind string

const (
	RepositoryKindAbsent         RepositoryKind = "absent"
	RepositoryKindNormal         RepositoryKind = "normal"
	RepositoryKindBare           RepositoryKind = "bare"
	RepositoryKindLinkedWorktree RepositoryKind = "linked_worktree"
	RepositoryKindSubmodule      RepositoryKind = "submodule"
	RepositoryKindNested         RepositoryKind = "nested"
	RepositoryKindAncestor       RepositoryKind = "ancestor"
	RepositoryKindInaccessible   RepositoryKind = "inaccessible"
	RepositoryKindAmbiguous      RepositoryKind = "ambiguous"
)

func (v RepositoryKind) Valid() bool {
	switch v {
	case RepositoryKindAbsent, RepositoryKindNormal, RepositoryKindBare, RepositoryKindLinkedWorktree,
		RepositoryKindSubmodule, RepositoryKindNested, RepositoryKindAncestor, RepositoryKindInaccessible,
		RepositoryKindAmbiguous:
		return true
	default:
		return false
	}
}

type HeadState string

const (
	HeadStateUnborn   HeadState = "unborn"
	HeadStateAttached HeadState = "attached"
	HeadStateDetached HeadState = "detached"
	HeadStateInvalid  HeadState = "invalid"
)

func (v HeadState) Valid() bool {
	return v == HeadStateUnborn || v == HeadStateAttached || v == HeadStateDetached || v == HeadStateInvalid
}

type Strategy string

const (
	StrategyBasic      Strategy = "basic"
	StrategyGitFlow    Strategy = "git-flow"
	StrategyGitHubFlow Strategy = "github-flow"
	StrategyTrunkBased Strategy = "trunk-based"
)

func (v Strategy) Valid() bool {
	return v == StrategyBasic || v == StrategyGitFlow || v == StrategyGitHubFlow || v == StrategyTrunkBased
}

type GitFlowDialect string

const (
	GitFlowDialectAVH  GitFlowDialect = "avh"
	GitFlowDialectNext GitFlowDialect = "git-flow-next"
)

func (v GitFlowDialect) Valid() bool { return v == GitFlowDialectAVH || v == GitFlowDialectNext }

type AuthorizationState string

const (
	AuthorizationStateIssued           AuthorizationState = "issued"
	AuthorizationStateClaimed          AuthorizationState = "claimed"
	AuthorizationStateMutationStarted  AuthorizationState = "mutation_started"
	AuthorizationStateApplied          AuthorizationState = "applied"
	AuthorizationStateFailed           AuthorizationState = "failed"
	AuthorizationStatePartiallyApplied AuthorizationState = "partially_applied"
	AuthorizationStateIndeterminate    AuthorizationState = "state_indeterminate"
)

func (v AuthorizationState) Valid() bool {
	switch v {
	case AuthorizationStateIssued, AuthorizationStateClaimed, AuthorizationStateMutationStarted,
		AuthorizationStateApplied, AuthorizationStateFailed, AuthorizationStatePartiallyApplied,
		AuthorizationStateIndeterminate:
		return true
	default:
		return false
	}
}

func (v AuthorizationState) terminal() bool {
	return v == AuthorizationStateApplied || v == AuthorizationStateFailed ||
		v == AuthorizationStatePartiallyApplied || v == AuthorizationStateIndeterminate
}

type ApplyStatus string

const (
	ApplyStatusApplied          ApplyStatus = "applied"
	ApplyStatusAlreadyApplied   ApplyStatus = "already_applied"
	ApplyStatusRefused          ApplyStatus = "refused"
	ApplyStatusFailed           ApplyStatus = "failed"
	ApplyStatusPartiallyApplied ApplyStatus = "partially_applied"
	ApplyStatusIndeterminate    ApplyStatus = "state_indeterminate"
)

func (v ApplyStatus) Valid() bool {
	switch v {
	case ApplyStatusApplied, ApplyStatusAlreadyApplied, ApplyStatusRefused, ApplyStatusFailed,
		ApplyStatusPartiallyApplied, ApplyStatusIndeterminate:
		return true
	default:
		return false
	}
}

type Reason string

const (
	ReasonInteractiveTerminalRequired            Reason = "interactive_terminal_required"
	ReasonInvalidStrategy                        Reason = "invalid_strategy"
	ReasonMissingRequiredBranch                  Reason = "missing_required_branch"
	ReasonRepositoryAbsent                       Reason = "repository_absent"
	ReasonAncestorRepository                     Reason = "ancestor_repository"
	ReasonRepositoryKindUnsupported              Reason = "repository_kind_unsupported"
	ReasonRepositoryStateIncompatible            Reason = "repository_state_incompatible"
	ReasonWorktreeConfigUnsupported              Reason = "worktree_config_unsupported"
	ReasonProjectIdentityUnavailable             Reason = "project_identity_unavailable"
	ReasonPlanInvalid                            Reason = "plan_invalid"
	ReasonPlanStale                              Reason = "plan_stale"
	ReasonConcurrentChange                       Reason = "concurrent_change"
	ReasonInterrupted                            Reason = "interrupted"
	ReasonAuthorizationInputIncomplete           Reason = "authorization_input_incomplete"
	ReasonAuthorizationIDExists                  Reason = "authorization_id_exists"
	ReasonAuthorizationMissing                   Reason = "authorization_missing"
	ReasonAuthorizationMismatch                  Reason = "authorization_mismatch"
	ReasonAuthorizationExpired                   Reason = "authorization_expired"
	ReasonAuthorizationConsumed                  Reason = "authorization_consumed"
	ReasonAuditUnavailable                       Reason = "audit_unavailable"
	ReasonAuditFailedAfterMutation               Reason = "audit_failed_after_mutation"
	ReasonResourceReleaseFailed                  Reason = "resource_release_failed"
	ReasonLockConflict                           Reason = "lock_conflict"
	ReasonGitCapabilityMissing                   Reason = "git_capability_missing"
	ReasonDevelopmentBranchPendingInitialHistory Reason = "development_branch_pending_initial_history"
	ReasonOutputExists                           Reason = "output_exists"
	ReasonUnsafeOutputPath                       Reason = "unsafe_output_path"
	ReasonOutputFailed                           Reason = "output_failed"
	ReasonOperationFailed                        Reason = "operation_failed"
	ReasonAttributesIncompatible                 Reason = "attributes_incompatible"
	ReasonPathUnrepresentable                    Reason = "path_unrepresentable"
	ReasonPathNormalizationIncompatible          Reason = "path_normalization_incompatible"
	ReasonPathCollision                          Reason = "path_collision"
	ReasonSensitiveContentSuspected              Reason = "sensitive_content_suspected"
	ReasonCommitMessageInvalid                   Reason = "commit_message_invalid"
	ReasonIdentityInvalid                        Reason = "identity_invalid"
	ReasonPlatformUnsupported                    Reason = "platform_unsupported"
	ReasonFilesystemUnsupported                  Reason = "filesystem_unsupported"
	ReasonDubiousOwnership                       Reason = "dubious_ownership"
	ReasonStrategyConflict                       Reason = "strategy_conflict"
	ReasonConfigurationConflict                  Reason = "configuration_conflict"
)

var validReasons = map[Reason]struct{}{
	ReasonInteractiveTerminalRequired: {}, ReasonInvalidStrategy: {}, ReasonMissingRequiredBranch: {},
	ReasonRepositoryAbsent: {}, ReasonAncestorRepository: {}, ReasonRepositoryKindUnsupported: {},
	ReasonRepositoryStateIncompatible: {}, ReasonWorktreeConfigUnsupported: {}, ReasonProjectIdentityUnavailable: {},
	ReasonPlanInvalid: {}, ReasonPlanStale: {}, ReasonConcurrentChange: {}, ReasonInterrupted: {}, ReasonAuthorizationInputIncomplete: {},
	ReasonAuthorizationIDExists: {}, ReasonAuthorizationMissing: {}, ReasonAuthorizationMismatch: {},
	ReasonAuthorizationExpired: {}, ReasonAuthorizationConsumed: {}, ReasonAuditUnavailable: {},
	ReasonAuditFailedAfterMutation: {}, ReasonResourceReleaseFailed: {}, ReasonLockConflict: {},
	ReasonGitCapabilityMissing: {}, ReasonDevelopmentBranchPendingInitialHistory: {}, ReasonOutputExists: {},
	ReasonUnsafeOutputPath: {}, ReasonOutputFailed: {}, ReasonOperationFailed: {}, ReasonAttributesIncompatible: {},
	ReasonPathUnrepresentable: {}, ReasonPathNormalizationIncompatible: {}, ReasonPathCollision: {},
	ReasonSensitiveContentSuspected: {}, ReasonCommitMessageInvalid: {}, ReasonIdentityInvalid: {},
	ReasonPlatformUnsupported: {}, ReasonFilesystemUnsupported: {}, ReasonDubiousOwnership: {},
	ReasonStrategyConflict: {}, ReasonConfigurationConflict: {},
}

func (v Reason) Valid() bool { _, ok := validReasons[v]; return ok }

type ResourceRole string

const (
	ResourceRoleApplyLock       ResourceRole = "apply_lock"
	ResourceRoleIndexLock       ResourceRole = "index_lock"
	ResourceRoleConfigTemporary ResourceRole = "config_temporary"
	ResourceRolePreparedIndex   ResourceRole = "prepared_index"
)

func (v ResourceRole) Valid() bool {
	return v == ResourceRoleApplyLock || v == ResourceRoleIndexLock ||
		v == ResourceRoleConfigTemporary || v == ResourceRolePreparedIndex
}

type ApprovalKind string

const (
	ApprovalKindNormal  ApprovalKind = "normal"
	ApprovalKindIgnored ApprovalKind = "ignored"
)

func (v ApprovalKind) Valid() bool { return v == ApprovalKindNormal || v == ApprovalKindIgnored }

type OperationKind string

const (
	OperationKindAuditWrite                   OperationKind = "audit_write"
	OperationKindAuthorizationTransition      OperationKind = "authorization_transition"
	OperationKindApplyLock                    OperationKind = "apply_lock"
	OperationKindRepositoryInit               OperationKind = "repository_init"
	OperationKindGitConfigWrite               OperationKind = "git_config_write"
	OperationKindCreateProjectConfigDirectory OperationKind = "create_project_config_directory"
	OperationKindProjectConfigWrite           OperationKind = "project_config_write"
	OperationKindInitialCommit                OperationKind = "initial_commit"
	OperationKindInitialRefCAS                OperationKind = "initial_ref_cas"
	OperationKindDevelopmentRefCAS            OperationKind = "development_ref_cas"
	OperationKindPreparedIndex                OperationKind = "prepared_index"
	OperationKindVerification                 OperationKind = "verification"
	OperationKindResourceRelease              OperationKind = "resource_release"
)

func (v OperationKind) Valid() bool {
	switch v {
	case OperationKindAuditWrite, OperationKindAuthorizationTransition, OperationKindApplyLock,
		OperationKindRepositoryInit, OperationKindGitConfigWrite, OperationKindCreateProjectConfigDirectory,
		OperationKindProjectConfigWrite, OperationKindInitialCommit, OperationKindInitialRefCAS,
		OperationKindDevelopmentRefCAS, OperationKindPreparedIndex, OperationKindVerification,
		OperationKindResourceRelease:
		return true
	default:
		return false
	}
}

func ValidateDecimalIdentity(value string) error {
	if value == "0" {
		return nil
	}
	if value == "" || value[0] == '0' {
		return invalid("decimal identity")
	}
	for _, c := range value {
		if c < '0' || c > '9' {
			return invalid("decimal identity")
		}
	}
	return nil
}

func EncodeReversiblePath(path []byte) string { return base64.RawURLEncoding.EncodeToString(path) }

func DecodeReversiblePath(encoded string) ([]byte, error) {
	for _, c := range []byte(encoded) {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return nil, invalid("reversible path alphabet")
		}
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("%w: reversible path: %v", errInvalidModel, err)
	}
	if EncodeReversiblePath(decoded) != encoded {
		return nil, invalid("non-canonical reversible path")
	}
	return decoded, nil
}

type PhysicalProjectIdentity struct {
	physicalPathUTF8    string
	reversiblePathBytes []byte
	deviceDecimal       string
	inodeDecimal        string
	digest              ProjectIdentityDigest
}

func NewPhysicalProjectIdentity(display string, path []byte, device, inode string) (PhysicalProjectIdentity, error) {
	v := PhysicalProjectIdentity{
		physicalPathUTF8:    display,
		reversiblePathBytes: cloneSlice(path),
		deviceDecimal:       device,
		inodeDecimal:        inode,
		digest:              ComputeProjectIdentityDigest(path, device, inode),
	}
	return v, v.Validate()
}

func ComputeProjectIdentityDigest(path []byte, device, inode string) ProjectIdentityDigest {
	h := sha256.New()
	_, _ = h.Write(path)
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(device))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(inode))
	return ProjectIdentityDigest(fmt.Sprintf("sha256:%x", h.Sum(nil)))
}

func (v PhysicalProjectIdentity) Validate() error {
	if len(v.reversiblePathBytes) == 0 {
		return invalid("physical project path")
	}
	if utf8.Valid(v.reversiblePathBytes) {
		if v.physicalPathUTF8 != string(v.reversiblePathBytes) {
			return invalid("physical project display path")
		}
	} else if v.physicalPathUTF8 != "" {
		return invalid("non-UTF-8 physical project display path")
	}
	if err := ValidateDecimalIdentity(v.deviceDecimal); err != nil {
		return err
	}
	if err := ValidateDecimalIdentity(v.inodeDecimal); err != nil {
		return err
	}
	if err := v.digest.Validate(); err != nil || v.digest != ComputeProjectIdentityDigest(v.reversiblePathBytes, v.deviceDecimal, v.inodeDecimal) {
		return invalid("physical project identity digest")
	}
	return nil
}

// IsZero reports whether v is the unset identity used for optional members.
func (v PhysicalProjectIdentity) IsZero() bool {
	return v.physicalPathUTF8 == "" && len(v.reversiblePathBytes) == 0 && v.deviceDecimal == "" &&
		v.inodeDecimal == "" && v.digest == ""
}

func (v PhysicalProjectIdentity) PhysicalPathUTF8() string { return v.physicalPathUTF8 }
func (v PhysicalProjectIdentity) ReversiblePathBytes() []byte {
	return cloneSlice(v.reversiblePathBytes)
}
func (v PhysicalProjectIdentity) DeviceDecimal() string         { return v.deviceDecimal }
func (v PhysicalProjectIdentity) InodeDecimal() string          { return v.inodeDecimal }
func (v PhysicalProjectIdentity) Digest() ProjectIdentityDigest { return v.digest }
