# Implementation Plan: Project Initializer

**Branch**: `feature/017-project-initializer` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

## Summary

- **`ai-dev new`** creates a project from a stack chosen step by step, through each ecosystem's official generator, and adds a harness from built-in templates, under a digest-confirmed plan ([contracts/new.md](contracts/new.md)).
- **The stack catalog** (`stack-catalog/1`) covers Java, Kotlin, Go, Python, TypeScript and JavaScript, with Spring Boot, Django and React as frameworks. It was verified on 2026-11-30 from official documentation, package metadata, published source and help output; no generator was run (research R-01 to R-03).
- **Generators** run as fixed argument vectors in a staging directory next to the target, with the developer's environment plus fixed catalog variables. The output is verified, the harness is added without touching generated files, and the result reaches the target with one `rename` (R-05, R-06, R-08).
- **The agent harness** comes from 016's rules and templates, evaluated on the signals the choices imply (R-07).
- **`new plan` / `new apply`** reuse 016's canonical plan, digest, `planoutput` and plan re-derivation; **`ai-dev new`** is a line-based assistant on the pattern of `ai-dev setup` that ends by offering `ai-dev init` and `ai-dev setup` (R-09, R-11).
- **Packages:** `internal/stack` is pure; `internal/stackapply` is the only writer and the only place that starts generators (R-13).

## Technical Context

- **Language and dependencies:** Go 1.27.4, standard library only: `encoding/json`, `crypto/sha256`, `embed`, `os.Root`, `os/exec` through `internal/system`. `go.mod` is unchanged. The harness templates are embedded text.
- **Storage:** none of ai-dev's own. `new plan` writes only its `--output` file; `new apply` writes only the staging directory, which becomes the target or is removed.
- **Testing:**
  - **`internal/stack`**, pure:
    - the catalog's completeness: every entry has a source, a version verified and a date (F017-FR-001);
    - every compatibility rule, accepted and refused (F017-FR-003);
    - each metadata pattern with hostile values (`-rf`, spaces, quotes, `$()`, `..`, control characters) (SC-003);
    - each generator's filled argument vector, byte for byte, for every catalog combination (SC-003);
    - only `npm exec --yes` carries an automatic acceptance (F017-FR-022);
    - plan determinism (each combination built twice, compared byte for byte), canonical encoding, digest, `ParsePlan` and re-derivation;
    - the harness templates against 016's deny list (SC-005);
    - the agent harness: 016's recommendations for each stack's implied signals (R-07).
  - **`internal/stackapply`**, on the real file system with fake generators (shell scripts in `testdata/fakes/`, on a private `PATH`):
    - the steps run in order, in staging, with the exact `argv` and the catalog variables;
    - each refusal and failure of SC-004, with the target and its parent compared before and after, and no staging directory left;
    - a target filled between the checks and the rename;
    - a step that exceeds its time limit;
    - the base constitution preserved across the fake `specify`.
  - **`internal/system`:** `Spec.Env` adds and replaces variables; the zero value keeps the parent's environment.
  - **`internal/app`:**
    - options, usage and exit codes of the four commands;
    - the assistant through a pseudo-terminal: compatible options only, cancel at each step, the digest typed, the same digest as `new plan` (SC-001, F017-FR-017);
    - the offers of `init` and `setup` with a recording launcher: run only when accepted, with the target as working directory (US4);
    - no terminal: exit 2.
  - **Structural:** `go list -deps` for `internal/stack` and `internal/stackapply`, and the write-call scan of `internal/testutil/sourcecheck` for `internal/stack` (SC-006, R-13).
  - **End-to-end** (built binary, fake generators only): `new options`, `new plan` and `new apply` for one stack per language, and the refusal matrix.
  - **Real toolchains:** SC-002 is the owner's manual verification, quickstart step 6, recorded in the tasks (spec Clarifications 2026-11-30).
- **Target platforms:** macOS and Linux. Elsewhere `new apply` and the assistant's apply refuse with `platform_unsupported`; `new options` and `new plan` work.
- **Project type:** CLI.
- **Performance:** no target in the spec. Each generator step has a 10-minute limit (R-08); planning reads only the target check, looks up each generator on `PATH`, and runs the language's read-only version command for the `language_version_missing` notice (contracts/new.md).
- **Constraints:**
  - Existing commands, outputs and cockpit behaviour are unchanged except A1–A3.
  - No real generator or coding agent runs in tests, and tests need no network (SC-007).
  - `ai-dev new` creates no Git repository, writes no agent configuration and records no Workflow state (SC-006).

## Constitution Check

| Principle | Status |
|---|---|
| I. Specification First | PASS: spec approved by the owner on 2026-11-30, with Amendments A1–A3 applied (`7f04786`) |
| II. Architecture Before Framework | PASS: no framework. The pure catalog and planner, the single writer, and the reuse of 016's plan machinery follow from F017-FR-015, FR-016 and FR-019 (R-13) |
| III. Simplicity and YAGNI | PASS: one build tool per ecosystem except Java (Gradle and Maven, both requested by the spec's examples); dependencies only for Spring Boot; a line-based assistant; no sandbox or merge engine. The new `system.Spec.Env` field is the smallest change that lets generators get fixed variables |
| IV. Testable by Design | PASS: pure functions over the catalog; fake generators on a private `PATH`; a pseudo-terminal for the assistant; real toolchains as the owner's recorded verification, since they need the network |
| V. Security by Design | PASS: threats and controls in R-14. Fixed argument vectors and strict metadata; pinned downloads; one admitted automatic acceptance; untrusted output verified before it reaches the target; plan re-derivation; no new dependency |
| VI. Observability by Design | PASS: every refusal has a closed reason and subject; the result lists each step's exit code; the plan shows the network, third-party-code and auto-accept warnings |
| VII. Reproducibility | PASS: the catalog records sources, versions and dates; plans are deterministic; the created project's commands live in its own `Makefile` and CI |
| VIII. AI-Assisted Engineering | PASS: independent review before the PR, as in 012–016. The base constitution carries "cross-agent review", so new projects inherit the principle |
| IX. Human Authority | PASS: nothing is created without the typed digest; `init` and `setup` run only on acceptance, with their own confirmations; no repository, agent configuration or Workflow record is created by `new` itself |

Post-design re-check: PASS. Changes to existing code:
- `system.Spec` gains `Env` (backward compatible);
- the catalog, help, usage and completion gain `new` (A1–A3);
- no change to 016's packages: `internal/stack` calls `advise.Evaluate` and `advise.BuildPlan` as published.

## Design

- **`internal/stack`** (new; pure):
  - `catalog.go`: languages, frameworks, build tools, generator entries and rules as data, with sources and dates (R-02, R-03).
  - `metadata.go`: the patterns and defaults of R-04.
  - `harness.go` and `templates/`: the four components per stack, embedded (R-06), and the base constitution (R-08).
  - `agents.go`: the synthetic tree and the call into 016 (R-07).
  - `plan.go`: `BuildPlan(choices) (Plan, *Refusal)`, the canonical encoding and digest, `ParsePlan(bytes)`, `Reproduces(plan) bool`, and the text renderer.
  - `options.go`: the `ai-dev.new-options/v1` document.
- **`internal/stackapply`** (new; the only writer): `CheckTarget`, `MissingProgram` and `LanguageNotice` (read-only, used when planning); `Apply(ctx, plan, launcher) Result`, with the target checks, staging, the steps through `system.Launcher` with `Spec.Env` and a per-step time limit, the verification walk, the harness writes in an `os.Root`, the rename and cleanup (R-08). `apply_posix.go` / `apply_other.go` as in `adviseapply`.
- **`internal/system`:** `Spec.Env`; `OSLauncher` sets `cmd.Env` from the parent's environment with those entries added or replaced.
- **`internal/app/new.go`** (new): `RunNew(ctx, args, deps)`: options, the assistant (R-11), `planoutput.Write` with the prohibited areas of R-09, `stackapply.Apply`, rendering and exit codes, and the offers of `init` and `setup` through the launcher.
- **`internal/app/{app,catalog,help,completion}.go`:** route `new`; the four catalog entries with completion from the stack catalog (R-12); `new` in the usage line and the general help after `advise`.
- **Documentation:** README and README.es (the command, the catalog summary, the harness, the warnings and what runs where), CHANGELOG and CHANGELOG.es under `[Unreleased]`, SECURITY (generators run with the developer's permissions; the one admitted auto-accept; verification of generated output).

## Owner decisions on the plan (confirmed 2026-11-30)

These interpretations go beyond the spec's text. The owner confirmed all ten on 2026-11-30 ("si, confirmo las diez"); the tasks follow them.

1. **"Official generator" includes the build tool's own initializer** (R-01): `uv init` (Astral), `gradle init`, Maven's archetype and `create-vite`, besides `spring init`, `django-admin` and `specify`. Without this, Python and JVM projects without a framework have no generator.
2. **The catalog of R-02:**
   - Java and Kotlin with Spring Boot 4.2.0, or none with Gradle (and Maven for Java);
   - Go with none;
   - Python with none or Django 6.1.3, through uv;
   - TypeScript and JavaScript with none (Vite's vanilla template) or React, through npm.
   - **FastAPI is excluded:** it has no project generator. Initial dependencies only for Spring Boot, from a closed list.
3. **Edits to generated manifests are generator steps** (R-06): `npm pkg set` and `uv add --dev --frozen`, listed in the plan and covered by its digest, setting only keys the pinned template does not define. ai-dev itself still writes no generated file (F017-FR-023). The alternative is no test runner, linter or formatter for Node and Python.
4. **JVM linting and formatting need no build-file edit** (R-06): a Gradle init script from the harness applies Spotless, and Maven runs fully qualified, pinned plugin goals with the harness's configuration file. The alternative is JVM projects without a linter or formatter, contrary to F017-FR-010.
5. **The base constitution is written before `specify init`,** which keeps an existing constitution, and is checked byte for byte afterwards (R-08). This is the one harness file that precedes the generators; otherwise `specify init`'s placeholder constitution would always collide with it under F017-FR-023.
6. **The agent harness follows 016 exactly as published** (R-07): JVM projects get the instruction file, the guard hook and the review subagent, but no format or tests extensions, because 016 has no JVM signals; no hosting MCP and no commit skill, because the project has no remote or repository yet.
7. **SC-002's "immediately after creation" includes the project's own dependency install** (`npm install`, `uv sync`), because the admitted generators install no dependencies.
8. **The assistant is line-based**, like `ai-dev setup`, and asks the developer to type the whole plan digest, like `ai-dev init` (R-11).
9. **`new apply` re-derives the plan from its choices** and refuses with `plan_not_reproduced` otherwise (R-09), as `advise apply` does after its review.
10. **Gradle and Maven's own downloads:** the generated builds resolve plugins and dependencies from their repositories when the developer first builds, as any Gradle or Maven project does; the plan warns `network` for those stacks.

## Project Structure

```text
specs/017-project-initializer/
  plan.md, research.md, data-model.md, quickstart.md, contracts/new.md
internal/stack/{catalog,metadata,harness,agents,plan,options}.go, templates/, *_test.go, deps_test.go   NEW
internal/stackapply/{apply,apply_posix,apply_other}.go, testdata/fakes/, *_test.go, deps_test.go     NEW
internal/system/{launcher,oslauncher}.go, oslauncher_test.go   MODIFIED (Spec.Env)
internal/app/new.go, new_test.go, new_pty_test.go              NEW
internal/app/{app,catalog,help,completion}.go                  MODIFIED (route, catalog, usage, help)
cmd/ai-dev/new_e2e_test.go                                      NEW
tests pinning usage, general help, catalog and completion      UPDATED (A1–A3)
README.md, README.es.md, CHANGELOG.md, CHANGELOG.es.md, SECURITY.md, SECURITY.es.md   UPDATED
```

## Quality Gates

| Gate | How | Pass condition |
|---|---|---|
| Format | `gofmt -l .` | no output |
| Vet | `go vet ./...` and `GOOS=linux go vet ./...` | exit 0 |
| Tests | `go test -race ./...` in `gates` on `macos-latest` and `ubuntu-latest` | exit 0 |
| Static analysis | `staticcheck ./...` for linux and darwin (CI `static-analysis`) | exit 0 |
| Vulnerabilities | `govulncheck ./...` (CI `static-analysis`) | no reachable vulnerability |
| Dependencies | `go.mod` and `go.sum` unchanged | pass |
| Build | the existing cross-builds (darwin, linux, windows, freebsd), and `CGO_ENABLED=0 go build ./cmd/ai-dev` | exit 0 |
| Boundaries | the structural tests of R-13 | pass |
| No real processes | the ordinary suites run only fakes and need no network (SC-007) | pass |
| Templates | 016's deny list over every harness template (SC-005) | pass |
| Regression | suites of Features 001–016 | pass with only the A1–A3 expectations updated (SC-008) |
| Real toolchains | quickstart step 6 by the owner | every default combination's build, test and lint pass, recorded in the tasks (SC-002) |
