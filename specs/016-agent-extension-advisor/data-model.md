# Data Model: Agent Extension Advisor

**Feature**: 016 | **Date**: 2026-11-27 | **Plan**: [plan.md](plan.md)

All entities are in memory, in `internal/advise`, except the Extension Plan, which is also a file outside the project. Nothing is stored inside the project except the targets of an applied plan.

## Extension Kind

One of `hook`, `subagent`, `skill`, `mcp-server`, `instructions` (F016-FR-001). This order is the kind order used for sorting (F016-FR-014).

## Capability Matrix Entry

| Field | Type | Rule |
|---|---|---|
| `agent` | catalog identifier | one entry per agent and kind; 8 × 5 = 40 entries (SC-002) |
| `kind` | Extension Kind | |
| `status` | `supported` \| `unsupported` \| `unverified` | |
| `locations` | list of project-relative paths or patterns | required and non-empty when `supported`; empty otherwise |
| `format` | `json` \| `markdown-frontmatter` \| `toml` \| `jsonc-or-json` \| `markdown` | required when `supported` |
| `readable` | bool | `true` only for `json` and `markdown-frontmatter` (research R-02) |
| `sources` | list of URLs or source paths | required when `supported`; for `unverified` and `unsupported`, the reason |
| `version_verified` | string | the catalog's version (013) |
| `verified_on` | date | `2026-11-27` for this version |
| `trust_required` | bool | `true` when the agent loads that project location only after its own trust step |

Validation: a test checks that every `supported` entry has a location, a format, at least one source, a version and a date, and that the matrix has exactly the catalog's agents in catalog order (SC-002).

## Project Signal

| Field | Type | Rule |
|---|---|---|
| `id` | closed set | `manifest.go`, `manifest.rust`, `manifest.node`, `manifest.python`, `config.ruff`, `config.prettier`, `ci.github`, `ci.gitlab`, `speckit`, `constitution.cross_agent_review`, `git.repository`, `git.hosting` |
| `file` | project-relative path | the file it came from; empty for `git.*` |
| `line` | int ≥ 1 | only for `constitution.cross_agent_review` |
| `value` | closed set | only for `git.hosting`: `github` \| `gitlab` \| `bitbucket` \| `other`, with the remote's name when it is a valid name (research R-07) |

No signal holds file content, a URL or any text read from the project, except the remote's name under the validation of R-07.

## Target Agents

| Field | Type | Rule |
|---|---|---|
| `agents` | list of catalog identifiers, in catalog order | from 011 when it is valid, from 003 when there is none, or the one `--agent` names |
| `source` | `project_configuration` \| `builtin_assignment` \| `agent_option` \| `configuration_invalid` | `configuration_invalid` has no agents and carries the 011 reasons; `--agent` overrides it (F016-FR-013) |

## Existing Extension

| Field | Type | Rule |
|---|---|---|
| `agent` | catalog identifier | |
| `kind` | Extension Kind | |
| `path` | project-relative path | |
| `name` | string | the entry or file name, validated as for remotes; otherwise omitted |
| `status` | `readable` \| `unreadable` \| `unknown` | `unreadable` reasons: `symlink`, `not_regular`, `outside_project`, `invalid_json`, `duplicate_member`; `unknown` reasons: `format_unsupported`, `frontmatter_unparsed`, `too_large` |
| `findings` | list of Unsafe Finding | |

### Unsafe Finding

| Field | Type | Rule |
|---|---|---|
| `check` | closed set from research R-05 | for example `claude.default_mode_relaxed`, `gemini.mcp_trust`, `kiro.auto_approve` |
| `path` | project-relative path | |
| `member` | JSON pointer or frontmatter key | never the value |

## Rule

| Field | Type | Rule |
|---|---|---|
| `id` | closed set | the eight rules of research R-03 |
| `kind` | Extension Kind | |
| `action` | `adopt` \| `create` | |
| `priority` | `high` \| `medium` \| `low` | |
| `signals` | predicate over Project Signals | |
| `rationale` | fixed text | |
| `templates` | map agent → Template | an agent absent from the map gets the recommendation as advisory, with status `unknown` and reason `no_verified_template` |
| `presence` | predicate over Existing Extensions | research R-03 |

Rule set version: `advise-rules/1`. Any change to rules or templates increments it, and it is reported in the JSON.

## Template

| Field | Type | Rule |
|---|---|---|
| `targets` | list of (path, operation) | operation `create` or `add` (a member path, or an event array, in a JSON file) |
| `content` | bytes from the embedded template, after substituting closed-table values | F016-FR-019 |
| `executes` | optional exact command or server definition | shown in the plan with the warning (F016-FR-020) |
| `env_refs` | list of variable names | for example `GITHUB_PERSONAL_ACCESS_TOKEN`; never a value |
| `third_party` | bool | adds the trust warning (F016-FR-012) |

## Recommendation

| Field | Type | Rule |
|---|---|---|
| `id` | `<rule>/<agent>` | stable (F016-FR-012) |
| `rule`, `kind`, `action`, `priority`, `rationale` | from the Rule | |
| `agent` | catalog identifier | the one target agent |
| `status` | `missing` \| `present` \| `unknown` | `unknown` carries a reason: an unreadable or unknown inventory item, or `no_verified_template` |
| `evidence` | list of Project Signals | from every rule that recommends the same extension; duplicates merged (spec Edge Cases) |
| `selectable` | bool | `true` only when `status` is `missing` and the agent has a template (F016-FR-018) |
| `warnings` | list of closed codes | `third_party_server`, `runs_with_your_permissions`, `agent_trust_required`, `guard_not_guarantee` |

Order: priority (`high`, `medium`, `low`), then kind order, then `id` (F016-FR-014). An agent for which a kind is not `supported` never appears for that kind (F016-FR-004). The report also lists those agents with the kind's matrix status (spec US2).

## Agent Suggestion

The agent's output is not stored. It is streamed by 002's execution to the terminal after the report. The 002 outcome is the only value ai-dev keeps, for the exit code.

## Extension Plan

| Field | Type | Rule |
|---|---|---|
| `schema_version` | `ai-dev.advise-plan/v1` | |
| `plan_digest` | `sha256:<64 hex>` | the SHA-256 of the canonical bytes of `plan` (research R-08) |
| `plan.rules_version` | string | `advise-rules/1` |
| `plan.project` | absolute, clean path | the physical directory the plan was made in (review M2) |
| `plan.selected` | list of Recommendation ids | sorted |
| `plan.targets[]` | list | sorted by `path` |
| `…path` | project-relative, clean, not under `.git` | |
| `…ids` | list of Recommendation ids | sorted; every selected id this target serves (research R-09, shared targets) |
| `…operation` | `create` \| `add` | |
| `…observed` | `absent` \| `sha256:<hex>` | the target as seen at planning; `absent` for `create` |
| `…content` | string (UTF-8) | the whole file after the change |
| `…content_digest` | `sha256:<hex>` | of `content` |
| `…executes` | list of strings | the commands or server definitions in this target |
| `…env_refs` | list of variable names | |
| `…warnings` | list of closed codes | |

Validation at apply:
- the file is canonical (re-encoding equals its bytes), or the result is `plan_modified`;
- the digest equals `plan_digest` and `--confirm-plan`, or the result is `digest_mismatch`;
- every path is valid (F016-FR-021), or the result is `unsafe_target`;
- `project` is the directory apply runs in, by identity, or the result is `project_mismatch`;
- every `pre` target is what planning the selection over the project now gives, byte for byte, or the result is `stale` with `not_reproduced` (review H1).

### Apply state per target

```text
pre      ── apply writes it ──▶ planned
pre      ── someone else changes it ──▶ other
planned  ── someone else changes it ──▶ other
```

| Targets | Result | Writes | Exit |
|---|---|---|---|
| all `pre` | `applied` | all | 0 |
| all `planned` | `already_applied` | none | 0 |
| `pre` and `planned` | `partially_applied` (completed) | the `pre` ones | 0 |
| any `other` | `stale` | none | 1 |
| a write fails part way | `partially_applied` (interrupted), with the lists | the ones written | 2 (internal failure, as in every ai-dev command) |
| a write fails before any file is written | `write_failed` (interrupted); empty directories it created are removed | none | 2 |
| a `pre` target the rules do not reproduce | `stale` with `not_reproduced` | none | 1 |
