# 017 · Project Initializer

**English** · [Español](017-project-initializer.es.md)

**`ai-dev new [--project-dir PATH]`** creates a new project. It asks for the stack step by step, generates the skeleton with each ecosystem's official generator, and adds a harness from built-in templates. Nothing is written until you type the plan's digest. The complete contract is in [`specs/017-project-initializer/contracts/new.md`](../../specs/017-project-initializer/contracts/new.md).

- **The stack catalog (`stack-catalog/1`, `ai-dev new options`):**

  | Language | Versions (default) | Frameworks | Build tools |
  |---|---|---|---|
  | Java | 21, 25 (25) | none; Spring Boot 4.2.0 | Gradle, Maven |
  | Kotlin | 21, 25 (25) | none; Spring Boot 4.2.0 | Gradle |
  | Go | 1.26, 1.27 (1.27) | none | go |
  | Python | 3.14, 3.15 (3.15) | none; Django 6.1.3 | uv |
  | TypeScript | Node 22, 24, 26 (24) | none (Vite's vanilla template); React (create-vite 9.4.0) | npm |
  | JavaScript | Node 22, 24, 26 (24) | none (Vite's vanilla template); React (create-vite 9.4.0) | npm |

  Each entry records its official source, the version verified and the date. Each step offers only the options compatible with the earlier ones; a combination given to `new plan` that breaks a rule is refused with the rule's name (for example `kotlin-gradle-only`). The generators are `spring init`, `gradle init`, Maven's quickstart archetype, `go mod init`, `uv init` with `django-admin startproject` through `uvx`, `create-vite` through `npm exec`, and `specify` for Spec Kit. ai-dev never installs them: a missing one is named with its installation page. FastAPI is not offered, because it has no project generator.
- **The harness, chosen per project:**
  - `tests-lint-format`: a test framework, a linter, a formatter and one example test per stack (Vitest, oxlint and Prettier; pytest and ruff; JUnit with Checkstyle, google-java-format or ktlint through a Gradle init script or pinned Maven goals; Go's own tools). Manifest entries are set with the ecosystem's own command (`npm pkg set`, `uv add --dev --frozen`), shown in the plan. No build file is edited.
  - `ci-commands`: a `Makefile` with `build`, `test`, `lint` and `format`, and a GitHub Actions workflow that runs build, test and lint with the chosen version. Its actions are pinned to full commit SHAs. `make lint` runs a linter only; `make format` applies the formatter, and CI never checks formatting, since generated code does not follow every formatter's style.
  - `agent-harness`: for each chosen agent, the files that 016's rules and templates give for the stack (instruction file, authority-files guard, format hook, tests skill, review subagent).
  - `speckit-constitution`: Spec Kit initialised for the chosen agents, and a base constitution that passes `ai-dev doctor` and asks for cross-agent review.
- **Plan and apply:** `ai-dev new plan … --output FILE` writes a canonical plan outside the target and outside its Git work tree, under 008's location rules. It holds every command line with its warnings and every harness file with its content. `ai-dev new apply --plan FILE --confirm-plan sha256:DIGEST` checks the digest, plans the choices again with the built-in catalog (`plan_not_reproduced` otherwise), and runs the generators in a hidden `.ai-dev-new-*` folder next to the target, with your environment plus fixed variables that disable colour and prompts. It then verifies their output (no `.git`, no links or special files, size limits) and adds the harness. A harness file never replaces a generated one (`harness_collision`). The result reaches the target with one rename; on any other outcome nothing reaches it and the staging folder is removed. Each generator step runs in its own process group: SIGINT, SIGTERM and SIGHUP interrupt the whole group (`cancelled`), and whatever a step leaves running is killed when it ends, so nothing writes after verification. With `--project-dir .` the rename replaces the directory your shell is in: run `cd .` afterwards. Spec Kit runs in its own staging folder that holds only the base constitution, so its `--force` only skips its not-empty confirmation; its output is then moved in without merging. The target must be absent or empty, and only macOS and Linux are supported for apply.

  | Outcome | Exit code |
  |---|---|
  | `report_produced`, `plan_written`, `created` | 0 |
  | `incompatible`, `generator_missing`, `target_not_empty`, `target_parent_missing`; `digest_mismatch`, `plan_modified`, `plan_invalid`, `plan_not_reproduced`, `generator_failed`, `generator_timeout`, `unsafe_output`, `output_too_large`, `harness_collision`, `platform_unsupported` | 1 |
  | usage error; no terminal; `output_exists`, `unsafe_output_path`, `output_failed`; `cancelled`, `internal_failure` | 2 |

- **Warnings in the plan:** each step says whether it uses the network, downloads and runs third-party code, or accepts a prompt automatically. Only two acceptances exist: npm's download prompt for the pinned `create-vite@9.4.0`, and Spec Kit's not-empty confirmation in its own folder. Generators that are your installed version (`spring`, `gradle`, `go`, `uv`, `specify`) carry `generator_unpinned`. The plan also says if the chosen language version does not seem installed; that notice is outside the plan's digest.
- **After the project exists:** the assistant offers `ai-dev init` and `ai-dev setup` in the new project. Each runs only if you answer yes, as if typed there, with its own confirmations. `ai-dev new` itself creates no Git repository, writes no agent configuration and records no Workflow state.
