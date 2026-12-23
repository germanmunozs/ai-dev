# 008 · Git Management

**English** · [Español](008-git-management.es.md)

Initializes and configures Git repositories in a **supervised, deterministic and audited** way on macOS (APFS), Linux (local ext4) and, from v0.9.0, Windows (local NTFS, with Git for Windows; see [020](020-windows-native.md#git-management)). It strictly separates four phases: **inspect → plan → authorize → apply**, plus a read-only **reconciliation**.

```mermaid
flowchart LR
    I["init inspect<br/>read-only"] --> P["init plan<br/>canonical plan + digest"]
    P --> F[("plan.json<br/>outside the project")]
    F --> A1["init apply<br/>--issue-authorization<br/>(issues and applies)"]
    F --> A2["init apply<br/>(consumes an<br/>issued authorization)"]
    A1 & A2 --> K{{"Safety kernel"}}
    K --> R1["applied / already_applied"]
    K --> R2["refused · failed ·<br/>partially_applied ·<br/>state_indeterminate"]
    R2 --> REC["init reconcile<br/>report without authority"]
    REC -. "new plan +<br/>--reconciles-authorization" .-> A1
```

## Strategies

| Strategy | Branches | Notes |
|---|---|---|
| `basic` | `--initial-branch` | Minimal repository |
| `github-flow` | `--initial-branch` | Main branch + short-lived branches |
| `trunk-based` | `--trunk-branch` | A single trunk branch |
| `git-flow` | `--initial-branch`, `--production-branch`, `--development-branch` + prefixes `feature/bugfix/release/hotfix/support/version-tag` | Dialects `avh` (exactly 8 `gitflow.*` keys) and `git-flow-next` |

```mermaid
gitGraph
    commit id: "initial_commit + initial_ref_cas"
    branch develop
    checkout main
```

In Git Flow, the development branch is created with a CAS (`development_ref_cas`) that points it at the initial commit; it does not create a new commit. If there is no history yet, it stays as a pending dependency (`development_branch_pending_initial_history`) instead of being invented.

## Inspection

`init inspect` reports:
- the project's physical identity (device + inode);
- the state of the repository, HEAD, refs, index and worktree;
- operations in progress (sequencer);
- local and Git Flow configuration;
- conversion risks (`.gitattributes`);
- the `.ai-dev/config.json` project configuration;
- the filesystem;
- the identity of the Git tool.

Everything runs under a sanitized Git environment: no system configuration, no prompts, no network and no credential helpers.

## Plan

`init plan` produces a **canonical, deterministic** plan identified by its `sha256` digest. It contains:
- the ordered list of operations, with the exact argv of each;
- the preconditions and postconditions;
- the approval tuples for each file in the initial commit;
- a strategy report.

The plan is written only outside the project and unsafe destinations are refused. Regenerating it on the same state produces the same digest.

Possible operations:
- `repository_init` and `git_config_write`;
- `create_project_config_directory` and `project_config_write`;
- `initial_commit`, `initial_ref_cas` and `prepared_index`;
- `development_ref_cas`;
- `verification`.

## Optional initial commit

With `--initial-commit`, a commit is planned from an explicit list of files (`--include`), with its message, author, committer and dates.

- **Before writing anything:** the message is validated as a Conventional Commit and the files are scanned for secrets.
- **Building the commit:** blobs, trees and commit are computed in process and created as objects. The ref is updated with a CAS on a nonexistent ref.
- **Index:** installed with a 13-step protocol over `index.lock`.
- **Approval:** each file requires its tuple (`--approve-file`, or `--approve-ignored-file` if it is ignored), plus `--confirm-initial-commit`.
- **Line endings:** with an effective `core.autocrlf` of `true` or `input` (Git for Windows' installer sets `true`), the commit is planned only when every included file is a regular file without a CR byte, because only then are the committed bytes the file's; otherwise the plan refuses with `attributes_incompatible`.

## Authorization and its lifecycle

An authorization binds a plan, by its digest, to a project, by its physical identity, and to its approvals. It is consumed **only once**.

```mermaid
stateDiagram-v2
    [*] --> issued: --issue-authorization
    issued --> claimed: owning attempt's CAS
    claimed --> issued: refusal without effects (claim released)
    claimed --> mutation_started: durable mutation intent
    mutation_started --> applied
    mutation_started --> failed
    mutation_started --> partially_applied
    mutation_started --> state_indeterminate
    applied --> [*]
    failed --> [*]
    partially_applied --> [*]
    state_indeterminate --> [*]
```

Repeating `apply` with an already `applied` authorization for the same plan returns `already_applied`, after verifying the postconditions again under the lock. It runs nothing again.

## Apply sequence (safety kernel)

```mermaid
sequenceDiagram
    actor O as Operator
    participant AP as init apply
    participant GM as gitmanager.Apply
    participant K as Safety kernel
    participant ST as gitstore
    participant D as OperationDispatcher
    participant G as gitprocess (Git)

    O->>AP: --plan, --confirm-plan sha256:…, --authorization-id
    AP->>GM: ApplyRequest
    GM->>ST: durable record of the attempt
    GM->>GM: fresh inspection + plan regeneration
    GM->>GM: regenerated digest == confirmed (otherwise: plan_stale)
    opt --issue-authorization
        GM->>ST: exclusive issuance (issued)
    end
    GM->>K: bind plan, project, scope and approvals
    K->>ST: apply lock by device/inode
    K->>ST: CAS issued → claimed
    K->>GM: preflight (message, secrets, objects)
    K->>ST: audit mutation_intent + CAS → mutation_started
    loop each operation, in order
        K->>D: Execute(op, MutationPermit)
        D->>D: revalidates preconditions
        D->>G: exact argv
        G-->>D: result
        D-->>K: completed | failed | indeterminate
        Note over K: stops at the first failure,<br/>no rollback or retry
    end
    K->>GM: postcondition verification
    K->>ST: audited release of resources
    K->>ST: terminal CAS (single close: terminal.go)
    K-->>AP: GitApplyResult
    AP-->>O: status, reason, exit
```

Key guarantees:
- **No rollback or retry:** on a failure, execution stops. The remaining operations are reported as not started and the state reflects only verified evidence.
- **A single terminal close:** `terminal.go` is the only place that closes an attempt. Store failures whose outcome cannot be verified produce `state_indeterminate`, never an assumed success.
- **A single winner:** with concurrent runs, the claim CAS and the apply lock guarantee that only one attempt mutates.
- **Supervised reconciliation:** `init reconcile` is read-only and grants no authority (`grants_mutation_authority: false`). Resuming needs a new plan and a new authorization that declares `--reconciles-authorization`. A plan over a repository ai-dev already initialized adopts the branch recorded in `.ai-dev/config.json`, but only if it reproduces that file byte for byte (REC-05). That way, recovering an interrupted initialization does not clash with its own configuration.
- **Interruptions (INT-01):**
  - A Ctrl-C (SIGINT) or SIGTERM **before** mutating is refused cleanly with the reason `interrupted`, and the authorization stays usable.
  - **During** the mutation, the interruption is deferred: the current operation, the verification, the release and the terminal close always finish, and no new operation starts. Git runs in its own process group, so the terminal's Ctrl-C never kills it halfway.
  - SIGKILL cannot be deferred, but it is covered by crash recovery.
- **Git locks:** an `index.lock`, `config.lock`, `HEAD.lock`, `packed-refs.lock` or `refs/**.lock` left by another process refuses the plan with `lock_conflict`. If one appears later, it refuses the operation before any object is created. ai-dev never deletes someone else's lock.
- **Effects that cannot be proven:** an effect that cannot be proven absent is never reported as `failed`, but as `state_indeterminate`.

## Project configuration

Once applied, the plan leaves `.ai-dev/config.json` (0644) with the strategy and branches. It is written with the cycle temp 0600 → chmod → fsync → digest verification → `link` to the absent destination. It **never overwrites** an existing file. A later plan compares the configuration with the repository (`compatible` or `configuration_mismatch`).

## Interactive wizard

`ai-dev init` without a subcommand guides you step by step:
1. Choose the strategy (there is no default).
2. Decide whether to initialize the repository.
3. Enter the branches.
4. Enter the plan destination and confirm the write.
5. **Type the plan digest.**
6. Enter the declared operator.

No authority is created until every confirmation is complete. Without a TTY it is refused with `interactive_terminal_required`, and cancellation or an EOF ends without effects.

## Conventional Commits validator

`ai-dev git commit validate` is independent of Git: it validates type, scope, `!`, description, body, footers and `BREAKING CHANGE`, with a size limit. It is the same validator the initial commit uses.

```sh
ai-dev git commit validate --message "feat(git): add initial commit"
```

## Non-interactive example from start to finish

```sh
ai-dev init inspect --project-dir ./my-project

ai-dev init plan --project-dir ./my-project --strategy trunk-based \
  --initialize-repository --trunk-branch trunk \
  --initial-commit --initial-commit-message-file ../msg.txt --include README.md \
  --author-name Ada --author-email ada@example.org \
  --committer-name Ada --committer-email ada@example.org \
  --author-date 2026-11-18T10:00:00Z --committer-date 2026-11-18T10:00:00Z \
  --output ../plan.json --format json

ai-dev init apply --plan ../plan.json --confirm-plan sha256:<digest> \
  --authorization-id <uuid> --issue-authorization --authorized-by operator \
  --confirm-initial-commit --approve-file '<tuple from the plan>'

ai-dev init reconcile --plan ../plan.json --authorization-id <uuid>
```
