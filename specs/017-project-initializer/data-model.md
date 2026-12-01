# Data Model: Project Initializer

**Feature**: 017 | **Date**: 2026-11-30 | **Plan**: [plan.md](plan.md)

All entities live in memory in `internal/stack`, except the Project Plan, which is also a file outside the target. ai-dev writes nothing of its own into the created project except the harness files of the plan.

## Stack Catalog (`stack-catalog/1`)

| Field | Type | Rule |
|---|---|---|
| `version` | string | `stack-catalog/1`; changes whenever an entry changes |
| `languages[]` | Language | catalog order: java, kotlin, go, python, typescript, javascript (R-02) |
| `rules[]` | Compatibility Rule | |
| `components[]` | Harness Component id | `tests-lint-format`, `ci-commands`, `agent-harness`, `speckit-constitution` |

### Language

| Field | Type | Rule |
|---|---|---|
| `id` | identifier | |
| `versions[]` | string | ascending; `default` is one of them |
| `frameworks[]` | Framework | the first is `none` |
| `version_command` | argument vector per OS | read-only, for the `language_version_missing` notice. Java and Kotlin: `/usr/libexec/java_home -v {version}` on macOS (never `/usr/bin/java`, a stub that can open an install dialog), `java -version` on Linux; Go: `go version`; Python: `uv python find {version}`; TypeScript and JavaScript: `node --version` |
| `source`, `version_verified`, `verified_on` | string, string, date | F017-FR-001 |

### Framework

| Field | Type | Rule |
|---|---|---|
| `id` | identifier | `none`, `spring-boot`, `django`, `react` |
| `versions[]` | string | empty for `none` |
| `build_tools[]` | identifier | `gradle`, `maven`, `go`, `uv`, `npm` |
| `generator` | Generator Entry per build tool | |
| `dependencies[]` | identifier | closed list; Spring Boot only (R-03) |
| `source`, `version_verified`, `verified_on` | | |

### Generator Entry

| Field | Type | Rule |
|---|---|---|
| `program` | executable name | looked up on `PATH` only (F017-FR-006) |
| `install_reference` | URL | shown when the program is missing |
| `steps[]` | argument vector with placeholders | fixed words plus `{name}`, `{group}`, `{artifact}`, `{package}`, `{module}`, `{version}`, `{framework_version}`, `{dir}`, `{deps}` (R-03) |
| `env[]` | `NAME=value` | fixed (R-05) |
| `workdir` (per step) | `staging` \| `project` \| `speckit` | `staging` for steps that create the project directory (`spring init --extract`, create-vite, Maven's archetype); `speckit` for Spec Kit's steps; `project` otherwise |
| `project_dir` | string | the directory the steps produce in staging: `project`, or `{artifact}` for Maven |
| `network` | bool | |
| `third_party_code` | bool | downloads and runs code at run time |
| `auto_accept` | string or empty | only the package manager's download prompt (F017-FR-022) |
| `pins` | list | what the invocation pins (versions) |
| `generator_pinned` | bool | the generator itself is pinned (`create-vite@9.4.0`, `django==6.1.3` through `uvx`, Maven's plugin and archetype); `false` gives the plan warning `generator_unpinned` |
| `unavoidable` | list of `vcs_init`, `installs_dependencies`, `prompts` | empty for every admitted generator in R-03 |

### Compatibility Rule

| Field | Type | Rule |
|---|---|---|
| `id` | identifier | the identifier a refusal names (R-02) |
| `when` | a partial choice | e.g. framework `spring-boot` |
| `requires` | a constraint on another choice | e.g. language version ≥ 17 |

## Choices

| Field | Type | Validation |
|---|---|---|
| `target` | absolute physical path | parent exists; target absent or an empty directory (R-08) |
| `language`, `language_version`, `framework`, `framework_version`, `build` | catalog ids | compatible under every rule (F017-FR-003) |
| `name`, `group`, `artifact`, `package`, `module` | strings | the patterns of R-04; only those the stack uses |
| `dependencies[]` | catalog ids | sorted, unique; Spring Boot only |
| `components[]` | component ids | sorted, unique |
| `created_on` | `YYYY-MM-DD` or empty | the base constitution's ratification date; required with `speckit-constitution`, empty otherwise, so other plans do not change by the day |
| `agents[]` | catalog agent ids | catalog order, unique; when `agent-harness` or `speckit-constitution` is chosen, at least one, by default the 003 built-in assignment's agents (`claude-code`, `codex-cli`); empty otherwise |

## Project Plan (`ai-dev.new-plan/v1`)

| Field | Type | Rule |
|---|---|---|
| `schema_version` | `ai-dev.new-plan/v1` | |
| `plan_digest` | `sha256:<64 hex>` | SHA-256 of the canonical bytes of `plan` |
| `plan.catalog_version` | string | `stack-catalog/1` |
| `plan.choices` | Choices | |
| `plan.project_dir` | path segment | the directory the steps produce in staging (Generator Entry `project_dir`, filled) |
| `plan.steps[]` | Step | in run order |
| `plan.harness[]` | Harness File | sorted by `path` |
| `plan.warnings[]` | closed codes | `network`, `third_party_code`, `auto_accept`, `generator_unpinned`, `runs_with_your_permissions`; sorted |

The `language_version_missing` notice depends on the machine, so it is not in the plan: it is shown with the plan and returned in the result's `notices` (contracts/new.md).

### Step

| Field | Type | Rule |
|---|---|---|
| `program` | executable name | |
| `argv` | list of strings | the filled vector, without the program |
| `env` | list of `NAME=value` | the catalog's fixed variables |
| `network`, `third_party_code` | bool | |
| `auto_accept` | string or empty | |
| `kind` | `generate` \| `edit_manifest` \| `speckit` | order: `generate`, `edit_manifest`, `speckit` (R-06, R-08) |
| `workdir` | `staging` \| `project` \| `speckit` | where the step runs; `speckit` is Spec Kit's own staging folder |

### Harness File

| Field | Type | Rule |
|---|---|---|
| `path` | project-relative, clean, not under `.git` | `ValidTargetPath` of 016 |
| `component` | component id | |
| `content` | UTF-8 text | from built-in templates only (F017-FR-014) |
| `content_digest` | `sha256:<hex>` | |
| `before_generators` | bool | `true` only for the base constitution, written into Spec Kit's staging folder before Spec Kit runs (R-08) |

Validation at apply:
- the file is canonical, or `plan_modified`;
- `plan_digest` equals `--confirm-plan`, or `digest_mismatch`;
- re-deriving the plan from `plan.choices` with the built-in catalog gives the same `plan`, or `plan_not_reproduced`;
- the target is still absent or empty, or `target_not_empty`;
- the platform is macOS or Linux, or `platform_unsupported`.

## Staging Output

A directory `.ai-dev-new-<random>/project` in the target's parent (R-08).

```text
created ── steps run ──▶ generated ── verified ──▶ verified ── harness written ──▶ complete ── rename ──▶ target
   │                        │                         │                              │
   └──────── any failure: staging removed, target unchanged ─────────────────────────┘
```

| Check | Limit or rule | Refusal |
|---|---|---|
| entries | ≤ 20,000 | `output_too_large` |
| total size | ≤ 256 MiB | `output_too_large` |
| one file | ≤ 64 MiB | `output_too_large` |
| `.git` at any depth | none | `unsafe_output` with the path |
| symbolic link, device, socket, FIFO | none | `unsafe_output` with the path |
| harness path exists | none | `harness_collision` with the path |
| base constitution after `specify` | byte-identical | `harness_collision` with the path |

## Result (`ai-dev.new-result/v1`)

| Field | Type | Rule |
|---|---|---|
| `schema_version` | `ai-dev.new-result/v1` | |
| `outcome` | see [contracts/new.md](contracts/new.md) | |
| `plan_digest` | string or null | |
| `output` | physical path or null | the plan file, for `plan_written` |
| `target` | physical path or null | |
| `steps[]` | `{program, exit_code}` | the steps run, in order |
| `reason`, `subject` | string or null | a refusal's detail code and the path, rule or program it concerns |
| `notices[]` | closed codes | `language_version_missing`, `staging_left`; sorted |
