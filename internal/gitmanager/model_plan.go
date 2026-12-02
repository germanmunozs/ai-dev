package gitmanager

import (
	"crypto/sha256"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type PartialEffectClassification string

const (
	PartialEffectNone            PartialEffectClassification = "none"
	PartialEffectAtomic          PartialEffectClassification = "atomic"
	PartialEffectPartialPossible PartialEffectClassification = "partial_possible"
)

func (v PartialEffectClassification) Valid() bool {
	return v == PartialEffectNone || v == PartialEffectAtomic || v == PartialEffectPartialPossible
}

type RecoveryInstruction string

const (
	RecoveryNotApplicable            RecoveryInstruction = "not_applicable"
	RecoverySupervisedReconciliation RecoveryInstruction = "supervised_reconciliation"
)

func (v RecoveryInstruction) Valid() bool {
	return v == RecoveryNotApplicable || v == RecoverySupervisedReconciliation
}

// DerivedOperation is one planner-regenerated operation. Runtime apply IDs,
// owner tokens, PIDs, audit timestamps, and temporary paths never appear in
// it, and an operation read from an input file is never dispatched directly.
type DerivedOperation struct {
	OperationID                 OperationID
	Ordinal                     uint64
	Kind                        OperationKind
	EnvironmentProfile          string
	StdinDigest                 ContentDigest
	TargetIdentity              string
	PartialEffectClassification PartialEffectClassification
	RecoveryInstruction         RecoveryInstruction
	exactArgv                   []string
	preconditions               []Condition
	affectedPaths               []ObservedPath
	affectedRefs                []ObservedRef
	affectedConfigKeys          []string
	expectedEffects             []Condition
	expectedPostconditions      []Condition
	failureOutcomes             []Reason
	temporaryResourceRoles      []ResourceRole
}

type DerivedOperationInput struct {
	OperationID                 OperationID
	Ordinal                     uint64
	Kind                        OperationKind
	ExactArgv                   []string
	EnvironmentProfile          string
	StdinDigest                 ContentDigest
	TargetIdentity              string
	Preconditions               []Condition
	AffectedPaths               []ObservedPath
	AffectedRefs                []ObservedRef
	AffectedConfigKeys          []string
	ExpectedEffects             []Condition
	ExpectedPostconditions      []Condition
	FailureOutcomes             []Reason
	PartialEffectClassification PartialEffectClassification
	RecoveryInstruction         RecoveryInstruction
	TemporaryResourceRoles      []ResourceRole
}

func NewDerivedOperation(in DerivedOperationInput) (DerivedOperation, error) {
	v := DerivedOperation{
		OperationID:                 in.OperationID,
		Ordinal:                     in.Ordinal,
		Kind:                        in.Kind,
		EnvironmentProfile:          in.EnvironmentProfile,
		StdinDigest:                 in.StdinDigest,
		TargetIdentity:              in.TargetIdentity,
		PartialEffectClassification: in.PartialEffectClassification,
		RecoveryInstruction:         in.RecoveryInstruction,
		exactArgv:                   cloneSlice(in.ExactArgv),
		preconditions:               cloneSlice(in.Preconditions),
		affectedPaths:               cloneSlice(in.AffectedPaths),
		affectedRefs:                cloneSlice(in.AffectedRefs),
		affectedConfigKeys:          cloneSlice(in.AffectedConfigKeys),
		expectedEffects:             cloneSlice(in.ExpectedEffects),
		expectedPostconditions:      cloneSlice(in.ExpectedPostconditions),
		failureOutcomes:             cloneSlice(in.FailureOutcomes),
		temporaryResourceRoles:      cloneSlice(in.TemporaryResourceRoles),
	}
	return v, v.Validate()
}

func (v DerivedOperation) Validate() error {
	if err := v.OperationID.Validate(); err != nil {
		return err
	}
	if !v.Kind.Valid() || !v.PartialEffectClassification.Valid() || !v.RecoveryInstruction.Valid() || len(v.preconditions) == 0 {
		return invalid("derived operation")
	}
	if !strings.HasPrefix(string(v.OperationID), strconv.FormatUint(v.Ordinal, 10)+":") {
		return invalid("operation ordinal")
	}
	// Only verification is effect-free; everything else declares what it
	// changes and how it can fail.
	verification := v.Kind == OperationKindVerification
	if verification != (len(v.expectedEffects) == 0) || verification != (v.PartialEffectClassification == PartialEffectNone) ||
		(!verification && len(v.failureOutcomes) == 0) {
		return invalid("operation effects")
	}
	if (v.PartialEffectClassification == PartialEffectNone) != (v.RecoveryInstruction == RecoveryNotApplicable) {
		return invalid("operation recovery instruction")
	}
	// A Git invocation is exact argv under a named environment profile;
	// neither appears without the other. Only a Git invocation reads stdin,
	// and its exact bytes are bound by digest (O-T011-1).
	if (len(v.exactArgv) > 0) != (v.EnvironmentProfile != "") {
		return invalid("operation argv and environment profile")
	}
	if v.StdinDigest != "" {
		if len(v.exactArgv) == 0 {
			return invalid("operation stdin without Git invocation")
		}
		if err := v.StdinDigest.Validate(); err != nil {
			return err
		}
	}
	for _, argument := range v.exactArgv {
		if strings.ContainsRune(argument, 0) {
			return invalid("operation argv")
		}
	}
	for _, role := range v.temporaryResourceRoles {
		if !role.Valid() {
			return invalid("operation temporary resource role")
		}
	}
	for _, reason := range v.failureOutcomes {
		if !reason.Valid() {
			return invalid("operation failure outcome")
		}
	}
	for _, key := range v.affectedConfigKeys {
		if err := validateConfigKey(key); err != nil {
			return err
		}
	}
	return firstError(
		validateOpaque("operation target identity", v.TargetIdentity),
		validateEach(v.preconditions),
		validateEach(v.expectedEffects),
		validateEach(v.expectedPostconditions),
		validateEach(v.affectedPaths),
		validateEach(v.affectedRefs),
	)
}

func (v DerivedOperation) ExactArgv() []string           { return cloneSlice(v.exactArgv) }
func (v DerivedOperation) Preconditions() []Condition    { return cloneSlice(v.preconditions) }
func (v DerivedOperation) AffectedPaths() []ObservedPath { return cloneSlice(v.affectedPaths) }
func (v DerivedOperation) AffectedRefs() []ObservedRef   { return cloneSlice(v.affectedRefs) }
func (v DerivedOperation) AffectedConfigKeys() []string  { return cloneSlice(v.affectedConfigKeys) }
func (v DerivedOperation) ExpectedEffects() []Condition  { return cloneSlice(v.expectedEffects) }
func (v DerivedOperation) ExpectedPostconditions() []Condition {
	return cloneSlice(v.expectedPostconditions)
}
func (v DerivedOperation) FailureOutcomes() []Reason { return cloneSlice(v.failureOutcomes) }
func (v DerivedOperation) TemporaryResourceRoles() []ResourceRole {
	return cloneSlice(v.temporaryResourceRoles)
}

type ProhibitedOperation string

// prohibitedOperationCatalogue is the closed, ordered minimum every plan
// lists completely (SCHEMA-103B-11).
var prohibitedOperationCatalogue = []ProhibitedOperation{
	"push", "fetch", "pull", "merge", "rebase", "tag_mutation", "remote_mutation", "branch_delete",
	"branch_rename", "reset", "checkout", "switch", "stash", "gc", "amend", "automatic_restore",
	"submodule_mutation", "linked_worktree_mutation", "git_flow_hooks", "git_flow_feature_finish",
}

func (v ProhibitedOperation) Valid() bool { return containsValue(prohibitedOperationCatalogue, v) }

// ProhibitedOperations returns the complete catalogue in its fixed order.
func ProhibitedOperations() []ProhibitedOperation { return cloneSlice(prohibitedOperationCatalogue) }

type RecoveryPolicy string

// RecoveryPolicySupervisedReconciliation is the only recovery policy: no
// automatic rollback, retry, repair, or cleanup ever runs.
const RecoveryPolicySupervisedReconciliation RecoveryPolicy = "supervised_reconciliation"

// GitInitializationPlanSchema is the only accepted plan schema version.
const GitInitializationPlanSchema = "ai-dev.git-init-plan/v1"

// GitInitializationPlan separates excluded metadata (IDs and timestamps)
// from the covered members that determine PlanDigest.
type GitInitializationPlan struct {
	SchemaVersion          string
	PlanID                 PlanID
	GeneratedAt            time.Time
	ExpiresAt              time.Time // zero when the plan does not expire
	InspectionID           InspectionID
	InspectedAt            time.Time
	ImmutableIntent        ImmutableIntent
	PreconditionSnapshot   PreconditionSnapshot
	RecoveryPolicy         RecoveryPolicy
	PlanDigest             PlanDigest
	derivedOperations      []DerivedOperation
	expectedPostconditions []Condition
	prohibitedOperations   []ProhibitedOperation
	partialEffectPoints    []OperationID
}

type GitInitializationPlanInput struct {
	SchemaVersion          string
	PlanID                 PlanID
	GeneratedAt            time.Time
	ExpiresAt              time.Time
	InspectionID           InspectionID
	InspectedAt            time.Time
	ImmutableIntent        ImmutableIntent
	PreconditionSnapshot   PreconditionSnapshot
	DerivedOperations      []DerivedOperation
	ExpectedPostconditions []Condition
	ProhibitedOperations   []ProhibitedOperation
	PartialEffectPoints    []OperationID
	RecoveryPolicy         RecoveryPolicy
	PlanDigest             PlanDigest
}

func NewGitInitializationPlan(in GitInitializationPlanInput) (GitInitializationPlan, error) {
	v := GitInitializationPlan{
		SchemaVersion:          in.SchemaVersion,
		PlanID:                 in.PlanID,
		GeneratedAt:            in.GeneratedAt,
		ExpiresAt:              in.ExpiresAt,
		InspectionID:           in.InspectionID,
		InspectedAt:            in.InspectedAt,
		ImmutableIntent:        in.ImmutableIntent,
		PreconditionSnapshot:   in.PreconditionSnapshot,
		RecoveryPolicy:         in.RecoveryPolicy,
		PlanDigest:             in.PlanDigest,
		derivedOperations:      cloneSlice(in.DerivedOperations),
		expectedPostconditions: cloneSlice(in.ExpectedPostconditions),
		prohibitedOperations:   cloneSlice(in.ProhibitedOperations),
		partialEffectPoints:    cloneSlice(in.PartialEffectPoints),
	}
	return v, v.Validate()
}

func (v GitInitializationPlan) Validate() error {
	if err := CheckLimit(LimitDerivedOperations, int64(len(v.derivedOperations))); err != nil {
		return err
	}
	postconditions := int64(len(v.expectedPostconditions))
	for _, operation := range v.derivedOperations {
		postconditions += int64(len(operation.expectedPostconditions))
	}
	if err := CheckLimit(LimitPostconditions, postconditions); err != nil {
		return err
	}
	if v.SchemaVersion != GitInitializationPlanSchema || len(v.derivedOperations) == 0 || len(v.expectedPostconditions) == 0 ||
		v.GeneratedAt.IsZero() || v.InspectedAt.IsZero() || v.RecoveryPolicy != RecoveryPolicySupervisedReconciliation {
		return invalid("initialization plan")
	}
	if !v.ExpiresAt.IsZero() && !v.ExpiresAt.After(v.GeneratedAt) {
		return invalid("initialization plan expiration")
	}
	if err := firstError(
		v.PlanID.Validate(),
		v.InspectionID.Validate(),
		v.ImmutableIntent.Validate(),
		v.PreconditionSnapshot.Validate(),
		v.PlanDigest.Validate(),
		validateEach(v.expectedPostconditions),
	); err != nil {
		return err
	}
	if v.ImmutableIntent.DevelopmentBase != v.PreconditionSnapshot.DevelopmentBase {
		return invalid("plan development base")
	}
	if len(v.prohibitedOperations) != len(prohibitedOperationCatalogue) {
		return invalid("plan prohibited operations")
	}
	for i, operation := range v.prohibitedOperations {
		if operation != prohibitedOperationCatalogue[i] {
			return invalid("plan prohibited operations")
		}
	}
	// Partial-effect points are exactly the operations that can leave an
	// effect behind, in plan order.
	var points []OperationID
	for i, operation := range v.derivedOperations {
		if operation.Ordinal != uint64(i) {
			return invalid("operation order")
		}
		if err := operation.Validate(); err != nil {
			return err
		}
		if operation.PartialEffectClassification != PartialEffectNone {
			points = append(points, operation.OperationID)
		}
	}
	if len(points) != len(v.partialEffectPoints) {
		return invalid("plan partial-effect points")
	}
	for i, point := range points {
		if v.partialEffectPoints[i] != point {
			return invalid("plan partial-effect points")
		}
	}
	// Identifiers and the digest are derived values: a plan whose stored
	// values differ from their recomputation was not produced by the planner.
	for _, operation := range v.derivedOperations {
		id, err := deriveOperationID(operation.Ordinal, operation.Kind, operation.exactArgv, operation.EnvironmentProfile,
			operation.StdinDigest, operation.TargetIdentity, operation.preconditions, operation.expectedEffects,
			operation.PartialEffectClassification, v.PreconditionSnapshot.EnvironmentProfile)
		if err != nil {
			return err
		}
		if id != operation.OperationID {
			return invalid("operation ID derivation")
		}
	}
	covered, err := CanonicalCoveredPlan(v)
	if err != nil {
		return err
	}
	if PlanDigest(fmt.Sprintf("sha256:%x", sha256.Sum256(covered))) != v.PlanDigest {
		return invalid("plan digest")
	}
	return nil
}

func (v GitInitializationPlan) DerivedOperations() []DerivedOperation {
	return cloneSlice(v.derivedOperations)
}
func (v GitInitializationPlan) ExpectedPostconditions() []Condition {
	return cloneSlice(v.expectedPostconditions)
}
func (v GitInitializationPlan) ProhibitedOperations() []ProhibitedOperation {
	return cloneSlice(v.prohibitedOperations)
}
func (v GitInitializationPlan) PartialEffectPoints() []OperationID {
	return cloneSlice(v.partialEffectPoints)
}
