# Contract: `ai-dev new`

**Feature**: 017 | **Date**: 2026-11-30 | **Plan**: [../plan.md](../plan.md)

## Commands

```text
ai-dev new [--project-dir PATH]
ai-dev new options [--format text|json]
ai-dev new plan [--project-dir PATH] --lang LANG --version V [--framework F] [--framework-version FV] --build B
                [--name N] [--group G] [--artifact A] [--package P] [--module M] [--dependency D]...
                [--harness COMPONENT]... [--agent ID]... --output FILE [--format text|json]
ai-dev new apply --plan FILE --confirm-plan sha256:DIGEST [--format text|json]
```

- **`ai-dev new`:** the assistant (F017-FR-017). It needs a terminal on stdin and stdout; otherwise exit 2. Its text is in R-11 of the research.
- **`--project-dir`:** default `.`, as in `ai-dev init` (008) (F017-FR-016). The assistant asks for it when it is not given.
- **`--framework`:** default `none`. **`--framework-version`:** required when the framework has versions.
- **`--harness`:** `tests-lint-format`, `ci-commands`, `agent-harness`, `speckit-constitution`; repeatable; none by default.
- **`--agent`:** catalog identifiers; repeatable. Default, when `agent-harness` or `speckit-constitution` is chosen: the 003 built-in assignment's agents, `claude-code` and `codex-cli`.
- **`--dependency`:** from the closed Spring Boot list; repeatable.
- **CI hosting:** `ci-commands` targets GitHub Actions only in this version (F017-FR-011 "at least GitHub Actions"); there is no hosting option.
- **Language notice:** `new plan` and the assistant run the language's read-only version command from the catalog (Java and Kotlin: `/usr/libexec/java_home -v VERSION` on macOS, which only reads and opens no dialog, unlike the `/usr/bin/java` stub, and `java -version` on Linux; Go: `go version`; Python: `uv python find VERSION`; TypeScript and JavaScript: `node --version`). When it is missing, fails or reports another major version, they show the notice `language_version_missing` (spec Edge Cases). When a plan step runs `uv add`, which needs the interpreter since every `uv` step runs with `UV_PYTHON_DOWNLOADS=never` (Python with `tests-lint-format`, and Django), the text says that `new apply` needs the version and names `uv python install VERSION`; otherwise it says that the project's own commands will need it. The code is the same in both cases. It never blocks the plan, and it is outside the plan and its digest, so the same plan applies on any machine.
- **Metadata:** each is validated against R-04; a missing one takes its default; one the stack does not use is a usage error.
- **`--output`:** under the rules of `ai-dev init plan --output` (008), through `planoutput`; never inside the target.
- **`--confirm-plan`:** `sha256:` and 64 lower-case hexadecimal digits.

## Exit codes and outcomes

| Command | Outcome | Exit |
|---|---|---|
| `new options` | `report_produced` | 0 |
| `new plan` | `plan_written` | 0 |
| `new plan` | `incompatible` (reason: the rule id), `generator_missing` (subject: the program), `target_not_empty`, `target_parent_missing` | 1 |
| `new plan` | `output_exists`, `unsafe_output_path`, `output_failed` | 2 |
| `new apply`, assistant | `created` | 0 |
| `new apply`, assistant | `digest_mismatch`, `plan_modified`, `plan_invalid`, `plan_not_reproduced`, `target_not_empty`, `target_parent_missing`, `generator_missing`, `generator_failed` (subject: the program), `generator_timeout`, `unsafe_output`, `output_too_large`, `harness_collision`, `platform_unsupported` | 1 |
| `new apply`, assistant | `internal_failure` (staging or rename failed for another reason), `cancelled` (interrupted during a step) | 2 |
| any | usage error; the assistant without a terminal; the assistant cancelled (`cancelled`, nothing written) | 2 |

For every outcome other than `created`, nothing reaches the target and no staging directory remains (SC-004).

Exit 2 also covers the plan-output refusals, `internal_failure` and `cancelled`, beyond F017-FR-020's usage and no-terminal cases. This follows `ai-dev init plan` (008) and `advise plan`/`advise apply` (016).

## `ai-dev.new-options/v1`

```json
{"schema_version":"ai-dev.new-options/v1","catalog_version":"stack-catalog/1",
 "languages":[{"id":"java","versions":["21","25"],"default_version":"25",
   "frameworks":[{"id":"none","versions":[],"build_tools":["gradle","maven"],"dependencies":[],"source":"…","version_verified":"…","verified_on":"2026-11-30"},
                 {"id":"spring-boot","versions":["4.2.0"],"build_tools":["gradle","maven"],
                  "dependencies":["actuator","data-jpa","devtools","security","validation","web","webflux"],"source":"…","version_verified":"4.2.0","verified_on":"2026-11-30"}],
   "source":"…","version_verified":"…","verified_on":"2026-11-30"}],
 "rules":[{"id":"spring-boot-java","when":{"framework":"spring-boot"},"requires":{"language_version_min":"17"}}],
 "components":["tests-lint-format","ci-commands","agent-harness","speckit-constitution"],
 "generators":[{"language":"java","framework":"spring-boot","build":"gradle","component":"","program":"spring","network":true,"third_party_code":false,
   "auto_accept":"","install_reference":"…"},
  {"language":"","framework":"","build":"","component":"speckit-constitution","program":"specify","network":false,"third_party_code":false,
   "auto_accept":"specify init --force: …","install_reference":"https://github.com/github/spec-kit"}],
 "tools":[{"name":"vitest","version":"5.1.2","source":"https://registry.npmjs.org/vitest/latest","version_verified":"5.1.2","verified_on":"2026-11-30"}]}
```

Canonical: fixed member order as above, compact, one final newline. It contains no time. A generator entry names its language, framework and build tool, or, for Spec Kit, its component; `program` is its first step's, and `network`, `third_party_code` and `auto_accept` summarise its steps. `tools` are the pinned harness tools and CI actions (for an action, `version` is the commit and `version_verified` the release tag).

## `ai-dev.new-plan/v1`: the plan file

```json
{"schema_version":"ai-dev.new-plan/v1","plan_digest":"sha256:…","plan":{
  "catalog_version":"stack-catalog/1",
  "choices":{"target":"/Users/ana/dev/shop","language":"typescript","language_version":"24","framework":"react",
             "framework_version":"9.4.0","build":"npm","name":"shop","group":"","artifact":"","package":"","module":"",
             "dependencies":[],"components":["agent-harness","tests-lint-format"],"agents":["claude-code","codex-cli"],"created_on":""},
  "project_dir":"project",
  "steps":[{"kind":"generate","program":"npm",
            "argv":["exec","--yes","--package=create-vite@9.4.0","--","create-vite","project","--template","react-ts","--no-interactive","--no-immediate"],
            "env":["NO_COLOR=1","npm_config_audit=false","npm_config_fund=false","npm_config_update_notifier=false"],
            "workdir":"staging","network":true,"third_party_code":true,"auto_accept":"npm exec --yes: download create-vite@9.4.0"}],
  "harness":[{"path":".prettierrc.json","component":"tests-lint-format","content":"…","content_digest":"sha256:…","before_generators":false}],
  "warnings":["auto_accept","network","runs_with_your_permissions","third_party_code"]}}
```

- One canonical line plus a newline; any other byte is `plan_modified`.
- **`project_dir`:** the directory the steps produce in staging, moved onto the target: `project`, the artifact for Maven's archetype, or the project name for create-vite, which names the package after it. **`workdir`:** where a step runs: `staging` (steps that create the project directory), `project`, or `speckit` (Spec Kit's own staging folder, which holds only the base constitution).
- `plan_digest` covers the target, the choices, every step and every harness file, not the generated content (spec Edge Cases).
- The text form shows, in order: the target; the choices; each step as a quoted command line with where it runs and its warnings ("uses the network", "downloads and runs third-party code", "accepts npm's download prompt for the pinned generator automatically", "accepts Spec Kit's not-empty confirmation automatically"); each harness file with its full content, shown literally with only control, format and line-separator characters escaped; the digest. After `created` in the working directory, the text says to run `cd .`, since the rename replaced that directory.

## `ai-dev.new-result/v1`

```json
{"schema_version":"ai-dev.new-result/v1","outcome":"created","plan_digest":"sha256:…","output":null,
 "target":"/Users/ana/dev/shop","steps":[{"program":"npm","exit_code":0},{"program":"npm","exit_code":0}],
 "reason":null,"subject":null,"notices":[]}
```

- **`notices`:** sorted; `language_version_missing` (from `new plan`) and `staging_left` (from `new apply`, when the staging folder could not be removed even after making its directories writable); never part of the plan.
- **Detail codes worth naming:** `target_parent_missing` with `target_moved` when the plan's target no longer resolves to the same physical path; `unsafe_output` with `project_dir` when a generator made the project directory something other than a directory.
- **Interruption:** SIGINT, SIGTERM and SIGHUP cancel `new apply` and the assistant: the running step's whole process group is interrupted, and the outcome is `cancelled`. Each generator step runs in its own process group, and whatever it leaves running is killed when it ends.
- **`steps`:** the steps that ran, with their exit codes; empty for refusals before any step.
- **`reason` and `subject`:** for a refusal or failure, its detail code and the rule, path or program it concerns; otherwise `null`. `generator_missing` has `reason` `not_found` and the program as `subject`; the text form also names the installation reference. Generator output is passed through to the terminal in text format and never parsed; in JSON format it goes to standard error.

## What `ai-dev new` never does

- Create a Git repository, write `.ai-dev/agents.json`, or read or write Workflow or Human Gate state (F017-FR-019, SC-006).
- Install, update or configure a generator or toolchain (F017-FR-006).
- Pass metadata through a shell or where it can be read as an option (F017-FR-005).
- Write into the target before the final rename, or merge a harness file with a generated one (F017-FR-016, FR-023).
