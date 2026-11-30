# Quickstart: Project Initializer

**Feature**: 017 | **Date**: 2026-11-30 | **Plan**: [plan.md](plan.md)

Validation scenarios for the owner. Steps 1 to 5 use fake generators only, so they need no network and no toolchain. Step 6 is the real-toolchain verification of SC-002.

## Prerequisites

- macOS or Linux; Go 1.27.4; this branch built with `go build -o /tmp/ai-dev-017 ./cmd/ai-dev`.
- A fake tools directory, `/tmp/new-fakes`, with executables named `spring`, `gradle`, `mvn`, `go`, `uv`, `uvx`, `npm`, `specify`, `java` and `node`. Each appends its arguments to `/tmp/new-fakes/calls.log` and writes a small fixed tree into its current directory. The tasks provide these fakes as test fixtures; copy them from `internal/stackapply/testdata/fakes/`.
- A shell with `PATH=/tmp/new-fakes:/usr/bin:/bin` for steps 1 to 5.

## 1. The catalog (US3, F017-FR-018)

Run `/tmp/ai-dev-017 new options` and `/tmp/ai-dev-017 new options --format json`.

Expected: the six languages, their versions and frameworks, the rules, the four components, and each generator's network and third-party-code flags, as in [contracts/new.md](contracts/new.md). Exit 0.

## 2. Plan and apply without the assistant (US3, SC-003, SC-004)

1. `/tmp/ai-dev-017 new plan --project-dir /tmp/new-a/shop --lang typescript --version 24 --framework react --framework-version 9.4.0 --build npm --harness tests-lint-format --harness agent-harness --output /tmp/new-plans/a.json`

   Expected: `plan_written`, the digest, and the text listing `npm exec --yes --package=create-vite@9.4.0 …` with its three warnings. `/tmp/new-a/shop` does not exist yet.
2. `/tmp/ai-dev-017 new apply --plan /tmp/new-plans/a.json --confirm-plan <digest>`

   Expected: `created`. `/tmp/new-a/shop` holds the fake tree plus the harness files. `calls.log` shows exactly the plan's argument vectors. No `.ai-dev-new-*` directory remains in `/tmp/new-a`.
3. Repeat step 1 with `--name -rf`. Expected: usage error, exit 2, and `calls.log` unchanged.
4. Repeat step 1 with `--lang kotlin --build maven`. Expected: `incompatible` with `kotlin-gradle-only`, exit 1, no plan file.

## 3. Refusals leave nothing (SC-004)

With a fresh plan for `/tmp/new-b/app`, check each case writes nothing into the target and leaves no staging directory:
- a wrong digest (`digest_mismatch`);
- one byte changed in the plan file (`plan_modified`);
- a file created in `/tmp/new-b/app` after planning (`target_not_empty`);
- the fake `npm` changed to exit 3 (`generator_failed`, subject `npm`);
- the fake writing a symbolic link (`unsafe_output`);
- the fake writing `.prettierrc.json` itself (`harness_collision`).

## 4. The assistant (US1, US2, US4, SC-001, SC-006)

In a terminal, `cd /tmp && /tmp/ai-dev-017 new`. Choose a target `/tmp/new-c/svc`, Go, 1.27, framework none, all four harness components, agents claude-code and codex-cli. Type the digest.

Expected:
- each step offered only compatible options;
- the plan showed the steps, every harness file and the digest before anything was written;
- `/tmp/new-c/svc` holds `go.mod`, `internal/example/`, `Makefile`, `.github/workflows/ci.yml`, the agent files, `.specify/` and `.specify/memory/constitution.md`;
- when offered, answer no to `ai-dev init` and `ai-dev setup`: `/tmp/new-c/svc` has no `.git` and no `.ai-dev/agents.json`.

Run it again for `/tmp/new-c/svc2`, cancel at the framework step: nothing exists at `/tmp/new-c/svc2`.

## 5. Help and usage (A1–A3)

`/tmp/ai-dev-017 help new`, `/tmp/ai-dev-017 new plan --help`, and `/tmp/ai-dev-017` alone. Expected: the help of each, and the usage line with `new` after `advise`.

## 6. Real toolchains (SC-002, the owner's verification)

With the real `PATH` and network, for each language's default combination (R-02: Java 25 none Gradle; Kotlin 25 none Gradle; Go 1.27; Python 3.15 none; TypeScript 24 none; JavaScript 24 none) and with all four components, create the project with `ai-dev new plan` and `new apply`. In each project install dependencies with its own command where it has one (`npm install`, `uv sync`), then run `make build`, `make test` and `make lint`: all must pass. Then `ai-dev doctor` in the project: its Spec Kit and constitution checks pass. Record each combination's result, the tool versions and the date in the feature's tasks. Repeat for Spring Boot (Java and Kotlin), Django and React when time allows.
