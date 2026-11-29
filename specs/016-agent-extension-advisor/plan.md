# Implementation Plan: Agent Extension Advisor

**Branch**: `feature/016-agent-extension-advisor` | **Date**: 2026-11-27 | **Spec**: [spec.md](spec.md)

## Summary

- **`ai-dev advise`** reports, deterministically, which hooks, subagents, skills, MCP servers and instruction files would help the project, for each target agent, with evidence ([contracts/advise.md](contracts/advise.md)).
- **The capability matrix** covers the 8 catalog agents and 5 kinds. It was verified on 2026-11-27 from vendor documentation, help output and, for OpenCode, its 1.19.6 source; no agent was run with an instruction (research R-01).
  - 38 entries are `supported`.
  - OpenCode's `hook` is `unsupported`, because it has code plugins only.
  - Mistral Vibe's `mcp-server` is `unverified`.
- **The rule set** has eight rules, with fixed templates parameterised only from closed tables (R-03).
- **`advise plan` and `advise apply`** create the chosen extensions:
  - the plan is a canonical file outside the project, under 008's location rules (R-08);
  - apply writes each file atomically, never modifies an existing entry, and classifies `already_applied`, `partially_applied` and `stale` (R-09).
- **`--ask`** runs one catalog agent through 002 with a fixed instruction, in text only (R-10).
- **The packages:**
  - `internal/advise` reads only, and cannot write or start processes, which a structural test enforces;
  - `internal/adviseapply` is the only writer;
  - the 008 plan-output check is extracted, unchanged, into `internal/planoutput` (R-12).

## Technical Context

- **Language and dependencies:** Go 1.27.4, standard library only:
  - `encoding/json`, `crypto/sha256` and `embed`;
  - `os.Root` for every project read and write.

  `go.mod` is unchanged. TOML, YAML and JSONC are not parsed (R-02).
- **Storage:** none of ai-dev's own. Apply writes only the plan's targets; the plan writes only its `--output` file.
- **Testing:**
  - **`internal/advise`**, over fixture trees in `fstest.MapFS` and `t.TempDir()`:
    - the matrix's completeness (SC-002);
    - no recommendation for a kind that is not `supported` (SC-003);
    - every template free of relaxing options, by a deny list of the strings in R-03 and R-05 (SC-004);
    - determinism over every fixture, by running each twice and comparing bytes (SC-005);
    - each rule's signals and presence;
    - inventory statuses (symbolic link, oversized, malformed, duplicate member, TOML, unparsed frontmatter);
    - each unsafe-finding check;
    - the cross-agent-review match, including line numbers;
    - remote URL parsing, with the credential vectors (SC-011);
    - hostile file names and contents, which never change template bytes (R-14);
    - plan encoding and digest.
  - **`internal/adviseapply`**, on the real file system:
    - apply, re-apply, partial and stale;
    - each refusal of F016-FR-021, with the project tree compared byte for byte before and after (SC-007);
    - a target replaced by a link between validation and write;
    - an injected write failure, giving an interrupted `partially_applied` followed by completion.
  - **`internal/planoutput`:** 008's existing `WritePlanOutput` tests, moved with the code, plus the `gitmanager` regression suite unchanged.
  - **`internal/app`:**
    - options, usage and exit codes, including `--ask` with `--format json`;
    - target resolution for valid, missing and invalid 011 configuration, and `--agent`;
    - a recording executor: `advise` runs only `git config --get-regexp ^remote\..*\.url$`; `plan` and `apply` also run only `git rev-parse` and `git worktree list --porcelain` (SC-006);
    - `--ask` with a fake agent that records its arguments (SC-009);
    - the matrix's agent list compared with the catalog.
  - **`internal/cockpit`:** the Advisor area against `advise --format json` on fixtures, and the three actions' commands, confirmation and unfilled values (A1).
  - **Structural:**
    - `go list -deps` checks for `internal/advise` and `internal/adviseapply` (R-12);
    - the write-call AST scan, moved from `internal/watch` into `internal/testutil/sourcecheck`.
  - **End-to-end** (the built binary, fake agents only):
    - SC-001 in a copy of this repository;
    - SC-008: `advise`, `plan`, `apply` creating a subagent;
    - the refusal matrix of SC-007.
- **Target platforms:** macOS and Linux, as for durable writes elsewhere. On other systems, `apply` refuses with `platform_unsupported`, exit 1; `advise`, `capabilities` and `plan` work.
- **Project type:** CLI.
- **Performance:** no target in the spec. Reads are bounded to 8 MiB in total (R-04); a test checks that the report over this repository finishes within 1 s (3 s under `-race`).
- **Constraints:**
  - Existing commands, outputs and cockpit behavior are unchanged except A1–A3.
  - The only processes are those of R-07 and R-08, plus `--ask`'s agent.
  - No real coding agent runs in tests.

## Constitution Check

| Principle | Status |
|---|---|
| I. Specification First | PASS: spec approved by the owner on 2026-11-27, with Amendments A1–A3 applied (`e21ab9a`) |
| II. Architecture Before Framework | PASS: no framework. The pure reader, the single writer and the shared plan-output check follow from F016-FR-015, FR-021 and FR-028 (R-12) |
| III. Simplicity and YAGNI | PASS: JSON only, no TOML or YAML parser (R-02); eight rules with closed tables; GitLab and Bitbucket advisory; no journal, authorization or audit store (Clarification 2026-11-27). The one extraction (`planoutput`) removes a would-be copy of a security rule |
| IV. Testable by Design | PASS: pure functions over `fs.FS` fixtures; real-file-system apply tests with injected failures; a recording executor; end-to-end with fake agents |
| V. Security by Design | PASS: threats and controls in R-14. Closed-table templates; no project text in commands; canonical plan with digest; per-component link checks; credential-free hosting; inert text; a deny list over templates. No new dependency |
| VI. Observability by Design | PASS: every status and refusal has a closed reason; findings name file and member; the plan shows exactly what will run |
| VII. Reproducibility | PASS: everything runs with `go test`; the matrix records sources, versions and dates for re-verification |
| VIII. AI-Assisted Engineering | PASS: independent review before the PR, as in 012–015. The `review-subagent` rule supports this principle in other projects without asserting a review |
| IX. Human Authority | PASS: advice only informs; creation needs the digest, typed by the person, also in the cockpit; created files are left unstaged; the guard hook says it is not a guarantee; `--ask` output is opinion, never a plan entry |

Post-design re-check: PASS. Changes to existing code:
- `gitmanager.WritePlanOutput` delegates to `planoutput`, with the same behavior and the same tests;
- the write-call checker moves into `testutil`;
- the catalog, help, usage and completion gain `advise` (A2, A3);
- the cockpit gains the Advisor area (A1).

## Design

- **`internal/planoutput`** (new; extracted): `Write(req Request, data []byte) (string, *Rejection)`, where `Request` holds the path, the working directory, the prohibited areas and `CheckParent func(parent string) error`, with the reasons `output_exists`, `unsafe_output_path` and `output_failed`. `CheckParent` carries 008's production-filesystem check, which lives in `gitmanager`, so `planoutput` does not import it. `gitmanager.WritePlanOutput` computes its areas and its filesystem check as before and calls it; `app` passes the same check for `advise plan` (owner adjustment, 2026-11-27).
- **`internal/advise`** (new; reads only):
  - `matrix.go`: the 40 entries of R-01 as data.
  - `signals.go`: the fixed-path checks of R-04, the constitution match of R-06, and `Remote` parsing to a hosting (R-07).
  - `inventory.go`: the matrix-location reads, the strict JSON with member rules, the restricted frontmatter reader (R-02) and the unsafe checks (R-05).
  - `rules.go`: the eight rules, and the formatter and test tables (R-03).
  - `templates/`: embedded files, one per rule and agent form.
  - `report.go`: `Evaluate(root fs.FS, targets Targets, remotes []Remote, filters Filters) Report` (the matrix carries the catalog order, which `app`'s test checks against the catalog), with the canonical JSON and the text renderer, which takes the quote function.
  - `plan.go`: `BuildPlan(report, selected, root) (Plan, error)`, including the JSON additions of R-09, the canonical encoding, the digest and `ParsePlan(bytes)`.
  - `ask.go`: the constant `AskInstruction` and the header.
- **`internal/adviseapply`** (new; the only writer): `Apply(root *os.Root, plan advise.Plan) Result`, with validation, classification and atomic writes (R-09), and injectable file operations for the failure tests.
- **`internal/app/advise.go`** (new): `RunAdvise(ctx, args, deps)`.
  - It parses the options and resolves the targets (`projectconfig.Load`, the 003 assignment, `--agent`).
  - It reads the remotes with the executor, opens `os.Root` and evaluates.
  - For `plan`, it computes the prohibited areas with `git rev-parse` and `git worktree list --porcelain` and calls `planoutput.Write`.
  - For `apply`, it calls `adviseapply.Apply`.
  - For `--ask`, it prints the report and runs the agent exactly as `agent run` does.
  - It renders the result and maps it to an exit code.
- **`internal/app/{app,catalog,help,completion}.go`:** route `advise`; add the four catalog entries, with help and completion (R-13); add `advise` to the usage line and the general help after `watch`.
- **`internal/cockpit`:** the Advisor area, in the Dashboard summary too, and three actions through the existing hand-over (R-13).
- **Documentation:**
  - README and README.es: the commands, the matrix summary, the rules, plan and apply, what `--ask` sends, and the trust and permission warnings.
  - CHANGELOG and CHANGELOG.es, under `[Unreleased]`.
  - SECURITY: templates and closed tables; apply's boundary; that created hooks and MCP entries run with the developer's permissions.

## Owner decisions on the plan (confirmed 2026-11-27)

These interpretations go beyond the spec's text. The owner confirmed all seven on 2026-11-27 ("si, confirmo las siete").

1. **The tests rule is a skill, not a `Stop` hook** (R-03). A `Stop` hook that blocks while tests fail can stop the agent from ever finishing. The skill tells the agent to run the tests and runs nothing itself.
2. **The 008 plan-output check is extracted into `internal/planoutput`** and reused (R-08). This touches 008's code without changing its behavior, which its unchanged tests prove. The alternative is a copy of a security rule.
3. **In the cockpit, the person types the digest to apply** (R-13). The cockpit shows the digest of the plan it just wrote but does not fill it in, because F012-FR-009 forbids prefilling a human decision.
4. **MCP for the Git hosting:** for GitHub, the remote endpoint with a variable reference, only for the six agents whose documentation shows variable expansion in headers. For GitLab and Bitbucket, advice only, with the official pages; not selectable (R-03).
5. **The matrix as verified:**
   - OpenCode follows its 1.19.6 source, because its website documents version 2;
   - OpenCode `hook` is `unsupported`;
   - Mistral Vibe `mcp-server` is `unverified`;
   - Kiro gets no hook rule until its edit-tool names are documented (R-01, R-03).
6. **A write failure part way through apply exits 2** (internal failure, as in every ai-dev command), with `partially_applied` and the lists. The next apply completes the rest or refuses as `stale`.
7. **Adding to an existing JSON file re-indents it** with two spaces (R-09). Existing members keep their order and meaning, and the plan shows the whole new file.

Two adjustments found while writing the tasks, accepted by the owner on 2026-11-27 ("si, acepto los dos ajustes"):

- **`planoutput.Write` takes the filesystem check as `CheckParent`,** because 008's production-filesystem classification lives in `gitmanager`.
- **`plan` and `apply` also run `git worktree list --porcelain`,** a read-only process, so linked worktrees are prohibited areas, as in 008.

## Project Structure

```text
specs/016-agent-extension-advisor/
  plan.md, research.md, data-model.md, quickstart.md, contracts/advise.md
internal/planoutput/{planoutput.go,planoutput_posix.go,planoutput_other.go,*_test.go}   NEW (extracted from gitmanager)
internal/gitmanager/planoutput*.go                            MODIFIED (delegates; tests unchanged)
internal/advise/{matrix,signals,inventory,rules,report,plan,ask}.go, templates/, *_test.go, deps_test.go   NEW
internal/adviseapply/{apply,apply_posix,apply_other}.go, *_test.go, deps_test.go         NEW
internal/testutil/sourcecheck/                                NEW (write-call checker moved from internal/watch)
internal/watch/deps_test.go                                   MODIFIED (uses sourcecheck)
internal/app/advise.go, advise_test.go                        NEW
internal/app/{app,catalog,help,completion}.go                 MODIFIED (route, catalog, usage, help)
internal/cockpit/…                                            MODIFIED (Advisor area and actions)
cmd/ai-dev/advise_e2e_test.go                                 NEW (SC-001, SC-007, SC-008)
tests pinning usage, general help, catalog, completion, cockpit areas   UPDATED (A1–A3)
README.md, README.es.md, CHANGELOG.md, CHANGELOG.es.md, SECURITY.md      UPDATED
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
| Read-only and writer boundary | the structural tests and the recording executor | pass |
| Templates | the SC-004 deny list and the hostile-input byte comparison | pass |
| Regression | suites of Features 001–015 | pass with only the A1–A3 expectations updated (SC-010) |
