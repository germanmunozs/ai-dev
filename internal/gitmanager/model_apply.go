package gitmanager

import (
	"sort"
	"time"
)

type GitApplyAttempt struct {
	SchemaVersion      string
	ApplyID            ApplyID
	AuthorizationID    AuthorizationID
	DeclaredPlanDigest PlanDigest
	ProjectIdentity    PhysicalProjectIdentity
	StartedAt          time.Time
	InvocationMode     InvocationMode
	ResultStatus       ApplyStatus
	ResultReason       Reason
}

func (v GitApplyAttempt) Validate() error {
	if v.SchemaVersion == "" || v.StartedAt.IsZero() || !v.InvocationMode.Valid() {
		return invalid("apply attempt")
	}
	if err := v.ApplyID.Validate(); err != nil {
		return err
	}
	if v.AuthorizationID != "" {
		if err := v.AuthorizationID.Validate(); err != nil {
			return err
		}
	}
	if v.DeclaredPlanDigest != "" {
		if err := v.DeclaredPlanDigest.Validate(); err != nil {
			return err
		}
	}
	if !v.ProjectIdentity.IsZero() {
		if err := v.ProjectIdentity.Validate(); err != nil {
			return err
		}
	}
	if v.ResultStatus != "" && !v.ResultStatus.Valid() {
		return invalid("attempt result status")
	}
	if v.ResultReason != "" && (!v.ResultReason.Valid() || v.ResultStatus == "") {
		return invalid("attempt result reason")
	}
	return nil
}

const SecondaryFailurePhaseResourceRelease = "resource_release"

// SecondaryFailure records one failed owned-resource release. It never
// contains a temporary path, token, descriptor, secret, or file content.
type SecondaryFailure struct {
	Code              Reason
	Phase             string
	ResourceRole      ResourceRole
	OperationID       OperationID
	FailureClass      string
	OwnershipVerified bool
	AuditRecordDigest ContentDigest
	ReleaseOrdinal    uint64
}

func (v SecondaryFailure) Validate() error {
	if v.Code != ReasonResourceReleaseFailed || v.Phase != SecondaryFailurePhaseResourceRelease || !v.ResourceRole.Valid() ||
		validateOpaque("secondary failure class", v.FailureClass) != nil {
		return invalid("secondary failure")
	}
	if v.OperationID != "" {
		if err := v.OperationID.Validate(); err != nil {
			return err
		}
	}
	if v.AuditRecordDigest != "" {
		if err := v.AuditRecordDigest.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func secondaryFailureLess(a, b SecondaryFailure) bool {
	if a.ReleaseOrdinal != b.ReleaseOrdinal {
		return a.ReleaseOrdinal < b.ReleaseOrdinal
	}
	return a.ResourceRole < b.ResourceRole
}

// SortSecondaryFailures orders by planned release ordinal, then resource role.
func SortSecondaryFailures(values []SecondaryFailure) {
	sort.SliceStable(values, func(i, j int) bool { return secondaryFailureLess(values[i], values[j]) })
}

// SecurityFinding identifies a high-risk category without the matched bytes.
type SecurityFinding struct {
	Path     ObservedPath
	Category string
}

func (v SecurityFinding) Validate() error {
	return firstError(v.Path.Validate(), validateOpaque("security finding category", v.Category))
}

// GitApplyResult is the result of one apply invocation. Status is derived
// from verified effects; Reason is the single primary cause and never
// substitutes for it. DurableAuthorizationState is empty only for a refusal
// that never resolved an authorization.
type GitApplyResult struct {
	SchemaVersion             string
	ApplyID                   ApplyID
	AuthorizationID           AuthorizationID
	PlanID                    PlanID
	PlanDigest                PlanDigest
	Status                    ApplyStatus
	Reason                    Reason
	DurableAuthorizationState AuthorizationState
	ExitCode                  int
	PriorAuthorizationState   AuthorizationState
	BeforeSnapshotDigest      ContentDigest
	AfterSnapshotDigest       ContentDigest
	FailedOperationID         OperationID
	CommitOID                 ObjectOID
	IndexTreeOID              ObjectOID
	DevelopmentBranchCreated  bool
	AuditStatus               string
	RecoveryRequired          bool
	secondaryFailures         []SecondaryFailure
	completedOperationIDs     []OperationID
	notStartedOperationIDs    []OperationID
	indeterminateOperationIDs []OperationID
	verifiedEffects           []Condition
	warnings                  []string
	findings                  []SecurityFinding
}

type GitApplyResultInput struct {
	SchemaVersion             string
	ApplyID                   ApplyID
	AuthorizationID           AuthorizationID
	PlanID                    PlanID
	PlanDigest                PlanDigest
	Status                    ApplyStatus
	Reason                    Reason
	DurableAuthorizationState AuthorizationState
	ExitCode                  int
	SecondaryFailures         []SecondaryFailure
	PriorAuthorizationState   AuthorizationState
	BeforeSnapshotDigest      ContentDigest
	AfterSnapshotDigest       ContentDigest
	CompletedOperationIDs     []OperationID
	FailedOperationID         OperationID
	NotStartedOperationIDs    []OperationID
	IndeterminateOperationIDs []OperationID
	VerifiedEffects           []Condition
	CommitOID                 ObjectOID
	IndexTreeOID              ObjectOID
	DevelopmentBranchCreated  bool
	AuditStatus               string
	Warnings                  []string
	Findings                  []SecurityFinding
	RecoveryRequired          bool
}

func NewGitApplyResult(in GitApplyResultInput) (GitApplyResult, error) {
	v := GitApplyResult{
		SchemaVersion:             in.SchemaVersion,
		ApplyID:                   in.ApplyID,
		AuthorizationID:           in.AuthorizationID,
		PlanID:                    in.PlanID,
		PlanDigest:                in.PlanDigest,
		Status:                    in.Status,
		Reason:                    in.Reason,
		DurableAuthorizationState: in.DurableAuthorizationState,
		ExitCode:                  in.ExitCode,
		PriorAuthorizationState:   in.PriorAuthorizationState,
		BeforeSnapshotDigest:      in.BeforeSnapshotDigest,
		AfterSnapshotDigest:       in.AfterSnapshotDigest,
		FailedOperationID:         in.FailedOperationID,
		CommitOID:                 in.CommitOID,
		IndexTreeOID:              in.IndexTreeOID,
		DevelopmentBranchCreated:  in.DevelopmentBranchCreated,
		AuditStatus:               in.AuditStatus,
		RecoveryRequired:          in.RecoveryRequired,
		secondaryFailures:         cloneSlice(in.SecondaryFailures),
		completedOperationIDs:     cloneSlice(in.CompletedOperationIDs),
		notStartedOperationIDs:    cloneSlice(in.NotStartedOperationIDs),
		indeterminateOperationIDs: cloneSlice(in.IndeterminateOperationIDs),
		verifiedEffects:           cloneSlice(in.VerifiedEffects),
		warnings:                  cloneSlice(in.Warnings),
		findings:                  cloneSlice(in.Findings),
	}
	return v, v.Validate()
}

func (v GitApplyResult) Validate() error {
	if v.SchemaVersion == "" || !v.Status.Valid() || (v.Reason != "" && !v.Reason.Valid()) {
		return invalid("apply result")
	}
	if err := firstError(v.ApplyID.Validate(), validateOpaque("apply result audit status", v.AuditStatus)); err != nil {
		return err
	}
	// Only a refusal may lack an authorization; every other status reports
	// on an authorization that was bound to a plan digest.
	if v.AuthorizationID == "" {
		if v.Status != ApplyStatusRefused || v.DurableAuthorizationState != "" || v.PriorAuthorizationState != "" {
			return invalid("apply result without authorization")
		}
	} else {
		if err := v.AuthorizationID.Validate(); err != nil {
			return err
		}
		if !v.DurableAuthorizationState.Valid() || !resultStateCompatible(v.Status, v.DurableAuthorizationState) {
			return invalid("result durable state")
		}
		if v.Status != ApplyStatusRefused && v.PlanDigest == "" {
			return invalid("apply result plan digest")
		}
	}
	if v.PriorAuthorizationState != "" && !v.PriorAuthorizationState.Valid() {
		return invalid("apply result prior authorization state")
	}
	for _, check := range []struct {
		present  bool
		validate func() error
	}{
		{v.PlanID != "", v.PlanID.Validate},
		{v.PlanDigest != "", v.PlanDigest.Validate},
		{v.BeforeSnapshotDigest != "", v.BeforeSnapshotDigest.Validate},
		{v.AfterSnapshotDigest != "", v.AfterSnapshotDigest.Validate},
		{v.FailedOperationID != "", v.FailedOperationID.Validate},
		{v.CommitOID != "", v.CommitOID.Validate},
		{v.IndexTreeOID != "", v.IndexTreeOID.Validate},
	} {
		if check.present {
			if err := check.validate(); err != nil {
				return err
			}
		}
	}
	if err := firstError(
		validateEach(v.secondaryFailures),
		validateEach(v.findings),
		validateEach(v.verifiedEffects),
		validateLabels("apply result warning", v.warnings),
	); err != nil {
		return err
	}
	for i := 1; i < len(v.secondaryFailures); i++ {
		if secondaryFailureLess(v.secondaryFailures[i], v.secondaryFailures[i-1]) {
			return invalid("secondary failure order")
		}
	}
	// An operation has exactly one outcome within a result.
	seen := make(map[OperationID]bool)
	for _, ids := range [][]OperationID{v.completedOperationIDs, v.notStartedOperationIDs, v.indeterminateOperationIDs} {
		for _, id := range ids {
			if id.Validate() != nil || seen[id] {
				return invalid("apply result operation ID")
			}
			seen[id] = true
		}
	}
	if seen[v.FailedOperationID] {
		return invalid("failed operation ID outcome")
	}
	if !resultReasonCompatible(v.Status, v.Reason, len(v.secondaryFailures) > 0) {
		return invalid("result reason/status")
	}
	return validateResultExit(v.Status, v.Reason, v.ExitCode, len(v.secondaryFailures) > 0)
}

func (v GitApplyResult) SecondaryFailures() []SecondaryFailure {
	return cloneSlice(v.secondaryFailures)
}
func (v GitApplyResult) CompletedOperationIDs() []OperationID {
	return cloneSlice(v.completedOperationIDs)
}
func (v GitApplyResult) NotStartedOperationIDs() []OperationID {
	return cloneSlice(v.notStartedOperationIDs)
}
func (v GitApplyResult) IndeterminateOperationIDs() []OperationID {
	return cloneSlice(v.indeterminateOperationIDs)
}
func (v GitApplyResult) VerifiedEffects() []Condition { return cloneSlice(v.verifiedEffects) }
func (v GitApplyResult) Warnings() []string           { return cloneSlice(v.warnings) }
func (v GitApplyResult) Findings() []SecurityFinding  { return cloneSlice(v.findings) }

func resultReasonCompatible(status ApplyStatus, reason Reason, secondary bool) bool {
	if reason == "" {
		return status == ApplyStatusApplied || status == ApplyStatusAlreadyApplied
	}
	if reason == ReasonAuditFailedAfterMutation {
		return status == ApplyStatusIndeterminate
	}
	if reason == ReasonDevelopmentBranchPendingInitialHistory {
		return status == ApplyStatusApplied
	}
	if reason == ReasonOutputFailed {
		return status != ApplyStatusRefused
	}
	if reason == ReasonResourceReleaseFailed {
		return secondary && status != ApplyStatusRefused
	}
	if reason == ReasonOperationFailed {
		return status == ApplyStatusFailed || status == ApplyStatusPartiallyApplied || status == ApplyStatusIndeterminate
	}
	// An interrupt (INT-01) is a refusal before the mutation intent and,
	// after it, a cause whose effects are classified like a concurrent
	// change.
	if reason == ReasonConcurrentChange || reason == ReasonInterrupted {
		return status == ApplyStatusRefused || status == ApplyStatusFailed || status == ApplyStatusPartiallyApplied || status == ApplyStatusIndeterminate
	}
	// All remaining normative reasons describe refusal before mutation.
	return status == ApplyStatusRefused
}

func resultStateCompatible(status ApplyStatus, state AuthorizationState) bool {
	switch status {
	case ApplyStatusApplied, ApplyStatusAlreadyApplied:
		return state == AuthorizationStateApplied
	case ApplyStatusRefused:
		return state == AuthorizationStateIssued || state == AuthorizationStateClaimed || state == AuthorizationStateMutationStarted || state.terminal()
	case ApplyStatusFailed:
		return state == AuthorizationStateFailed
	case ApplyStatusPartiallyApplied:
		return state == AuthorizationStatePartiallyApplied
	case ApplyStatusIndeterminate:
		return state == AuthorizationStateIndeterminate || state == AuthorizationStateMutationStarted || state == AuthorizationStateClaimed
	default:
		return false
	}
}

func validateResultExit(status ApplyStatus, reason Reason, exit int, secondary bool) error {
	if secondary {
		if exit == 1 {
			return nil
		}
		return invalid("secondary exit")
	}
	if reason == ReasonOutputFailed {
		if exit == 2 {
			return nil
		}
		return invalid("output failure exit")
	}
	if status == ApplyStatusApplied || status == ApplyStatusAlreadyApplied {
		if reason != "" && reason != ReasonDevelopmentBranchPendingInitialHistory {
			return invalid("success reason")
		}
		if exit != 0 {
			return invalid("success exit")
		}
		return nil
	}
	if reason == "" {
		return invalid("missing failure reason")
	}
	usage := reason == ReasonInteractiveTerminalRequired || reason == ReasonInvalidStrategy || reason == ReasonMissingRequiredBranch || reason == ReasonOutputExists || reason == ReasonUnsafeOutputPath
	want := 1
	if usage {
		want = 2
	}
	if exit != want {
		return invalid("failure exit")
	}
	return nil
}
