# Tasks: Project Initializer

**Input**: `spec.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/new.md` and `quickstart.md` in this directory.

**Tests**: mandatory (constitution IV), written before the code they cover; each must be seen failing before its implementation. Each test task names the requirement or success criterion it proves.

- **No test may start a real generator or a real coding agent, or need the network** (SC-007). Every generator (`spring`, `gradle`, `mvn`, `go`, `uv`, `uvx`, `npm`, `specify`) is a fake shell script from `internal/stackapply/testdata/fakes/`, on a private `PATH` built like `makeFakePATH` in `cmd/ai-dev/main_test.go`. A test that needs the real `go` binary for building ai-dev itself never puts it on the fakes' `PATH`.
- **`internal/stack` tests** are pure: no file system except `fstest.MapFS` and the embedded templates.
- **`internal/stackapply`, `internal/app` and end-to-end tests** use the real file system in `t.TempDir()`.

**Owner decisions applied** (plan.md, confirmed 2026-11-30, "si, confirmo las diez"):

1. "Official generator" includes the build tool's own initializer: `uv init`, `gradle init`, Maven's archetype, `create-vite`, besides `spring init`, `django-admin` and `specify`.
2. The catalog of research R-02, without FastAPI; initial dependencies only for Spring Boot, from the closed list of R-03.
3. Edits to generated manifests are `edit_manifest` steps (`npm pkg set`, `uv add --dev --frozen`), in the plan and its digest; ai-dev writes no generated file.
4. JVM lint and format need no build-file edit: a Gradle init script from the harness, and fully qualified, pinned Maven goals.
5. The base constitution is written before `specify init` and checked byte for byte afterwards.
6. The agent harness follows 016 as published (no JVM format or tests extensions; no hosting MCP, no commit skill).
7. SC-002 includes the project's own dependency install (`npm install`, `uv sync`).
8. The assistant is line-based and asks for the whole plan digest typed.
9. `new apply` re-derives the plan and refuses with `plan_not_reproduced` otherwise.
10. Gradle and Maven stacks carry the `network` warning.

**After `/speckit-analyze`** (2026-11-30, "si, aplícalos directamente y haz el commit"):
- **I1:** `--project-dir` defaults to `.` in `new plan` too.
- **U1:** the language-version check is a notice outside the plan and its digest.
- **A1:** T005 has closed lists of prompt-disabling and accepting options.
- **C1:** `gradle init --use-defaults` and `mvn -B` are prompt-disabling options under F017-FR-004, not automatic acceptances (R-03).
- **I2:** R-09 follows the contract's plan shape.
- **I3:** `q` cancels and an empty line takes the default.
- **U2:** no `.ai-dev-new-*` prohibited area.
- **I4:** the contract notes its exit-2 cases follow 008 and 016.
- **U3:** the CI hosting is GitHub Actions only.
- **I5:** agents default to 003's assignment.
- **G1:** T001 lists `catalog_test.go:51`.
- **S1:** the assistant applies its plan in memory.
- **T1:** the spec's example is Django.
- **G2:** `--dependency` completes the closed list.

**After the second `/speckit-analyze`** (2026-11-30, "si, aplícalos directamente y haz el commit"):
- **U4:** on macOS the Java check uses `/usr/libexec/java_home`, never the `/usr/bin/java` stub; the notice tests use a recording launcher; the quickstart fakes include `java` and `node`.
- **A2:** `generator_unpinned` derives from the catalog field `generator_pinned`.
- **I6:** plan.md says planning runs the read-only lookups.
- **A3:** `--console=plain` is an output option.
- **U5:** each language's version command is named.
- **T2:** the spec's edge case says the warning is shown with the plan.

**Story order**: US1's generator steps, plan and apply are the engine every other story uses, so US1 comes first and builds plans without harness files. US2 adds the harness to the same plan and apply. US3 exposes the engine without the assistant. US4 adds the offers. The MVP is US1 and US2 together (both P1).

## Phase 1: Setup

- [X] T001 Confirm the baseline on `feature/017-project-initializer`: run `gofmt -l .`, `go vet ./...`, `GOOS=linux go vet ./...` and `go test ./...`, and record the result here.
  - List every test that pins the top-level usage line, the general help's command list or the completion command list, with `git grep -n -E 'advise\|version|"advise", "version"' -- '*_test.go'`. At planning time these were:
    - `cmd/ai-dev/workflowguide_test.go:180`
    - `internal/app/completion_test.go:75,84`
    - `internal/app/gitmanagement_regression_test.go:35-36`
    - `internal/app/help_test.go:61,108`
    - `internal/app/workflowguide_test.go:197-198`
    - `internal/app/workflowstate_test.go:268`
  - Also list `internal/app/catalog_test.go:51,63` (`TestCatalogCoversRoutedPaths`): the command list, which gains `new`, `new options`, `new plan` and `new apply`, and the group list, which gains `new` because `new` has subcommands.
  - Record both lists here. Only these expectations may change (A1–A3, SC-008).

  **Result (2026-11-30):** `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `go test ./...` exit 0, every package ok. The pinned usage and command-list expectations are exactly the ten locations listed above, plus `internal/app/catalog_test.go:51,63`. The checklist `checklists/requirements.md` is 16 of 16.

## Phase 2: Foundational (blocks every story)

**The process environment (R-05)**

- [X] T002 [P] Tests in `internal/system/oslauncher_test.go`, before T003 (F017-FR-007):
  - a `Spec` with `Env: []string{"AI_DEV_T=1"}` gives the child the parent's environment plus `AI_DEV_T=1`;
  - an entry whose name the parent already has replaces it, and the child sees exactly one entry of that name;
  - the zero value of `Env` keeps the parent's environment exactly, as today.
- [X] T003 Add `Env []string` to `system.Spec` in `internal/system/launcher.go`, and in `internal/system/oslauncher.go` set `cmd.Env` only when `Env` is not empty: `os.Environ()` with each `NAME=value` entry added or replacing the entry of the same name. Every existing caller is unchanged.

**The shared template deny list (SC-005)**

- [X] T004 [P] Move the forbidden strings and the two regular expressions of `TestTemplatesNeverRelax` (`internal/advise/templates_test.go`) into `internal/testutil/templatecheck/templatecheck.go`, unchanged in content, exporting `CheckNeverRelaxes(t *testing.T, texts map[string]string)`. `TestTemplatesNeverRelax` calls it with the same texts and its own `len(texts) < 60` guard; `go test ./internal/advise/ ./internal/testutil/...` passes with the same result.

**The stack catalog (R-02, R-03, R-05)**

- [X] T005 [P] Tests `internal/stack/catalog_test.go`, before T006 and T007 (F017-FR-001, FR-002, FR-003, FR-004, FR-022):
  - `version` is `stack-catalog/1`; the languages are exactly, in order, `java`, `kotlin`, `go`, `python`, `typescript`, `javascript`, each with its versions ascending and its default among them (R-02: Java and Kotlin 21, **25**; Go 1.26, **1.27**; Python 3.14, **3.15**; TypeScript and JavaScript 22, **24**, 26);
  - every language's first framework is `none`; frameworks are exactly those of R-02 (Spring Boot 4.2.0 for Java and Kotlin, Django 6.1.3 for Python, React for TypeScript and JavaScript with create-vite 9.4.0); no `fastapi`;
  - every language, framework and generator entry has a non-empty `source`, `version_verified` and a `verified_on` date in `YYYY-MM-DD` (F017-FR-001);
  - every generator entry has a `program`, an `install_reference` starting with `https://`, at least one step, and `unavoidable` empty (R-03);
  - the closed dependency list is exactly `actuator`, `data-jpa`, `devtools`, `security`, `validation`, `web`, `webflux`, and only Spring Boot has one;
  - the fixed environment per step is exactly R-05's: `NO_COLOR=1` for all; `UV_PYTHON_DOWNLOADS=never`, `UV_NO_PROGRESS=1` for `uv` and `uvx`; `npm_config_update_notifier=false`, `npm_config_fund=false`, `npm_config_audit=false` for `npm`;
  - exactly one step in the whole catalog has a non-empty `auto_accept`, the `npm exec --yes --package=create-vite@9.4.0` step; no step's argument vector contains any of the accepting options `--yes`, `-y`, `--assume-yes`, `--force`, `-f`, except that one `--yes` (F017-FR-022);
  - the only prompt-disabling options in the catalog are exactly `--non-interactive` (`specify`), `--no-interactive` (`create-vite`), `-B` (`mvn`) and `--use-defaults` (`gradle`), each only on its own program (F017-FR-004, R-03); `--console=plain`, `-ntp` and `NO_COLOR` only change output;
  - `generator_pinned` is `true` exactly for the create-vite step, the `uvx` Django step and the Maven archetype step, and `false` for `spring`, `gradle init`, `go mod init`/`go mod edit`, `uv init` and `specify`; `edit_manifest` steps (`npm pkg set`, `uv add`) are not generators and carry no `generator_pinned` (data-model "Generator Entry");
  - every step whose program is downloaded at run time (`npm exec`, `uvx`, Maven's plugin and archetype) names an exact version (`create-vite@9.4.0`, `django==6.1.3`, `maven-archetype-plugin:3.4.1`, `archetypeVersion=1.5`) (F017-FR-022);
  - the create-vite templates are exactly `vanilla`, `vanilla-ts`, `react`, `react-ts` (R-03 note);
  - the Gradle and Maven entries carry `network: true` (owner decision 10).
- [X] T006 [P] Tests `internal/stack/rules_test.go`, before T007 (F017-FR-003, US3 scenario 1): each rule of R-02 accepted and refused, the refusal naming exactly its identifier: `spring-boot-java`, `kotlin-gradle-only` (Kotlin with Maven), `django-python`, `vite-node`, `framework-build` (for example Django with npm). An unknown language, version, framework, framework version or build tool is a usage refusal, distinct from a rule refusal. `Compatible(partial choices)` lists, for each next step, only the options that some complete combination accepts (US1 scenario 1).
- [X] T007 Implement `internal/stack/catalog.go`: the types of data-model.md ("Stack Catalog", "Language", "Framework", "Generator Entry", "Compatibility Rule"), the catalog as Go data with R-02's and R-03's sources, versions and dates, the rules, and `Compatible`. Generator argument vectors are fixed words plus the placeholders `{name}`, `{group}`, `{artifact}`, `{package}`, `{module}`, `{version}`, `{framework_version}`, `{dir}`, `{deps}` only.

**Metadata (R-04)**

- [X] T008 [P] Tests `internal/stack/metadata_test.go`, before T009 (F017-FR-005, SC-003):
  - each pattern of R-04 accepts its valid examples and refuses, for every field: a leading `-` (`-rf`, `--help`), a space, `'`, `"`, `=`, `\`, `$`, `$(id)`, `` ` ``, `..`, `/` (except in `module`), a NUL, a newline and other control characters, a non-ASCII letter, an empty value and an over-long value (`module` over 200 bytes);
  - defaults: `name` is the target's base name when it matches `^[a-z][a-z0-9-]{0,62}$`, otherwise a usage refusal asking for `--name`; a JVM `package` defaults to `{group}.{artifact with - removed}`; `artifact` defaults to `name`; Go's `module` defaults to `name`; `group` has the default `com.example`;
  - a field the chosen stack does not use is refused (contract: "one the stack does not use is a usage error").
- [X] T009 Implement `internal/stack/metadata.go`.

**Boundaries (R-13, SC-006)**

- [X] T010 [P] Structural tests `internal/stack/deps_test.go`: `go list -deps ./internal/stack` contains no `os/exec`, `internal/system`, `internal/gitmanager`, `internal/gitprocess`, `internal/gitstore`, `internal/configstore`, `internal/gatestore`, `internal/workflow`; its non-standard imports are only `internal/advise` and what `internal/advise` imports; and `sourcecheck.CheckPackageWritesNothing(t, ".")` passes.

**Fake generators (SC-007)**

- [X] T011 [P] Create `internal/stackapply/testdata/fakes/` with POSIX `sh` scripts named `spring`, `gradle`, `mvn`, `go`, `uv`, `uvx`, `npm`, `specify`, `java` and `node` (the last two only answer their version command, for quickstart runs on Linux; the unit tests of the notice use a recording launcher). Each appends one line `<program> <args joined with NUL-safe quoting>` and one line with the values of `NO_COLOR`, `UV_PYTHON_DOWNLOADS` and `npm_config_fund` to `$AI_DEV_FAKE_LOG`, then writes a small fixed tree into its working directory (or `{dir}`) matching the real generator's manifest (`build.gradle.kts`, `pom.xml`, `go.mod`, `pyproject.toml`, `package.json`, `manage.py`, `.specify/…`). Behaviour switches read from `$AI_DEV_FAKE_MODE` (`exit3`, `symlink`, `dotgit`, `fifo`, `big`, `sleep`, `prettierrc`, `constitution`, `escape`), so one fake set covers every refusal test. `specify` keeps an existing `.specify/memory/constitution.md` and otherwise writes a placeholder one, as the real one does (R-08). Add `internal/stackapply/fakes_test.go` with a helper `fakePATH(t) (dir, log string)` that copies the scripts with mode 0755 into `t.TempDir()`. Copy them for quickstart step 1 as its prerequisites say.

**Checkpoint:** catalog, rules, metadata, environment and fakes ready.

**Result of Phase 2 (2026-11-30):**
- `gofmt -l .` empty; `go vet ./...`, `GOOS=linux go vet ./...` and `GOOS=windows go vet` of `stack`, `advise` and `templatecheck` ok.
- `go test -race ./...` exit 0, every package ok.
- Builds for linux, windows and freebsd and `CGO_ENABLED=0 go build ./cmd/ai-dev` ok; `go.mod` and `go.sum` unchanged against `dev`.
- Each new test was seen failing (missing code) before its implementation; the fake tests run only the scripts of `testdata/fakes`.
- Every source and installation URL of the catalog answered HTTP 200 on 2026-11-30 (`curl -I`, read-only).

Notes for review:
- **Where steps run.** Spring Boot (`--extract {dir}`), create-vite (`{dir}`) and Maven's archetype create the project directory themselves; the other steps run inside it. Each step template has `Workdir` (`staging` or `project`) and each generator `ProjectDir` (`project`, or `{artifact}` for Maven, whose archetype names the directory after the artifact). data-model.md records both. US1 (T022) moves `staging/<ProjectDir>` onto the target.
- **Spec Kit placeholder.** The Spec Kit steps use `{agent}`, filled with the integration key (R-03's "`{first}`" and "`{key}`").
- **Rule order.** `framework-build` is checked before `vite-node`, so Python with npm is refused as `framework-build`, not by a Node version rule that does not concern it.
- **Not verified here:** whether `gradle init --test-framework junit-jupiter` is accepted for `kotlin-application` (R-03 gives it for both types); the owner's SC-002 run (T050) will show it.
- `templatecheck.Violations` returns the reasons, and `CheckNeverRelaxes` reports them; `TestTemplatesNeverRelax` keeps its guard of at least 60 texts.

## Phase 3: User Story 1 — Create a new project by choosing its stack step by step (Priority: P1) 🎯 MVP

**Goal**: the assistant asks the stack step by step, shows the plan with its exact generator commands and digest, and creates the skeleton through the official generator only after the typed digest.

**Independent Test**: with the fakes on `PATH`, drive `ai-dev new` through a pseudo-terminal choosing Java 25, Spring Boot 4.2.0 and Gradle: the fake `spring` receives exactly the catalog's vector, the target holds exactly the fake tree, and nothing exists before the digest is typed.

### Tests for User Story 1

- [X] T012 [P] [US1] Tests `internal/stack/steps_test.go` (SC-003, F017-FR-005, FR-007, FR-022): for every catalog combination (language × version × framework × framework version × build tool), the filled steps equal, byte for byte, a golden table written from R-03's argument vectors, with `program`, `argv`, `env`, `network`, `third_party_code`, `auto_accept` and `kind` `generate`. In particular: Spring Boot uses `--type=gradle-project-kotlin` or `--type=maven-project`, `--language=java|kotlin` and `--dependencies=` with the chosen dependencies sorted and comma-joined (the option omitted when none); Go is `go mod init {module}` then `go mod edit -go={version}`; Django is the three steps `uv init --bare …`, `uvx --from django==6.1.3 django-admin startproject {package} .`, `uv add --frozen django==6.1.3`; create-vite's `{dir}` is `.`. Every metadata value is its own argument or follows a fixed `--option=`, so none can be read as an option.
- [X] T013 [P] [US1] Tests `internal/stack/plan_test.go` (F017-FR-015, R-09, data-model "Project Plan"):
  - `BuildPlan(choices)` for every combination twice gives identical canonical bytes; the encoding has the member order of contracts/new.md, is compact and ends with one newline; `plan_digest` is `sha256:` plus the SHA-256 of the canonical bytes of `plan`;
  - `plan.warnings` is sorted and uses only `network`, `third_party_code`, `auto_accept`, `generator_unpinned`, `runs_with_your_permissions` (never `language_version_missing`, which is a notice outside the plan); `runs_with_your_permissions` is always present; `auto_accept` exactly for create-vite; `generator_unpinned` exactly when some `generate` or `speckit` step has `generator_pinned` `false` (so for every stack except TypeScript and JavaScript without `speckit-constitution`, and Java with Maven without it);
  - `choices.dependencies` and `choices.components` are "sorted, unique"; `choices.agents` is in "catalog order, unique";
  - `ParsePlan` returns `plan_modified` for any changed, added or removed byte (including a trailing space and a missing final newline), `plan_invalid` for another `schema_version` or `catalog_version`, a relative or unclean `target`, or a `plan_digest` that is not `sha256:` and 64 lower-case hexadecimal digits;
  - `Reproduces(plan)` is true for a built plan and false when any step, environment entry, warning or harness file differs, even with a recomputed digest (owner decision 9);
  - an incompatible combination returns the rule's refusal and no plan.
- [X] T014 [P] [US1] Tests `internal/stackapply/target_test.go` (R-08 step 1, US1 scenario 4, spec Edge Cases): `CheckTarget(path)` resolves to an absolute physical path; accepts an absent target and an empty directory; refuses a directory with any entry, including only `.git` (`target_not_empty`); refuses a missing parent or a parent that is a file (`target_parent_missing`); refuses a target that is a file or a symbolic link (`target_not_empty`). `MissingProgram(plan, lookPath)` returns the first step program that `lookPath` cannot find with its catalog `install_reference` (`generator_missing`, US1 scenario 5). `LanguageNotice(choices, goos, launcher)` runs only the language's read-only version command of the catalog for that OS (Java and Kotlin: `/usr/libexec/java_home -v {version}` on `darwin`, never `/usr/bin/java`, and `java -version` on `linux`; Go: `go version`; Python: `uv python find {version}`; TypeScript and JavaScript: `node --version`) through a recording launcher, never the real program, and returns `language_version_missing` when the program is missing, fails, or reports another major version; it never blocks (spec Edge Cases).
- [X] T015 [P] [US1] Tests `internal/stackapply/apply_test.go`, with the fakes of T011 and a recording of the parent before and after (SC-004, F017-FR-007, FR-008, FR-016, R-08):
  - success: the steps run in plan order, each with working directory `<staging>/project`, exactly the plan's `argv` and its `env` entries visible to the child; the target then holds exactly the fake tree; no `.ai-dev-new-*` entry remains in the parent; the result is `created` with each step's exit code;
  - both an absent target and an empty directory target succeed;
  - refusals and failures, each with the parent's listing and the target unchanged and no staging left: `target_not_empty` (a file created after planning), `target_parent_missing`, `generator_missing`, `generator_failed` (fake exits 3; `subject` is the program, and its exit code is in `steps`), `generator_timeout` (a short limit injected through an option), `unsafe_output` with the path (a symbolic link, a `.git` directory two levels down, a FIFO), `output_too_large` (limits injected low: entries, total size, one file);
  - the target filled between the checks and the rename (injected hook before the rename) gives `target_not_empty` and leaves the other process's file untouched;
  - a cancelled context during a step interrupts it and removes the staging;
  - staging is created with mode 0700 in the target's parent.
- [X] T016 [P] [US1] Test `internal/stackapply/apply_other_test.go` with build tag `!darwin && !linux`: `Apply` returns `platform_unsupported` and starts nothing (F017-FR-016). Run it with `GOOS=windows go vet ./internal/stackapply/` and `GOOS=freebsd go test -c`.
- [X] T017 [P] [US1] Structural test `internal/stackapply/deps_test.go` (R-13, SC-006): the non-standard imports of `internal/stackapply` are only `internal/stack`, `internal/system` and what they import; none of `internal/gitmanager`, `internal/gitprocess`, `internal/gitstore`, `internal/configstore`, `internal/gatestore`, `internal/workflow`.
- [X] T018 [P] [US1] Tests `internal/app/new_wizard_test.go`, with scripted input lines and a fake launcher over the fakes of T011 (F017-FR-017, US1 scenarios 1–5):
  - after `kotlin`, the build step offers only `gradle`; after `java` `21`, the framework step offers `none` and `spring-boot`; Spring Boot asks the closed dependency list; Go asks no framework version and no dependencies; options are numbered and accept the number or the identifier; an unknown answer asks again;
  - the questions come in the order target (unless `--project-dir`), language, language version, framework, framework version, build tool, metadata with defaults, dependencies, harness components, agents;
  - `q` at each step cancels with `cancelled`, exit 2, and nothing is written; an empty line takes the step's default (metadata, agents) or asks again where there is none; a typed digest that differs cancels like `q`;
  - a `language_version_missing` notice is shown with the plan and does not change its digest;
  - a non-empty target is refused before the language question, explaining it must be absent or empty;
  - a missing generator names the program and its installation reference and creates nothing;
  - the plan text shows the target, the choices, each step as a quoted command line with its warnings ("uses the network", "downloads and runs third-party code", "accepts the package manager's download prompt automatically"), every harness file and the digest, before "Type the plan digest to create the project:";
  - without a terminal on stdin or stdout: exit 2 and nothing asked.
- [X] T019 [P] [US1] Test `internal/app/new_wizard_pty_test.go`, on the pattern of `internal/app/setup_wizard_pty_test.go` (SC-001, US1 Independent Test): the whole run for Java 25, Spring Boot 4.2.0, Gradle in a pseudo-terminal; the fake log shows exactly the catalog's `spring init` vector; the target does not exist before the digest is typed and holds exactly the fake tree after.

### Implementation for User Story 1

- [X] T020 [US1] Implement `internal/stack/steps.go`: fill the catalog's argument vectors from validated choices only, in the order `generate`, `edit_manifest`, `speckit`.
- [X] T021 [US1] Implement `internal/stack/plan.go`: `Choices`, `Step`, `HarnessFile`, `Plan` as in data-model.md; `BuildPlan(choices) (Plan, *Refusal)`; the canonical encoding and `Digest` (reuse `advise.Digest`); `ParsePlan(bytes)`; `Reproduces(plan)`. Harness files stay empty until US2.
- [X] T022 [US1] Implement `internal/stackapply/target.go` (`CheckTarget`, `MissingProgram`, `LanguageNotice`) and `internal/stackapply/apply.go`, `apply_posix.go`, `apply_other.go` (build tags as in `internal/adviseapply`): `Apply(ctx, plan, launcher, options) Result` with the re-check of the target, `os.MkdirTemp(parent, ".ai-dev-new-*")`, the steps through `system.Launcher` with `Spec.Env` and a 10-minute limit per step, the verification walk with `Lstat` in an `os.Root` (20,000 entries, 256 MiB, 64 MiB per file, no `.git`, no symbolic link, device, socket or FIFO), `os.Rename(staging/project, target)` mapping `ENOTEMPTY`/`EEXIST` to `target_not_empty`, and `os.RemoveAll` of the staging path only, on every path out. Options inject the limits, the timeout and the pre-rename hook for tests only.
- [X] T023 [US1] Implement `internal/app/new_render.go`: the plan text of contracts/new.md, quoting every developer or generator value with `report.ShellInertQuote`.
- [X] T024 [US1] Implement `internal/app/new_wizard.go` and the routing of `new` in `internal/app/app.go` (without changing the usage line, which is T044): the line-based assistant of R-11 on the pattern of `internal/app/setup_wizard.go`; it builds the plan with `stack.BuildPlan`, shows it with any notice, asks for the whole digest and applies the same in-memory plan with `stackapply.Apply`; it writes no plan file.

**Checkpoint:** US1 works with the fakes: quickstart steps 2.2 and 4 (without harness) pass.

**Result of Phase 3 (2026-11-30):**
- `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `GOOS=windows go vet` of `stack` and `stackapply` ok.
- `go test -race ./...` exit 0, every package ok, including the pseudo-terminal test of T019, which runs the built binary with only the fakes on `PATH`.
- Builds for linux, windows and freebsd and `CGO_ENABLED=0 go build ./cmd/ai-dev` ok; `go.mod` and `go.sum` unchanged against `dev`.
- Each new test was seen failing before its implementation; no real generator or agent ran.

Notes for review:
- **The rename uses `syscall.Rename`.** Go's `os.Rename` refuses any existing destination directory, even an empty one, before calling `rename(2)`. `apply_posix.go` therefore calls `rename(2)` directly, which replaces an empty directory and fails with `ENOTEMPTY`, `EEXIST` or `ENOTDIR` otherwise (R-08 step 6). Tested on macOS here; Linux runs in CI.
- **`project_dir` and `workdir` are in the plan.** Apply needs them, and the digest covers them; contracts/new.md and data-model.md record both. `Apply` accepts only a single path segment as `project_dir`.
- **An interrupted apply is `cancelled`, exit 2** (contracts/new.md).
- **The plan text** quotes every word of a command and every metadata value with `report.ShellInertQuote`; harness file lines are shown with the same escaping, without the surrounding quotes.
- **`GOOS=windows go vet ./internal/system/`** still fails on the existing `syscall.Kill` in `oslauncher_test.go`, as it did before this feature (checked with the changes stashed); the new packages pass.
- **On macOS, T019 runs the real `/usr/libexec/java_home -v 25`** for the language notice. It only reads, opens no dialog, and is not a generator; the notice is not asserted there. The unit tests of the notice use a recording launcher.
- In the assistant, `q` cancels, an empty line takes the shown default, and harness components default to all four (SC-001). Components are recorded in the plan; their files and steps come with US2.

## Phase 4: User Story 2 — Get a ready harness with the project (Priority: P1)

**Goal**: the four harness components, from built-in templates, without touching generated files.

**Independent Test**: with the fakes, for each stack and component set, the harness files are exactly the templates; a collision refuses; the base constitution survives the fake `specify`. SC-002 with real toolchains is T050.

### Pinned tool versions (owner decision; research R-06)

- [X] T025 [US2] Verify and pin the harness tool versions from their official sources, without installing or running any of them: Vitest, Prettier and oxlint (registry.npmjs.org metadata), pytest and ruff (pypi.org JSON), Spotless Gradle plugin and Spotless Maven coordinates, google-java-format, ktlint, `com.spotify.fmt:fmt-maven-plugin`, `maven-checkstyle-plugin` and Checkstyle (Maven Central metadata, Gradle Plugin Portal), and the full commit SHAs of the release tags of `actions/checkout`, `actions/setup-java`, `actions/setup-go`, `astral-sh/setup-uv` and `actions/setup-node` (GitHub). Record each with its source, version and date in a new table in `research.md` R-06, and in the catalog data of `internal/stack/catalog.go`. Check each against the stack's language versions (for example the oxlint and Vitest `engines.node` against Node 22). Note here anything that could not be verified.

### Tests for User Story 2

- [X] T026 [P] [US2] Tests `internal/stack/harness_test.go` (F017-FR-009, FR-010, FR-011, FR-013, FR-014, US2 scenarios 1, 2, 4, 5):
  - for each stack (Go; Java/Gradle; Java/Maven; Kotlin/Gradle; Python none and Django; TypeScript and JavaScript none and React) and each subset of `tests-lint-format` and `ci-commands`, the harness paths are exactly those of R-06's table plus `Makefile` and `.github/workflows/ci.yml` for `ci-commands`, "sorted by `path`", each with its `component` and a `content_digest` of its content;
  - a component not chosen contributes none of its files and none of its steps;
  - the `Makefile` has the targets `build`, `test`, `lint` and `format` with R-06's commands per stack (Gradle's lint and format use `--init-script gradle/ai-dev-quality.init.gradle.kts`; Maven's use the fully qualified, pinned goals of T025);
  - `ci.yml` has one job on `ubuntu-latest`, installs the chosen language version with the official setup action pinned to a 40-character SHA, and runs build, test and lint; with dependencies installed first for npm and uv (owner decision 7);
  - `edit_manifest` steps: npm `npm pkg set` sets only keys the pinned template does not define (for React, not `lint`), uv `uv add --dev --frozen pytest==<pin> ruff==<pin>`; they come after every `generate` step;
  - `speckit-constitution`: the steps `specify init --here --non-interactive --integration {first} --script sh --ignore-agent-tools`, then `specify integration install {key} --script sh` per further agent, with the keys `claude`, `codex`, `droid`, `gemini`, `kiro-cli`, `vibe`, `opencode`, `qwen` mapped from the agent catalog in its order; the harness file `.specify/memory/constitution.md` with `before_generators: true` "only for the base constitution";
  - the base constitution passes `checks.NewConstitutionCheck` over a `fstest.MapFS` holding it, and contains `cross-agent review`;
  - every template is valid for its format (the JSON files parse; `ci.yml` has no tab; `Makefile` recipe lines start with a tab).
- [X] T027 [P] [US2] Test `internal/stack/templates_test.go` (SC-005, F017-FR-014): `templatecheck.CheckNeverRelaxes` (T004) over every harness file of every combination with every component, and over the agent-harness files of T028's combinations.
- [X] T028 [P] [US2] Tests `internal/stack/agents_test.go` (F017-FR-012, R-07, US2 scenario 3):
  - the synthetic tree holds exactly the stack's empty manifest, the chosen harness files, `.specify/` and the constitution when `speckit-constitution` is chosen, `.github/workflows/` when `ci-commands` is chosen, and nothing else;
  - for each stack with all four components and agents `claude-code` and `codex-cli`, the agent files equal what `advise.Evaluate` and `advise.BuildPlan` give for that tree with every selectable `missing` recommendation selected, all as creates;
  - Go, Python and TypeScript get `format-on-edit` and `tests-skill`; JVM stacks do not (owner decision 6); no stack gets `hosting-mcp` or `commit-message-skill`; `review-subagent` appears only with `speckit-constitution`;
  - only kinds `supported` in 016's matrix for each agent appear (F016-FR-004);
  - an agent-harness path equal to another harness path is a planning refusal naming it.
- [X] T029 [P] [US2] Tests `internal/stackapply/harness_test.go`, with the fakes (F017-FR-023, R-08 steps 3 and 5, SC-004):
  - the base constitution exists in staging before the fake `specify` runs, and is byte-identical after;
  - the fake in mode `constitution` rewrites it → `harness_collision` with `.specify/memory/constitution.md`;
  - the fake in mode `prettierrc` writes `.prettierrc.json` → `harness_collision` with that path;
  - each harness file is created with mode 0644 and exactly its content; directories are created as needed inside the `os.Root`;
  - in every refusal the parent and target are unchanged and no staging remains.

### Implementation for User Story 2

- [X] T030 [US2] Add `internal/stack/templates/` (embedded with `embed`) and `internal/stack/harness.go`: per stack and component, the files of R-06, the `Makefile`, `ci.yml`, the Gradle init script, the Checkstyle configuration, `ruff.toml`, `.prettierrc.json`, the example tests, and the base constitution (Version, Ratified, "cross-agent review"); the `edit_manifest` and `speckit` steps.
- [X] T031 [US2] Implement `internal/stack/agents.go`: the synthetic `fstest.MapFS` of R-07 and the calls to `advise.Evaluate` and `advise.BuildPlan`, turning each target into a harness file of component `agent-harness`.
- [X] T032 [US2] Extend `BuildPlan` in `internal/stack/plan.go` with the harness files and steps, and `Apply` in `internal/stackapply/apply.go` with the constitution first, the check after the steps, and the harness writes with `O_EXCL` before the rename.

**Checkpoint:** US1 + US2 is the MVP: quickstart steps 2–4 pass with the fakes.

**Result of Phase 4 (2026-11-30):**
- `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `GOOS=windows go vet` of `stack`, `stackapply` and `templatecheck` ok.
- `go test -race ./...` exit 0, every package ok.
- Builds for linux, windows and freebsd and `CGO_ENABLED=0 go build ./cmd/ai-dev` ok; `go.mod` and `go.sum` unchanged against `dev`.
- T025's versions were read from registries and GitHub only (research R-06); nothing was installed or run.
- Each new test was seen failing before its implementation; only the fake generators ran.

Two owner decisions taken during this phase (spec Clarifications, "Session 2026-11-30 (implementation, Phase 4)"):
1. **Lint is a linter, not a format check** ("Lint sin formato"). The generated code does not follow the formatters' styles, so `make lint` runs Checkstyle (Java), the Kotlin compiler with warnings as errors, `ruff check` or oxlint, and `make format` applies the formatter. CI never checks formatting. Research R-06 records it.
2. **Spec Kit runs in its own staging folder with `--force`** ("Carpeta propia + --force"). Spec Kit's source refuses `init --here --non-interactive` in a non-empty folder without `--force`. The folder `.speckit` holds only the base constitution, which Spec Kit keeps; its output is verified, the constitution checked byte for byte, and moved into the project, refusing any path the project already has. F017-FR-022 is amended to admit this second automatic acceptance, shown in the plan with its warning.

Notes for review:
- **The Gradle init script is Groovy** (`gradle/ai-dev-quality.init.gradle`, not `.kts`): Groovy configures the Kotlin compile tasks without their classes on the script's classpath.
- **`created_on`** is a new plan choice: the base constitution's ratification date, required with `speckit-constitution` and empty otherwise, so a plan reproduces on a later day. The assistant sets it to today; contracts/new.md and data-model.md record it.
- **The agent harness is 016's output for the synthetic tree.** For Python 016 has no tests command, so Python gets no tests skill; JVM stacks get no format hook or tests skill, as owner decision 6 accepted.
- **Without `tests-lint-format`,** the Makefile's targets that need its tools print "not configured" and succeed; Go always has its own, and Django tests with `manage.py test`.
- **Not verified here, for the owner's SC-002 run (T050):** that the Groovy init script applies Spotless and Checkstyle in Gradle 9.9.3; that `fmt-maven-plugin` 2.29 and `maven-checkstyle-plugin` 3.6.0 use their own bundled google-java-format and Checkstyle versions (the CLI cannot set them); that the React (JavaScript) template, like `react-ts`, defines its own `lint` script; whether Spec Kit's integrations write `.claude/settings.json` or `.codex/config.toml` (only when workflow events are configured, from its source), which would collide with the agent harness and refuse the apply.

## Phase 5: User Story 3 — Create a project without the assistant (Priority: P2)

**Goal**: `new options`, `new plan` and `new apply` with the JSON contracts and exit codes of contracts/new.md.

**Independent Test**: plan and apply the same choices with `new plan`/`new apply` and with the assistant: the same digest and the same tree.

### Tests for User Story 3

- [X] T033 [P] [US3] Tests `internal/stack/options_test.go` (F017-FR-018, US3 scenario 3): `ai-dev.new-options/v1` lists every language, version, framework, framework version, build tool, dependency, rule, component and generator with `network`, `third_party_code`, `auto_accept` and `install_reference`; member order as in contracts/new.md; compact with one final newline; no time; deterministic.
- [X] T034 [P] [US3] Tests `internal/app/new_test.go` for `new options` and `new plan` (F017-FR-015, FR-020, contracts/new.md):
  - `new options` text and `--format json`, exit 0, `report_produced`;
  - `--project-dir` defaults to `.` (F017-FR-016): with the working directory as an empty target and `--output` a sibling file, `plan_written` with that target; with `--output plan.json` (inside the target) `unsafe_output_path`;
  - a `language_version_missing` notice appears in the text and in the result's `notices`, and the plan file and digest are the same with and without it;
  - `new plan` usage errors, exit 2: a missing `--lang`, `--version`, `--build` or `--output`; an unknown option; a hostile metadata value (`--name -rf`, `--group 'a b'`); a metadata option the stack does not use; `--framework-version` missing where required; `--format` other than `text` or `json`;
  - exit 1 with no plan file: `incompatible` with `reason` the rule identifier; `generator_missing` with `subject` the program; `target_not_empty`; `target_parent_missing`;
  - exit 2: `output_exists`; `unsafe_output_path` for an output inside the target, or inside the Git areas of the work tree that contains the target, when there is one (R-09);
  - exit 0, `plan_written`: the file is the canonical plan, mode 0600; the JSON result is `ai-dev.new-result/v1` with `output` and `plan_digest`; the text lists the plan as T018 checks; `--agent` defaults to `claude-code` and `codex-cli` when `agent-harness` or `speckit-constitution` is chosen.
- [X] T035 [P] [US3] Tests `internal/app/new_apply_test.go` for `new apply` with the fakes (F017-FR-016, FR-020, US3 scenario 2, SC-004): every outcome of the contract table with its exit code: `created` (0); `digest_mismatch`, `plan_modified`, `plan_invalid`, `plan_not_reproduced` (a hand-edited step with a recomputed digest), `target_not_empty`, `target_parent_missing`, `generator_missing`, `generator_failed`, `generator_timeout`, `unsafe_output`, `output_too_large`, `harness_collision` (1); `internal_failure` (2, a staging creation failure injected); a malformed `--confirm-plan` (2). Each non-`created` outcome leaves the target and parent unchanged and no staging. In JSON, generator output goes to standard error and the JSON alone to standard output.
- [X] T036 [P] [US3] Test in `internal/app/new_wizard_test.go` (F017-FR-017, US3 Independent Test): for the same target and choices, the assistant's plan digest equals `new plan`'s, and both applies give the same tree with the same fakes.

### Implementation for User Story 3

- [X] T037 [US3] Implement `internal/stack/options.go`: the `ai-dev.new-options/v1` document and its text form.
- [X] T038 [US3] Implement `internal/app/new.go`: `RunNew(ctx, args, deps)` with `options`, `plan` and `apply`; `--project-dir` defaulting to `.`; the plan written with `planoutput.Write` and the prohibited areas of R-09 (the target, and 008's Git areas read as `advise plan` reads them); the `language_version_missing` notice in the text and the result's `notices`; `stackapply.Apply`; the `ai-dev.new-result/v1` document; the exit codes of contracts/new.md. The assistant of T024 shares the same functions.

**Checkpoint:** quickstart steps 1–3 pass.

**Result of Phase 5 (2026-11-30):**
- `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `GOOS=windows go vet` of `stack` and `stackapply` ok.
- `go test -race ./...` exit 0, every package ok; the 22 `TestNew…` tests of `internal/app` ran, none skipped (the temporary directory is on APFS here).
- Builds for linux, windows and freebsd and `CGO_ENABLED=0 go build ./cmd/ai-dev` ok; `go.mod` and `go.sum` unchanged against `dev`.
- A built binary ran `new options` and `new plan` with only the fakes on `PATH`: `plan_written`, exit 0.
- Each new test was seen failing before its implementation (T033: with `options.go` moved away).

Notes for review:
- **The options document** has, beyond the contract's example, each framework's source, each generator's language and component, the Spec Kit entry, and `tools`; contracts/new.md now shows them.
- **`new plan` reads the Git areas of the target's parent** with `git -C <parent> rev-parse …` and `git -C <parent> worktree list --porcelain`, the same read-only commands as `advise plan`, so a plan cannot be written inside the work tree or `.git` that would hold the project.
- **`generator_missing`** has `reason` `not_found` in JSON; the text names the installation reference.
- **In JSON, the generators' output goes to standard error,** and standard output holds only the result line.
- `ai-dev new` with an unknown word (`ai-dev new bogus`) is a usage error, exit 2; the assistant starts only with no argument or options.

## Phase 6: User Story 4 — Continue into Git and agent setup (Priority: P3)

**Goal**: after `created`, the assistant offers `ai-dev init` and `ai-dev setup`, each run unchanged on acceptance.

**Independent Test**: with a recording launcher, accepting both runs `ai-dev init --project-dir <target>` and `ai-dev setup` with the target as working directory and the terminal handed over; declining runs nothing.

### Tests for User Story 4

- [X] T039 [P] [US4] Tests in `internal/app/new_wizard_test.go` (F017-FR-019, US4 scenarios 1–2, SC-006):
  - after `created`, "Initialise Git now with ai-dev init? [y/N]" then "Configure the project's agents with ai-dev setup? [y/N]";
  - `y` launches `os.Executable()` with `init --project-dir <target>`, then with `setup`, each with `Dir` the target and stdin, stdout and stderr the terminal's; an empty answer or `n` launches nothing; no offer after any other outcome;
  - after declining both, the target has no `.git` and no `.ai-dev/agents.json`.
- [X] T040 [P] [US4] Structural test `internal/app/new_deps_test.go` (SC-006, R-11): the source files `internal/app/new*.go` (not tests) reference none of `gitmanager`, `gitprocess`, `gitstore`, `configstore`, `gatestore`, `workflow`.

### Implementation for User Story 4

- [X] T041 [US4] Implement the offers in `internal/app/new_wizard.go` through the launcher, as R-11 describes.

**Checkpoint:** quickstart step 4 passes in full.

**Result of Phase 6 (2026-11-30):**
- `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `GOOS=windows go vet` of `stack` and `stackapply` ok.
- `go test -race ./...` exit 0, every package ok.
- Builds for linux, windows and freebsd and `CGO_ENABLED=0 go build ./cmd/ai-dev` ok; `go.mod` and `go.sum` unchanged against `dev`.
- T039 and T041 were seen failing before the implementation; T040 is a guard that passed on the existing code, as expected.

Notes for review:
- **The terminal is handed over.** The other wizards' line reader keeps a read pending on standard input, which would compete with a child process for the terminal. The `new` assistant reads a line only when it asks (`readLinesOnDemand`), so nothing is read while `ai-dev init` or `ai-dev setup` runs. `setup` and `init` are unchanged.
- **A further pseudo-terminal test** (`TestNewWizardOffersInPTY`, beyond T039) runs the built binary, accepts both offers, and checks that `ai-dev init` starts and reads its answer from the terminal (it refuses an unknown strategy, and the assistant reports its exit code), and that `ai-dev setup` starts and is cancelled with its own "no". Neither leaves `.git` or `.ai-dev`. `init`'s inspection runs the real `git`, read-only; no generator or coding agent runs.
- **T040 allows two gitmanager functions:** `new.go` uses `gitmanager.CheckPathBytes` and `gitmanager.ProductionParentCheck`, the read-only plan-output checks that `advise plan` also uses. The test forbids every other gitmanager identifier, and the `gitprocess`, `gitstore`, `configstore`, `gatestore`, `workflow`, `gate` and `projectconfig` packages.
- An offered command's failure is reported ("ai-dev init ended with exit code N.") and does not change the exit code of `ai-dev new`, since the project was created.

## Phase 7: Help, completion and usage (A1–A3)

- [X] T042 [P] Tests first, in `internal/app/catalog_test.go`, `help_test.go` and `completion_test.go` (F017-FR-021, R-12):
  - the catalog has `new`, `new options`, `new plan` and `new apply` with their options;
  - `--lang` completes the six languages; `--framework` and `--build` complete every framework and build tool; `--harness` completes the four components; `--agent` completes the agent catalog; `--format` completes `text` and `json`; `--project-dir`, `--output` and `--plan` complete file names; `--dependency` completes the closed Spring Boot list; `--confirm-plan`, `--version`, `--framework-version`, `--name`, `--group`, `--artifact`, `--package` and `--module` complete nothing;
  - `ai-dev help new` and `ai-dev new plan --help` print the help and start nothing.
- [X] T043 Add the four catalog entries, their help and completion in `internal/app/catalog.go` (and `help.go`, `completion.go` only if the catalog does not cover them), with the value lists taken from `internal/stack`.
- [X] T044 Change the top-level usage line to `Usage: ai-dev <doctor|agents|agent|workflow|init|git|setup|tui|open|watch|advise|new|version|help|completion> [options]` and add `new` after `advise` in the general help, in `internal/app/app.go` and `help.go`. Update exactly the expectations T001 listed, and no other.

**Result of Phase 7 (2026-11-30):**
- `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `GOOS=windows go vet` of `stack` and `stackapply`, and `GOOS=windows go build ./internal/app/`, ok.
- `go test -race ./...` exit 0, every package ok, including the bash and zsh completion tests and `TestCatalogMatchesEachCommand`, which checks that each `new` entry's options are its flag set's and its usage line is the one it prints.
- Builds for linux, windows and freebsd and `CGO_ENABLED=0 go build ./cmd/ai-dev` ok; `go.mod` and `go.sum` unchanged against `dev`.
- T042's tests failed before T043 (catalog entries and help) and T044 (usage line).

Notes for review:
- **Pinned expectations changed:** exactly the twelve lines T001 listed (`cmd/ai-dev/workflowguide_test.go:180`, `internal/app/completion_test.go:75,84`, `gitmanagement_regression_test.go:35-36`, `help_test.go:61,108`, `workflowguide_test.go:197-198`, `workflowstate_test.go:268`, `catalog_test.go:51,63`), and no other.
- **The general help needed no code change:** it is built from the catalog in order, so `new` appears after `advise` once its entries are there.
- **Completion** takes the languages, frameworks, build tools, components and Spring Boot's dependencies from the stack catalog, and the agents from the agent catalog; `--project-dir`, `--output` and `--plan` complete file names; the version, metadata and digest options offer nothing.

## Phase 8: End-to-end and polish

- [X] T045 [P] End-to-end tests `cmd/ai-dev/new_e2e_test.go` with the built binary and the fakes only (SC-003, SC-004, SC-006, SC-007):
  - one stack per language with all four components: `new plan`, then `new apply` with the digest; the fake log holds exactly the plan's vectors; the target holds the fake tree and every harness file; no `.ai-dev-new-*` remains; no `.git` and no `.ai-dev/agents.json`;
  - the refusal matrix of quickstart step 3, each with the parent unchanged;
  - `--name -rf` is a usage error and the fake log stays empty;
  - the `language_version_missing` notice depends on the machine, so these tests do not assert it.
- [X] T046 [P] Update `README.md` and `README.es.md`: the commands, the catalog summary, the harness per stack, the plan's warnings, what runs where and with which permissions, and that `ai-dev new` creates no repository and configures no agent.
- [X] T047 [P] Update `CHANGELOG.md` and `CHANGELOG.es.md` under `[Unreleased]`, and `SECURITY.md` and `SECURITY.es.md`: generators run with the developer's environment and permissions; the one admitted automatic acceptance; the verification of generated output; a generator acting outside staging is not prevented.
- [X] T048 Run every quality gate of plan.md: `gofmt -l .`, `go vet ./...`, `GOOS=linux go vet ./...`, `go test -race ./...`, `staticcheck ./...` for linux and darwin, `govulncheck ./...`, the cross-builds (darwin, linux, windows, freebsd) and `CGO_ENABLED=0 go build ./cmd/ai-dev`; check `go.mod` and `go.sum` are unchanged. `staticcheck` and `govulncheck` are not installed locally and are not to be installed: record them as unverified here and verified in CI. Record the results here.
  **Result (2026-11-30):** `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `go test -race ./...` exit 0, every package ok, including the end-to-end tests of T045 (`cmd/ai-dev/new_e2e_test.go`: six stacks with all four components, the six refusals of quickstart step 3 and hostile names, all with the built binary and the fakes only; none skipped); builds for darwin, linux, windows and freebsd, and `CGO_ENABLED=0 go build ./cmd/ai-dev`, ok; `go.mod` and `go.sum` unchanged against `dev`. **Not verified locally:** `staticcheck` and `govulncheck` are not installed here and were not installed (owner instruction); they run in CI.

  Notes on T045–T047: T046 and T047 also update `SECURITY.es.md` and `CHANGELOG.es.md`, the translations, so they stay in step. The README marks 017 as implemented with the real-toolchain verification (SC-002) pending.
- [X] T049 Independent review before the PR (constitution VIII), as in 012–016, recording the implementing and reviewing agents, the findings and their resolution.

  **Record (2026-11-30):** implementing agent Claude Opus 5.5 (Claude Code); independent reviewer Claude Fable 5.1, a separate read-only subagent, on `dev...cc22333` plus the uncommitted Phase 8 changes, against spec.md, plan.md, research.md, data-model.md, contracts/new.md, quickstart.md, tasks.md and the constitution. It ran `go vet ./...` and `go test -race ./...` (both passing), and probed a built binary with the repository's fakes and its own fake `npm` on a private `PATH`; no real generator or coding agent ran. No Critical or High findings; four confirmed and one plausible Medium, seven Low. The owner asked for the fixes ("espera la revisión y luego corrige los hallazgos"). Findings and resolution:
  - **M1** a generator's descendants survived cancellation and timeouts and could recreate the staging folder after its removal, or write after verification. **Fixed:** `system.Spec.ProcessGroup` starts the process in its own group, signals the group on cancellation and kills whatever is left in it when the process ends (Unix); every generator step uses it. Tests: `TestOSLauncherProcessGroup`, `TestApplyLeavesNoGeneratorProcess` (fake modes `linger`, `lingersleep`).
  - **M2** SIGTERM and SIGHUP killed `new apply` and the assistant and left staging. **Fixed:** `new` turns them into cancellation, as `init` does (INT-01). Test: `TestNewEndToEndTerminationSignals`, with the built binary.
  - **M3** the plan text said Spec Kit's `--force` step ran in the project directory and called it npm's download prompt. **Fixed:** each step says where it runs, and each acceptance is named for what it is; the plan-level `auto_accept` text no longer names npm. Test: `TestNewPlanTextNamesEachAcceptance`.
  - **M4** Node projects never received the chosen name: create-vite names the package after the directory it creates, which was always `project`. **Fixed:** create-vite creates `{name}`, and that is the project directory (`project_dir`). Test: `TestApplyNamesTheNodePackage` (the fake now names the package after its directory, as create-vite does); the steps and plan tests updated.
  - **M5 (plausible)** the offered `init`/`setup` could get a second SIGINT, then SIGKILL, from the assistant's own cancellation. **Fixed:** they are launched with `context.WithoutCancel`, so only the terminal's signals reach them, as when typed. Test: `TestNewWizardOffersInitAndSetup` checks their context cannot be cancelled.
  - **L1** `--project-dir .` replaces the shell's working directory. **Fixed (notice):** after `created` there, the text says to run `cd .`; README and contract say so. Test: `TestNewApplyInTheWorkingDirectory`.
  - **L2** a failed staging removal was ignored. **Fixed:** on failure every directory in staging is made writable and the removal retried; if it still fails, `new apply` warns and reports the `staging_left` notice. Test: `TestApplyRemovesAReadOnlyStaging` (fake mode `readonly`), seen failing with the retry disabled.
  - **L3** a step in the project directory could follow a `project` link a generator made. **Fixed:** such a step requires a real directory, otherwise `unsafe_output` with `project_dir`. Test: `TestApplyRefusesALinkedProjectDirectory` (fake mode `linkdir`).
  - **L4** the assistant exited 2 for any planning refusal. **Fixed:** 2 for a usage refusal, the contract's code otherwise. Test: `TestNewRefusalExit`.
  - **L5** harness content was shown as escaped Go strings. **Fixed:** shown literally, escaping only control, format and line-separator characters. Test: `TestNewPlanTextShowsContentLiterally`.
  - **L6** documentation drift. **Fixed:** contracts/new.md and data-model.md name the `speckit` workdir, `project_dir` for create-vite, `target_moved`, `project_dir` as an `unsafe_output` reason, the `staging_left` notice and interruption; README (both languages) describe process groups, signals and `cd .`; CHANGELOG (both) records `ProcessGroup`.
  - **L7** T045's test file was untracked. **Resolved** by the Phase 8 commit.

  Each new test was seen failing before its fix (M3 and L5: missing function; M5: once the test's context was made cancellable; L2: with the retry disabled). After the fixes: `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `GOOS=windows go vet` of `stack` and `stackapply` and `GOOS=windows go build` of `system` and `app` ok; `go test -race ./...` exit 0; builds for darwin, linux, windows and freebsd and `CGO_ENABLED=0` ok; `go.mod` and `go.sum` unchanged. `staticcheck` and `govulncheck` remain for CI.
- [ ] T050 SC-002, the owner's real-toolchain verification (quickstart step 6), recorded here: for each language's default combination (Java 25 none Gradle; Kotlin 25 none Gradle; Go 1.27; Python 3.15 none; TypeScript 24 none; JavaScript 24 none) with all four components, `new plan` and `new apply`, then the project's dependency install where it has one (`npm install`, `uv sync`), `make build`, `make test`, `make lint` and `ai-dev doctor`. Record per combination the result, the tool versions and the date; Spring Boot (Java and Kotlin), Django and React when time allows. Also record whether `gradle init` created a `.gitignore` or downloaded anything, and whether a Spec Kit integration file collided with an agent-harness file (research open points).

  **Pre-run of step 6 for Go, TypeScript, JavaScript and Python (2026-12-03):** run by Claude Opus 5.5 (Claude Code) at the owner's request, on macOS (Darwin 27.2.0, arm64), with the binary of `dev` at `c15bf90` (`v0.0.0-20261203164008-c15bf909cc10`, Go 1.27.4), targets and plans in a throwaway directory. Java and Kotlin were not run: Gradle is not installed on this machine (JDK 25.0.4 is, though not the default `java`).
  - Go 1.27 none go, the four components, agents claude-code and codex-cli (2026-12-03, pre-run by the assistant): binary of `dev` at `c15bf90` (`v0.0.0-20261203164008-c15bf909cc10`), real `PATH`, Go 1.27.4, Spec Kit CLI 1.0.13.dev0, GNU Make 3.81, Git 2.54.0, macOS (darwin/arm64), target in a throwaway directory. `new plan` listed `go mod init`, `go mod edit -go=1.27`, `specify init … --integration claude` and `specify integration install codex`; `new apply` with the digest printed `Created` in under a second, with no download seen; the constitution and the `Makefile` match the plan's hashes, no staging directory remained, and no Spec Kit file collided with a harness file (`specify integration install codex` reported the 12 shared `.specify/` paths already present and left them). `make build`, `make test` and `make lint` passed. `ai-dev doctor` passed Spec Kit, Spec Kit Initialization, Project Constitution and both integrations; it failed only Current Git Repository, since `new` creates no repository; after `git init` in a copy, Overall: Ready, exit 0.
  - TypeScript 24 none npm and JavaScript 24 none npm, the four components, agents claude-code and codex-cli (2026-12-03, pre-run by the assistant): same binary, real `PATH` and network, Node 24.21.0, npm 11.19.0, Spec Kit CLI 1.0.13.dev0, GNU Make 3.81. `new plan` listed `npm exec --yes --package=create-vite@9.4.0 -- create-vite … --template vanilla-ts` (`vanilla` for JavaScript) with its three warnings, `npm pkg set` with vitest 5.1.2, prettier 3.10.1 and oxlint 1.96.0, and the two `specify` steps; `new apply` with the digest printed `Created` in 1 to 2 seconds; the constitution, the `Makefile` and `.prettierrc.json` match the plan's hashes, no staging directory remained, and no Spec Kit file collided with a harness file. `npm install` (38 packages for JavaScript; Vite 8.4.1, TypeScript ~7.0.2 from create-vite's template), then `make build` (tsc and vite build), `make test` (vitest, 1 test) and `make lint` (oxlint) passed in both. `ai-dev doctor` passed Spec Kit, Spec Kit Initialization, Project Constitution and both integrations, and failed only Current Git Repository, as for Go.
  - Python 3.15 none uv, the four components, agents claude-code and codex-cli (2026-12-03, pre-run by the assistant): same binary, real `PATH` and network, uv 0.12.19, Spec Kit CLI 1.0.13.dev0, GNU Make 3.81. With no Python 3.15 installed, `new plan` showed `language_version_missing` and `new apply` refused with `generator_failed` (`uv` exited 2: `uv add` needs an interpreter and the plan sets `UV_PYTHON_DOWNLOADS=never`), creating nothing and leaving no staging directory; so for Python the spec's Edge Case "it does not block creation, because the generator may not need it" does not hold: the generator needs it. After `uv python install 3.15` (uv offered only 3.15.0rc2), `new plan` wrote the same digest without the notice, and `new apply` printed `Created` in about a second; the constitution and the `Makefile` match the plan's hashes and no Spec Kit file collided with a harness file. `uv sync`, then `make build` (compileall), `make test` (pytest 9.2.0 on 3.15.0rc2, 1 test) and `make lint` (ruff 0.17.6) passed. `ai-dev doctor` passed Spec Kit, Spec Kit Initialization, Project Constitution and both integrations, and failed only Current Git Repository. The project has no `.gitignore` (`uv init --vcs none` writes none), so once it is a repository the `__pycache__/*.pyc` files of `make build` and `make test` show as untracked; `.venv`, `.pytest_cache` and `.ruff_cache` do not, since uv, pytest and ruff each write a `.gitignore` of `*` inside them (corrected on review of T054, 2026-12-03, with `git status` in a copy of the project).
  - Findings for the owner: (1) the Python Edge Case in the record above (spec.md, Edge Cases); (2) the Python project has no `.gitignore`. Both are opened as Phase 9 (T052–T057); F3, from the second pre-run below, as T058 and T059.

  **Second pre-run of step 6: Python again, Java and Kotlin (2026-12-03):** run by Claude Opus 5.5 (Claude Code) at the owner's request, on macOS (Darwin 27.2.0, arm64), with the binary of `feature/017-t054-gitignore` at `9c2cdc5` (`v0.0.0-20261203224226-9c2cdc579e6f`, Go 1.27.4: `dev` at `0e780c9`, with T052 and T053, plus T054 and T055), Spec Kit CLI 1.0.13.dev0, GNU Make 3.81, targets in a throwaway directory, the four components and agents claude-code and codex-cli.
  - Python 3.15 none uv, with uv 0.13.12 (after `brew upgrade uv`, authorized by the owner; 0.12.19 offered only 3.15.0rc2, 0.13.12 offers 3.15.2): with no Python 3.15 installed (the release candidate removed), `new plan` showed the new notice ("new apply needs it (uv add runs with Python downloads off): install it with uv python install 3.15.") and `new apply` refused with `generator_failed` (`uv` exited 2), creating nothing, so F1 holds with uv 0.13 too. After `uv python install 3.15` (3.15.2), `new apply` printed `Created`; `.gitignore`, the constitution, the `Makefile` and `ruff.toml` match the plan's hashes; the generated `pyproject.toml` bounds `uv_build` by the local uv (`>=0.13.12,<0.14.0`); `uv sync`, `make build`, `make test` (pytest 9.2.0 on Python 3.15.2) and `make lint` passed; `ai-dev doctor` passed Spec Kit, Spec Kit Initialization, Project Constitution and both integrations, and failed only Current Git Repository; in a copy with `git init`, no `.pyc` file or cache was untracked.
  - Java 25 none gradle and Kotlin 25 none gradle, with Gradle 9.9.3 (installed by the owner) and `JAVA_HOME` set to JDK 25.0.4 (`/usr/libexec/java_home -v 25`; the default `java` is 21): `new plan` listed `gradle init --type {java,kotlin}-application … --java-version 25 … --console=plain` with its network warning, then the two `specify` steps, and no language notice; `new apply` printed `Created` in about a second for each; the constitution, the `Makefile` and `gradle/ai-dev-quality.init.gradle` match the plan's hashes, and no Spec Kit or Gradle file collided with a harness file. `make build` (`./gradlew assemble`, 19 s with the wrapper's download of Gradle 9.9.3 and the dependencies) and `make test` (JUnit) passed for both. **`make lint` failed for both: `Task 'aiDevLint' not found in root project`** (F3, Phase 9). `ai-dev doctor` passed Spec Kit, Spec Kit Initialization, Project Constitution and both integrations, and failed only Current Git Repository.
  - The two questions of `gradle init`: it downloads nothing (the same command with `--offline` succeeds in a throwaway directory; the downloads come with the first `./gradlew`), and it writes a `.gitignore` (`.gradle`, `build`, `.kotlin`) and a `.gitattributes`.

  **Owner's verification:** pending: the six combinations above by the owner, with a binary of `dev` at `26e0258` or later (F1 to F3 fixed: T052–T055 in #89 and #90, T058 and T059 in #93), which also checks F3's fix in a project made from scratch (T059 checked it by copying the new script into the projects above), and the review of the records above, to be recorded here with the owner's name, the date and their words. Until then T050 stays open.

- [ ] T051 The owner's manual check: quickstart steps 1 to 5.

  **Pre-run of quickstart steps 1, 2, 3 and 5 (2026-12-02):** run by Claude Opus 5.5 (Claude Code) at the owner's request, on macOS (Darwin 27.2.0, arm64), with the fakes of `internal/stackapply/testdata/fakes/` only and `PATH=<fakes>:/usr/bin:/bin`: no real generator and no network. Binary built from `dev` at `05f3fed` (`v0.0.0-20261202190649-05f3fedae96a`, Go 1.27.4); targets, plans and the fakes' log in a throwaway directory.
  - Step 1: `new options` lists the six languages with their versions and frameworks, the five rules, the four components, the fourteen generators with their network, third-party-code and auto-accept flags, and the pinned tools; exit 0 in text and JSON.
  - Step 2: the TypeScript 24 React plan shows `npm exec --yes --package=create-vite@9.4.0 -- create-vite shop --template react-ts --no-interactive --no-immediate` with its three warnings and the plan digest, and the target does not exist yet. `new apply` with that digest gives `Created`: the target holds the fake tree and the harness files (11 files), the fakes' log holds exactly the plan's two argument vectors (`npm exec …`, `npm pkg set …`), and no `.ai-dev-new-*` directory remains. `--name -rf` gives `invalid_metadata "name"`, exit 2, the log unchanged. Kotlin with Maven gives `incompatible` with `kotlin-gradle-only`, exit 1, no plan file; the text names the rule twice, as both reason and subject.
  - Step 3 (SC-004): a wrong digest (`digest_mismatch`), one byte changed in the plan (`plan_modified`), a file added to the target after planning (`target_not_empty`), the fake `npm` exiting 3 (`generator_failed`, `npm`), writing a symbolic link (`unsafe_output`, `link`) and writing `.prettierrc.json` (`harness_collision`) each exit 1, leave the target absent (or holding only the added file) and leave no staging directory.
  - Step 5: `help new`, `new plan --help` and the usage line, with `new` after `advise`; `ai-dev` alone exits 2.
  - Step 4 (2026-12-03): driven through a pseudo-terminal by a script that waits for each question and types the answer, with the binary of `dev` at `a50f7d4` (`v0.0.0-20261203150459-a50f7d4faf6f`, Go 1.27.4), the same fakes and `PATH`, and targets in a throwaway directory instead of `/tmp/new-c`. `ai-dev new` asked for the project directory, then offered the six languages; for Go, versions 1.26 and 1.27, framework `none` only and build tool `go` only (for Kotlin, `none` and `spring-boot`, and build tool `gradle` only); then name and module, the four harness components (all by default) and the eight agents (claude-code and codex-cli by default). The plan showed the four steps (`go mod init`, `go mod edit -go=1.27`, `specify init … --integration claude`, `specify integration install codex`) with their warnings, every harness file in full with its hash, and the digest. Stopped at the digest prompt, the target did not exist and the fakes' log held only `go version`. With the digest typed: `Created`; `svc` holds `go.mod`, `internal/example/` (code and test), `Makefile`, `.github/workflows/ci.yml`, `AGENTS.md`, `CLAUDE.md`, `.claude/`, `.codex/`, `.agents/`, `.specify/` and `.specify/memory/constitution.md`; the log holds exactly the plan's four argument vectors. Answering no to `ai-dev init` and `ai-dev setup` left no `.git` and no `.ai-dev/agents.json`, exit 0. Cancelling `svc2` at the framework step printed "Cancelled. Nothing was created.", exit 2 (`cancelled`, contracts/new.md), and nothing exists at `svc2`, nor any staging directory.

  **Owner's check:** pending: steps 1 to 5 by the owner, and the review of the records above, to be recorded here with the owner's name, the date and their words. Until then T051 stays open.

## Phase 9: Findings of the T050 pre-run

Found by the pre-runs of quickstart step 6 (T050, 2026-12-03): F1 and F2 for Python 3.15 with `uv` (fixed by T052–T055), F3 for Java and Kotlin with Gradle (T058, T059).

**F1, the missing language version blocks Python.** `uv init --python {version}` works without the interpreter, but `uv add --frozen` needs one, and the plan sets `UV_PYTHON_DOWNLOADS=never` (R-05). So `new apply` refuses with `generator_failed` (`uv` exits 2) for Python with `tests-lint-format` (`uv add --dev --frozen pytest… ruff…`, `internal/stack/harness.go`) and for Django in every case (`uv add --frozen django…`, `internal/stack/catalog.go`). Reproduced offline with Python 3.12 not installed. The refusal is clean, but the spec's Edge Case ("it does not block creation, because the generator may not need it") and the notice ("the project's own commands will need it") promise otherwise. Decision: keep R-05, with no implicit interpreter download; fix the notice and the documents.

**F2, the Python projects have no `.gitignore`.** `uv init --vcs none` writes none (only `--vcs git` does, and that also creates the `.git` that verification refuses), no harness component writes one, and neither does `ai-dev init`. After `uv sync` and the make targets, only the `__pycache__/*.pyc` files are untracked: `.venv`, `.pytest_cache` and `.ruff_cache` each hold a `.gitignore` of `*` written by uv, pytest and ruff (checked with `git status` in a copy of the T050 project, 2026-12-03). No requirement of 017 asks for one; create-vite brings its own, and Go produces no artifacts.

**F3, lint and format fail for the JVM stacks with Gradle.** Found by the second pre-run of T050 (2026-12-03). `gradle init --type {java,kotlin}-application` with `--no-split-project` still makes a multi-project build: the root has no build file and the code is in `:app` (`include("app")`). The harness's init scripts (`internal/stack/templates/quality-java.init.gradle`, `quality-kotlin.init.gradle`) configure only `rootProject { pluginManager.withPlugin('java' or 'org.jetbrains.kotlin.jvm') { … } }`, so Spotless, Checkstyle and `aiDevLint` are never registered: `make lint` and `make format` fail with `Task 'aiDevLint' not found`, and so would the generated CI's lint step. The fakes write a fixed tree and never run the init script, so no test caught it. Spring Boot with Gradle (a single-project build at the root) and Maven (no init script) are probably not affected; not checked.

- [X] T052 [P] Tests first, for F1 (the code stays `language_version_missing`, so the JSON contract does not change; only the text does). Each is seen failing before T053:
  - `internal/stack`: a test of a function that says, from a plan's steps alone, whether `new apply` needs the language version: true when a step runs `uv add` (Python with `tests-lint-format`, Django in every case), false otherwise (Python none without `tests-lint-format`, Go, Node, JVM). It is computed, never stored in the plan, so the plan file and its digest do not change.
  - `internal/app/new_test.go`, next to `TestNewPlanLanguageNotice`, with the fake `uv` failing `uv python find` (`AI_DEV_FAKE_MODE=exit3`, `AI_DEV_FAKE_MODE_ON=uv`; `new plan` runs no generator): Python 3.15 none with `tests-lint-format` and Django with no component give a text that names `new apply` and `uv python install 3.15`; Python none without `tests-lint-format` and Go 1.26 keep today's text; the plan file is identical with and without the notice.
  - `internal/app/new_wizard_test.go`, next to `TestNewWizardWarningsAndNotice`: for Python with `tests-lint-format`, the new text appears before the digest prompt.
  - `internal/stackapply/target_test.go` (`TestLanguageNotice`) already covers `uv python find` found and not found, and stays as it is.
  - Check by hand, and record here, whether `uvx --from django==… django-admin startproject` also needs the version; `uv add --frozen django==…` after it does in any case.
- [X] T053 Implement F1: the function of T052 in `internal/stack`, and one helper in `internal/app` that writes each notice's text by its code, used by `new.go` (where the loop now writes the same text for any notice) and `new_wizard.go` (where the text is copied). For the cases that need it the text reads: `Notice: language_version_missing: python 3.15 does not seem installed; new apply needs it (uv add runs with Python downloads off): install it with uv python install 3.15.` Update the Edge Case of `spec.md`, the Language notice of `contracts/new.md`, the Python and Django rows of research R-03 (the interpreter is needed at `uv add`), and CHANGELOG (both) under `[Unreleased]`; README (both) does not describe the notice and stays as it is.

  **Record of T052 and T053 (2026-12-03):** implemented by Claude Opus 5.5 (Claude Code) at the owner's request.
  - Tests: `TestNeedsLanguageVersionAtApply` (`internal/stack/plan_test.go`: Python none without and with `tests-lint-format`, Django with none and all components, Go, TypeScript, Java with Gradle and Maven); `TestNewPlanLanguageNoticeText` (`internal/app/new_test.go`: Python with `tests-lint-format` and Django get the new text, Python with `ci-commands` and Go 1.26 keep today's, one notice each, and each plan file equal to `stack.BuildPlan`'s); and `TestNewWizardWarningsAndNotice` extended for Python with `tests-lint-format`, the notice between the digest and its prompt. Seen failing before T053: the `stack` test on the missing function, the Python and Django cases on the text; the unchanged cases passed.
  - Implementation: `stack.NeedsLanguageVersionAtApply` (a `uv` step whose first argument is `add`), never stored in the plan; `writeNewNotice` in `internal/app/new.go`, used by `new plan` and the assistant. Documents: the Edge Case of `spec.md`, the Language notice of `contracts/new.md`, the Python and Django rows of research R-03, and CHANGELOG (both) under `[Unreleased]`, Fixed.
  - The hand check of `uvx --from django==… django-admin startproject` without the version was not run: it downloads Django. F1 holds for Django anyway through the `uv add --frozen django==…` after it.
  - Gates: `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `GOOS=windows go vet` of `stack` and `stackapply` ok; `go test -race -timeout 30m ./...` exit 0, 36 packages ok; builds for windows, freebsd and linux, and `CGO_ENABLED=0`, ok; `go.mod` and `go.sum` unchanged. staticcheck is not installed locally and is left to CI.

- [X] T054 [P] Tests first, for F2. The file belongs to `tests-lint-format`, the component that already adds Python's files in R-06's table (proposed here; the owner may change it at review); a Python project without that component gets none. Each test is seen failing before T055:
  - `internal/stack/harness_test.go`: `testsLintFormatFiles` gives Python `.gitignore`, `ruff.toml` and `tests/test_example.py`; `TestHarnessFiles` then checks it per subset; the `npm`, `go` and JVM stacks get no `.gitignore`.
  - `internal/stack/agents_test.go` (`TestSyntheticTree`): the Python tree with `tests-lint-format` holds `.gitignore` (no `advise` rule reads it, so the agent harness's output must not change).
  - `internal/stack/templates_test.go`: the content is exactly T055's, with `db.sqlite3` added for Django only.
  - `cmd/ai-dev/new_e2e_test.go`, with the fakes: `TestNewEndToEnd` already compares every harness file of Python with all four components; add Django to its stacks, so that `new apply` writes the file with no `harness_collision` (neither the fake `uv` and `uvx` nor `uv init --vcs none`, `uv init --bare` and `django-admin startproject` write one).
- [X] T055 Implement F2 in `internal/stack/harness.go` (`testsLintFormat`, Python) with two templates under `internal/stack/templates/`, `python.gitignore` and `django.gitignore` (as `quality-java` and `quality-kotlin`); their names must not start with a dot, because `//go:embed templates` leaves out dot files (the destination path is still `.gitignore`). The content is what `uv init --vcs git` writes, checked with uv 0.12.19 offline on 2026-12-03: `# Python-generated files`, `__pycache__/`, `*.py[oc]`, `build/`, `dist/`, `wheels/`, `*.egg-info`, a blank line, `# Virtual environments`, `.venv`; Django adds `db.sqlite3` (proposed; the owner may drop it at review). No `.pytest_cache/` or `.ruff_cache/`: pytest and ruff already ignore them. Record the decision in R-06 (the component, and the Python row of the harness table), and update CHANGELOG (both) under `[Unreleased]`, Added; README and data-model.md do not list the harness files per stack and stay as they are.

  **Record of T054 and T055 (2026-12-03):** implemented by Claude Opus 5.5 (Claude Code) at the owner's request, with `tests-lint-format` and `db.sqlite3` as proposed above.
  - Tests: `testsLintFormatFiles` (so `TestHarnessFiles`) and `TestSyntheticTree` give Python `.gitignore`; `TestPythonGitignore` (`internal/stack/templates_test.go`) checks the exact content for every combination with `tests-lint-format`, `db.sqlite3` for Django only and no `.gitignore` elsewhere; `TestNewEndToEnd` now includes Django. Seen failing before T055: the three `stack` tests, on the missing file. The end-to-end test passed before T055 too, since nothing wrote the file; after it, it checks the file written with no `harness_collision` for Python and Django.
  - Implementation: `python.gitignore` and `django.gitignore` under `internal/stack/templates/`, and `.gitignore` in `testsLintFormat` for Python; R-06 (the Python row and a note on the decision) and CHANGELOG (both) under `[Unreleased]`, Added, with that section's headings put in the order of earlier versions (Added, Changed, Fixed).
  - Gates: `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `GOOS=windows go vet` of `stack` and `stackapply` ok; `go test -race -timeout 30m ./...` exit 0, 36 packages ok; builds for windows, freebsd and linux, and `CGO_ENABLED=0`, ok; `go.mod` and `go.sum` unchanged. staticcheck is left to CI.

- [ ] T056 The owner's decision on Python's default version, recorded here with the owner's name, the date and their words. Cause found on review (2026-12-03): the pre-run of T050 got only 3.15.0rc2 because the local uv, 0.12.19 from Homebrew (2026-09-24; 0.13.12 is stable), is older than Python 3.15 final, and each uv carries its own list of downloadable Pythons; research R-02 records 3.15.2 and 3.14.10 in bugfix on python.org (verified 2026-11-30), so 3.15 is final and the default is not at fault. Proposal: keep 3.15 as the default; repeat T050's Python run with a current uv (`brew upgrade uv`, `uv python uninstall 3.15` to drop the release candidate, then `uv python install 3.15`), which also checks F1 with uv 0.13; optionally, note in quickstart step 6 that an old uv may offer only pre-releases of the newest Python. Checked by T050's second pre-run (2026-12-03): with uv 0.13.12, `uv python install 3.15` installs 3.15.2, and the Python run passed (record above), so the proposed re-run is done. A project made by `uv init` also bounds `uv_build` by the local uv (`>=0.12.19,<0.13.0` here); that is uv's behaviour, covered by `generator_unpinned`.
- [X] T057 After T050's answer, for the JVM stacks: record whether `spring init` and the Maven quickstart archetype write a `.gitignore`. For a generator that writes one, nothing is added (a harness `.gitignore` would be a `harness_collision`). For one that does not, add its `.gitignore` as in T054 and T055, tests first, with a test that the stacks whose generator writes one get none. Gradle is answered (second pre-run of T050, 2026-12-03): `gradle init` writes its own `.gitignore` (`.gradle`, `build`, `.kotlin`), so Java and Kotlin with Gradle get none.

  **Record of T057 (2026-12-04):** done by Claude Opus 5.5 (Claude Code) at the owner's request, who authorized installing the tools: Spring Boot CLI 4.2.0 (`brew install spring-io/tap/spring-boot`) and Maven 3.10.2 (`brew install maven`), on macOS (Darwin 27.2.0, arm64), with JDK 25.0.4 as `JAVA_HOME`, Gradle 9.9.3, the binary of `dev` at `3cd9da6`, the four components and agents claude-code and codex-cli.
  - The answer: the Maven quickstart archetype (Java 25, no framework) writes no `.gitignore`, and after `make build` the whole `target/` was untracked. `spring init` writes its own with Gradle and with Maven, for Java and Kotlin (`HELP.md`, `build/` or `target/`, the wrappers' exceptions, STS, IntelliJ IDEA, NetBeans and VS Code; Kotlin also `.kotlin`), so those stacks get none.
  - Tests: `testsLintFormatFiles` (so `TestHarnessFiles`) and `TestSyntheticTree` give Java with Maven and no framework a `.gitignore`; `TestPythonGitignore` becomes `TestHarnessGitignore` (`internal/stack/templates_test.go`), which also checks the exact content for Java with Maven and no framework, and none for every Gradle and Spring Boot stack; `TestNewEndToEnd` now includes Java with Maven. Seen failing before the implementation: the three `stack` tests, on the missing file; the end-to-end test passed before too, since nothing wrote the file.
  - Implementation: `testsLintFormat` (Java) adds `.gitignore` from the template `maven.gitignore` (`# Maven build output`, `target/`) when the build is Maven and the framework none; R-06 (the Java / Maven row and a note) and CHANGELOG (both) under `[Unreleased]`, Added.
  - Real check with the branch's binary: a new Java 25 project with Maven got the `.gitignore`; `make build`, `make test`, `make lint`, `make format` and `make lint` again passed; in it, after `git init` and `git add -A`, nothing under `target/` was staged and `git status --ignored` listed only `target/`.
  - Also checked with the binary of `dev` at `3cd9da6`, for the records of T050 and T059 (not a requirement of T057): Java 25 with Maven and no framework, and Spring Boot 4.2.0 with the `web` dependency as Java 25 with Gradle, Java 25 with Maven and Kotlin 25 with Gradle. `new apply` printed `Created` for each; `make build`, `make test`, `make lint`, `make format` and `make lint` again passed in all four. In copies, lint failed as it should: an unused import in Java (Checkstyle `UnusedImports`, with Maven and with Gradle) and an unchecked cast in Kotlin (`warnings found and -Werror specified`); an unused local variable in Kotlin did not fail it, because the Kotlin compiler does not warn about it. With Maven, `make lint` also printed a `[WARNING]` about an expired certificate of `maven.java.net`, while resolving plugin prefixes; it did not fail the build.
  - Gates: `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `GOOS=windows go vet` of `stack` and `stackapply` ok; `go test -race -timeout 30m ./...` exit 0, 36 packages ok; builds for windows, freebsd and linux, and `CGO_ENABLED=0`, ok; `go.mod` and `go.sum` unchanged. staticcheck is left to CI.
- [X] T058 [P] Tests first, for F3, in `internal/stack/templates_test.go`: for Java and Kotlin with Gradle, the init script configures every project that applies the plugin (`allprojects { pluginManager.withPlugin(…) }`), not only the root, and resolves Checkstyle's `config/checkstyle/checkstyle.xml` from the root directory (`rootProject.file(…)`), since from `:app` a relative `file(…)` points to `app/config/…`. Seen failing before T059. The fakes cannot run Gradle, so T059 also records a real check.
- [X] T059 Fix F3 in `internal/stack/templates/quality-java.init.gradle` and `quality-kotlin.init.gradle`; update the Gradle part of research R-06 (the init script configures every project that applies the plugin) and CHANGELOG (both) under `[Unreleased]`, Fixed. Check it for real in the projects of T050's second pre-run, with Gradle 9.9.3 and JDK 25, by copying the new script in: `make lint`, `make format`, then `make lint` again pass in both, and record it here. Then check Spring Boot with Gradle once, if the owner installs the `spring` CLI, or record it as not checked.

  **Record of T058 and T059 (2026-12-03):** implemented by Claude Opus 5.5 (Claude Code) at the owner's request.
  - Test: `TestGradleInitScriptConfiguresEveryProject` (`internal/stack/templates_test.go`), over every combination with Gradle (Java and Kotlin, none and Spring Boot, 21 and 25). Seen failing before T059 for all eight.
  - Implementation: both init scripts configure `allprojects { pluginManager.withPlugin(…) }` instead of `rootProject { … }`, and Java's finds Checkstyle's configuration with `rootProject.file(…)`; R-06 (the Gradle part) and CHANGELOG (both) under `[Unreleased]`, Fixed.
  - Real check, with Gradle 9.9.3 and JDK 25.0.4 on macOS (Darwin 27.2.0, arm64): the scripts rendered by the branch's binary, copied into the Java and Kotlin projects of T050's second pre-run; `make lint`, `make format` and `make lint` again passed in both (Java: `checkstyleMain`, `checkstyleTest`, `aiDevLint`; Kotlin: `compileKotlin`, `compileTestKotlin`, `aiDevLint`). In a copy with the same change, lint failed as it should on an unused import in Java (Checkstyle `[ERROR]`) and on a compiler warning in Kotlin (`warnings found and -Werror specified`). Spring Boot with Gradle was not checked: the `spring` CLI is not installed. Checked later with Spring Boot CLI 4.2.0 (record of T057, 2026-12-04): `make lint` and `make format` pass for Java and Kotlin, and lint fails on an unused import and an unchecked cast.
  - Gates: `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `GOOS=windows go vet` of `stack` and `stackapply` ok; `go test -race -timeout 30m ./...` exit 0, 36 packages ok; builds for windows, freebsd and linux, and `CGO_ENABLED=0`, ok; `go.mod` and `go.sum` unchanged. staticcheck is left to CI.

## Dependencies & Execution Order

- **Phase 1** → **Phase 2** (T002 → T003; T005, T006 → T007; T008 → T009; T004, T010, T011 independent) → **US1** (Phase 3) → **US2** (Phase 4) → **US3** (Phase 5) → **US4** (Phase 6).
- **US2** extends US1's `BuildPlan` and `Apply` (T032 after T021 and T022). T025 comes before T030, since templates need the pinned versions.
- **US3** needs US1's engine; T036 needs the assistant (T024).
- **US4** needs the assistant (T024).
- **Phase 7** can start after T024, since `new` is routed; T044 is best done last among code tasks, as it touches pinned tests.
- **Phase 8** needs every story; T050 and T051 need a build of the branch and come after T049.
- **Phase 9** comes after T050's pre-run: T052 → T053 and T054 → T055, the two pairs in parallel; T057 waits for T050 and comes after T055; T058 → T059, found by T050's second pre-run, which they block for Java and Kotlin; T056 is the owner's and blocks nothing.
- Within each story, tests come first and must fail before the implementation.

## Parallel Examples

- **Phase 2:** T002, T004, T005, T006, T008, T010 and T011 together (different files and packages).
- **US1:** T012, T013, T014, T015, T016, T017, T018 and T019 together; then T020 → T021, T022 and T023 in parallel, then T024.
- **US2:** T025 first; then T026, T027, T028 and T029 together; then T030 → T031 → T032.
- **US3:** T033, T034, T035 and T036 together; then T037 and T038 in parallel.
- **Phase 8:** T045, T046 and T047 together.

## Implementation Strategy

1. **MVP:** Phases 1–4 (US1 and US2): projects created with their harness through the assistant. Stop for the owner's validation of quickstart step 4 with the fakes.
2. **Automation:** Phase 5 (US3), then quickstart steps 1–3.
3. **Continuation:** Phase 6 (US4), then Phase 7.
4. **Release readiness:** Phase 8, the independent review, the owner's SC-002 run, then the PR to `dev`. Target release v0.5.0.
