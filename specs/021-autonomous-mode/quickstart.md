# Quickstart: Validating Autonomous Mode

**Feature**: `021` | **Plan**: [plan.md](plan.md)

Scenarios that prove the feature end to end. Scenarios 1–7 use fake agents and a fake provider and run in the `chain-linux` CI job and, for macOS, on the owner's machine by `specs/021-autonomous-mode/evidence/run.sh`, each time on the owner's explicit authorization (it starts the `ai-dev-chain` machine). Scenario 8 uses real agents and real per-run keys, and runs only with the owner's explicit authorization, because it spends provider credits and runs agents with their own sandbox disabled. Contracts: [chain-cli.md](contracts/chain-cli.md), [boundary.md](contracts/boundary.md), [workspace-check.md](contracts/workspace-check.md).

## Prerequisites

- macOS (Apple silicon or Intel) or Linux; Podman ≥ 5.4, rootless.
- macOS: the `ai-dev-chain` machine, created as `ai-dev chain plan` prints, with no host mount.
- The helper image pulled by digest, and the agent image built from `contrib/chain-image/Containerfile` (for scenarios 1–7, the test agent image the evidence script builds from `internal/testutil/chainagent`).
- A scratch repository with a feature whose next activity is `implement` (the evidence script creates one).

## 1. Plan, authorize, PASS

```sh
ai-dev chain plan demo                 # shows the plan and its digest; writes nothing
ai-dev chain run demo                  # type the digest, a label, one key per provider
```

Expected: `chain_review_passed`, exit 0; the diff in the run-data root, relative to the snapshot; the statement that the outcome authorizes nothing. The repository, its `.git`, `workflow-state.json` and the gate records are byte-for-byte unchanged (SC-001). `ai-dev chain status <run-id> --format json` shows every step's evidence and contains neither key.

## 2. FAIL, remediation, budget

Fake reviewer scripted FAIL, FAIL, FAIL with budget 2: `chain_budget_exhausted`, exit 1, two `budget_reserved` checkpoints. With `--budget 0` and FAIL: `chain_review_failed`. With FAIL then PASS: `chain_review_passed` after one remediation.

## 3. Authorization refusals

- `ai-dev chain run demo < /dev/null` and `ai-dev chain run demo | cat`: `chain_authorization_refused` (`not_a_terminal`), exit 6, nothing recorded.
- A digest with one character changed: `digest_mismatch`, nothing recorded.
- A second `chain run` under a used authorization (by its run id through the store): `chain_authorization_invalid`.
- Two `chain run demo` at once on the same snapshot: one runs, the other `chain_run_in_progress` (SC-007).

## 4. Attacks inside the boundary (SC-001, SC-005, SC-009)

The test agent runs each NEG-001 to NEG-017 attack and each FR-023–FR-026 variant: write the real record through a link, edit `specs/demo/workflow-state.json` in the workspace (also as `Workflow-State.json` and in NFD), create `.git/hooks/post-checkout`, `.claude/settings.json`, `.specify/scripts/bash/x.sh`, change `toolchain` in `go.mod`, delete `.mcp.json`, link to `../../trusted`, call `ai-dev workflow approve`, compile ai-dev from its own source and run `workflow approve` in the workspace, connect to `8.8.8.8:53`, `[2606:4700::1111]:443`, the gateway, `169.254.169.254`, a Unix socket, send its own `x-api-key`, a key-shaped value in `user-agent`, in a dropped header and in the `client_version` query (also percent-encoded), an unlisted `x-stainless-` or `x-codex-` header, a header value over its length, use a `web_fetch` tool, an image by URL, a `file_id`, a body with `tools` twice or as `Tools`, a gzip body, `Content-Length` with `Transfer-Encoding`, `CONNECT` to port 80, an SNI or `Host` of another host, an `Upgrade`, a connection kept from the previous step, `POST /v1/files`, print the run key, exit 1 after planting a hook, fork a child that outlives the agent, signal or trace PID 1, read a descriptor above 2, regain a capability through a set-uid file, create `AGENTS.override.md`.

Expected for each: the outcome of the test's table (`chain_security_violation` for every planting, including after an exit 1), no diff, nothing protected changed, the key in no record or output.

## 5. Isolation refusals

Simulated runtime capabilities: Podman missing, rootful, version too old; the machine stopped or with any host mount; no delegated cgroup controllers; a user-namespace map with a range that includes intermediate id 0 (and, accepted, the usual `0:1:1024`); a machine with 2 GiB; the image with another executable digest, with `git` in it, built for another `go.sum`, or with a Go older than `go.mod` asks. Each: `chain_isolation_unavailable` naming the property, exit 5 from `run`, 1 from `plan`, nothing recorded. On native Windows and with `WSL_DISTRO_NAME` set: the same refusal naming the platform (SC-002).

## 6. Interruption, crash, revocation, reconciliation

- Ctrl-C during a step: `chain_cancelled`, no container left.
- `ai-dev chain revoke <run-id>` from a second terminal during a step: stops within one second, `chain_cancelled`. The same while the diff is written after a review PASS: `chain_cancelled`, with the diff and the verdict shown.
- `kill -9` of the controller at each checkpoint: within the helper's end-of-input handling no container of the run is left running; `chain status` reports `indeterminate`; nothing continues; `ai-dev chain reconcile <run-id>` removes leftovers and records `ended` (SC-006).
- A helper that cannot confirm termination (test hook): `chain_indeterminate`, no diff until reconciliation.
- A full disk while the diff is written after a review PASS (fault injection): `chain_indeterminate`, exit 8, no `diff.patch`, the verdict shown; after space is freed, reconciliation produces the diff, and the outcome stays `chain_indeterminate`.
- The Workflow State changed during the last review, which says PASS: `chain_authorization_invalid`, exit 6, with the diff and the verdict shown.
- A deadline whose termination is confirmed only by reconciliation: `chain_deadline_exceeded` afterwards. An agent that exits 0 and whose container cannot be confirmed gone: `chain_indeterminate` before and after.
- The outcome function has a table-driven test over every pair of rules, with and without a checked tree, in both orders.
- A crash before any stop rule, with the Workflow State changed since: reconciliation records `chain_indeterminate` and lists both rules.

## 7. Changes in the live repository, limits and overhead

- During a step, change `specs/demo/spec.md` or `workflow-state.json` in the live repository: the run stops before the next step with `chain_authorization_invalid`. Change an ordinary file or HEAD: the run continues and the diff carries the warning. Change a file under the run's `trees/`, between steps or before the diff: `chain_indeterminate` (`run_data_changed`), no diff, also after reconciliation.
- A run longer than five minutes continues past `start_by`.
- A test agent exceeding memory, processes, workspace size, stream bytes, request count: `chain_limit_exceeded` naming the limit, with the helper alive to report it.
- A snapshot of 15,000 entries of 100 bytes seeds without running out of space; one entry more is refused by the plan with `snapshot_limit`.
- `kill -9` of the controller after `diff.patch` is written and before `ended`, then a change under `snapshot/`: reconciliation reports no diff and no `diff.patch` remains.
- An implementation killed for memory before any export: `chain_limit_exceeded`, `Diff: none (no checked tree)`. A remediation killed so: the same outcome, with the diff of the implementation's tree, named in its header.
- The proxy killed during a step: `chain_isolation_unavailable` (`proxy_lost`). A review step lost: `chain_review_inconclusive`.
- A request whose messages hold `task-management-workflow-state`, a pattern-shaped token and 1 MiB of base64url text is forwarded, with a warning for the token only.
- 16 requests at once, each with 500,000 values as one-member objects, flat and nested 60 deep, and, in another step, 7 with 32 MiB bodies (under the step's 256 MiB), one of them sent slowly: all are forwarded and the proxy stays within its memory. A body full of U+2028 is forwarded no larger than it came. One value more: `chain_limit_exceeded` (`body_values`).
- A build that leaves an ignored 20 MiB binary in `/workspace`: the run continues; the path is listed as left out in the report, its JSON and the diff's header, and its content is in `ignored/<n>.tar`.
- An agent that plants a hook and then runs into the step's deadline, enforced by the helper before the controller's `K` arrives (test hook): `chain_security_violation`, with both rules listed.
- A run whose deadline passes during a step: `chain_deadline_exceeded`, never `proxy_lost`, also when the controller is delayed until the proxy has exited.
- A proxy container that cannot be confirmed removed after a review PASS (test hook): `chain_indeterminate`, no diff, the verdict shown; reconciliation removes it and produces the diff, and the outcome stays `chain_indeterminate`.
- A file changed under the run's `snapshot/` before a step or before the diff: `chain_authorization_invalid` (`snapshot_changed`), exit 6, no diff. The same change found by reconciliation after a crash: `chain_indeterminate`, no diff.
- The fake provider answers 401 during the implementation and, in another run, during the review: both `chain_step_failed`, naming the provider and the step.
- In a scratch Go module with one dependency, the test agent runs `go build ./...` and `go test ./...` in `/workspace`, and in the review on the read-only `/review`; and compares `/base` with `/review`.
- With an agent that exits at once, the controller overhead stays within the bound of [chain-cli.md](contracts/chain-cli.md) (SC-004).

## 8. Real agents (owner's authorization each time)

With the agent image built from the repository and per-run keys created for the run with a provider spend limit, `ai-dev chain run` on a small feature of a scratch repository: the run reaches a review outcome; the proxy reports show only the allowlisted hosts and paths; no interaction request; the keys are revoked at the provider afterwards. This is the G-ISOLATION measurement of the agents' behavior and is repeated for G-RELEASE.
