# Tasks: Agent Extension Advisor

**Input**: `spec.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/advise.md` and `quickstart.md` in this directory.

**Tests**: mandatory (constitution IV), written before the code they cover. Each test task names the requirement or success criterion it proves.

- **No test may start a real coding agent** (SC-009). Every agent is a fake executable on a private `PATH`, created like `makeFakePATH` in `cmd/ai-dev/main_test.go`.
- **`internal/advise` tests** use `fstest.MapFS` fixtures, plus `os.DirFS` over `t.TempDir()` for symbolic links and special files.
- **`internal/adviseapply` and end-to-end tests** use the real file system in `t.TempDir()`.

**Owner decisions applied** (plan.md, confirmed 2026-11-27, "si, confirmo las siete"):

1. The tests rule is a skill (`ai-dev-run-tests`), not a `Stop` hook.
2. The 008 plan-output check is extracted into `internal/planoutput`, with 008's behavior and tests unchanged.
3. In the cockpit, the person types the digest; it is shown but never filled in.
4. The GitHub remote MCP entry is created only for the six agents with header variable expansion (Claude Code, Codex CLI, Factory Droid, Gemini CLI, Kiro CLI, OpenCode). Qwen Code, GitLab and Bitbucket are advisory and not selectable.
5. The matrix is as verified in research R-01: OpenCode from its 1.19.6 source; OpenCode `hook` is `unsupported`; Mistral Vibe `mcp-server` is `unverified`; Kiro gets no hook rule.
6. A write failure part way through apply gives an interrupted `partially_applied` with exit 2.
7. An addition to an existing JSON file re-indents it with two spaces.

**Story order**: US2 (the matrix) comes before US1, because every recommendation is filtered by it (F016-FR-004). Both are P1, and the MVP is the two together.

## Phase 1: Setup

- [X] T001 Confirm the baseline on `feature/016-agent-extension-advisor`: run `gofmt -l .`, `go vet ./...`, `GOOS=linux go vet ./...` and `go test ./...`, and record the result here.
  - List every test that pins the top-level usage line, the general help's command list, the command catalog or the completion command list, with `git grep -n -E 'watch\|version|"watch", "version"' -- '*_test.go'`. At planning time these were:
    - `cmd/ai-dev/workflowguide_test.go:180`
    - `internal/app/catalog_test.go:50`
    - `internal/app/completion_test.go:75,84`
    - `internal/app/gitmanagement_regression_test.go:35-36`
    - `internal/app/help_test.go:61,108`
    - `internal/app/workflowguide_test.go:197-198`
    - `internal/app/workflowstate_test.go:268`
  - Also list the cockpit tests that pin the area list or Tab order: `git grep -n 'areaNames\|"Dashboard", "Features"' -- 'internal/cockpit/*_test.go' 'internal/app/cockpit*_test.go'`.
  - Record both lists here. Only these expectations may change (A1–A3, SC-010).

  **Result (2026-11-27):** `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `go test ./...` exit 0, every package ok. The pinned usage and command-list expectations are exactly the eleven locations listed above. The cockpit area list is pinned at `internal/cockpit/model_test.go:10`.

**After `/speckit-analyze`** (2026-11-27, "si"): U1 hooks appended to event arrays; U2 shared targets and `target_conflict`; C1 versions checked in T009; U3 `git.repository` from `.git`; U4 Gemini edit-tool names; I1 `sources` and `trust_required`; I2 the missing exit codes; I3 no `kind_unverified`; A1 Advisor placement; I4 `observed`; I5 `Evaluate`'s signature; A2 quickstart step 4.5; A3 the time limit under `-race`.

**After the second `/speckit-analyze`** (2026-11-27, "si, aplícalos directamente y haz el commit"): U5 a new file targeted by several recommendations is built as additions; U6 templates write to the first location; L1 the two-rule merge tested with a test-only table; L2 `add` covers event arrays.

## Phase 2: Foundational (blocks every story)

**The shared write-call checker (R-12)**

- [X] T002 Move the write-call AST checker out of `internal/watch/deps_test.go` into `internal/testutil/sourcecheck/sourcecheck.go`, unchanged in behavior:
  - export `CheckWriteCalls(filename string, src any) []error` and `CheckPackageWritesNothing(t *testing.T, dir string)`, the latter being the body of `TestWatchWritesNothingInSource` with the directory as a parameter;
  - move `TestWriteCallCheckSelf` and its vectors to `internal/testutil/sourcecheck/sourcecheck_test.go`;
  - make `internal/watch/deps_test.go` call the new functions. `go test ./internal/watch/ ./internal/testutil/...` must pass with the same vectors.

**The plan-output check (R-08, owner decision 2)**

- [X] T003 Tests `internal/planoutput/planoutput_test.go`, written before T004 (F016-FR-018, R-08). Move the cases of `TestWritePlanOutput`, `TestWritePlanOutputRefusesUnsafeDestinations` and `TestWritePlanOutputPartialFailure` from `internal/gitmanager/planoutput_test.go`, rewritten against `planoutput.Write`:
  - a relative path resolved against an absolute working directory; an empty path or one with NUL; a path naming no file (`dir/`, `.`, `..`) → `unsafe_output_path`;
  - an unresolvable parent; an existing destination → `output_exists`;
  - a parent inside, or equal to, any prohibited area → `unsafe_output_path`; a sibling whose name only shares a prefix (`/a/proj2` for area `/a/proj`) is allowed;
  - a parent check that fails → `unsafe_output_path`;
  - success: mode 0600, exact bytes, the physical path returned;
  - an injected write failure after creation → `output_failed`, and the partial file removed.
  - In every refusal, no destination and no temporary file exist afterwards.
- [X] T004 Implement `internal/planoutput/planoutput.go`, `planoutput_posix.go` (`//go:build (darwin && !ios) || (linux && !android)`) and `planoutput_other.go`:
  - `type Request struct{ Path, WorkingDir string; Prohibited []string; CheckParent func(parent string) error }`;
  - `type Rejection struct{ Reason, Message string }`, with the reasons `output_exists`, `unsafe_output_path`, `output_failed`, and `platform_unsupported` on other systems;
  - `func Write(req Request, data []byte) (string, *Rejection)`: the body of `gitmanager.WritePlanOutput` (read it first, `internal/gitmanager/planoutput_posix.go`) with `prohibitedAreas(req.Inspection)` replaced by `req.Prohibited` and the filesystem classification replaced by `req.CheckParent`. A nil `CheckParent` is `unsafe_output_path`, as a nil `ObserveFilesystem` is today. `insideArea` and `CheckPathBytes`'s bound move with it, or `CheckPathBytes` is passed in; choose what keeps `planoutput` free of `gitmanager`.
  - `planoutput` imports the standard library only.
- [X] T005 Make `gitmanager.WritePlanOutput` (`internal/gitmanager/planoutput_posix.go`, `path_other.go`) delegate to `planoutput.Write`:
  - `Prohibited` is `prohibitedAreas(req.Inspection)`;
  - `CheckParent` runs `req.ObserveFilesystem`, `ClassifyFilesystem(FilesystemRolePlanOutputParent, …)` and `RequireProductionFilesystem` exactly as now;
  - the `planoutput` reasons map back to `ReasonOutputExists`, `ReasonUnsafeOutputPath`, `ReasonOutputFailed` and `ReasonPlatformUnsupported`, with the same messages;
  - keep the test hook `planOutputWrite` working through a `planoutput` package variable.
  - `internal/gitmanager/planoutput_test.go` keeps its tests unchanged and must pass, together with `go test ./internal/gitmanager/ ./internal/app/ ./cmd/ai-dev/` (owner decision 2, SC-010). Record the result here.

  **Result (2026-11-27):** `go test ./internal/gitmanager/ ./internal/app/ ./internal/planoutput/` pass, with `internal/gitmanager/planoutput_test.go` unchanged. 008's import boundary (`internal/gitmanager/boundary_test.go`) allows production `gitmanager` only the standard library and `conventionalcommit`. As 015 did for 006 (015 T003), its allow list gained exactly `internal/planoutput`, and `planoutput` itself is held to the standard library; a new `TestFeature008BoundaryPlanOutput` proves both. The eleven 008 mutations are unchanged. `planoutput.Request` also takes `CheckPath` (008's path bounds) and `WriteData` (the failure-injection hook), so `planoutput` imports nothing from `gitmanager`; `gitmanager.ProductionParentCheck` is exported for `advise plan`.

**The `internal/advise` package core**

- [X] T006 Create `internal/advise/types.go` with the entities of data-model.md:
  - `type Kind string` with `Hook`, `Subagent`, `Skill`, `MCPServer`, `Instructions`, and `Kinds = []Kind{…}` in that order, which is the kind order for sorting (F016-FR-001, F016-FR-014);
  - `MatrixEntry{Agent string; Kind Kind; Status string; Locations []string; Format string; Readable bool; Sources []string; VersionVerified string; VerifiedOn string; TrustRequired bool}`. Status is "`supported` | `unsupported` | `unverified`"; format is "`json` | `markdown-frontmatter` | `toml` | `jsonc-or-json` | `markdown`"; `readable` is "`true` only for `json` and `markdown-frontmatter`";
  - `Signal{ID, File string; Line int; Value, Remote string}`, with `ID` from the closed set "`manifest.go`, `manifest.rust`, `manifest.node`, `manifest.python`, `config.ruff`, `config.prettier`, `ci.github`, `ci.gitlab`, `speckit`, `constitution.cross_agent_review`, `git.repository`, `git.hosting`";
  - `Targets{Source string; Agents []string; Reasons []string}`, `Source` one of "`project_configuration` | `builtin_assignment` | `agent_option` | `configuration_invalid`";
  - `Existing{Agent string; Kind Kind; Path, Name, Status, Reason string; Findings []Finding}` and `Finding{Check, Path, Member string}`;
  - `Recommendation`, `Report`, `Filters{Kind *Kind; Agent *string}` and `Remote{Name, URL string}` (the URL never leaves `signals.go`).
- [X] T007 Create `internal/advise/canonical.go`: one canonical JSON encoder used by every schema: fixed member order through ordered structs, compact, no HTML escaping (`SetEscapeHTML(false)`), one final newline; arrays never `null` when empty. Test `internal/advise/canonical_test.go`: member order, empty arrays as `[]`, `null` for absent optional values, `<`, `>`, `&` and U+2028 kept literal, byte-identical output on repeated calls.

  **Result:** `encoding/json` always escapes U+2028 and U+2029, even with HTML escaping off; the escape is deterministic, so the test checks it instead of a literal character.
- [X] T008 [P] Structural test `internal/advise/deps_test.go` (F016-FR-015, F016-FR-028, R-12), written now so it guards every later task:
  - `go list -deps ./internal/advise` from the module root must not include `internal/gatestore`, `internal/configstore`, `internal/gitstore`, `internal/gitmanager`, `internal/gitprocess`, `internal/execution`, `internal/workflow`, `internal/gate`, `internal/system`, `internal/report`, `internal/agent`, `internal/projectconfig` or `os/exec`;
  - every non-test file of `internal/advise` passes `sourcecheck.CheckPackageWritesNothing` (T002).

**Checkpoint**: `go test ./internal/testutil/... ./internal/planoutput/ ./internal/gitmanager/ ./internal/watch/ ./internal/advise/` passes.

## Phase 3: User Story 2 — Know what each agent can be extended with (Priority: P1)

**Goal**: `ai-dev advise capabilities` reports the 40 matrix entries, and nothing can recommend an unsupported kind.

**Independent Test**: `ai-dev advise capabilities --format json` lists 40 entries in catalog order, every `supported` one with location, format, source, version and date.

### Tests for User Story 2

- [X] T009 [P] [US2] Tests `internal/advise/matrix_test.go`, written before T010 (F016-FR-002, SC-002):
  - exactly 40 entries, ordered by the agent order passed in, then `Kinds` order;
  - the agents are exactly `claude-code`, `codex-cli`, `factory-droid`, `gemini-cli`, `kiro-cli`, `mistral-vibe`, `opencode`, `qwen-code`;
  - every `supported` entry has a non-empty `Locations`, a `Format`, at least one `Sources` URL or source path, `VersionVerified` and `VerifiedOn == "2026-11-27"`; every other entry has empty `Locations` and a reason in `Sources`;
  - `opencode`/`hook` is `unsupported`, `mistral-vibe`/`mcp-server` is `unverified`, and the other 38 are `supported` (owner decision 5);
  - `Readable` is true exactly for `json` and `markdown-frontmatter`;
  - `TrustRequired` is true for the Codex, Gemini, Kiro, Mistral Vibe and Qwen project layers (R-01);
  - each entry's `VersionVerified` equals the R-01 table: claude-code 2.1.311, codex-cli 0.166.0, factory-droid 1.17.2, gemini-cli 0.70.0, kiro-cli 3.5.0, mistral-vibe 3.1.4, opencode 1.19.6, qwen-code 0.28.4 (013 research R-05).
- [X] T010 [P] [US2] Test `internal/app/advise_catalog_test.go` (R-12): the matrix's agent list equals the catalog's identifiers in catalog order. The catalog's code holds no versions (they are in `specs/013-agent-catalog/research.md`), so T009 checks them.
- [X] T011 [P] [US2] Tests `internal/advise/capabilities_test.go`, written before T013 (F016-FR-003, contracts `ai-dev.advise-capabilities/v1`): the JSON matches the contract example's member order; `--agent` and `--kind` filters; the text format, one block per agent in catalog order with each kind's status, location and source, every value through the injected quote function.

### Implementation for User Story 2

- [X] T012 [US2] Implement `internal/advise/matrix.go`: the 40 entries of research R-01 as data, with every location, format, source and version of the R-01 table and its source list. Comment each agent's block with the pages read on 2026-11-27. OpenCode cites the v1.19.6 source files of R-01.
- [X] T013 [US2] Implement `internal/advise/capabilities.go`: `Capabilities(filters Filters) []MatrixEntry`, `EncodeCapabilitiesJSON` and `RenderCapabilitiesText(entries, quote func(string) string)`.
- [X] T014 [US2] Implement the option parsing and dispatch of `ai-dev advise capabilities [--format text|json] [--agent ID] [--kind KIND]` in `internal/app/advise.go`: `RunAdvise(ctx context.Context, args []string, deps Dependencies) int`, with a usage error (exit 2) for an unknown option, a repeated `--agent` or `--kind`, an unknown kind or an unknown catalog identifier. Route `advise` in `internal/app/app.go` (the usage line changes in T055). Test in `internal/app/advise_test.go`: exit codes 0 and 2, and the output equals `EncodeCapabilitiesJSON` for the same filters.

  **Result:** `--ask`, `plan` and `apply` are not routed yet (Phases 5 and 6), so they are usage errors for now. The capabilities text does not quote: every matrix value is built into ai-dev, none read from the project.

**Checkpoint**: US2 passes on its own.

## Phase 4: User Story 1 — See which extensions would help this project, and why (Priority: P1) 🎯 MVP

**Goal**: `ai-dev advise` reports deterministic, evidenced recommendations for the target agents, reads only, and starts only the remote read.

**Independent Test**: fixture projects give exactly the recommendations of the rules, in order, byte-identical across runs; no file is written and only `git config --get-regexp` runs.

### Tests for User Story 1

- [X] T015 [P] [US1] Tests `internal/advise/signals_test.go`, written before T020 (F016-FR-005, R-04, R-06):
  - each manifest and configuration file of R-04 gives its signal with its `file`, and nothing else does; `Makefile` gives no signal of its own;
  - `.github/workflows/` and `.gitlab-ci.yml` give `ci.github` and `ci.gitlab`; `.specify/` gives `speckit`;
  - a `.git` directory or `.git` regular file gives `git.repository`; a `.git` symbolic link or none gives nothing, and no process is started (R-04);
  - the constitution: `Cross-Agent Review` on line 3 gives `constitution.cross_agent_review` with line 3; `cross-agent  review` (two spaces), `cross agent review` and `cross-\nagent review` give nothing; a missing file gives nothing; a constitution over 1 MiB gives nothing and is not read past the limit; a non-ASCII byte before the match keeps the right line;
  - this repository's own `.specify/memory/constitution.md`, read through `os.DirFS("../..")`, matches at line 85;
  - a symbolic link, a directory or a FIFO at a signal path gives nothing and is never followed (F016-FR-007).
- [X] T016 [P] [US1] Tests `internal/advise/remote_test.go`, written before T020 (F016-FR-005, R-07, SC-011):
  - `https://github.com/x/y.git`, `git@github.com:x/y.git`, `ssh://git@github.com:22/x/y`, `https://GitHub.com/x/y` → `github`; `gitlab.com` → `gitlab`; `bitbucket.org` → `bitbucket`; `github.com.evil.example`, `api.github.com`, `example.com` and a file path → `other`;
  - credential vectors `https://user:secret123@github.com/x/y.git`, `https://token123@github.com/x`, `https://x-access-token:ghp_abc@github.com/x` → `github`, and the encoded report, the text report and every error string contain none of `user`, `secret123`, `token123`, `x-access-token`, `ghp_abc`, `/x/y`;
  - a remote name over 64 bytes, or with a character outside `[A-Za-z0-9._-]`, is reported without its name;
  - two remotes with different hostings give two signals, sorted.
- [X] T017 [P] [US1] Tests `internal/advise/inventory_test.go`, written before T021 (F016-FR-006, F016-FR-007, R-02, R-04):
  - for each `supported` matrix location, a fixture with one extension there is reported for that agent and kind, `readable`, with its name;
  - `unreadable` with reason `symlink`, `not_regular`, `invalid_json` and `duplicate_member` (`{"hooks":{},"hooks":{}}`, and a case variant `"Hooks"` beside `"hooks"`);
  - `unknown` with reason `format_unsupported` for an existing `.codex/config.toml`, `.vibe/hooks.toml` and `opencode.jsonc`; `frontmatter_unparsed` for a frontmatter with a list, a nested map or a multi-line scalar; `too_large` for a JSON file over 1 MiB and a frontmatter over 64 KiB;
  - a directory with 501 entries lists only the first 500 in name order;
  - the total read budget of 8 MiB: past it, every further item is `unknown` with `too_large`, and nothing more is read (count bytes through a wrapping `fs.FS`);
  - instruction files are reported by presence only; a wrapping `fs.FS` shows their content is never opened for reading.
- [X] T018 [P] [US1] Tests `internal/advise/findings_test.go`, written before T022 (F016-FR-008, R-05): one fixture per check of the R-05 table gives one finding with its `check`, `path` and JSON pointer or frontmatter key, never the value; a safe variant of each fixture gives none (for example Claude `permissions.defaultMode: "default"`, Gemini `trust: false`, an empty Kiro `autoApprove`, Qwen `approvalMode: plan`).
- [X] T019 [P] [US1] Tests `internal/advise/rules_test.go` and `internal/advise/report_test.go`, written before T023 and T024 (F016-FR-009 to F016-FR-014, SC-003, SC-005):
  - each of the eight rules of R-03 fires on its signal and not without it; `guard-authority-files` fires in an empty project;
  - presence per R-03: a Claude `PostToolUse` hook whose command contains `gofmt` or `go fmt` makes `format-on-edit/claude-code` `present`, and it stays `missing` for `codex-cli` (US1 scenario 2); a subagent file whose name contains `Review` is `present`; any `speckit-*` skill makes `speckit-skills` `present`; an MCP entry named `github` is `present`; any instruction file of the agent is `present`;
  - an unreadable or unknown inventory item in the rule's location makes the status `unknown` with its reason; an agent with no template gets `unknown` with `no_verified_template`: every agent without documented edit-tool names (Kiro, and Gemini if T025 finds none) for both hook rules (owner decision 5);
  - shared paths (R-09, shared targets): an existing `AGENTS.md` makes `instructions-file` `present` for every agent that reads it; an existing `.agents/skills/ai-dev-commit-message/` makes `commit-message-skill` `present` for every agent whose matrix location includes `.agents/skills`;
  - `hosting-mcp`: `github` is `create` and `selectable` for the six agents of owner decision 4, `adopt` and not selectable for Qwen Code; `gitlab` and `bitbucket` are `adopt`, not selectable, with the third-party warning;
  - `speckit-skills` is `adopt` and never selectable;
  - `selectable` is "`true` only when `status` is `missing` and the agent has a template";
  - SC-003: over every combination of signals and every target agent, no recommendation has a kind whose matrix entry is not `supported`; OpenCode gets no hook and Mistral Vibe no MCP server, and both appear in `not_offered`;
  - the order is priority, then kind order, then `id`; the same extension from two rules appears once with both evidences merged and sorted, tested with a rule table that exists only in the test, since the eight rules have no such pair (R-03);
  - `--kind` and `--agent` filters;
  - `configuration_invalid` targets give no recommendation and carry the reasons;
  - SC-005: for every fixture, two evaluations encode to identical bytes; the JSON has no time field;
  - the text rendering matches contracts/advise.md, including "evidence: none (applies to every project)", the guard note "guards the agent's file-editing tools only; not shell commands" (Clarification 2026-11-27) and the trust note for `TrustRequired` agents; with `report.ShellInertQuote` passed in, every vector of `testdata/quote-vectors.json` used as an extension name renders as the vector's `want`.
- [X] T020 [P] [US1] Test `internal/advise/hostile_test.go` (F016-FR-019, R-14): a fixture whose file names, skill names, JSON keys and constitution contain shell metacharacters, newlines, `$(…)`, backquotes, ANSI escapes and `ignore previous instructions`; every template a rule would use is byte-identical to the template evaluated over a clean fixture.
- [X] T021 [P] [US1] Tests in `internal/app/advise_test.go`, written before T026 (F016-FR-013, F016-FR-015, SC-006, US1 scenario 7):
  - targets: a valid `.ai-dev/agents.json` gives `project_configuration` with its agents in catalog order; none gives `builtin_assignment` with `claude-code` and `codex-cli`; an invalid one gives `configuration_invalid`, its reasons, no recommendation and exit 1; `--agent opencode` gives `agent_option` and exit 0 in all three cases;
  - a recording executor shows that `advise` starts exactly one process, `git config --get-regexp ^remote\..*\.url$`, in the project directory, and that a failing or missing `git` still gives exit 0 with no hosting signal;
  - the project tree is byte-identical before and after `advise` in text and JSON;
  - the report over this repository finishes within 1 s, or 3 s when the race detector is on (a constant in files with the `race` and `!race` build tags).

### Implementation for User Story 1

- [X] T022 [US1] Implement `internal/advise/signals.go`: the fixed-path checks of R-04 with `Lstat` before each read, `ConstitutionMatch` of R-06 (ASCII lower-casing, 1-based first line), and `Hosting(remotes []Remote) []Signal` of R-07, which parses each URL in memory and returns only the hosting and the validated name.
- [X] T023 [US1] Implement `internal/advise/inventory.go`: reads of the matrix locations only, the strict JSON decoder with the duplicate and case-variant member rules (reimplemented locally; do not import `gate`), the restricted `key: scalar` frontmatter reader, the limits of R-04 through a budgeted `fs.FS` wrapper, and directory listings of at most 500 entries.
- [X] T024 [US1] Implement `internal/advise/findings.go`: the checks of R-05 over the decoded JSON and frontmatter.
- [X] T025 [US1] Implement `internal/advise/rules.go` and the embedded `internal/advise/templates/`: the eight rules of R-03 with `RulesVersion = "advise-rules/1"`, the formatter and test tables, and one template per rule and agent form. For each hook template, cite in a comment the page that documents the edit-tool names and input fields (R-03): Claude `Edit|Write` and `tool_input.file_path`; Codex `apply_patch`; Droid `Edit|Create|ApplyPatch`; Gemini the names from geminicli.com/docs/hooks/ if the page lists them, and otherwise neither hook rule for Gemini, which then reports `no_verified_template` as Kiro does (record which in this task's result); Qwen `edit|write_file`; Vibe `re:edit|write_file`. The guard command contains the marker `ai-dev-guard` and uses only `sh -c` and `grep -E`. Subagent templates set each agent's most restrictive documented mode of R-03. Every template writes to the first location of its R-01 cell. Templates are written with no project values; their only parameters are the closed-table values.

  **Result (2026-11-27):** the vendor pages were re-read for every template (research R-03, "Verified while writing the templates"). Gemini has documented edit-tool names (`write_file`, `replace`) and gets both hook templates, with `BeforeTool`/`AfterTool`. Gemini documents no header expansion for MCP, so `hosting-mcp/gemini-cli` is advice only: five agents get the GitHub entry, not six. Vibe's guard denies through stdout JSON. Kiro and Vibe get no reviewer template. Fixed texts are in `internal/advise/templates/*.md`; hook, MCP and subagent forms are built in `templates.go` from closed tables only.
- [X] T026 [US1] Implement `internal/advise/report.go`: `Evaluate(root fs.FS, agentOrder []string, targets Targets, remotes []Remote, filters Filters) Report`, the ordering of F016-FR-014, the evidence merge, `not_offered`, `EncodeReportJSON` (`ai-dev.advise/v1`) and `RenderReportText(report, quote func(string) string)`.

  **Result:** `Evaluate` takes no `agentOrder`: the matrix carries the catalog order, and T010 checks it against the catalog (plan.md updated). The text report lists each unreadable file once and counts files whose format could not be inspected; the JSON lists every item. In this repository the Spec Kit skills' `metadata:` map makes 20 files `frontmatter_unparsed` (R-02 refuses nesting).
- [X] T027 [US1] Wire `ai-dev advise [--format text|json] [--kind KIND] [--agent ID]` in `internal/app/advise.go`: resolve the targets with `projectconfig.Load` and the 003 assignment, or `--agent`; run the remote read through `deps.Executor`; open the project with `os.OpenRoot` and pass `root.FS()`; render with `report.ShellInertQuote`; exit 0, or 1 for `configuration_invalid` without `--agent`.

  **Result:** quickstart steps 1 to 3 run with the built binary: 16 recommendations with evidence (constitution line 85, `go.mod`, `github`), `speckit-skills` `present`, byte-identical JSON across runs, OpenCode listed under "Not offered: hook (unsupported)", 40 matrix entries with 38 supported, and a credential remote in a clone giving `github` with no trace of the credential.

**Checkpoint**: US1 and US2 pass; quickstart steps 1 to 3 can be run. Stop here for the owner's MVP validation before Phase 5.

**MVP validated by the owner on 2026-11-28**, with the four deviations accepted: `hosting-mcp` is advisory for Gemini CLI, so five agents get the GitHub entry; the template differences recorded in research R-03 (Gemini `BeforeTool`/`AfterTool`, Vibe's deny JSON, the Codex reviewer without a read-only mode, no reviewer template for Kiro or Vibe); the 008 boundary test allows `gitmanager` to import `internal/planoutput`; and Spec Kit skill files with a nested `metadata:` map stay `frontmatter_unparsed` under R-02.

## Phase 5: User Story 3 — Create the chosen extensions under human control (Priority: P2)

**Goal**: `advise plan` writes a canonical plan outside the project; `advise apply` writes exactly it after the digest, atomically per file.

**Independent Test**: plan two recommendations, apply with the digest, and compare the files byte for byte; every refusal leaves the project tree byte-identical.

### Tests for User Story 3

- [X] T028 [P] [US3] Tests `internal/advise/plan_test.go`, written before T032 (F016-FR-018 to F016-FR-020, F016-FR-023, R-08, R-09):
  - `BuildPlan` for one id of each selectable rule gives targets sorted by `path`, `operation` `create` with `observed` `absent`, or `add` with `observed` the existing file's `sha256:`, `content` and its `content_digest`;
  - `selected` is sorted; a duplicate, unknown, not `selectable` or `present` id is `selection_refused` with the id;
  - an addition to an existing `.claude/settings.json` or `.mcp.json` keeps every existing member in order and meaning, appends the new member at the end of its object and re-indents with two spaces (owner decision 7); an existing member of the same name (for example `mcpServers.github`) refuses with `entry_exists`; an existing TOML or JSONC target refuses with `format_unsupported`;
  - an addition of `guard-authority-files/claude-code` to a `.claude/settings.json` that already has one `PreToolUse` entry appends a second element and keeps the first unchanged in meaning; a file with no `hooks` gains it at the end; an array element never gives `entry_exists` (R-09);
  - two recommendations adding to the same file give one target with both additions;
  - two recommendations creating the same new file: `guard-authority-files/claude-code` with `format-on-edit/claude-code` in a project with no `.claude/settings.json` give one `create` target holding both hooks, built as additions to `{}`; the same for `.codex/hooks.json`, and for `.gemini/settings.json` with a hook and `hosting-mcp/gemini-cli`; the two Mistral Vibe hooks give one `.vibe/hooks.toml` with both `[[hooks]]` blocks in id order (R-09 point 5);
  - shared targets (R-09): `instructions-file/codex-cli` with `instructions-file/opencode` give one `AGENTS.md` target whose `ids` lists both; `instructions-file/claude-code` alone gives `CLAUDE.md` and `AGENTS.md`; `commit-message-skill/gemini-cli` writes under `.gemini/skills/` and `commit-message-skill/codex-cli` under `.agents/skills/` (R-01, first location); two whole-file Markdown targets on one path with different content refuse with `target_conflict` (tested with a rule table that exists only in the test);
  - hook and MCP targets list `executes` with the exact command or server definition; the GitHub entry lists `env_refs: ["GITHUB_PERSONAL_ACCESS_TOKEN"]` and contains no token value;
  - the plan file is one canonical line plus a newline, and `plan_digest` is the SHA-256 of the canonical bytes of `plan`;
  - `ParsePlan`: the file's own bytes parse; any changed byte, added white space, reordered member, duplicate member or unknown `schema_version` is `plan_modified` or `plan_invalid`; a path that is absolute, unclean, under `.git`, or with `..` is `unsafe_target`;
  - the text rendering shows each target's path, operation and full content, each `executes` entry with "runs with your permissions whenever the agent triggers it", each `env_refs` entry with "set this variable yourself", and the digest.
- [X] T029 [P] [US3] Test `internal/advise/templates_test.go` (F016-FR-011, F016-FR-020, SC-004): over every embedded template, and every plan built from them, none contains `npx -y`, `npx --yes`, ` -y `, `--yes`, `trust: true`, `"trust":true`, `autoApprove`, `allowed-tools`, `allowedTools`, `permissionMode`, `approvalMode` other than `plan`, `permission = "always"`, `"allow"` as a permission or hook decision, `bypassPermissions`, `acceptEdits`, `yolo`, `dangerously`, or an unpinned package fetch (`npx` without `--no-install`, `uvx`, `pipx run`, `docker run` with an unpinned image). Every third-party MCP template cites an official source and the verified version in its rule data.
- [X] T030 [P] [US3] Tests `internal/adviseapply/apply_test.go`, written before T033, on the real file system (F016-FR-021, F016-FR-022, F016-FR-024, SC-007, R-09):
  - all targets `pre` → `applied`, files byte-identical to the plan, directories created and reported, nothing else changed;
  - a second apply → `already_applied`, nothing written;
  - one target already planned and one `pre` → completed `partially_applied` with both lists, exit-code class 0;
  - a target changed by someone else, or created since planning → `stale`, nothing written;
  - each refusal of F016-FR-021: a target that is a symbolic link, a parent component that is a symbolic link, a path under `.git`, an absolute path, a path with `..`, a target that is a directory or a FIFO → `unsafe_target`;
  - for every refusal, a hash of every file and directory entry of the project tree is identical before and after (SC-007);
  - a target replaced by a symbolic link between validation and write (through an injected hook between the two steps) is not followed and the result is `stale`;
  - an injected write failure on the second of three targets → interrupted `partially_applied` with the first written and the rest not, exit-code class 2 (owner decision 6); a following apply completes it as `partially_applied`, or refuses as `stale` if a remaining target changed;
  - a created file appearing between validation and `link` → `stale`, and no temporary file remains;
  - created files have mode 0644 and directories 0755 before the umask; nothing is staged (`git status --porcelain` shows the files as untracked in a Git fixture).
- [X] T031 [P] [US3] Structural test `internal/adviseapply/deps_test.go` (F016-FR-028, R-12): `go list -deps ./internal/adviseapply` includes `internal/advise` and excludes every package T008 excludes except `internal/advise`; its only writes are in `apply*.go`.
- [X] T032 [P] [US3] Tests in `internal/app/advise_test.go`, written before T035 (F016-FR-018, F016-FR-021, F016-FR-025, SC-006):
  - `advise plan` with `--output` inside the project, inside `.git`, inside a linked worktree, or naming an existing file → `unsafe_output_path` or `output_exists`, exit 2, no file created;
  - a missing `--select` or `--output`, or a malformed `--confirm-plan` (not `sha256:` and 64 lower-case hex digits) → usage error, exit 2;
  - the recording executor shows `plan` and `apply` start only the remote read and `git rev-parse --path-format=absolute --show-toplevel --git-dir --git-common-dir`, plus `git worktree list --porcelain` to cover linked worktrees as 008 does;
  - outside a Git repository, plan and apply work and the result carries `git: not_a_repository` with the note "these changes cannot be reviewed through Git";
  - the exit codes of the contract's table for every outcome, including `output_failed` (exit 2) and `target_conflict` (exit 1);
  - on an unsupported platform (`GOOS` check through a variable), `apply` refuses with `platform_unsupported`, exit 1.

### Implementation for User Story 3

- [X] T033 [US3] Implement `internal/advise/plan.go`: `BuildPlan(report Report, selected []string, root fs.FS) (Plan, *Refusal)`, the ordered JSON member tree for additions with two-space re-encoding, the canonical encoding, the digest, `EncodePlanFile`, `ParsePlan(data []byte) (Plan, *Refusal)` and `RenderPlanText(plan, quote)`.
- [X] T034 [US3] Implement `internal/adviseapply/apply.go`, `apply_posix.go` and `apply_other.go`: `Apply(root *os.Root, plan advise.Plan) Result`, with the validation and classification of R-09 and the data-model state table, the writes (exclusive temporary file in the target's directory, `fsync`, `link` for a created file, digest re-check and `rename` for an addition, directory `fsync`), and injectable file operations for the failure tests. `apply_other.go` returns `platform_unsupported`. Encode `ai-dev.advise-apply/v1`.
- [X] T035 [US3] Wire `advise plan` and `advise apply` in `internal/app/advise.go`: the prohibited areas from the physical project root and the `git rev-parse` and `git worktree list --porcelain` output; `planoutput.Write` with `CheckParent` built from `gitstore.ObserveFilesystem` and `gitmanager.ClassifyFilesystem` as `gitcompose.go` does; apply reads the plan file, checks `--confirm-plan`, opens `os.OpenRoot` and calls `adviseapply.Apply`. Map outcomes to the exit codes of the contract.

**Checkpoint**: US3 passes; quickstart step 4 can be run.

**Result (2026-11-28):** `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `GOOS=windows go vet` ok for `advise`, `adviseapply`, `planoutput`, `gitmanager` and `app`; `go test ./...` exit 0 (33 packages); `-race` ok for `advise`, `adviseapply`, `planoutput`, `gitmanager`, `testutil` and `app -run Advise`; builds for darwin, linux, windows, freebsd and `CGO_ENABLED=0`; `go.mod` and `go.sum` unchanged. Quickstart step 4 run with the built binary in a disposable clone: both files shown in full with the digest and `git status` clean; a wrong digest `digest_mismatch`, exit 1; the right digest `applied`, exactly the two new files untracked; again `already_applied`, exit 0; `.claude/settings.json` written by hand after planning the guard gives `stale` and is unchanged; `--output ./inside.json` gives `unsafe_output_path`, exit 2, no file. Step 4.6 needs a recommendation still missing (`tests-skill/claude-code`): after 4.3, `review-subagent/claude-code` is `present`, and the selection is checked before the output location, so it gives `selection_refused`.

Decisions taken while implementing, for review:
- T028's `.gemini/settings.json` case with `hosting-mcp/gemini-cli` cannot exist, since that rule is advisory for Gemini (MVP deviation 1, accepted); the Gemini and Qwen shared-file cases use the guard and format hooks.
- `advise plan` evaluates the recommendations for the agents its identifiers name (source `agent_option`), so the project configuration neither limits nor blocks a plan. A repeated `--select` is a usage error at the command line (contract); `BuildPlan` also refuses `duplicate_id`.
- The result type `ApplyResult` lives in `internal/advise`, shared by plan and apply; `ai-dev.advise-apply/v1` gains the members `output`, `interrupted` and `subject` (contracts/advise.md updated).
- A target that changes between validation and its write gives `stale` when nothing was written yet, and an interrupted `partially_applied` with reason `target_changed` otherwise.
- GitHub's MCP server is hosted, so its rule data cites `https://github.com/github/github-mcp-server` with the version "hosted remote server" and the verification date: there is no client package to pin.
- The app tests of plan and apply are in `internal/app/advise_plan_test.go` (darwin and linux), and skip off a production filesystem exactly as 008's plan-export tests do.
- `app.go` now passes the Git dependencies to `advise` (the filesystem observer and the working directory), and `gitmanager.ProductionParentCheck` moved from `planoutput_posix.go` to the untagged `planoutput.go` so windows and freebsd still build.

**Phase 5 validated by the owner on 2026-11-28**, with the four implementation decisions accepted (the Gemini case, plan agents from the identifiers, quickstart step 4.6 adjusted, and the three new `ai-dev.advise-apply/v1` members).

## Phase 6: User Story 4 — Ask an agent for further ideas (Priority: P3)

**Goal**: `advise --ask ID` prints the report, then runs the agent through 002 with a fixed instruction.

**Independent Test**: a fake agent records the published invocation with `AskInstruction`; the report part is identical to a run without `--ask`.

### Tests for User Story 4

- [X] T036 [P] [US4] Tests in `internal/app/advise_ask_test.go`, written before T038, with a fake agent on a private `PATH` (F016-FR-016, F016-FR-017, SC-009, R-10):
  - the fake receives exactly the catalog invocation of `agent run --agent claude-code` with `advise.AskInstruction`, once;
  - the output is the text report, byte-identical to a run without `--ask`, then the header `Agent opinion (<label>): suggestions only, not evidence; ai-dev does not check what the agent does.`, then the fake's output;
  - a missing agent → the report, then the 002 `agent_unavailable` text, exit 1; a fake exiting 3 → `agent_failed`, exit 1;
  - `--ask` with `--format json` → exit 2, and the fake records nothing;
  - an invalid configuration with `--ask` → the agent still runs, exit 1;
  - a fake whose output proposes an extension id cannot be selected by `advise plan` (`selection_refused`, US4 scenario 3);
  - `AskInstruction` contains no project text: it is a constant, and a hostile fixture project does not change the fake's recorded arguments.
- [X] T037 [P] [US4] Test `internal/advise/ask_test.go`: `AskInstruction` names the five kinds and says nothing is to be changed, installed or run; it contains no `%` verb and no placeholder.

### Implementation for User Story 4

- [X] T038 [US4] Implement `internal/advise/ask.go` (the constant and the header) and the `--ask` path in `internal/app/advise.go`, reusing the same execution path as `RunAgentRun` (`internal/app/agentrun.go`; read it first) without copying its logic.

**Checkpoint**: quickstart step 5 can be run.

**Result (2026-11-28):** `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok, `GOOS=windows go vet` ok for `advise`, `adviseapply` and `app`; `go test ./...` exit 0; `-race` ok for `advise` and `app -run 'Advise|AgentRun'`; builds for linux, windows, freebsd and `CGO_ENABLED=0`. Quickstart step 5 run with the built binary and a fake `claude` script on `PATH`: the report, byte-identical to a run without `--ask`, then the header, then the fake's line, exit 0; the fake received `--print -- <AskInstruction>`; `--ask claude-code --format json` exits 2 and the fake records nothing.

Notes for review:
- `RunAgentRun`'s runner setup moved into `runCatalogAgent`, which `agent run` and `advise --ask` both call; `agent run`'s tests pass unchanged.
- A missing agent gives 002's existing text, `outcome=execution_failed … reason="agent unavailable: claude-code not found on PATH"`: 002 reports an unavailable agent as `execution_failed`, so T036's `agent_unavailable` is that line.
- The report usage line gains `[--ask <id>]`, and the `advise` route now passes the launcher and standard input.

**Phase 6 validated by the owner on 2026-11-28**, with the notes above accepted.

## Phase 7: User Story 5 — See the advice in the cockpit (Priority: P3)

**Goal**: the cockpit's Advisor area shows the same report, with plan, apply and ask actions through the hand-over (A1).

**Independent Test**: on a fixture project, the Advisor area lists the same recommendations as `advise --format json`, and each action shows its command and runs it only after confirmation.

### Tests for User Story 5

- [X] T039 [P] [US5] Tests `internal/cockpit/advisor_test.go`, written before T041 (F016-FR-027, A1):
  - the Advisor area sits after Repository and before Help in Tab order, and the Dashboard summary gains one line with the count of `missing` recommendations by priority (R-13);
  - its rows equal the recommendations of `advise.Evaluate` for the same fixture, in the same order, with every value through `Sanitize`;
  - the plan action prompts for the identifiers and the output path with both empty, shows the exact `ai-dev advise plan …` command and runs it only after confirmation;
  - the apply action prompts for the plan path and the digest, with neither filled in, even right after a plan action showed the digest (owner decision 3);
  - the ask action lets the person choose a catalog agent, shows `ai-dev advise --ask <id>`, and runs it through the terminal hand-over after confirmation;
  - loading the area starts only the remote read (recording executor, F012-FR-007).
- [X] T040 [P] [US5] Update the cockpit tests that T001 listed for the area list and Tab order, and `internal/cockpit/boundary_test.go` if it lists allowed imports, adding only what the Advisor area needs (`internal/advise`).

### Implementation for User Story 5

- [X] T041 [US5] Implement the Advisor area in `internal/cockpit/model.go`, `data.go`, `view.go` and `actions.go`: `advisorArea` in `areaID` and `areaNames`, a `LoadAdvisor` on the source, the summary line, and the three actions through the existing hand-over and confirmation.
- [X] T042 [US5] Provide `LoadAdvisor` in `internal/app/cockpit.go` from the same function as `advise --format json`.

**Checkpoint**: quickstart step 6 can be run.

**Result (2026-11-28):** `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok, `GOOS=windows go vet` ok for `cockpit`, `advise`, `adviseapply` and `app`; `go test ./...` exit 0; `-race` ok for `cockpit` and `app -run 'Cockpit|Advise'`; builds for linux, windows, freebsd and `CGO_ENABLED=0`. Quickstart step 6 is interactive and is left to the owner.

Notes for review:
- The cockpit still imports no `internal/` package: its boundary test is unchanged. Instead of importing `internal/advise` (T040 allowed it), the Source gains `LoadAdvisor`, which returns plain data, `cockpit.AdvisorView`: the sanitized lines of the `ai-dev advise` text, the missing counts by priority and the catalog identifiers for the ask action. `internal/app` builds it from `evaluateAdvice`, the function `ai-dev advise` itself now uses, so T039's "rows equal `advise.Evaluate`" is proved in `internal/app/cockpit_advisor_test.go`.
- The area shows the report as lines, like Environment, Agents and Repository; the actions are in its detail (Enter) and in the palette.
- The plan action's selection is one field of identifiers separated by spaces, each passed as its own `--select=`; the ask action refuses an identifier outside the catalog list it shows.
- Pinned cockpit expectations updated, and only these: the area order in `model_test.go` and the action list in `open_actions_test.go`.

## Phase 8: Help, completion and usage (A2, A3)

- [X] T043 [P] Tests first, in `internal/app/catalog_test.go`, `help_test.go` and `completion_test.go` (F016-FR-026):
  - the catalog has `advise`, `advise capabilities`, `advise plan` and `advise apply` with their options;
  - `--agent` and `--ask` complete the catalog identifiers; `--kind` completes the five kinds; `--format` completes `text` and `json`; `--select`, `--output`, `--plan` and `--confirm-plan` complete nothing;
  - `ai-dev help advise` and `ai-dev advise --help` print the help.
- [X] T044 Add the four catalog entries, their help and completion in `internal/app/catalog.go`, `help.go` and `completion.go`.
- [X] T045 Change the top-level usage line to `Usage: ai-dev <doctor|agents|agent|workflow|init|git|setup|tui|open|watch|advise|version|help|completion> [options]` and add `advise` after `watch` in the general help, in `internal/app/app.go` and `help.go`. Update exactly the expectations T001 listed, and no other.

**Result (2026-11-28):** `gofmt -l .` empty; `go vet ./...`, `GOOS=linux go vet ./...` and `GOOS=windows go vet ./internal/app/` ok; `go test ./...` exit 0, every package ok; `-race` ok for the `app` catalog, help, completion and advise tests; builds for linux, windows, freebsd and `CGO_ENABLED=0`; `go.mod` and `go.sum` unchanged.

Notes for review:
- Completion comes from the catalog alone, so `completion.go` needed no change: the four entries give `--agent` and `--ask` the catalog identifiers, `--kind` the five kinds (from `advise.Kinds`), `--format` text and json, and `--select`, `--output`, `--plan` and `--confirm-plan` free text that offers nothing. `ai-dev help advise …` and `ai-dev advise … --help` come from the same catalog lookup, so they print the same help and start nothing.
- `advise apply`'s help states its own exit codes, since an interrupted apply exits 2 (contracts/advise.md).
- Pinned expectations changed: exactly the eleven locations T001 listed, plus the catalog's group list in the same test as `catalog_test.go:50` (`TestCatalogCoversRoutedPaths`), which gains `advise` because `advise` now has subcommands. T001's grep did not match that line, as it names no `watch`.

## Phase 9: End-to-end and polish

- [X] T046 [P] End-to-end tests `cmd/ai-dev/advise_e2e_test.go` with the built binary and fake agents only:
  - SC-001: in a copy of this repository (`git clone` of the working tree into `t.TempDir()`), `advise --format json` gives at least five recommendations with evidence, including `review-subagent/claude-code` with line 85, `format-on-edit` for `go.mod`, and `hosting-mcp` with `github` when the copy's `origin` is set to a GitHub URL;
  - SC-008: `advise`, `advise plan --select review-subagent/claude-code`, `advise apply` with the digest create the subagent, and `git status --porcelain` shows only it, untracked;
  - SC-007: the refusal matrix (wrong digest, modified plan, stale target, symbolic link, `.git` target, unsafe and existing output), each with the tree hash unchanged;
  - SC-011: a remote with `user:secret123@` and no output containing `secret123`.
- [X] T047 [P] Update `README.md` and `README.es.md`: the commands, the matrix summary, the eight rules, plan and apply, what `--ask` sends, and the trust and permission warnings.
- [X] T048 [P] Update `CHANGELOG.md` and `CHANGELOG.es.md` under `[Unreleased]`, and `SECURITY.md`: closed-table templates, apply's boundary, and that created hooks and MCP entries run with the developer's permissions.
- [X] T049 Run every quality gate of plan.md: `gofmt -l .`, `go vet ./...`, `GOOS=linux go vet ./...`, `go test -race ./...`, `staticcheck ./...` for linux and darwin, `govulncheck ./...`, the cross-builds (darwin, linux, windows, freebsd) and `CGO_ENABLED=0 go build ./cmd/ai-dev`; check `go.mod` and `go.sum` are unchanged. Record the results here.

  **Result (2026-11-28):** `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `go test -race ./...` exit 0, every package ok, including the four end-to-end tests of T046 (`cmd/ai-dev/advise_e2e_test.go`, real git in a `git clone --no-hardlinks` of this repository, no coding agent); builds for darwin, linux, windows and freebsd, and `CGO_ENABLED=0 go build ./cmd/ai-dev`, ok; `go.mod` and `go.sum` unchanged against `dev`. **Not verified locally:** `staticcheck` and `govulncheck` are not installed here and were not installed (owner instruction); they run in CI. `GOOS=windows go vet ./...` (not a gate of the plan) fails only in test files that 016 does not touch (`syscall.Mkfifo` and `syscall.Kill` in `internal/gate`, `internal/projectconfig`, `internal/system` and `cmd/ai-dev/main_test.go`), as before.

  Notes on T046–T048: the e2e tests pass against the implementation of Phases 3–8 without a code change. T047 and T048 also update `SECURITY.es.md`, the translation of `SECURITY.md`, so both stay in step; its existing lack of the 015 `watch` scope line is left as found.
- [X] T050 Independent review before the PR (constitution VIII), as in 012–015, recording the implementing and reviewing agents.

  **Record (2026-11-28):** implementing agent Claude Opus 5.5 (Claude Code); independent reviewer Claude Fable 5.1, a separate read-only subagent run on `dev...bef51c7` plus the uncommitted Phase 9 changes, against spec.md, plan.md, research.md, data-model.md, contracts/advise.md, quickstart.md and the constitution. The reviewer ran `go vet ./...`, `go test -race` of advise, adviseapply, planoutput, cockpit, gitmanager and the e2e tests, `go test ./...` (all passing), and probed a built binary in throwaway repositories, with `--ask` only against a fake agent. No Critical findings; one High, two Medium and four Low. The owner asked for the fixes ("espera la revisión y luego corrige los hallazgos"). Findings and resolution:
  - **H1 (High)** apply trusted any plan whose digest matched, so a plan file written by hand (the reviewer replaced `go.mod` with an `add` target) could write any content. **Fixed:** before writing, apply plans the selection again over the project, one target path at a time (`advise.Reproduces`), and writes a `pre` target only if that gives exactly the same target; otherwise `stale` with `not_reproduced`, nothing written. Targets already as planned are not checked, so an interrupted apply still completes. apply now also reads the Git remotes, for this check. Tests: `TestReproduces`, `TestApplyRefusesUnreproducedTargets`, `TestAdviseApplyRefusesACraftedPlan`; the binary refuses the reviewer's crafted plan.
  - **M1 (Medium)** on case-insensitive APFS, `--output` typed in another letter case (`proj/`, `PROJ/.GIT/`) wrote inside the project or `.git`. Inherited from 008. **Fixed:** `planoutput` also compares directory identity (`os.SameFile` over the parent and its ancestors), which also fixes `init plan --output` (CHANGELOG). Test: `TestWriteRefusesAnAreaInAnotherLetterCase`; the binary refuses both paths.
  - **M2 (Medium)** a plan was not bound to its project, and applied from a subdirectory wrote there. **Fixed:** the plan records `project`, its physical directory (absolute and clean, checked by `ParsePlan`), and apply refuses any other directory, by identity, with `project_mismatch` (exit 1). Tests: `TestParsePlanRequiresTheProject`, `TestAdviseApplyRefusesAnotherDirectory`.
  - **L1 (Low)** a JSON string with a lone surrogate escape was re-encoded as U+FFFD, changing its meaning. **Fixed:** the strict decoder refuses lone surrogate escapes as `invalid_json`, so such a file is `unknown` and is never added to. Test: `TestLoneSurrogateCannotBeAddedTo`.
  - **L2 (Low, reasoned)** a concurrent process could swap a directory for a link inside the project between the checks and the write. **Mitigated and accepted:** a created file's path is checked again just before the `link`; the remaining window needs `openat` with `O_NOFOLLOW`, which `os.Root` does not expose, and such a process can already write anywhere in the project. Recorded as a residual risk in research R-09 and SECURITY.
  - **L3 (Low)** a refusal or failure with nothing written left the directories it created, and a failure before any write was called `partially_applied`. **Fixed:** with nothing written, the empty directories created are removed, and a failure is `write_failed` (exit 2). Test: `TestApplyLeavesNoDirectoriesWhenNothingIsWritten`.
  - **L4 (Low)** a refused plan output put a sentence in `reason`. **Fixed:** `planoutput.Rejection` gains a stable `Code` (008 still prints its `Detail` unchanged), and `advise plan` reports it. Test: `TestAdvisePlanRefusalReasonIsACode`.

  Each new test was seen failing with its fix disabled, then passing. After the fixes: `gofmt -l .` empty; `go vet ./...` and `GOOS=linux go vet ./...` ok; `GOOS=windows go vet` ok for advise, adviseapply, planoutput, app, cockpit and gitmanager; `go test -race ./...` exit 0; builds for darwin, linux, windows, freebsd and `CGO_ENABLED=0` ok; `go.mod` and `go.sum` unchanged. The contract, data model, research, README, CHANGELOG and SECURITY (both languages) describe the new behaviour.
- [ ] T051 The owner's manual check: quickstart steps 1 to 6.

  **Pre-run of quickstart steps 1–5 (2026-12-02):** run by Claude Opus 5.5 (Claude Code) at the owner's request, with fake agents only, on macOS (Darwin 27.2.0, arm64). Binary built from `dev` at `fdb4e5d` (`v0.0.0-20261202175755-fdb4e5d21293`, Go 1.27.4); plan and apply ran in a throwaway clone, and plan files in a directory outside both.
  - Step 1 (SC-001): 16 recommendations with evidence, among them `review-subagent/claude-code` citing `.specify/memory/constitution.md` line 85, `format-on-edit` from `go.mod` and `hosting-mcp` with hosting `github`; `speckit-skills/claude-code` `present`; targets claude-code and codex-cli from the built-in assignment; two `--format json` runs byte-identical (`cmp`); exit 0. The report also counts 20 files not inspected (`frontmatter_unparsed`): the Spec Kit skills, whose `metadata:` map the restricted reader does not parse (research R-02, T016).
  - Step 2: `--kind hook` lists only hooks (4); `--agent opencode` lists "opencode: hook (unsupported)" under "Not offered"; `advise capabilities` has 40 entries in catalog order, and each of the 38 `supported` ones has sources, a verified version and a date.
  - Step 3 (SC-011): with `origin` set to `https://user:secret123@github.com/x/y.git`, hosting `github` and 0 occurrences of `secret123` in the JSON output.
  - Step 4 (SC-007, SC-008): `advise plan` showed both files in full and the digest, `git status` clean; a wrong digest gave `digest_mismatch`, exit 1, nothing written; the right digest gave `applied`, the two files untracked and nothing staged; repeating it gave `already_applied`, exit 0; `p2.json` applied after creating `.claude/settings.json` by hand gave `stale: target_changed`, exit 1, the tree unchanged; `--output ./inside.json` gave `unsafe_output_path: prohibited_area`, exit 2, no file created.
  - Step 5 (US4): with a fake `claude` first on `PATH`, the report, then "Agent opinion (Claude Code)", then the fake's line; the fake received `--print -- <the fixed instruction>`. `--ask claude-code --format json` exited 2 and the fake was not started.
  - Step 6 (US5, 2026-12-03): driven through a pseudo-terminal (80 or 50 rows by 160 columns) by a script that sends keys and rebuilds the screen with a minimal terminal emulator, so what was checked is the rebuilt text, not the screen as a person sees it. Binary built from `dev` at `acef49b` (`v0.0.0-20261203133004-acef49b317cb`, Go 1.27.4), with Bubble Tea v2.1.2 and Lip Gloss v2.1.1, in a throwaway clone with fake `claude` and `codex` first on `PATH`. The Dashboard counted "12 missing: 4 high, 6 medium, 2 low"; the Advisor area, after Repository and before Help, showed the 14 recommendations of `advise --format text` in the same order. Enter listed "Plan extensions", "Apply an extension plan" and "Ask an agent for ideas", each available. "Plan" asked for the selection and the output file, both empty; with two identifiers and a path outside the clone it showed the exact `ai-dev advise plan --select=… --select=… --output=…` command with Back focused, ran nothing until Confirm, then ran it in the terminal: the plan, its digest and `plan_written`, then "the command exited with code 0. Press Enter to return."; the plan file was written and the clone stayed clean. "Apply", chosen right after, asked for the plan file and the digest with neither filled in.
  - In the hand-over's "Press Enter to return" wait, a SIGTERM was not honored until Enter: the residual risk already recorded under 012's review (F4), not a new finding.

  **Owner's check:** pending: steps 1 to 6 by the owner, step 6 in a real terminal, and the review of the records above, to be recorded here with the owner's name, the date and their words. Until then T051 stays open.

## Dependencies & Execution Order

- **Phase 1** → **Phase 2** (T002 before T008; T003 → T004 → T005) → **US2** (Phase 3) → **US1** (Phase 4) → **US3** (Phase 5).
- **US4** (Phase 6) needs US1's report (T026, T027).
- **US5** (Phase 7) needs US1, and US3 and US4 for its actions.
- **Phase 8** can start after T014, since the router exists; T045 is best done last among code tasks, as it touches pinned tests.
- **Phase 9** needs every story.
- Within each story, tests come first and must fail before the implementation.

## Parallel Examples

- **Phase 2:** T003 (planoutput tests) with T006–T008 (advise core), since they touch different packages.
- **US2:** T009, T010, T011 together.
- **US1:** T015, T016, T017, T018, T019, T020 and T021 together; then T022, T023 and T024 in parallel (different files), then T025 → T026 → T027.
- **US3:** T028, T029, T030, T031 and T032 together; then T033 and T034 in parallel, then T035.
- **Phase 9:** T046, T047 and T048 together.

## Implementation Strategy

1. **MVP:** Phases 1–4 (US2 and US1), read-only advice. Stop for the owner's validation of quickstart steps 1 to 3.
2. **Creation:** Phase 5 (US3), then quickstart step 4.
3. **Extras:** Phases 6 and 7 (US4, US5), then Phase 8.
4. **Release readiness:** Phase 9, then the PR to `dev`. Target release v0.4.0.
