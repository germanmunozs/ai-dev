# Contract: `ai-dev chain`

G-CONTRACT items covered: the command names; the outcome and run-state vocabularies; the mapping of every stop rule; the exit codes; the expiry, single-use and revocation semantics; the reconciliation results; the controller-overhead bound; the WSL2 detection.

## Usage

```text
Usage: ai-dev chain <plan|run|status|reconcile|revoke|remove> [options]
  ai-dev chain plan <feature> [--include PATH]... [--budget 0|1|2] [--format text|json]
  ai-dev chain run <feature> [--include PATH]... [--budget 0|1|2] [--format text|json]
  ai-dev chain status [<run-id>] [--format text|json]
  ai-dev chain reconcile <run-id> [--format text|json]
  ai-dev chain revoke <run-id> [--actor LABEL] [--format text|json]
  ai-dev chain remove <run-id> [--format text|json]
```

- **Top-level usage line** (F009-FR-005, amendment A6): `Usage: ai-dev <doctor|agents|agent|workflow|init|git|setup|tui|open|watch|advise|new|update|chain|version|help|completion> [options]`.
- **Help catalog** (009): `chain` and each subcommand, with "Changes:" lines: `plan` "nothing"; `run` "the chain's records and run data, outside the project"; `status` "nothing, except marking a run whose ai-dev died as indeterminate"; `reconcile` "the run's record"; `revoke` "a revocation record"; `remove` "the run's data".
- **Completion** (010): `chain` after `ai-dev`; the six subcommands after `ai-dev chain`; `--include`, `--budget`, `--format`, `--help` after `plan` and `run`; features after `plan` and `run`, as `workflow state` completes them; `0 1 2` after `--budget`; `text json` after `--format`.
- **Every subcommand** checks the platform first (FR-004): on any GOOS other than darwin and linux, and on WSL (research R-16: `WSL_DISTRO_NAME` or `WSL_INTEROP` set, `/proc/sys/fs/binfmt_misc/WSLInterop` present, or `microsoft` in `/proc/sys/kernel/osrelease`), it refuses with `chain_isolation_unavailable` before reading or writing anything.
- **Not offered**: any flag, file or environment value that authorizes (FR-008); any command that writes the diff into the working tree (FR-003); `--yes`.

## `chain plan`

Builds and shows the plan; writes nothing, reserves nothing, starts nothing (US1 AS1). It verifies the isolation profile, checks the agent image's contents in a container it creates, never starts and removes, and builds the snapshot in memory to digest it.

Example (digests illustrative and shortened here only; ai-dev always prints a digest in full, all 71 characters):

```text
Chain plan for 021-autonomous-mode
Plan digest: sha256:4f1c…e09a
Snapshot: sha256:9b2d…71c0 (312 files, 2.1 MiB; untracked included: none)
Workflow State: tasks_approved (sha256:…)
Implementation: codex-cli 0.177.4 (OpenAI), sandbox disabled inside the boundary
Review: claude-code 2.1.346 (Anthropic), read-only
Remediation: codex-cli 0.177.4 (OpenAI), budget 2
Snapshot sent to: Anthropic, OpenAI
At most 6 agent invocations; run deadline 5h; per step at most 2000 requests, 256 MiB sent, 512 MiB received
Images: agent sha256:… (Go 1.27.5, modules sha256:…), helper sha256:…
Isolation: Podman 6.1.2, machine ai-dev-chain (applehv, rootless, no host mounts), network none plus the run's proxy
This plan authorizes nothing. To run it: ai-dev chain run 021-autonomous-mode
```

Refusals (standard error, exit 1): `ai-dev: chain plan: refused: chain_plan_refused: <detail>` or `…: chain_isolation_unavailable: <detail>`. Details are closed words followed by a sentence: `next_activity` (the next activity is not `implement`), `agent_unavailable`, `agent_ineligible`, `same_provider`, `snapshot_limit`, `snapshot_special_file`, `snapshot_link_outside`, `submodules`, `index_unsupported`, `include_ignored`, `include_outside`; for isolation `platform`, `runtime_missing`, `runtime_version`, `rootful`, `machine_missing`, `machine_stopped`, `machine_mounts`, `host_memory`, `cgroup`, `subids`, `userns`, `image_missing`, `image_contents`, `image_modules`, `go_version`, `image_digest`, `helper_digest`.

## `chain run`

1. Builds the plan as `chain plan` does and shows it.
2. Requires standard input and standard output to be terminals; otherwise `chain_authorization_refused` (`not_a_terminal`), nothing recorded.
3. Reads, from the controlling terminal through the standard-input descriptor and with echo off for keys: `Type the plan digest to authorize it:`, `Your name or label:`, then `API key for Anthropic (not shown):` and `API key for OpenAI (not shown):` for the plan's providers in sorted order. The digest is the full `sha256:` value; only the line ending is removed before it is compared byte for byte (SC-003). A digest that differs from the plan's in any character, an empty or over-long label, an empty key, or end of input is `chain_authorization_refused` (`digest_mismatch`, `label_invalid`, `key_missing`, `input_ended`), nothing recorded.
4. Writes the authorization, takes the authorization and snapshot locks without waiting, creates the run record (the authorization is now used), and runs the chain, streaming agent output with control sequences neutralized and the run keys removed.
5. Ends with the outcome report.

```text
Outcome: chain_review_passed
Run: 01JH3K… (2 steps, 18m 04s)
Review: PASS by claude-code (Anthropic), independent of codex-cli (OpenAI)
Diff: ~/Library/Application Support/ai-dev/chain-runs/01JH3K…/diff.patch (relative to snapshot sha256:9b2d…; 7 files changed; governing artifacts changed: none)
Left out (ignored by the project's .gitignore, kept in the run data): bin/ (1 file)
Warning: HEAD changed since the snapshot.
This outcome authorizes no transition, gate or merge. A PASS is advisory: it is not the review the constitution requires, and it can be the product of content injected through the workspace or a provider. Apply the diff yourself if you accept it.
```

Without a checked tree the `Diff:` line is `Diff: none (no checked tree)`. After a security violation it is replaced by `Diff: none (security violation); paths: <list>`; for `chain_indeterminate`, by `Diff: none until ai-dev chain reconcile <run-id>`.

### Outcomes and exit codes of `chain run`

| Outcome | When (FR-035 stop rule) | Exit |
|---|---|---|
| `chain_review_passed` | review PASS, effective | 0 |
| `chain_review_failed` | review FAIL with budget 0 | 1 |
| `chain_budget_exhausted` | review FAIL after the last allowed remediation | 1 |
| `chain_review_inconclusive` | review INCONCLUSIVE, including a review process that failed or a review step that was lost (`review_process_failed`) | 1 |
| `chain_step_failed` | an implementation or remediation process failed, its step was lost, or its agent became unavailable; in any role, the provider rejected the run's key | 3 |
| `chain_interaction_requested` | an interaction request | 3 |
| `chain_deadline_exceeded` | a step or run deadline | 3 |
| `chain_limit_exceeded` | a resource, stream, request or byte limit | 3 |
| `chain_security_violation` | a security violation; an effect outside the plan | 4 |
| `chain_isolation_unavailable` | an unverifiable boundary, including the loss of the proxy during a run (`proxy_lost`); an unsupported platform | 5 |
| `chain_plan_refused` | the plan cannot be built | 6 |
| `chain_authorization_refused` | an authorization attempt refused | 6 |
| `chain_authorization_invalid` | an invalid, expired or used authorization, or one revoked before its run started; a scope change, including a stored snapshot that no longer matches the plan's digest (`snapshot_changed`); an external Workflow State change | 6 |
| `chain_run_in_progress` | the authorization's or the snapshot's lock is held | 6 |
| `chain_cancelled` | a cancellation or a revocation during the run, termination confirmed | 7 |
| `chain_indeterminate` | a termination not confirmed (`termination_unconfirmed`); a crash (`crash`); a diff that could not be completed (`diff_incomplete`); a checked tree that no longer matches its evidence (`run_data_changed`) | 8 |
| usage or output failure | as every ai-dev command | 2 |

### How the outcome is decided

One function decides it, for a live run and for reconciliation alike. The first line that applies wins (FR-036b):

1. A termination is unconfirmed now: `chain_indeterminate`, and the run stays in the state `indeterminate`.
2. Any rule that maps to `chain_security_violation` was ever observed, including by the workspace check that follows a stopped step: `chain_security_violation`.
3. A diff is owed and is not complete and verified now: `chain_indeterminate`.
4. Otherwise, the outcome of the first rule in `stop_rules_observed`.

**When a diff is owed**: exactly when a checked tree exists, no security violation was ever observed and the stored snapshot, the diff's other side, still matches the plan's digest. When it does not, no correct diff can exist: the report says `Diff: none (snapshot changed)` and line 4 decides, so `snapshot_changed` observed first is `chain_authorization_invalid` (FR-011, FR-035), and after another rule it changes nothing. The diff is made from the last checked tree, and its header names the step that wrote it. Without a checked tree (for example, the implementation's export was lost to an out-of-memory kill) nothing is owed, the report says `Diff: none (no checked tree)`, and line 4 decides.

**End of the chain**: a verdict that ends the chain (PASS, INCONCLUSIVE, or FAIL with no budget left) becomes a stop rule last. After the review's termination, the controller records the verdict in the review result and its checkpoint, closes the boundary (below), writes and verifies the diff, rechecks everything the plan binds (FR-011, FR-035 "at the end"; the stored snapshot's check at the end is the one made as the diff was written, on the same bytes), and only then appends the verdict's rule and records `ended`, in one write. A PASS is therefore never followed by another rule: a change to the Workflow State during the last review is `chain_authorization_invalid`, a failed diff or a crash is `chain_indeterminate`, and each report still shows the review's verdict. A run stopped by another rule closes the boundary, then writes its diff, and is not rechecked.

**Closing the boundary**: after the last step's termination, whatever ended the run, the controller closes the proxy's input, removes its container and the run's volume, and confirms that no container or volume of the run exists. A failure is `termination_unconfirmed`: line 1 applies, and no diff is written until reconciliation. "A termination" in line 1 is that of any container of the run, the proxy's included, or of its volume.

**Rules beyond FR-035's list**, all mapped to `chain_indeterminate`: `termination_unconfirmed`, `crash`, `diff_incomplete`, `run_data_changed`. They are appended when observed, like any other. If a deadline came first and its termination was confirmed only by reconciliation, the outcome after reconciliation is the deadline's; if nothing came first, it stays `chain_indeterminate`.

**Rules learned at the same moment**, when a step ends, are appended in this order: a security violation, `proxy_lost`, a rejected key, a limit, a deadline, a cancellation, an interaction request, a process failure. So an agent that exits because its key was rejected or its proxy died is not reported as a failed agent. A proxy that ends at or after the run deadline is the deadline, not `proxy_lost`.

`stop_rules_observed` lists every rule. An indeterminate run whose rules include a security violation shows `Security violation observed: <paths>` on the line after the outcome, in `chain run` and in `chain status`, whose list marks such a run with `!` (S5).

## `chain status`

Without a run id, one line per run, newest first: `<run-id>  <state>  <outcome or ->  <feature>  <started>`. With one, the run's record: plan summary, authorization (`id`, `actor_label`, `issued_at`, used, revoked), each step's evidence and review result (ORCH-004, ORCH-005), stop rules observed, outcome, the security-violation line of S5 when it applies, diff. Exit 0; an unknown run id is a refusal, exit 1. A run found not `ended` whose controller is gone (its lock is free) is reported as `indeterminate` and recorded so (FR-042).

## `chain reconcile`

For a run in `indeterminate`, the five steps of [data-model.md](../data-model.md) "Run states": confirm termination, recheck, find the last checked tree, produce a diff only when no security violation was ever observed (S2), record `ended`. It starts no step. Results: `reconciled` (exit 0, with the run's outcome), `not_indeterminate` (exit 1, nothing changed), `termination_unconfirmed` (exit 1, still indeterminate).

## `chain revoke`

Writes the revocation of the run's authorization with the actor label: `--actor`, or asked for when standard input is a terminal. With neither, or with an invalid label, it is refused with `label_invalid` (exit 1) and writes nothing. A running chain sees the revocation within one second and stops as a cancellation. Exit 0 when written or already revoked; 1 for an unknown run id.

## `chain remove`

Deletes the run's data in the run-data root, never the trusted records. Refuses (exit 1) while the run is not `ended`. Exit 0 when removed or already absent.

## JSON reports

`--format json` prints one object on standard output, `schema_version` `ai-dev.chain/v1` and `command`, with the text report's facts as fields named as in [data-model.md](../data-model.md); `outcome` and `exit_code` for `run`; `refusal` `{outcome, detail, message}` for a refusal. A JSON report never contains a key, agent output or findings text; `run` streams agent output to standard error only when the format is text.

## Controller-overhead bound (SC-004)

With the fake agent of the `chain-linux` job, which exits at once, the controller's time per step excluding the agent's process time, measured from the step's checkpoint `step_started` to `workspace_checked`, is at most 15 seconds on `ubuntu-latest` for a snapshot of 1,000 files and 10 MiB, plus 1 second per further 50 MiB of snapshot.
