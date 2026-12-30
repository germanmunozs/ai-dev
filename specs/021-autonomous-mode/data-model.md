# Data Model: Autonomous Mode

**Feature**: `021` | **Date**: 2026-12-28 | **Plan**: [plan.md](plan.md)

Every trusted record is a canonical JSON object (keys sorted, no insignificant whitespace, UTF-8, integers only, no floating point, strings NFC) with `schema_version: 1` and a `kind`. Digests are `sha256:` followed by 64 lowercase hexadecimal digits. Times are RFC 3339 UTC with second precision. Records live in the trusted-record root (research R-08) and hold metadata, digests and references only (FR-039): no key, no agent text.

## Layout

```text
<trusted-record root>/            0700
├── locks/                        flock files: authorization-<id>, snapshot-<digest>
├── authorizations/<auth-id>.json Chain Authorization, with its plan embedded
├── revocations/<auth-id>.json    Revocation
└── runs/<run-id>/                0700
    ├── run.json                  Orchestration Run (the only record rewritten, by CAS)
    ├── checkpoints/<seq>.json    Trusted Checkpoint, append only
    ├── steps/<n>.json            Step Evidence
    └── reviews/<n>.json          Review Result

<run-data root>/                  0700, host only: never mounted in a container or the machine
└── <run-id>/                     0700
    ├── snapshot/                 the input snapshot, content-addressed, written once
    ├── trees/<n>/                the checked tree after step n, written only after the key scan and the workspace check passed
    ├── ignored/<n>.tar           the ignored paths step n created, left out of the tree, kept unextracted
    ├── rejected/<n>.tar          an export that stopped the run, kept unextracted
    ├── findings/<n>.txt          review findings text (agent text, untrusted)
    └── diff.patch                the checked diff, when one is produced
```

`<auth-id>` and `<run-id>` are 26-character random identifiers (128 bits, Crockford base32), never derived from content.

## Workflow Plan (ORCH-001)

Computed by the controller; embedded in the authorization; never stored on its own before authorization (US1 AS1).

| Field | Type | Rule |
|---|---|---|
| `kind` | `"chain_plan"` | |
| `feature` | string | feature directory name, as 004 resolves it |
| `workflow_state` | object | the state 004 reports and the record's digest |
| `next_activity` | `"implement"` | any other value refuses the plan (FR-007) |
| `snapshot` | object | `digest`, `file_count`, `total_bytes`, `included_untracked` (sorted paths) |
| `governing_artifacts` | array | `{path, digest}` for the feature's spec, plan, tasks, contracts and the constitution, sorted by path |
| `roles` | object | `implementation`, `review`, `remediation`: each `{agent, provider, version, executable_digest, permission_profile}` |
| `providers_receiving_snapshot` | array | provider organizations, sorted (FR-006) |
| `images` | object | `agent` and `helper` digests; `helper_binary` digest; `go_version`; `modules_digest` or null |
| `templates` | object | digest of each instruction template |
| `allowlists` | object | per provider, the contract's allowlist digest |
| `effects` | object | `permitted` and `forbidden`, the words of [boundary.md](contracts/boundary.md) "Permitted and forbidden effects" |
| `deadlines` | object | seconds: `implementation`, `review`, `remediation`, `run` |
| `limits` | object | `proxy_memory_bytes`, `cpus`, `memory_bytes`, `pids`, `workspace_bytes`, `stream_bytes`, `requests`, `bytes_sent`, `bytes_received`, `request_bytes`, `response_bytes` |
| `budget` | 0, 1 or 2 | default 2 (FR-033) |
| `max_invocations` | integer | `2 + 2 × budget`, at most 6 (FR-006) |
| `stop_rules` | array | the contract's list, in FR-035 order |
| `isolation_profile` | object | see below, with its digest |
| `digest` | digest | over the canonical form of every field above |

## Isolation Profile

| Field | Rule |
|---|---|
| `platform` | `darwin` or `linux` |
| `runtime` | `{path, version}` of Podman; version ≥ 5.4 |
| `rootless` | `true`, verified from `podman info` |
| `machine` | macOS only: `{name, provider, rootful: false, mounts: []}` |
| `user_namespace` | `auto`; no range of the maps includes intermediate id 0, the developer |
| `cgroup` | v2, with the `memory`, `cpu` and `pids` controllers |
| `containers` | the fixed options of [boundary.md](contracts/boundary.md) "Options of both containers", "Agent container" and "Egress proxy" |
| `limits` | as the plan's |
| `host_memory` | total memory `podman info` reports ≥ `memory_bytes` + `proxy_memory_bytes` + 256 MiB |
| `digest` | over the fields above |

Verified before every step (FR-014): any property that cannot be read, or differs, refuses the step with `chain_isolation_unavailable`.

## Chain Authorization (ORCH-002)

| Field | Rule |
|---|---|
| `kind` | `"chain_authorization"` |
| `id` | `<auth-id>` |
| `plan` | the full plan object |
| `plan_digest` | equals `plan.digest`, typed by the human |
| `actor_label` | 1–64 printable characters, recorded verbatim (FR-008) |
| `issued_at` | |
| `start_by` | `issued_at + 5 minutes`; checked once, when the run record is created |
| `expires_at` | `issued_at + deadlines.run + 5 minutes`; checked before every step (FR-011) |
| `terminal` | `{stdin_tty: true, stdout_tty: true}` as observed |
| `budget` | equals `plan.budget` |

**Lifecycle**: `issued` → `used` (when its run record is created, under the authorization's lock) | `expired` | `revoked`. An authorization is never rewritten: `used` is the existence of a run whose `authorization_id` names it; `revoked` is the existence of its revocation record. Single use: a second run under it is `chain_authorization_invalid` (FR-011).

## Revocation

`{kind: "chain_revocation", authorization_id, revoked_at, actor_label}`. Written by `ai-dev chain revoke`; the controller checks for it every second from the creation of the run record until `ended`, before every step and in the recheck at the end. Whenever it is seen in that time, the rule is a cancellation (`chain_cancelled`), never an invalid authorization (FR-011, FR-034); reconciliation records it as the same rule.

## Orchestration Run (ORCH-003)

| Field | Rule |
|---|---|
| `kind` | `"chain_run"` |
| `id`, `authorization_id`, `plan_digest`, `snapshot_digest` | |
| `revision` | starts at 1; every rewrite is compare-and-swap on it |
| `state` | a run state, below |
| `step` | index of the current or last step |
| `budget_remaining` | from the last checkpoint |
| `stop_rules_observed` | array of `{rule, step, at}`, in order (FR-036b) |
| `outcome` | a `chain_` outcome, set only in `ended` |
| `diff` | `{produced: bool, digest, relative_to: snapshot_digest, head_changed, worktree_changed}`; the last two are about the live repository (FR-013) |
| `started_at`, `ended_at` | |

### Run states

Separate from 004 and from the outcomes (AD-05, AD-20).

```text
starting ──▶ running ──▶ stopping ──▶ ended
    │           │            │
    └───────────┴────────────┴──▶ indeterminate ──(reconcile)──▶ ended
```

- `starting`: the run record exists, the snapshot is being built into the boundary.
- `running`: a step is active or between steps.
- `stopping`: a stop rule was observed, or a verdict ended the chain; termination, the workspace check, the closing of the boundary and the diff are in progress.
- `ended`: an outcome is recorded; terminal.
- `indeterminate`: termination was not confirmed (`termination_unconfirmed`); the diff could not be completed or verified (`diff_incomplete`, `run_data_changed`); or a command found the run not `ended` without a live owner, and appended the rule `crash` to `stop_rules_observed` as it marked the run, before any recheck. Only `ai-dev chain reconcile` leaves it.

A run is never resumed and reconciliation starts no step (AD-22). In order, it:

1. **Confirms termination**: no container or volume of the run exists, removing any that does. If it cannot, the run stays `indeterminate`.
2. **Rechecks** the authorization (exactly one run names it; not revoked), the Workflow State, the governing artifacts and the digest of the stored snapshot (a mismatch is `snapshot_changed`, and no diff is owed). The authorization's age is not an error. Each difference is added to `stop_rules_observed` after those already recorded.
3. **Finds the last checked tree**: that of the latest writing step whose evidence has an `output_tree_digest`. A later export that was never checked is not used, and the report names its step. If the tree's digest differs from the evidence, `run_data_changed` is added and there is no diff: an older tree is never used in its place. Otherwise the workspace check runs again on it.
4. **Deletes any `diff.patch`** the run already has, then **produces a diff** when one is owed ([chain-cli.md](contracts/chain-cli.md), "How the outcome is decided"). A failure adds `diff_incomplete`.
5. **Records `ended`** with the outcome that the same function gives. The verdict of a review that finished before the crash stays in its review result and in the report, but does not become a rule: a run whose first rule is `crash` or `diff_incomplete` ends as `chain_indeterminate`, with its diff when one could be produced, whatever the rechecks find. The state `ended` tells a reconciled run from an open one.

## Trusted Checkpoint (ORCH-006)

`{kind: "chain_checkpoint", run_id, seq, at, event, budget_remaining, detail_digest}`, append only, `seq` strictly increasing from 1. Events: `snapshot_bound`, `step_started`, `step_terminated`, `workspace_checked`, `review_verdict`, `budget_reserved`, `stop_observed`, `ended`, `reconciled`. `budget_reserved` is written and synced before the remediation's container is created, and never undone (FR-032).

## Step Evidence (ORCH-004)

| Field | Rule |
|---|---|
| `kind` | `"chain_step"` |
| `run_id`, `n`, `role` | role is `implementation`, `review` or `remediation` |
| `agent`, `provider`, `version`, `executable_digest`, `image_digest` | |
| `instruction_digest` | digest of the materialized instruction (FR-027) |
| `input_tree_digest`, `output_tree_digest` | |
| `ignored_archive_digest` | of `ignored/<n>.tar`, or null |
| `started_at`, `ended_at`, `exit_code`, `termination_confirmed` | |
| `resources` | peak memory, CPU time, peak process count, workspace bytes, as the helper's `T` frame reports them; stream bytes; the limit observed, if any |
| `proxy` | `provider_rejected_key`, if any; credential-pattern warnings by pattern name; requests, bytes sent and received, rejections by class, hosts and paths (no bodies, no headers) |
| `workspace_check` | counts and paths by class, links, binaries, mode changes, every ignored path left out, pattern warnings (paths only) |
| `stop_rule` | the rule this step observed, if any |

## Review Result (ORCH-005)

| Field | Rule |
|---|---|
| `kind` | `"chain_review"` |
| `run_id`, `n`, `step` | |
| `verdict` | `PASS`, `FAIL` or `INCONCLUSIVE` |
| `inconclusive_reason` | when INCONCLUSIVE: `review_process_failed` (the review agent exited with failure, its step was lost, or it became unavailable, for a reason other than a key the provider rejected, which is `chain_step_failed`), `verdict_missing`, `verdict_malformed`, `nonce_mismatch`, `review_tree_changed`, `governing_artifact_changed` |
| `findings` | `{digest, bytes}`; the text is in run data (FR-039) |
| `independence` | the reviewer's provider and allowlist hosts; the writers' providers and hosts; `independent: bool` |
| `read_only` | `{before_digest, after_digest}` |
| `effective_pass` | `verdict == PASS && independent && before == after` |

## Input Snapshot

The canonical tree encoding: for each entry sorted by its NFC path bytes, `path \0 type \0 mode \0 size \0 sha256 \n`, where type is `file` or `link` (a link's `sha256` is of its target text), and mode is `644` or `755`. The digest is SHA-256 over that encoding. The checked trees use the same encoding.

## Workspace Check

`{changed, created, removed}` paths, each with its class: `governance_record` (Workflow State Record or Human Gate evidence), `agent_loaded`, `governing_artifact`, `link`, `binary`, `mode`, `ordinary`; and `violations`, the paths that stop the run (FR-024–FR-026).

## Checked Diff

Produced only when the run ends without any `chain_security_violation` rule observed and with confirmed termination (FR-024, FR-034b). When it is owed, and from which tree, is defined in [chain-cli.md](contracts/chain-cli.md), "How the outcome is decided". It is written to a temporary file, synced, read back against its digest and then renamed. A failure at any point removes the temporary file and is `diff_incomplete`. Before any tree, findings text or diff is written, it is scanned for the run keys; on a match nothing of that step is written, and the run's `trees/`, `ignored/`, `rejected/`, `findings/` and `diff.patch` are deleted when the run ends (FR-040). Content: a header naming the snapshot digest, the run, the step that wrote the tree, the warnings of FR-013, the ignored paths left out and the line `Outcome: see ai-dev chain status <run-id>`; it never states an outcome or a verdict, because neither is final when the diff is written; then governing-artifact changes listed; then the unified diff with links, binaries and mode changes listed explicitly, control characters escaped.
