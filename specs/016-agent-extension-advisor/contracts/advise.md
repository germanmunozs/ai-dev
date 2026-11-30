# Contract: `ai-dev advise`

**Feature**: 016 | **Date**: 2026-11-27 | **Plan**: [../plan.md](../plan.md)

## Commands

```text
ai-dev advise [--format text|json] [--kind KIND] [--agent ID] [--ask ID]
ai-dev advise capabilities [--format text|json] [--agent ID] [--kind KIND]
ai-dev advise plan --select ID [--select ID]... --output FILE [--format text|json]
ai-dev advise apply --plan FILE --confirm-plan sha256:DIGEST [--format text|json]
```

- **`--kind`:** one of `hook`, `subagent`, `skill`, `mcp-server`, `instructions`. It may be given once.
- **`--agent` and `--ask`:** catalog identifiers (013). They may be given once each.
- **`--ask`:** only with `--format text`. With `--format json` it is a usage error (exit 2) and starts nothing.
- **`--select`:** a recommendation identifier `<rule>/<agent>`, repeatable. Duplicates are a usage error.
- **`--output`:** follows 008's `init plan --output` rules (research R-08).
- **`--confirm-plan`:** `sha256:` followed by 64 lower-case hexadecimal digits; any other form is a usage error.

## Exit codes and outcomes

| Command | Outcome | Exit |
|---|---|---|
| `advise` | `report_produced`, including no recommendations | 0 |
| `advise` | `configuration_invalid` (no `--agent`) | 1 |
| `advise --ask` | agent `agent_failed`, `agent_unavailable` or `execution_failed` (002) | 1 |
| `advise capabilities` | `report_produced` | 0 |
| `advise plan` | `plan_written` | 0 |
| `advise plan` | `selection_refused`: an unknown id, one not `selectable`, `entry_exists`, `format_unsupported` or `target_conflict` | 1 |
| `advise plan` | `output_exists`, `unsafe_output_path`, `output_failed` | 2 |
| `advise apply` | `applied`, `already_applied`, `partially_applied` (completed) | 0 |
| `advise apply` | `digest_mismatch`, `plan_modified`, `plan_invalid`, `project_mismatch`, `stale`, `unsafe_target`, `platform_unsupported` | 1 |
| `advise apply` | `partially_applied` (interrupted by a write failure after a file was written); `write_failed` (a write failure before any file was written) | 2 |
| any | usage error | 2 |

## `ai-dev.advise/v1`

The JSON is canonical: fixed member order as below, compact, with one final newline. It contains no time, so two runs over unchanged files are byte-identical (SC-005).

```json
{"schema_version":"ai-dev.advise/v1",
 "outcome":"report_produced",
 "rules_version":"advise-rules/1",
 "targets":{"source":"builtin_assignment","agents":["claude-code","codex-cli"],"reasons":[]},
 "filters":{"kind":null,"agent":null},
 "signals":[{"id":"manifest.go","file":"go.mod"},
            {"id":"constitution.cross_agent_review","file":".specify/memory/constitution.md","line":85},
            {"id":"git.hosting","value":"github","remote":"origin"}],
 "recommendations":[
   {"id":"guard-authority-files/claude-code","rule":"guard-authority-files","kind":"hook","action":"create",
    "agent":"claude-code","priority":"high","status":"missing","reason":null,"selectable":true,
    "evidence":[],"rationale":"…","warnings":["runs_with_your_permissions","agent_trust_required","guard_not_guarantee"]}],
 "not_offered":[{"agent":"opencode","kind":"hook","status":"unsupported"}],
 "inventory":[{"agent":"claude-code","kind":"skill","path":".claude/skills/speckit-plan/SKILL.md","name":"speckit-plan",
               "status":"readable","reason":null,"findings":[]}]}
```

The example above is wrapped for reading; the real output is one line.

Rules:
- **`targets.reasons`:** the 011 reasons when the source is `configuration_invalid`. With that source, `recommendations` is empty and the exit is 1.
- **`not_offered`:** lists, for the target agents, each kind whose matrix status is not `supported` (spec US2, scenario 2).
- **The order of the arrays:**
  - `signals`: by `id`, then `file`;
  - `recommendations`: priority, kind, `id`;
  - `inventory`: agent in catalog order, kind, `path`;
  - `not_offered`: agent, kind.

### Text rendering

One header line with the target agents and their source, then one block per recommendation:

```text
Recommendations (targets: claude-code codex-cli, from the built-in assignment)
[high] guard-authority-files/claude-code  hook  create  missing
  why: …
  evidence: none (applies to every project)
  note: guards the agent's file-editing tools only; not shell commands
  note: takes effect after Claude Code trusts this project
```

Every value from files or the environment is passed through `report.ShellInertQuote`. With `--ask`, the agent's section follows the report under the fixed header of research R-10.

## `ai-dev.advise-capabilities/v1`

```json
{"schema_version":"ai-dev.advise-capabilities/v1",
 "matrix":[{"agent":"claude-code","kind":"hook","status":"supported","locations":[".claude/settings.json"],
            "format":"json","readable":true,"sources":["https://code.claude.com/docs/en/hooks"],
            "version_verified":"2.1.311","verified_on":"2026-11-27","trust_required":false}]}
```

There are 40 entries, ordered by agent in catalog order and then by kind. `--agent` and `--kind` filter them.

## `ai-dev.advise-plan/v1`: the plan file

```json
{"schema_version":"ai-dev.advise-plan/v1","plan_digest":"sha256:…","plan":{
  "rules_version":"advise-rules/1",
  "project":"/Users/ana/dev/app",
  "selected":["review-subagent/claude-code"],
  "targets":[{"path":".claude/agents/ai-dev-reviewer.md","ids":["review-subagent/claude-code"],"operation":"create","observed":"absent",
              "content":"---\nname: ai-dev-reviewer\n…","content_digest":"sha256:…",
              "executes":[],"env_refs":[],"warnings":[]}]}}
```

- `plan_digest` is the SHA-256 of the canonical bytes of the value of `plan` (research R-08).
- `project` is the physical directory `advise plan` ran in: absolute and clean. `advise apply` refuses to run in any other directory with `project_mismatch`, compared by directory identity (review M2).
- Before writing a target, `advise apply` plans the selection again over the project as it is now, and writes the target only if that gives exactly the same target; otherwise the result is `stale` with reason `not_reproduced`, and nothing is written. So a plan file, whoever wrote it, can only write what the rules plan for this project (review H1). To do so apply reads the Git remotes, as `advise` and `advise plan` do.
- The file is written as one canonical line plus a newline. Any other byte makes apply refuse it as `plan_modified`.
- `advise plan` prints the result: in JSON (`ai-dev.advise-apply/v1` with outcome `plan_written`, the output path and the digest), or in text. The text shows, for each target, its path, its operation, its full content, every `executes` entry with the warning "runs with your permissions whenever the agent triggers it", and every `env_refs` entry as "set this variable yourself".

## `ai-dev.advise-apply/v1`

```json
{"schema_version":"ai-dev.advise-apply/v1","outcome":"partially_applied","plan_digest":"sha256:…","output":null,
 "written":[".claude/agents/ai-dev-reviewer.md"],"already":[".agents/skills/ai-dev-commit-message/SKILL.md"],
 "directories_created":[".claude/agents"],"interrupted":false,"reason":null,"subject":null,"git":"not_a_repository"}
```

- **`outcome`:** one of the apply outcomes above, or `plan_written` for `advise plan`.
- **`output`:** the physical path of the plan written, for `plan_written`; otherwise `null`.
- **`interrupted`:** `true` only for a `partially_applied` or `write_failed` stopped by a write failure (exit 2).
- **`directories_created`:** the directories apply created. When nothing was written (`stale` or `write_failed` at write time), the empty ones are removed again and only those that remain are listed (review L3).
- **`reason` and `subject`:** for a refusal, its detail code and the identifier or path it concerns; otherwise `null`. A refused plan output gives a code: `prohibited_area`, `file_exists`, `path_bounds`, `unresolved_directory`, `not_a_file`, `invalid_path`, `working_directory`, `uninspectable`, `filesystem_unobservable`, `filesystem_refused`, `directory_unopenable`, `not_exclusive`, `write_failed`, `sync_failed` or `platform` (review L4).
- **`git`:** `repository` or `not_a_repository`. With `not_a_repository`, the text adds "these changes cannot be reviewed through Git" (spec Edge Cases).
- **No staging:** nothing is staged or committed (F016-FR-024).

## Compatibility

- Within v1, members may only be added.
- Removing or renaming a member, or changing a value's meaning, requires v2.
- Clients must ignore members they do not know.
