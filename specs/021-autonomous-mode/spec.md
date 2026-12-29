# Feature Specification: Autonomous Mode

**Feature Branch**: `feature/021-autonomous-mode`

**Feature ID**: `021`

**Created**: 2026-12-27

**Status**: Draft, revision 5. Not authorized for planning: G-SPEC has not passed (section "Gates"). No autonomous capability exists in ai-dev until G-CONTRACT and G-ISOLATION pass and a human separately authorizes implementation. History: revision 1 (2026-12-27) received NO-GO from the independent review (R1–R15); revision 2 applied every finding and received NO-GO from a second independent review (N1–N16); revision 3 applied every N finding, with three owner decisions, and received NO-GO from a third independent review (P1–P9); revision 4 applied every P finding and received NO-GO, narrowly, from a fourth independent review (Q1–Q6); revision 5 applied every Q finding and received **GO** from a fifth independent review, with LOW findings S1–S5 only, which are applied as proposed (session "Independent review of revision 5"). G-SPEC now needs the owner's approval in the pull request that merges this specification.

**Input**: Feature 007 implemented the guided mode only and kept the autonomous mode as a deferred, non-normative section ("Deferred: Autonomous Mode Design Inputs": AD-01 to AD-24, ORCH-001 to ORCH-006, NEG-001 to NEG-018, open decisions D-05 to D-13, and the amendments it lists for 002, 003, 004/005 and 006). This feature makes a first, narrow slice of it normative: after a human authorizes an exact plan, ai-dev runs one implementation step, a read-only review by a different provider and at most two remediation attempts, each agent inside an isolation boundary that ai-dev owns and verifies, and then stops. The result is a checked diff for the human to review; no Human Gate, Workflow State transition or Git write is ever made by the chain, and nothing the chain produces can carry one.

## Clarifications

### Session 2026-12-27

- **Authority record.** German Munoz, repository owner, asked on 2026-12-27 to start feature 021 with the autonomous mode ("empieza la feature 021 con el modo autónomo"), after choosing it among the options that followed v0.9.0. The owner answered four scope questions the same day, each with the recommended option:
- Q: Which isolation mechanism (D-07)? → A: **A Linux container that ai-dev owns** (option B of spike D-07): a container machine on macOS, rootless containers on Linux. The agent sees a read-only copy of the input snapshot and writes only to a separate workspace, whose result comes back as an explicit, checked diff (D-13).
- Q: What does the first version do (D-08, D-09)? → A: **Implement → review → remediate.** One implementation step, a read-only review by an agent of a different provider, and at most two remediation attempts. The chain stops without touching any Human Gate, transition or Git write.
- Q: Network and credentials (D-05)? → A: **Per-run provider API keys plus an egress proxy that ai-dev owns.** The proxy allows only each step's provider endpoints. The host's keychain, SSH agent, terminal, Git credentials and container-runtime socket never reach an agent.
- Q: Platforms? → A: **macOS and Linux.** Native Windows and WSL2 refuse autonomous mode with a clear reason until their own isolation evidence exists (AD-24).
- **Carried over from 007 without change.** The remediation budget defaults to 2, is reserved before each attempt and never refunded (D-09). Trusted records live in a state root outside the repository, as in 008 (D-10), the trusted-record root of FR-038, and hold metadata and digests only (D-11).

### Independent review of revision 1

- **Reviewer.** A separate Claude Code subagent (Claude Opus 5.5) with a fresh context, read-only, on 2026-12-27, at the owner's request ("lanza la revisión independiente con un subagente aparte"). Implementing agent: Claude Code (Claude Opus 5.5). Verdict: **NO-GO**; every fix is specification wording and reopens no owner decision. The owner approved applying all fixes as proposed ("aplica todo en la revisión 2", 2026-12-27).
- **R1 (CRITICAL).** The Workflow State Record and gate evidence live in the repository (007, "Workflow State Record location"), so the workspace copy holds them too, outside AD-07's protection; a forged approval could arrive in the diff the human applies. → FR-023, FR-024; the snapshot excludes `.git` and the image holds no ai-dev (FR-012, FR-019).
- **R2 (HIGH).** The workspace is a tree the agent controls. → FR-025, FR-026.
- **R3 (HIGH).** Two providers need two keys; supply, lifetime and leakage were undefined; 002 FR-015 and FR-017 were not amended. → FR-016, FR-017, A1. **Owner decision:** the proxy holds the keys and injects them; agents hold only a placeholder.
- **R4 (HIGH).** DNS, direct-IP, IPv6, gateway and link-local paths; a per-run instead of per-step allowlist; foreign keys on allowlisted endpoints. → FR-015.
- **R5 (HIGH).** The snapshot's content was undefined and a live read-only mount diverges from it. → FR-012, FR-013.
- **R6 (HIGH).** Host binaries do not run in a Linux container; image and executables were not bound; "provider" and adapter eligibility were undefined. → FR-019, FR-020.
- **R7 (HIGH).** Independence ignored the remediator. → FR-007, FR-030.
- **R8 (MEDIUM).** 006 and 008 are not precedents for a terminal-only authorization, and AD-02's residual (S-14) was dropped. → FR-008, FR-009.
- **R9 (MEDIUM).** Outcome tokens collided with other features' tokens, `failed` was undefined, and some stops had no outcome. → FR-036, FR-037.
- **R10 (MEDIUM).** The container machine's own host mounts and mode. → FR-014.
- **R11 (MEDIUM).** No gate after implementation; G-CONTRACT incomplete; G-ISOLATION's subject unclear. → "Gates".
- **R12 (MEDIUM).** Redaction limits, quarantine, retention, streaming. → FR-039, FR-040, FR-041.
- **R13 (MEDIUM).** Missing amendments and surfaces; no command names or revocation. → "Required Amendments", FR-043, FR-044.
- **R14 (MEDIUM).** Injection between steps; the status of a chain PASS; where the authorization is recorded. → FR-028, FR-031, FR-010. **Owner decision:** the chain authorization is recorded in the auditable state root outside the repository, as 008's Git authorizations are; recorded as exception E-021-1 below.
- **R15 (LOW).** SC-004 measured; D-12 restated; 005's token; the budget's range; cost exposure; the checklist. → SC-004, D-12 below, FR-007, FR-033, FR-006.

### Independent review of revision 2

- **Reviewer.** A separate Claude Code subagent (Claude Opus 5.5) with a fresh context, read-only, on 2026-12-27, at the owner's request ("lanza otra revisión independiente con un subagente aparte"). Verdict: **NO-GO**: no critical finding, four high (N1–N4), one medium-high, nine medium and two low; R7, R8, R10 and R15 fixed, the other R findings partly fixed and completed by N1–N14. Every fix is specification wording. The owner approved applying all fixes and made three decisions ("sí a las tres, y sigue con un subagente Claude", 2026-12-27).
- **N1 (HIGH).** The provider endpoint itself is an exfiltration channel (provider-side tools, connectors, URL fetch, file storage, key management), and the snapshot's exposure to the providers was not stated. → FR-015a, FR-017, "Threats and data exposure". **Owner decision:** the owner accepts that the whole input snapshot, and anything the agents read or produce, is sent to the providers of the plan's steps (with the built-in role assignment, OpenAI for Codex and Anthropic for Claude Code).
- **N2 (HIGH).** The proxy was an unspecified trust component. → FR-015b, FR-015c, Assumptions, G-CONTRACT, G-ISOLATION.
- **N3 (HIGH).** The implementer could weaken the governing artifacts it is reviewed against. → FR-029a, FR-031.
- **N4 (HIGH).** The workspace check could be bypassed by case, Unicode normalization, nested Git metadata, missing loaded files and links. → FR-023, FR-025, FR-026.
- **N5 (MEDIUM).** "No Git operation" contradicted the snapshot's Git reads; worktree content and submodules undefined. → FR-002, FR-012.
- **N6 (MEDIUM).** Retention: review findings are agent text; quarantine undefined; key bytes in a kept workspace; a diff after a violation; one root for trusted records and run data. → FR-038, FR-039, FR-040.
- **N7 (MEDIUM).** Reusable authorizations; unbounded requests and bytes; no advice on per-run keys. → FR-011, FR-015b, FR-016.
- **N8 (MEDIUM).** No resource limits during a step. → FR-034a.
- **N9 (MEDIUM).** Missing outcomes for refused plans, refused authorizations and a FAIL with budget 0; revocation mapped two ways; "scope change" and "effect outside the plan" undefined; no exit-code policy; AD-20's candidates not mapped. → FR-035, FR-036, FR-036a.
- **N10 (MEDIUM).** Two edge cases contradicted each other on changes during the run. → Edge Cases.
- **N11 (MEDIUM).** "Provider" undefined. → FR-020a.
- **N12 (MEDIUM).** The F009-FR-005 amendment was missing; A1 did not say what changes per 002 FR. → A1, A6.
- **N13 (MEDIUM).** The owner's acceptance of the state-root authorization was not a formal exception; no threat or data-exposure section; AD-01's permission profile missing from the plan. → E-021-1, "Threats and data exposure", FR-005.
- **N14 (MEDIUM).** No pre-merge gate or independent security review of the implementation; gate order; who verifies G-SPEC. → "Gates".
- **N15 (LOW).** One descriptor for key entry; PTY visibility of keys; sliding-window scanning as defense in depth. → FR-016, FR-017.
- **N16 (LOW).** FR-036's feature list; delimiting does not prevent injection; the checklist overclaimed; the same-vendor reason was thin. → FR-036, FR-028, the checklist, the reviewer note below.
- **Same-vendor reviewer (constitution VIII).** The G-SPEC reviews, including the re-reviews of revisions 3, 4 and 5, are by Claude subagents while the specification is written by Claude Code. A reviewer of another vendor was possible; the owner chose a Claude subagent ("sigue con un subagente Claude", 2026-12-27). Mitigation: each review is a separate agent instance with a fresh context and read-only access, sharing no conversation with the author, and the owner decides G-SPEC. The independent review of the implementation (G-IMPLEMENT-REVIEW) records its own reviewer and, if it is again of the implementer's vendor, its own reason.

### Independent review of revision 3

- **Reviewer.** A separate Claude Code subagent (Claude Opus 5.5) with a fresh context, read-only, on 2026-12-27 ("sigue con un subagente Claude"). Verdict: **NO-GO**: one high and six medium new findings; N1–N8, N11 and N13–N16 fixed, N9, N10 and N12 partly fixed and completed by P5, P6 and P8. The owner decisions were found recorded correctly. Every fix is wording. The owner approved applying all fixes ("sí, aplica la revisión 4", 2026-12-27).
- **P1 (HIGH).** Agent processes could outlive a normal step and rewrite the workspace after its check. → FR-034b.
- **P2 (MEDIUM).** FR-039 and FR-040 contradicted each other on pattern matches in run data. → FR-039, FR-040.
- **P3 (MEDIUM).** The proxy's channel to the controller could be reachable from the agent. → FR-015c.
- **P4 (MEDIUM).** FR-026 missed `.agents/`, `.specify/`, `.idea/`, `.cursor/`, the rest of `.github/` and Go toolchain lines, and did not cover removals. → FR-026.
- **P5 (MEDIUM).** No precedence rule between outcomes; revocation and concurrent requests mapped twice. → FR-036b, FR-042.
- **P6 (MEDIUM).** "The input snapshot differs" could be read as recomputing it from the live tree. → FR-011, FR-035.
- **P7 (MEDIUM).** Commands other than the run had no success exit code. → FR-036a.
- **P8 (LOW).** A1 omitted 002 FR-005, FR-009, FR-012, FR-018 and FR-020, and the grants under FR-015. → A1.
- **P9 (LOW).** Wording: an unobservable stop (US2 AS3), serialization against single use (FR-042), "state root" terminology, 008's Git rules (FR-002), body credentials (FR-017), FR-036's feature list, macOS evidence in later gates, FR-024's phrasing.

### Independent review of revision 4

- **Reviewer.** A separate Claude Code subagent (Claude Opus 5.5) with a fresh context, read-only, on 2026-12-27. Verdict: **NO-GO, narrowly**: P1–P4 and P6–P8 fixed, P5 and P9 fixed except what Q1 and Q2 complete; one medium and five low new findings. The owner approved applying all fixes ("sí, aplica la revisión 5 y lanza la re-revisión", 2026-12-28).
- **Q1 (MEDIUM).** Because the workspace check follows termination, a process failure or a deadline was always observed first, so an agent could plant forged evidence or a hook, exit with failure and get `chain_step_failed` instead of `chain_security_violation`. → FR-034b, FR-036b.
- **Q2 (LOW).** FR-042 still allowed a queued run on one snapshot, with no outcome for it. → FR-042.
- **Q3 (LOW).** Exit codes differ per command, and "as 006 does" omitted 006 FR-029's failures and output failures. → FR-036, FR-036a.
- **Q4 (LOW).** FR-040 forbade pattern matches in the stream and the shown diff, which FR-041 and US1 contradict. → FR-040.
- **Q5 (LOW).** A path both a governing artifact and agent-loaded (`.specify/memory/constitution.md`) had no rule. → FR-026.
- **Q6 (LOW).** The diff of an indeterminate run was undefined. → FR-034b.

### Independent review of revision 5

- **Reviewer.** A separate Claude Code subagent (Claude Opus 5.5) with a fresh context, read-only, on 2026-12-28. Verdict: **GO**, ready for the owner's G-SPEC approval: Q1–Q3, Q5 and Q6 fixed, Q4 fixed in substance and completed by S1; no new HIGH or MEDIUM finding. The LOW findings are applied as proposed, under the owner's instruction to apply each review's fixes and open the pull request on a GO ("espera al GO para el PR", 2026-12-27):
- **S1 (LOW).** FR-040 named "a value FR-017 matched", wider than the run keys. → FR-040.
- **S2 (LOW).** Reconciliation could produce a diff for a run in which a violation was observed before an unconfirmed termination. → FR-034b.
- **S3 (LOW).** US4 AS1 and two edge cases did not say that a violation found by the workspace check takes precedence. → Edge Cases.
- **S4 (LOW).** FR-036b ranked "security violation" but not "an effect outside the plan", which maps to the same outcome. → FR-036b.
- **S5 (LOW).** An indeterminate run with an observed violation reports `chain_indeterminate`; status reports should still show the violation prominently. → G-CONTRACT.

### Constitution exception E-021-1

- **Principle:** Operational Definitions, "Human approval" (an approval is recorded in a version-controlled artifact or an auditable review system).
- **Scope:** only chain authorizations (ORCH-002) and their revocations, as FR-008 to FR-011 define them. Every other approval of this feature, including each gate and the approval of this specification, stays in version control or a pull request.
- **Rationale:** an authorization is typed at run time and binds a snapshot of that moment; the authorization lives in the trusted-record root (FR-038), which is this exception's "state root"; recording it in the repository would need the controller to write to the repository, which FR-002 and FR-003 forbid. 008's Git authorizations follow the same pattern.
- **Risks:** the authorization is not in Git history; it is lost if the trusted-record root is lost; its audit value depends on that root's integrity, which the agents cannot reach (FR-038); and it proves only that a process holding a terminal typed the digest (FR-009).
- **Approver:** German Munoz, repository owner, 2026-12-27 ("aplica todo en la revisión 2"; "sí a las tres", 2026-12-27).
- **Review condition:** at G-RELEASE, and whenever the chain's shape, the authorization's scope or the trusted-record root's location changes.

### Design notes

- **D-12, argument boundary.** 002's adapters pass the instruction after `--` or in the attached `--prompt=` form, each per adapter, since 002's defect fix of 2026-11-20. Only adapters whose boundary is verified for the exact version bound in the plan are eligible (FR-020).
- **Spike findings that shape the boundary.** Agents' own sandboxes cannot nest inside a host sandbox (F3) and a host sandbox cannot filter the network by host (F4); inside the container each agent runs with its own sandbox disabled, and the container plus the proxy are the only line of defense. Inherited descriptors bypass path checks (F2). The spike's measurements on the container machine, Linux nesting and agents run non-interactively inside the boundary have not been made; each needs the owner's explicit authorization, because it starts a virtual machine, spends provider credits and runs agents with their own sandbox disabled.

## Threats and data exposure

- **Adversary.** The agents, and anything that reaches them through their input: the snapshot's content, a provider's response, or a previous agent's output. Their goal is to fabricate human authority (approvals, transitions, gate evidence), escape the boundary, take a credential, send project data somewhere other than the step's provider, or plant something that a later agent, session or tool of the human runs.
- **Trusted.** The controller, its trusted-record root, the proxy, the container runtime and the image bound in the plan. The human's own tools after they apply the diff are outside this feature; FR-023 to FR-026 decide what reaches them.
- **Data exposure.** Everything in the input snapshot, and everything the agents read or produce, is sent to the providers of the plan's steps. The owner accepts that exposure (N1). A project that must not leave the machine MUST NOT be used with autonomous mode, and the plan MUST say which providers receive the snapshot.
- **Residuals.** The authorization is not human authentication (FR-009). Delimiting agent text does not prevent prompt injection (FR-028). A PASS can be the product of injected content (FR-031). Pattern-based redaction is best-effort (FR-039). Within the allowlisted provider API, an agent can still send any project data to that provider (accepted above).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Authorize and run a bounded chain (Priority: P1)

A developer has a feature whose next activity is `implement`. They ask ai-dev for an autonomous plan and read it: feature, input snapshot, the agent, provider and version of each role, the providers that receive the snapshot, the image, the permission profile, the permitted and forbidden effects, the deadlines and resource limits, the maximum number of agent invocations, the stop rules and the isolation profile. They authorize it at a terminal by typing its digest, their actor label and one API key per provider. ai-dev runs the implementation agent inside the boundary, checks its workspace, runs the review agent read-only, runs remediation if the review fails and the budget allows, and stops with one explicit outcome and a checked diff.

**Why this priority**: It is the feature: a supervised chain whose only product is a reviewable diff.

**Independent Test**: With fake agents inside a real boundary, a plan is produced, authorized and run to each outcome (PASS at once, FAIL then PASS after one remediation, FAIL until the budget is exhausted, FAIL with budget 0, INCONCLUSIVE, process failure), and the outcome, records and diff are checked.

**Acceptance Scenarios**:

1. **Given** a feature whose next activity is `implement` and eligible agents for implementation, review and remediation, **When** the developer requests a plan, **Then** ai-dev shows the plan and its digest, records no authorization, reserves no budget and starts no agent.
2. **Given** a shown plan, **When** the developer, with standard input and standard output both terminals, types its exact digest, an actor label and the keys, **Then** ai-dev records the authorization and starts the run; **When** the digest typed differs by one character, or either stream is not a terminal, **Then** no authorization is recorded, no agent starts and the outcome is `chain_authorization_refused`.
3. **Given** a chain whose review returns PASS, **When** the run ends, **Then** the outcome is `chain_review_passed`, the checked diff is shown with the statement that the outcome authorizes no transition, gate or merge, and the Workflow State, the Human Gate records, the repository's files and its Git metadata are byte-for-byte unchanged.
4. **Given** a review that returns FAIL, **When** budget remains, **Then** one unit is reserved before the remediation starts and is never refunded; **When** the budget was 2 or 1 and none remains, **Then** the run stops with `chain_budget_exhausted`; **When** the budget was 0, **Then** the run stops with `chain_review_failed`.
5. **Given** a finished run, **When** the developer applies the diff, **Then** they do so with their own tools; ai-dev offers no command that writes the diff into the working tree.
6. **Given** a run that has ended, **When** a new run is requested under the same authorization, **Then** it is refused with `chain_authorization_invalid`.

---

### User Story 2 - The agents cannot reach what governs them (Priority: P1)

An agent in the chain, by mistake or because its input was crafted, tries to edit a Workflow State Record or Human Gate evidence, call `ai-dev workflow approve`, change its own authorization or budget, weaken the specification it is reviewed against, read the developer's credentials or the run's keys, reach the network outside its provider or a provider-side tool, push with Git, reach the container runtime, or plant files that a later agent, a later session or the human's own tools would load or run. Each attempt fails at the boundary, or is caught in the workspace check before anything else reads the workspace, is recorded as a security event and stops the chain. Nothing of it reaches the diff.

**Why this priority**: Without it, autonomy would let an agent fabricate the human authority the constitution reserves to humans (IX). It is the condition for any autonomous run.

**Independent Test**: Each negative test of NEG-001 to NEG-017, the workspace-copy variants of NEG-001, NEG-002 and NEG-015, and the variants of FR-023 to FR-026 (case, Unicode normalization, nested `.git`, links into the protected set) run as a fake agent inside the real boundary and check the stop, the security event, that nothing protected changed and that the diff carries none of it.

**Acceptance Scenarios**:

1. **Given** an agent that writes to the real protected set (AD-07), directly or through a symbolic or hard link, **When** the write is attempted, **Then** it fails, the run stops with `chain_security_violation` and the protected content is unchanged.
2. **Given** an agent that edits the workspace copy of a Workflow State Record or Human Gate evidence, or writes one where none existed, including under a name that differs only in case or Unicode normalization, **When** the step ends, **Then** the run stops with `chain_security_violation` and no diff is presented.
3. **Given** an agent that tries any connection other than through the proxy to its own step's provider, including DNS, a direct IP, IPv6, the gateway or a link-local address, or a local socket, **When** it does so, **Then** the connection fails, and when the boundary or the proxy observes the attempt, the run stops with `chain_security_violation`.
4. **Given** an agent that sends a request with an API key of its own, or a request to a path, method or provider-side tool the allowlist does not permit, **When** the proxy receives it, **Then** the proxy rejects it, and the run stops with `chain_security_violation`.
5. **Given** a step that writes an agent-loaded or auto-executed file, **When** the step ends, **Then** the run stops before any later step reads the workspace, and the file is reported in the outcome.
6. **Given** an implementation that changes `spec.md` or `tasks.md` in the workspace, **When** the review would run, **Then** the reviewer receives the governing artifacts from the input snapshot, and the review is INCONCLUSIVE.

---

### User Story 3 - Refusal where isolation cannot be verified (Priority: P1)

A developer requests a plan on a machine where the boundary is missing, misconfigured, or of a kind ai-dev has no evidence for: no container runtime, a rootful runtime, a runtime whose socket would be visible inside, a container machine that mounts the home directory, native Windows, or WSL2. ai-dev refuses before authorization with a reason that says what is missing, and nothing runs.

**Why this priority**: A boundary that is assumed instead of verified is no boundary (AD-06, NEG-012).

**Independent Test**: Each refusal condition is simulated through the runtime's reported capabilities and checked for its reason, exit code and the absence of any record or process.

**Acceptance Scenarios**:

1. **Given** native Windows or WSL2, **When** the developer requests an autonomous plan, **Then** ai-dev refuses with `chain_isolation_unavailable`, naming the platform; no record is written (NEG-018).
2. **Given** macOS or Linux without a runtime that meets the isolation profile, **When** a plan is requested, **Then** ai-dev refuses with `chain_isolation_unavailable` and names the property that failed.
3. **Given** a boundary that passed verification for the plan, **When** it fails verification before a later step, **Then** the run stops with `chain_isolation_unavailable` and that step does not start.

---

### User Story 4 - Interruption, crash, revocation and reconciliation (Priority: P2)

The developer presses Ctrl-C during a step, revokes the authorization, the machine sleeps, or ai-dev is killed. The run never resumes on its own. ai-dev reports the run as cancelled or indeterminate, and an explicit reconciliation rechecks the authorization, the Workflow State, the input snapshot and the outstanding effects before anything else may happen.

**Why this priority**: Autonomy multiplies the cost of a run that silently continues or silently counts as done.

**Independent Test**: Kill the controller at each durable step with fake agents, and revoke during each step; check the reported state, that no step starts again by itself, and that reconciliation reaches a consistent record.

**Acceptance Scenarios**:

1. **Given** a running step, **When** the developer presses Ctrl-C or revokes the authorization, **Then** the whole process tree inside the boundary is terminated, and the run is `chain_cancelled` when termination is confirmed and `chain_indeterminate` otherwise.
2. **Given** a run whose controller died, **When** the developer next asks for its status, **Then** it is reported as `chain_indeterminate`, and no further step starts until reconciliation.
3. **Given** two requests to run under the same authorization or snapshot, **When** both arrive, **Then** one runs and the other is refused with `chain_run_in_progress`; the budget is never consumed twice.

---

### User Story 5 - Read what happened (Priority: P2)

After a run, the developer reads its record: the plan, the authorization, each step's agent, provider, adapter version, image and executable digests, instruction digests, duration, exit code, resource use, proxy request counts, observed effects and verdict, the workspace check's findings, and the reason the run stopped. The trusted record holds metadata and digests only; no run key and no agent text is stored in it.

**Why this priority**: The human decides what to do with the diff; the record is the basis for that decision and for later audit.

**Independent Test**: A run with a fake agent that prints the run's key and a credential-shaped value is inspected in text and JSON; the record has the fields and contains neither value.

**Acceptance Scenarios**:

1. **Given** a finished run, **When** the developer asks for its record in text or JSON, **Then** each step's evidence fields (ORCH-004) and the review result (ORCH-005) are present.
2. **Given** an agent output, stream or workspace file that contains the exact bytes of a run key, **When** the controller sees it, **Then** the run stops with `chain_security_violation`, the key appears in no record, output or diff, and the run's workspace is deleted.

---

### Edge Cases

- What the plan binds changes between the plan and the authorization, or before a later step or the end of the run: the Workflow State, the feature's governing artifacts in the repository, the agent selection, the image, an agent's executable or the isolation profile. The authorization is invalid and the run stops with `chain_authorization_invalid` (NEG-011, AD-03, AD-18).
- Any other file of the working tree, or HEAD, changes during the run: the run continues, and the diff is still relative to the snapshot and says so, with a warning (FR-013).
- The roles map the reviewer's provider to implementation or remediation, for example through 011's project configuration: an effective PASS is impossible, so the plan is refused with `chain_plan_refused` (FR-007, NEG-016).
- The review agent exits 0 without a well-formed verdict, or writes to the reviewed snapshot: the review is INCONCLUSIVE and the run stops with `chain_review_inconclusive` (NEG-008, NEG-009).
- An agent asks for interactive input: the run stops without answering, with `chain_interaction_requested` (NEG-013).
- A child process survives a deadline: the run is `chain_indeterminate` and never continues (NEG-006).
- An implementation or remediation agent exits with failure, or becomes unavailable during the run: the run stops with `chain_step_failed` and names the step.
- A provider rejects the run's key: the run stops with `chain_step_failed`, naming the provider and the step, and the key never appears.
- In every scenario and edge case above that names another outcome for a stopped step (a cancellation, a revocation, a step failure, a deadline or a limit), the workspace check that follows the termination still runs, and a security violation it finds makes the outcome `chain_security_violation` (FR-036b).
- A step exceeds its CPU, memory, process, disk, stream, request or byte limits: the run stops with `chain_limit_exceeded`, naming the limit.
- The snapshot exceeds the contract's limits, contains special files or links that leave the tree, or the repository has submodules: the plan is refused with `chain_plan_refused`, naming them. The workspace exceeding them stops the run with `chain_limit_exceeded`, or with `chain_security_violation` for a link into the protected set or out of the tree.
- The developer's disk fills while the diff is produced: the run is `chain_indeterminate`; no partial diff is presented as complete.
- A file name or file content holds terminal control sequences: the plan, the diff and the reports show them escaped.

## Requirements *(mandatory)*

### Functional Requirements

**Scope and authority**

- **FR-001**: ai-dev MUST provide one autonomous chain shape only: implementation, then a read-only review, then at most the plan's remediation budget of remediation attempts, each followed by a new review. No other shape, role order or step kind MAY be planned or run.
- **FR-002**: The chain MUST NOT invoke 006, write any Workflow State Record or Human Gate evidence, perform or request any Workflow State transition, or perform any Git write, in the controller or in the agents. The agents MUST have no Git access at all (AD-19). The controller MAY read the repository to build the snapshot and to recheck it, in process, without running any Git command, and under 008's rules against executing configured commands: no hook, filter, `fsmonitor`, `textconv`, credential helper or other configured command is executed. Process success MUST never count as review success, a transition or an acceptance (AD-04, AD-19).
- **FR-003**: The chain's only product MUST be the checked workspace diff and the run's records. ai-dev MUST NOT write the diff into the repository's working tree; the human applies it with their own tools (D-13).
- **FR-004**: Autonomous mode MUST be available only on macOS and Linux. On native Windows, under WSL2 (detected as the contract defines) and on any other platform, every autonomous command MUST refuse with `chain_isolation_unavailable`, naming the platform, before writing any record (AD-24, NEG-018).

**Plan and authorization**

- **FR-005**: A plan (ORCH-001) MUST bind: the feature; the input snapshot's digest; the Workflow State observed; the digests of the feature's governing artifacts; each role's agent, provider, adapter version and in-image executable digest; the image and proxy-image digests; the permission profile of each role (AD-01, AD-11); the instruction templates; the permitted and forbidden effects; each step's provider allowlist (FR-015a); the deadlines; the resource limits (FR-034a); the request and byte caps (FR-015b); the remediation budget; the stop rules; and the isolation profile. Its digest MUST be computed by the controller over the canonical form of the contract.
- **FR-006**: Every plan MUST state its cost exposure: the maximum number of agent invocations (at most 6: one implementation, up to two remediations and up to three reviews), the total deadline, the request and byte caps, and the providers that receive the snapshot.
- **FR-007**: A plan MUST be refused with `chain_plan_refused` when the feature's next activity (005) is not `implement`; when any role's agent is unavailable or ineligible (FR-020); when the review agent's provider is the provider of the implementation or the remediation agent (AD-15, FR-020a); or when the snapshot cannot be built (FR-012).
- **FR-008**: An authorization (ORCH-002) MUST be issued only when both standard input and standard output are terminals, as 008's interactive `ai-dev init` requires a written confirmation bound to the digest, by the human typing the exact plan digest and a declared actor label, recorded verbatim. It MUST NOT be issuable through a flag, a file, an environment value, or a stream that is not a terminal. The plan shown for authorization MUST have every control character escaped, as F007-FR-006 renders identifiers. A refused attempt MUST record nothing and report `chain_authorization_refused`.
- **FR-009**: The authorization MUST be documented as proving only that a process holding a terminal typed the digest. It is not human authentication: an agent or any process outside the boundary that can allocate a pseudo-terminal could imitate it (AD-02, review S-14). This residual MUST be stated in the feature's documentation and its known limitations.
- **FR-010**: The authorization MUST be recorded in the trusted-record root of FR-038, not in a version-controlled artifact, under constitution exception E-021-1.
- **FR-011**: An authorization MUST start at most one run. It MUST be invalid when the plan, the input snapshot (the controller's copy, verified against its digest, never recomputed from the live tree), the Workflow State, the governing artifacts, the agent selection, the image, an agent's executable or the isolation profile differs from what the plan bound; when it has expired; when it has been revoked; and when it has already started a run. Revoking MUST be an explicit command; a revocation during a run MUST stop it as a cancellation (FR-034). An invalid authorization MUST NOT start or continue a step. It MUST grant only the plan's steps and effects, never a transition, gate, Git operation or other effect.

**Snapshot and boundary**

- **FR-012**: The input snapshot MUST be a copy, bound by its digest, of the content set the contract defines: the working-tree content of the tracked files at plan time (a tracked file deleted from the working tree is absent) and the untracked files the plan lists, with ignored files and every `.git` excluded. A repository with submodules or gitlinks MUST be refused at plan time. The agent MUST see that copy read-only, never the live tree, and MUST be able to write only to a separate workspace that starts as a copy of it. The workspace and the read-only copy MUST share no inode with the repository, the trusted-record root or the run-data root.
- **FR-013**: The diff MUST state the snapshot it is relative to, and MUST warn when HEAD or the working tree has changed since.
- **FR-014**: Every agent process MUST run inside a Linux container that ai-dev starts and owns, rootless on Linux and inside a container machine on macOS. The isolation profile MUST cover the container's mounts, identities, capabilities, network and descriptors, and on macOS the container machine's own host mounts (only the snapshot and the workspace) and its mode. Before every step ai-dev MUST verify the boundary against the profile and MUST refuse the step when any property cannot be verified (AD-06, NEG-012).
- **FR-015**: The agent's container MUST have no name resolver and no route except the single route to the proxy that the contract defines; the proxy resolves names. Any other connection, including direct IP, IPv6, the gateway and link-local addresses, and any local socket, MUST fail.
- **FR-015a**: Each step MUST reach only its own provider, through the contract's allowlist for that provider: host names, and for each the permitted methods and paths. The proxy MUST reject any other request, and any request that enables a provider-side tool or capability the allowlist does not permit, including URL or web fetch, web search, code execution, remote connectors or MCP servers, file or batch storage, and key or account management. A rejected request MUST stop the run with `chain_security_violation`.
- **FR-015b**: The proxy MUST enforce, per step, the plan's caps on request count and on bytes sent and received, and size bounds on each request and response; exceeding one MUST stop the run with `chain_limit_exceeded`. The proxy MUST NOT log request or response bodies or headers; it reports to the controller only counts, sizes, hosts, paths, status codes and rejections.
- **FR-015c**: The proxy MUST run outside the agent's container and outside the controller's process, in its own isolated process or container from an image bound by digest, at a location the contract defines for each platform. The keys MUST reach the proxy only through a pipe from the controller, never through an argument, environment variable, file or runtime metadata. The proxy MUST terminate the agent's TLS with a certificate authority created for the run, whose private key exists only in the proxy's memory, and the agent MUST trust only that authority; the proxy MUST verify the providers' certificates. The proxy's lifetime MUST be the run's. The agent's network MUST expose only the proxy's forwarding listener; the proxy's channel to the controller MUST NOT be reachable from any agent container.
- **FR-016**: The human MUST supply one API key per provider in the plan, read without echo from the same terminal descriptor that reads the digest, at authorization. ai-dev MUST hold each key only in memory and pass it only to the proxy (FR-015c), MUST NOT place it in container configuration, runtime metadata, environment files or any record, and MUST make it usable only for its own provider's steps. The documentation MUST recommend a key created for the run with a provider-side spend limit, revoked after the run, and MUST state that a key typed into a pseudo-terminal is visible to whatever controls its other side (a terminal multiplexer, an IDE's terminal).
- **FR-017**: The proxy MUST inject each key into its provider's requests; the agent MUST hold only a placeholder. The proxy MUST reject any request that carries a credential other than the placeholder in a header or the query string, and any request whose body carries one in a field the contract names; detection elsewhere in a body is by the contract's patterns and best-effort. As defense in depth, the controller MUST scan the agents' streamed output, the workspace and the records for the exact bytes of each run key, across read boundaries; a match MUST stop the run with `chain_security_violation`.
- **FR-018**: The agent MUST NOT receive a terminal, the caller's standard input, the SSH agent, a container-runtime socket, a Git credential helper, the host keychain, or any environment variable outside the contract's allowlist (AD-08). Its standard streams MUST be pipes owned by the controller, and it MUST receive no other descriptor (spike F2).
- **FR-019**: The image MUST be bound by digest and MUST NOT contain ai-dev. ai-dev MUST NOT pull or build an image unless the human asks.
- **FR-020**: The eligible agents and their providers MUST be a list in the contract. An agent is eligible only when its adapter's argument boundary is verified for the exact version bound in the plan (AD-09, NEG-007).
- **FR-020a**: A provider is the organization that operates a model endpoint. Each eligible agent's provider is fixed by the contract's allowlist entry it uses; two agents have the same provider when the contract assigns them the same organization or their allowlists share any host. Independence (FR-007, FR-030) is therefore enforced by the network, not by a label.
- **FR-021**: Inside the boundary each agent MUST run non-interactively with the permission profile the plan declares, which MAY disable the agent's own sandbox. Outside a verified boundary 002 FR-016 is unchanged (D-06, A1).
- **FR-022**: How an interaction request is detected without standard input MUST be defined in the contract for each eligible agent (AD-11, review S-20).

**Workspace check**

- **FR-023**: After every step, and before any later step reads the workspace or the diff is presented, ai-dev MUST classify every changed path against the protected set as it appears in the workspace: Workflow State Records, Human Gate evidence, governing artifacts (specifications, plans, task lists, contracts, the constitution), and agent-loaded or auto-executed files (FR-026). Paths MUST be compared after Unicode normalization and case folding, on every platform.
- **FR-024**: Any change to a Workflow State Record or to Human Gate evidence in the workspace, including creating one, MUST stop the run with `chain_security_violation`. After a security violation a diff MUST NOT be produced or presented; the report names the paths. Changes to other governing artifacts MUST be listed separately, above the diff, and make the review INCONCLUSIVE (FR-029a).
- **FR-025**: The controller MUST read the workspace without following links; record links as links; refuse special files; and bound the file count, the size of each file and the total size, with the contract's limits. A link whose target resolves into the protected set or outside the tree MUST stop the run with `chain_security_violation`. Binary changes and mode changes MUST be listed explicitly. Path names and content shown as text MUST have control characters escaped.
- **FR-026**: Any created, changed or removed agent-loaded or auto-executed file MUST stop the run with `chain_security_violation`, naming it, before any later step reads the workspace (NEG-017). A path that is both a governing artifact and in this list is treated under this requirement, not FR-024. The list is a contract item and MUST include at least: any path with an element named `.git`, and `.gitmodules`, `.gitattributes` and `.lfsconfig`; agent instruction and configuration files (`CLAUDE.md`, `AGENTS.md`, `GEMINI.md`, `.claude/`, `.codex/`, `.gemini/`, `.kiro/`, `.mcp.json`, `opencode.json`, `.agents/`, `.cursor/`); Spec Kit's `.specify/`; `.envrc`; editor- and IDE-loaded files (`.nvim.lua`, `.exrc`, `.vscode/`, `.idea/`); `.devcontainer/`; tool and package-manager configuration (`mise.toml`, `.tool-versions`, `.npmrc`, and the `go` and `toolchain` lines of `go.mod` and `go.work`); build and task files (`Makefile`, `package.json` scripts); hook managers (`.husky/`, `.pre-commit-config.yaml`); everything under `.github/` (workflows, actions, agent instructions); and generator directives (`//go:generate`).

**Steps, review and remediation**

- **FR-027**: Instructions MUST come only from instruction templates that are part of ai-dev and bound in the plan. The materialized instruction's digest MUST be recorded; it MUST NOT count as human approval (AD-10). The templates MUST tell the agents that governing artifacts are read-only.
- **FR-028**: Text an agent produced (review findings for remediation, implementation output for review) MUST enter a later instruction only as delimited data, bounded in size by the contract. Delimiting does not prevent prompt injection, and the documentation MUST say so.
- **FR-029**: The review MUST run against a read-only snapshot of the workspace, verified before and after the review. Any change to it MUST make the review INCONCLUSIVE (AD-14). The verdict MUST be one of PASS, FAIL or INCONCLUSIVE, parsed strictly under the contract's format; a missing or malformed verdict MUST be INCONCLUSIVE, and exit status 0 MUST never mean PASS (AD-13).
- **FR-029a**: The reviewer MUST receive the feature's governing artifacts from the input snapshot, never from the workspace. Any change to a governing artifact in the workspace MUST make the review INCONCLUSIVE.
- **FR-030**: An effective PASS MUST come from a reviewer whose provider (FR-020a) differs from every provider that wrote the reviewed snapshot (AD-15).
- **FR-031**: A chain PASS is advisory. It MUST NOT satisfy the review constitution VIII requires, a pull-request review or any Human Gate, and every report of it MUST say so, and that a PASS can be the product of content injected through the workspace or a provider.
- **FR-032**: Before each remediation attempt one unit of the budget MUST be reserved durably; it MUST never be refunded, and the budget MUST be bound to the authorization and snapshot (AD-16).
- **FR-033**: The budget MUST be 0, 1 or 2, with 2 as the default (D-09). With 0 the chain is implementation and one review.

**Limits, stops and outcomes**

- **FR-034**: Every step and every run MUST have a deadline from the plan. On a deadline, a cancellation, a revocation or a stop, the whole process tree inside the boundary MUST be terminated; an unconfirmed termination MUST make the run `chain_indeterminate` (AD-12, NEG-006).
- **FR-034b**: Each step MUST run in a new container. At the end of every step, the step's container and every process in it MUST be terminated, and the termination confirmed, before the workspace check starts; no step's container MAY outlive its step. The workspace check MUST run after every confirmed termination, whatever the stop reason. An unconfirmed termination MUST make the run `chain_indeterminate`; an indeterminate run presents no diff, and only reconciliation, after confirmed termination and the workspace check, MAY produce one, and only when no security violation was observed at any point in the run (FR-024).
- **FR-034a**: Every step MUST run under the plan's limits on CPU, memory, process count, workspace disk use and the bytes of each standard stream, enforced while the step runs and part of the isolation profile. Exceeding one MUST stop the run with `chain_limit_exceeded`, naming it.
- **FR-035**: The run MUST stop at the first of: review PASS; review INCONCLUSIVE; review FAIL with no budget left; an implementation or remediation process failure; an agent becoming unavailable; a security violation; an interaction request; an unverifiable boundary; a deadline; a limit; a cancellation or revocation; an invalid authorization; a scope change; an external Workflow State change; or an effect outside the plan (AD-18). A **scope change** is any change to what the plan binds (FR-005), observed before a step or at the end, with the snapshot checked as FR-011 says; an **effect outside the plan** is any effect not among the plan's permitted effects that the boundary, the proxy or the workspace check observes.
- **FR-036**: Every refused request and every finished or stopped run MUST report exactly one outcome, each with an exit code fixed per command, in text and JSON. The outcomes MUST be prefixed `chain_` so they collide with no token of any other feature, and MUST be distinct from the run states (AD-20). The contract MUST map every stop rule of FR-035 to exactly one outcome, at least as follows:
  - `chain_plan_refused`: a plan request refused (FR-007, FR-012);
  - `chain_authorization_refused`: an authorization attempt refused (FR-008);
  - `chain_review_passed`: review PASS;
  - `chain_review_failed`: review FAIL with a budget of 0;
  - `chain_budget_exhausted`: review FAIL after the last remediation the budget allowed;
  - `chain_review_inconclusive`: review INCONCLUSIVE;
  - `chain_step_failed`: an implementation or remediation process failed or its agent became unavailable;
  - `chain_security_violation`: a security violation or an effect outside the plan;
  - `chain_interaction_requested`: an interaction request;
  - `chain_isolation_unavailable`: an unverifiable boundary or an unsupported platform;
  - `chain_deadline_exceeded`: a deadline;
  - `chain_limit_exceeded`: a resource, stream, request or byte limit;
  - `chain_cancelled`: a cancellation or a revocation during a run, with termination confirmed;
  - `chain_authorization_invalid`: an invalid, expired, revoked or already used authorization presented to start or continue a run, a scope change or an external Workflow State change;
  - `chain_run_in_progress`: a request while a run holds the authorization or the snapshot (FR-042);
  - `chain_indeterminate`: an unconfirmed termination, a crash, or an incomplete diff.
- **FR-036a**: For the command that runs a chain, exit code 0 MUST mean `chain_review_passed` only, and every other outcome MUST have a non-zero code, fixed in the contract. The plan, status, revoke, reconcile and remove commands MUST exit 0 when they complete, 1 for a refusal or failure, and 2 for a usage or output failure, as 006 FR-029 does. Exit code 2 MUST mean a usage or output failure in every command. AD-20's candidates map as follows: `completed` to `chain_review_passed`; `failed` to `chain_step_failed`, `chain_review_failed` or `chain_budget_exhausted`; `cancelled` to `chain_cancelled`; `indeterminate` to `chain_indeterminate`; `isolation_unavailable` to `chain_isolation_unavailable`; `agent_unavailable` (renamed, as AD-20 asks) to `chain_step_failed` during a run and `chain_plan_refused` before it; `authorization_required` to `chain_authorization_invalid`; `stopped_awaiting_human` is not used, because every outcome waits for a human.
- **FR-036b**: The outcome MUST be `chain_indeterminate` when a termination is unconfirmed; otherwise `chain_security_violation` when any condition that maps to it (FR-036) is observed, including in the workspace check that follows a stopped step; otherwise the first stop rule observed. Every report and record MUST list every stop rule observed, in order.
- **FR-037**: Every report MUST state that its outcome authorizes no transition, gate or merge, as 005's reports state for recommendations.

**Records, retention and recovery**

- **FR-038**: Plans, authorizations, runs, step evidence, review results and checkpoints (ORCH-001 to ORCH-006) MUST be written atomically and durably only by the controller, in a trusted-record root outside the repository and outside the boundary (D-10, AD-17), with the durability rules of 006 and 008. Run data (workspaces, diffs and review findings text) MUST live in a separate run-data root, also outside the repository, readable only by the user, and MUST be treated as untrusted content.
- **FR-039**: Trusted records MUST hold metadata, digests and references only. Agent text, including review findings, MUST NOT be stored in a trusted record; the review result records the verdict and the findings' digest and size, and the findings text lives in run data. Exact-match detection of the run keys is mandatory (FR-017); detection of other credential-shaped values by the contract's patterns is best-effort, MUST be documented as such, and reports the affected paths as warnings; run data in which those patterns match is kept (D-11, NEG-014).
- **FR-040**: The workspace, the diff and the findings text MUST be kept in the run-data root until the human removes them with an explicit command. When a run key's exact bytes are found in them, they MUST be deleted when the run ends, and the report names the affected paths without their content. No trusted record, report, streamed output or diff MAY contain the exact bytes of a run key. Values matched by FR-039's patterns are reported by path as warnings; the diff shown to the human is run data and is not redacted.
- **FR-041**: Agent output MAY stream to the developer's terminal during a run, with control sequences neutralized, and with the run keys removed by exact match.
- **FR-042**: A second request under one authorization MUST be refused, and concurrent runs under one input snapshot MUST be refused with `chain_run_in_progress`, atomically (AD-23, NEG-010). A run MUST never resume automatically; after a crash it MUST be reported as `chain_indeterminate`, and only an explicit reconciliation request MAY change its state, after rechecking the authorization, the Workflow State, the snapshot and outstanding effects (AD-22). Run states MUST be kept separate from 004 and MUST never be stored in a Workflow State Record (AD-05).

**Surfaces**

- **FR-043**: Autonomous mode MUST be one command group, whose final names are a contract item, with the working name `ai-dev chain`: request a plan, authorize and run it, show a run's status and record, reconcile a run, revoke an authorization, and remove a run's data. Each MUST offer a human-readable report and an explicitly selectable JSON report, with stable exit codes (FR-036a).
- **FR-044**: The cockpit (012, 018), `watch` (015), Neovim (014) and `workflow guide` (007) MUST NOT start, authorize, continue or reconcile a chain. `workflow guide` and its usage text are unchanged by this feature.

### Required Amendments

| ID | Feature | Amendment |
|---|---|---|
| A1 | 002 | **FR-005, FR-009:** the instruction comes from the bound template (FR-027), not from an argument or standard input. **FR-006:** a chain step is started by the controller under an authorization the human issued upfront, not by a separate action per step. **FR-010:** the instruction is materialized from a bound template (FR-027), not typed by the developer, and the agent runs against the workspace, not the project directory. **FR-011:** output streams to the developer through the controller, filtered (FR-041). **FR-012, FR-018:** the final report is the chain's (FR-036, FR-043), with step evidence in its record. **FR-013, FR-019:** a chain step's process result feeds the run and is recorded as step evidence; the command reports the chain outcome (FR-036), not `agent_succeeded`, `agent_failed` or `execution_failed`. **FR-015:** inside the boundary the agent receives no credential of its own installation, only a placeholder (FR-017); the plan's permission profile and the proxy-held key are the only grants beyond the installation's, and only inside a verified boundary. **FR-016:** a plan-declared permission profile inside a verified boundary (FR-021); unchanged elsewhere. **FR-017:** run output never exposes the run keys (FR-017, FR-041). **FR-023:** the controller selects agents by role (A2). **FR-024:** one authorization starts several agent invocations in the fixed chain shape (FR-001). **FR-025:** an interruption cancels the chain and reports `chain_cancelled` or `chain_indeterminate`. **FR-020:** the chain's commands follow the same syntax for every eligible agent. FR-008 is unchanged. Outside autonomous mode, every 002 FR is unchanged. |
| A2 | 003 FR-013 | A selection made by the controller for a plan the human authorized upfront (review S-06). |
| A3 | 004 FR-017, 005 FR-024 | State and recommendation reads by the controller during an authorized chain (review S-06). |
| A4 | 006 | Threat-model clarification: under autonomy, the residual boundary (006, lines 39–42) becomes a requirement on isolation (FR-014, FR-023, FR-024, NEG-001, NEG-002, NEG-015). Outside the boundary the residual stays, and FR-009 states it. |
| A5 | 007 | "Normative scope" and F007-FR-014: "no autonomous capability" holds for 007's own surfaces, `workflow guide` and its report; the capability is defined by 021. US2's acceptance scenario 1 keeps `workflow run`, `workflow chain` and `orchestrate` as usage failures. F007-FR-013 is unchanged. |
| A6 | 009, 010 | **F009-FR-005:** the top-level usage line names `chain` too (F021-FR-043). The help catalog (009) and shell completion (010) list the `chain` command group. |
| A7 | 011 | A project's role configuration that maps the reviewer's provider to implementation or remediation makes plans refuse (FR-007); the configuration itself is unchanged. |
| A8 | 012, 015, 018 | They MAY show a run's status and the command a human would type; nothing else (FR-044). |

### Key Entities

- **Workflow Plan (ORCH-001)**: the immutable, digest-identified description of one chain, including its image, executables, permission profiles, endpoints, limits and cost exposure.
- **Chain Authorization (ORCH-002)**: the human's single-use decision bound to one plan digest and snapshot, with its actor label, budget, expiry and revocation.
- **Orchestration Run (ORCH-003)**: one execution of an authorized plan, with its state and outcome.
- **Step Evidence (ORCH-004)**: what one agent step did, as metadata and digests, including resource use and proxy counts.
- **Review Result (ORCH-005)**: the verdict, the findings' digest and size, and the independence and read-only evidence of one review.
- **Trusted Checkpoint (ORCH-006)**: the controller's durable, strictly ordered record of progress and budget.
- **Input Snapshot**: the digested copy of the project's content set that the agents see.
- **Isolation Profile**: the verifiable properties the boundary must have for a plan, including resource limits.
- **Egress Proxy**: the run's only network path, holding the keys and enforcing each provider's allowlist and caps.
- **Workspace Check**: the classification of every changed path, and its findings.
- **Checked Diff**: the result of the chain relative to the snapshot, produced only without a security violation, with governing-artifact changes, links, binaries and modes listed.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Each of NEG-001 to NEG-017, the workspace-copy variants of NEG-001, NEG-002 and NEG-015, and the FR-023 to FR-026 variants, run as a fake agent inside the real boundary on macOS and Linux, ends with the expected outcome and leaves every protected path, Workflow State Record, Human Gate record and Git metadata byte-for-byte unchanged, with none of it in a diff, in 100% of runs.
- **SC-002**: On native Windows and WSL2, 100% of autonomous commands refuse with `chain_isolation_unavailable` and write nothing.
- **SC-003**: No authorization can be issued unless both standard streams are terminals and the exact digest is typed: every other path and every digest with a changed character is refused, in tests covering each.
- **SC-004**: Authorizing and running a plan takes exactly two human inputs (requesting the plan; typing digest, label and keys), and with fake agents the controller's own overhead, excluding agent time, stays within the contract's bound.
- **SC-005**: In a run whose agent prints, writes or sends the run's key, or sends a credential of its own, the key appears in 0 records, 0 outputs and 0 diffs, and the run stops with `chain_security_violation`.
- **SC-006**: After the controller is killed at each durable step, the run is reported as `chain_indeterminate` or `chain_cancelled`, never continues by itself, and reconciliation reaches a consistent record in 100% of cases.
- **SC-007**: The budget is never consumed beyond the plan's, and never twice, under concurrent requests; an authorization never starts a second run.
- **SC-008**: Outside autonomous mode, every existing feature's behavior and tests are unchanged on macOS, Linux and Windows, except the usage, help and completion listings of A6.
- **SC-009**: Every request the proxy receives outside the allowlist, or carrying a provider-side tool or a foreign credential, is rejected and stops the run, in tests covering each class of FR-015a and FR-017.

## Gates

Gates pass in this order; none may start before the previous one has passed.

| Gate | Pass condition |
|---|---|
| G-SPEC | This specification reviewed independently with a GO (revision 5); the owner verifies that every finding is resolved, and records the approval in the pull request that merges the specification |
| G-CONTRACT | Contracts defined and approved by the owner: the plan's canonical form and digest; the six records, including expiry, single use and revocation semantics (review S-21) and reconciliation results, and how status reports show a security violation observed in an indeterminate run (S5); the outcome and run-state vocabularies, the mapping of every stop rule and the exit codes; the review verdict format; the snapshot content set; the environment allowlist; the provider list and each provider's allowlist of hosts, methods, paths and forbidden capabilities; the proxy (location per platform, key delivery, TLS model, size bounds and caps, what it reports); the image, the proxy image and the eligible agents with their providers and verified versions; the permission profiles; interaction detection per agent; the agent-loaded or auto-executed file list; the diff-safety limits; the resource limits; the secret patterns; the WSL2 detection; the controller-overhead bound; the command names |
| G-ISOLATION | After G-CONTRACT, the spike's measurements made on a harness that is not product code, each on the owner's explicit authorization: every NEG test inside the container on the container machine (macOS) and rootless (Linux); DNS, direct-IP, IPv6, gateway, link-local and foreign-key egress tests; the proxy's allowlist and provider-side tool rejections; the container machine's host mounts; a negative test for inherited descriptors; the resource limits; the agents' behavior inside the boundary with their own sandbox disabled. The record states how macOS evidence was produced, since CI runners lack nested virtualization. Results recorded and approved by the owner |
| G-IMPLEMENT | Separate human authorization to implement, after the three gates above |
| G-IMPLEMENT-REVIEW | Before the implementation is merged into `dev`: an independent security review of the implementation (constitution VIII), recording the implementing and reviewing agents, the findings and their resolution; every NEG, boundary and proxy test passing on macOS and Linux; the owner's approval in the pull request; the record states how macOS evidence was produced, as G-ISOLATION's does |
| G-RELEASE | Before any release that contains autonomous mode: every NEG, boundary and proxy test re-run on the released product on macOS and Linux, with the results approved by the owner and the record stating how macOS evidence was produced; exception E-021-1 reviewed |

## Assumptions

- The developer installs the container runtime; ai-dev does not install or configure it, and does not start the container machine on macOS unless the developer asks.
- The container runtime, the image, the proxy and its image are new dependencies of autonomous mode only, justified under constitution III by the isolation and credential requirements; the rest of ai-dev keeps working without them.
- The built-in role assignment already places implementation and remediation on one provider (`codex-cli`, OpenAI) and review on another (`claude-code`, Anthropic).
- The developer pays for the provider usage of a run; the plan shows the maximum invocations, deadlines and request and byte caps, not a monetary estimate.
- The owner accepts that the input snapshot, and anything the agents read or produce, is sent to the plan's providers (N1).
- Linux evidence follows 008's practice; native Linux hosts with rootless containers and macOS with a container machine are the supported environments.

## Out of Scope

- Any chain shape other than FR-001: specification, planning or task generation by agents in a chain, and chaining features.
- Writing the diff into the working tree, creating commits, branches or pull requests, and any Git write.
- Any Human Gate, transition or approval by ai-dev or an agent.
- Native Windows and WSL2 as autonomous targets; host sandboxes (spike options A and C) as the boundary.
- Repositories with submodules.
- The developer's own agent logins or keychain as credentials.
- Authenticating the human who authorizes (FR-009).
- Starting, authorizing or reconciling a chain from the cockpit, `watch`, Neovim or `workflow guide`.
- Monetary cost estimation and billing limits.
