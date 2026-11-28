# Quickstart: Agent Extension Advisor

**Feature**: 016 | **Date**: 2026-11-27 | **Plan**: [plan.md](plan.md)

Validation scenarios for the owner. They use fake agents only, never a real coding agent. The shapes are in [contracts/advise.md](contracts/advise.md).

## Prerequisites

- ai-dev built from this branch: `go build -o /tmp/ai-dev-016 ./cmd/ai-dev`.
- This repository, and a throwaway copy of it for plan and apply: `git clone . /tmp/advise-copy`.
- A directory outside both for plan files, for example `/tmp/advise-plans`.

## 1. Advice in this repository (US1, SC-001)

```sh
/tmp/ai-dev-016 advise
/tmp/ai-dev-016 advise --format json > /tmp/a1.json
/tmp/ai-dev-016 advise --format json > /tmp/a2.json
cmp /tmp/a1.json /tmp/a2.json
```

Expected:
- at least five recommendations, each with evidence. Among them:
  - `review-subagent/claude-code`, citing `.specify/memory/constitution.md` line 85;
  - `format-on-edit` for the Go module;
  - `hosting-mcp` with hosting `github`;
- `speckit-skills/claude-code` reported `present`;
- the targets are the built-in assignment, Claude Code and Codex CLI;
- `cmp` prints nothing;
- exit code 0.

## 2. Filters and the capability matrix (US1, US2)

```sh
/tmp/ai-dev-016 advise --kind hook
/tmp/ai-dev-016 advise --agent opencode
/tmp/ai-dev-016 advise capabilities
```

Expected:
- only hooks in the first command;
- OpenCode with no hook recommendation, listed under "not offered: hook (unsupported)";
- 40 matrix entries in catalog order, every `supported` one with a source, a version and the date.

## 3. A credential in a remote (SC-011)

In the copy, run `git -C /tmp/advise-copy remote set-url origin https://user:secret123@github.com/x/y.git`, then `/tmp/ai-dev-016 advise --format json` from the copy.

Expected: hosting `github`, and `grep -c secret123` over the output prints 0.

## 4. Plan and apply (US3, SC-007, SC-008)

From `/tmp/advise-copy`:

1. Run `/tmp/ai-dev-016 advise plan --select review-subagent/claude-code --select commit-message-skill/claude-code --output /tmp/advise-plans/p1.json`.

   Expected: the text shows both files in full and the digest; `git status` is clean.
2. Run `/tmp/ai-dev-016 advise apply --plan /tmp/advise-plans/p1.json --confirm-plan sha256:<wrong>`.

   Expected: `digest_mismatch`, exit 1, `git status` clean.
3. Run the same with the right digest.

   Expected: `applied`; `git status` shows exactly the two new files, unstaged.
4. Repeat step 3.

   Expected: `already_applied`, exit 0.
5. Plan `guard-authority-files/claude-code` to `p2.json`, then create or edit `.claude/settings.json` by hand (this repository has none), then apply `p2.json`.

   Expected: `stale`, nothing written.
6. Run `advise plan --select tests-skill/claude-code --output ./inside.json` (a recommendation still missing: the selection is checked before the output location).

   Expected: `unsafe_output_path`, exit 2, no file created.

## 5. Ask an agent (US4)

Use a fake `claude` early on `PATH` that records its arguments and prints a fixed line. Run `PATH=/tmp/fake:$PATH /tmp/ai-dev-016 advise --ask claude-code`.

Expected: the report, then the "Agent opinion" header, then the fake's line; the fake received the catalog invocation with the fixed instruction. `--ask claude-code --format json` exits 2 and the fake records nothing.

## 6. Cockpit (US5)

Run `/tmp/ai-dev-016 tui` in the copy and open the Advisor area.

Expected: the same recommendations as step 1, in the same order. Choosing "plan" asks for the identifiers and the output path, shows the exact command and runs it only after confirmation. Choosing "apply" asks for the plan path and the digest, with neither filled in.

## Automated suite

```sh
go test -race ./...
```

It includes:
- the matrix and rule-set tests (SC-002, SC-003, SC-004);
- the determinism test over fixtures (SC-005);
- the structural and recording-executor tests (SC-006);
- every refusal of plan and apply with a 0-byte check of the project tree (SC-007);
- the credential-URL vectors (SC-011);
- the `--ask` test with a fake agent (SC-009).
