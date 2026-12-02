package gitmanager

import (
	"time"
)

// GitAuthorization is local supervised mutation authority for at most one
// mutation sequence. DeclaredOperator is a label, not an authentication.
type GitAuthorization struct {
	SchemaVersion           string
	AuthorizationID         AuthorizationID
	PlanDigest              PlanDigest
	ProjectIdentity         PhysicalProjectIdentity
	Strategy                Strategy
	GitFlowDialect          GitFlowDialect
	InitialCommitAuthorized bool
	DeclaredOperator        string
	IssuedAt                time.Time
	ExpiresAt               time.Time // zero when the authorization does not expire
	State                   AuthorizationState
	StateVersion            uint64
	OwnerApplyID            ApplyID
	TerminalResultDigest    ContentDigest
	PreviousAuthorizationID AuthorizationID
	PreviousApplyID         ApplyID
	PreviousPlanDigest      PlanDigest
	authorizedOperationIDs  []OperationID
	authorizedRefs          []ObservedRef
	authorizedConfigKeys    []string
	approvedFiles           []AuthorizedFile
	transitionHistory       []AuthorizationTransition
}

// AuthorizationTransition is one immutable history entry. OwnerApplyID is
// the apply attempt that performed the transition.
type AuthorizationTransition struct {
	From         AuthorizationState
	To           AuthorizationState
	StateVersion uint64
	OwnerApplyID ApplyID
}

type GitAuthorizationInput struct {
	SchemaVersion           string
	AuthorizationID         AuthorizationID
	PlanDigest              PlanDigest
	ProjectIdentity         PhysicalProjectIdentity
	AuthorizedOperationIDs  []OperationID
	Strategy                Strategy
	GitFlowDialect          GitFlowDialect
	AuthorizedRefs          []ObservedRef
	AuthorizedConfigKeys    []string
	InitialCommitAuthorized bool
	ApprovedFiles           []AuthorizedFile
	DeclaredOperator        string
	IssuedAt                time.Time
	ExpiresAt               time.Time
	State                   AuthorizationState
	StateVersion            uint64
	OwnerApplyID            ApplyID
	TerminalResultDigest    ContentDigest
	PreviousAuthorizationID AuthorizationID
	PreviousApplyID         ApplyID
	PreviousPlanDigest      PlanDigest
	TransitionHistory       []AuthorizationTransition
}

func NewGitAuthorization(in GitAuthorizationInput) (GitAuthorization, error) {
	v := GitAuthorization{
		SchemaVersion:           in.SchemaVersion,
		AuthorizationID:         in.AuthorizationID,
		PlanDigest:              in.PlanDigest,
		ProjectIdentity:         in.ProjectIdentity,
		Strategy:                in.Strategy,
		GitFlowDialect:          in.GitFlowDialect,
		InitialCommitAuthorized: in.InitialCommitAuthorized,
		DeclaredOperator:        in.DeclaredOperator,
		IssuedAt:                in.IssuedAt,
		ExpiresAt:               in.ExpiresAt,
		State:                   in.State,
		StateVersion:            in.StateVersion,
		OwnerApplyID:            in.OwnerApplyID,
		TerminalResultDigest:    in.TerminalResultDigest,
		PreviousAuthorizationID: in.PreviousAuthorizationID,
		PreviousApplyID:         in.PreviousApplyID,
		PreviousPlanDigest:      in.PreviousPlanDigest,
		authorizedOperationIDs:  cloneSlice(in.AuthorizedOperationIDs),
		authorizedRefs:          cloneSlice(in.AuthorizedRefs),
		authorizedConfigKeys:    cloneSlice(in.AuthorizedConfigKeys),
		approvedFiles:           cloneSlice(in.ApprovedFiles),
		transitionHistory:       cloneSlice(in.TransitionHistory),
	}
	return v, v.Validate()
}

func (v GitAuthorization) Validate() error {
	if v.SchemaVersion == "" || !v.State.Valid() || v.StateVersion == 0 || !v.Strategy.Valid() ||
		len(v.authorizedOperationIDs) == 0 || v.IssuedAt.IsZero() {
		return invalid("authorization")
	}
	if v.GitFlowDialect != "" && (v.Strategy != StrategyGitFlow || !v.GitFlowDialect.Valid()) {
		return invalid("authorization Git Flow dialect")
	}
	if !v.ExpiresAt.IsZero() && !v.ExpiresAt.After(v.IssuedAt) {
		return invalid("authorization expiration")
	}
	if v.InitialCommitAuthorized != (len(v.approvedFiles) > 0) {
		return invalid("authorization initial commit approvals")
	}
	for _, key := range v.authorizedConfigKeys {
		if err := validateConfigKey(key); err != nil {
			return err
		}
	}
	if err := firstError(
		v.AuthorizationID.Validate(),
		v.PlanDigest.Validate(),
		v.ProjectIdentity.Validate(),
		validateOpaque("declared operator", v.DeclaredOperator),
		validateEach(v.authorizedOperationIDs),
		validateEach(v.authorizedRefs),
		validateAuthorizedFiles(v.approvedFiles),
	); err != nil {
		return err
	}
	// A reconciliation authorization links to all three prior identifiers.
	linked := v.PreviousAuthorizationID != "" || v.PreviousApplyID != "" || v.PreviousPlanDigest != ""
	if linked {
		if err := firstError(v.PreviousAuthorizationID.Validate(), v.PreviousApplyID.Validate(), v.PreviousPlanDigest.Validate()); err != nil {
			return err
		}
		if v.PreviousAuthorizationID == v.AuthorizationID {
			return invalid("self-linked authorization")
		}
	}
	if v.State.terminal() {
		if err := v.TerminalResultDigest.Validate(); err != nil {
			return invalid("terminal authorization")
		}
	} else if v.TerminalResultDigest != "" {
		return invalid("premature terminal digest")
	}
	return validateAuthorizationHistory(v.State, v.StateVersion, v.OwnerApplyID, v.transitionHistory)
}

// Transition returns the authorization that results from applying req. It
// reports ErrAuthorizationConflict when the compared state, version, or
// owner differs, and never mutates v.
func (v GitAuthorization) Transition(req AuthorizationTransitionRequest) (GitAuthorization, error) {
	if err := req.Validate(); err != nil {
		return GitAuthorization{}, err
	}
	if req.AuthorizationID != v.AuthorizationID || req.ProjectIdentityDigest != v.ProjectIdentity.Digest() ||
		req.ExpectedState != v.State || req.ExpectedVersion != v.StateVersion || req.ExpectedOwner != v.OwnerApplyID {
		return GitAuthorization{}, ErrAuthorizationConflict
	}
	next := v
	next.State = req.To
	next.StateVersion = v.StateVersion + 1
	next.OwnerApplyID = req.Owner
	if req.To == AuthorizationStateIssued {
		next.OwnerApplyID = "" // a clean pre-mutation release leaves no owner
	}
	next.TerminalResultDigest = req.TerminalResultDigest
	next.transitionHistory = append(cloneSlice(v.transitionHistory), AuthorizationTransition{
		From: v.State, To: req.To, StateVersion: next.StateVersion, OwnerApplyID: req.Owner,
	})
	return next, next.Validate()
}

func (v GitAuthorization) AuthorizedOperationIDs() []OperationID {
	return cloneSlice(v.authorizedOperationIDs)
}
func (v GitAuthorization) AuthorizedRefs() []ObservedRef   { return cloneSlice(v.authorizedRefs) }
func (v GitAuthorization) AuthorizedConfigKeys() []string  { return cloneSlice(v.authorizedConfigKeys) }
func (v GitAuthorization) ApprovedFiles() []AuthorizedFile { return cloneSlice(v.approvedFiles) }
func (v GitAuthorization) TransitionHistory() []AuthorizationTransition {
	return cloneSlice(v.transitionHistory)
}

// validateAuthorizationHistory replays the history from the initial issued
// state. The owner of a transition is the attempt that performed it, so it
// may only change on the claim and on a proven orphan reassignment.
func validateAuthorizationHistory(state AuthorizationState, version uint64, owner ApplyID, history []AuthorizationTransition) error {
	current, currentVersion, currentOwner := AuthorizationStateIssued, uint64(1), ApplyID("")
	for _, transition := range history {
		if transition.From != current || transition.StateVersion != currentVersion+1 ||
			transition.OwnerApplyID.Validate() != nil || !authorizationTransitionAllowed(transition.From, transition.To) {
			return invalid("authorization transition history")
		}
		reassignment := transition.From == AuthorizationStateClaimed && transition.To == AuthorizationStateClaimed
		if current != AuthorizationStateIssued && reassignment == (transition.OwnerApplyID == currentOwner) {
			return invalid("authorization transition owner")
		}
		current, currentVersion, currentOwner = transition.To, transition.StateVersion, transition.OwnerApplyID
		if current == AuthorizationStateIssued {
			currentOwner = ""
		}
	}
	if current != state || currentVersion != version {
		return invalid("authorization state history")
	}
	if owner != currentOwner {
		return invalid("authorization owner")
	}
	return nil
}

func authorizationTransitionAllowed(from, to AuthorizationState) bool {
	switch from {
	case AuthorizationStateIssued:
		return to == AuthorizationStateClaimed
	case AuthorizationStateClaimed:
		return to == AuthorizationStateIssued || to == AuthorizationStateClaimed || to == AuthorizationStateMutationStarted
	case AuthorizationStateMutationStarted:
		return to.terminal()
	default:
		return false
	}
}
