# Research: Project Initializer

**Feature**: 017 | **Date**: 2026-11-30 | **Plan**: [plan.md](plan.md)

Every fact below comes from official documentation, official package metadata, a project's own published source, or a tool's own `--help`/`--version` output (F013-FR-004). No generator was run to create a project, and no coding agent was run. "Verified" means verified on 2026-11-30 from the source named.

## R-01: What "official generator" admits

**Decision:** a generator is admitted when it is published by the maintainers of the language, the framework or the build tool the catalog entry uses, and meets the other criteria of F017-FR-004. Admitted:

| Generator | Maintainer | Used for |
|---|---|---|
| `spring init` (Spring Boot CLI) | Spring (Broadcom) | Java and Kotlin with Spring Boot |
| `gradle init` | Gradle | Java and Kotlin, framework none, Gradle |
| `mvn archetype:generate` with `maven-archetype-quickstart` | Apache Maven | Java, framework none, Maven |
| `go mod init`, `go mod edit` | Go | Go, framework none |
| `uv init`, `uv add`, `uvx` | Astral (uv) | Python, framework none, and the Django project's `pyproject.toml` |
| `django-admin startproject` | Django | Python with Django |
| `create-vite` | Vite | TypeScript and JavaScript, framework none or React |
| `npm pkg set` | npm | harness entries in `package.json` (R-06) |
| `specify init`, `specify integration install` | GitHub Spec Kit | harness component (d) |

**Rationale:** Python has no generator from the language itself; PyPA publishes none. The build tool's own initializer is the generator a developer of that stack uses, and it is official for that build tool. Admitting only language or framework generators would leave Python, and JVM projects without a framework, with none.

**Excluded, with evidence:**
- **FastAPI:** it has no project generator. Its `fastapi` command runs and serves an application; the "Full Stack FastAPI Template" is generated with a third-party tool (copier). The draft named FastAPI only as an example.
- **Go web frameworks:** none has a generator from the Go project.
- **`npm init -y`:** `-y` accepts the whole questionnaire automatically, which F017-FR-022 forbids; `create-vite` covers framework none for TypeScript and JavaScript.
- **Poetry and pip-tools:** a second Python build tool adds options without a requirement; uv alone covers Python.

**Alternatives considered:** language-official only (leaves Python uncovered); any widely used generator (admits third-party templates such as copier, contrary to the hybrid decision).

## R-02: The stack catalog (`stack-catalog/1`)

**Decision:** the catalog offers these combinations. The **default** of each language is in bold; it is the one SC-002 verifies first.

| Language | Versions | Framework (version) | Build tools | Generator steps |
|---|---|---|---|---|
| Java | 21, **25** | **none**; Spring Boot (4.2.0) | **Gradle**, Maven | none + Gradle: `gradle init`; none + Maven: archetype; Spring Boot: `spring init` |
| Kotlin | 21, **25** (JVM target) | **none**; Spring Boot (4.2.0) | Gradle | none: `gradle init`; Spring Boot: `spring init` |
| Go | 1.26, **1.27** | **none** | go | `go mod init`, `go mod edit -go=<version>` |
| Python | 3.14, **3.15** | **none**; Django (6.1.3) | uv | none: `uv init --app`; Django: `uv init --bare`, `uvx … django-admin startproject`, `uv add --frozen` |
| TypeScript | Node 22, **24**, 26 | **none**; React (create-vite 9.4.0 template `react-ts`) | npm | `create-vite` with `vanilla-ts` or `react-ts` |
| JavaScript | Node 22, **24**, 26 | **none**; React (template `react`) | npm | `create-vite` with `vanilla` or `react` |

Sources and versions verified:
- **Spring Boot:** `start.spring.io/metadata/client` lists boot versions 4.2.0, 4.1.3 and 4.0.10 as releases, default 4.2.0; Java versions 27, 25, 21, 17; languages java, kotlin, groovy; types `gradle-project`, `gradle-project-kotlin`, `maven-project`. The Spring Boot CLI reference (docs.spring.io, Spring CLI v4.2.0) documents `spring init`.
- **Gradle:** the Build Init Plugin user guide, Gradle 9.9.3: types `java-application`, `kotlin-application`; options `--dsl`, `--test-framework`, `--project-name`, `--package`, `--java-version`, `--no-split-project`, `--no-incubating`, `--use-defaults`; "All build types also set up Gradle Wrapper".
- **Maven:** `maven-archetype-quickstart` 1.5 (properties `javaCompilerVersion`, default 17; `junitVersion`, default 5.11.0); `maven-archetype-plugin` 3.4.1.
- **Go:** go.dev/dl lists go1.27.4 and go1.26.11 as the supported releases. Local `go version`: go1.27.4.
- **Python:** python.org: 3.15.2 and 3.14.10 in bugfix; 3.13 security-only. Local `uv --version`: 0.12.19.
- **Django:** djangoproject.com/download: 6.1.3 latest, 6.1 supported to December 2027; the 6.1 `django-admin` reference documents `startproject name [directory]`.
- **Node.js:** nodejs.org previous releases: 26 (26.13.1), 24 (24.22.3) and 22 (22.23.5) are LTS. Local `node --version`: v24.21.0.
- **Vite:** registry.npmjs.org `create-vite` latest 9.4.0, `engines.node` `^20.19.0 || >=22.12.0`; the Vite guide (v8.4.0) lists the templates `vanilla`, `vanilla-ts`, `react`, `react-ts`; the `template-react-ts/package.json` pins React ^19.3.1, TypeScript ~7.0.2, Vite ^8.4.0 and a `lint` script with oxlint.

**Compatibility rules** (F017-FR-003), each refused with its rule identifier:
- `spring-boot-java`: Spring Boot 4.2.0 needs Java ≥ 17; offered with 21 and 25.
- `kotlin-gradle-only`: Kotlin is offered with Gradle only.
- `django-python`: Django 6.1 needs Python ≥ 3.12; offered with 3.14 and 3.15.
- `vite-node`: create-vite 9.4.0 needs Node `^20.19.0 || >=22.12.0`; all offered versions satisfy it.
- `framework-build`: each framework lists its build tools; any other pair is refused.

**Lag:** start.spring.io accepts only the boot versions it currently lists. When 4.2.0 leaves that list, `spring init` fails for it, the plan reports the generator failure (F017-FR-020, exit 1), and updating the catalog is maintenance (spec Assumptions).

## R-03: Generator invocations, network and third-party code

**Decision:** each step is an argument vector with fixed words and the placeholders `{name}`, `{group}`, `{artifact}`, `{package}`, `{module}`, `{version}`, `{framework_version}` and `{dir}`, filled only from the catalog and validated metadata (R-04). Every step runs in the staging directory (R-08).

| Step | Argument vector | Network | Downloads and runs third-party code | VCS init | Installs dependencies | Prompts |
|---|---|---|---|---|---|---|
| Spring Boot | `spring init --boot-version={framework_version} --java-version={version} --language={java\|kotlin} --type={gradle-project-kotlin\|maven-project} --group-id={group} --artifact-id={artifact} --name={name} --package-name={package} --dependencies={deps} --extract {dir}` | yes (start.spring.io) | no (downloads a generated archive) | no | no | no |
| Gradle, none | `gradle init --type {java\|kotlin}-application --dsl kotlin --test-framework junit-jupiter --project-name {name} --package {package} --java-version {version} --no-split-project --no-incubating --use-defaults --console=plain` | possibly (the generated build resolves plugins later; the user guide does not say whether `init` itself downloads) | no at generation | not documented in the user guide; a `.git` in the output is refused by verification (R-08) | no | no with `--use-defaults` and every option given |
| Maven, none | `mvn -B -ntp org.apache.maven.plugins:maven-archetype-plugin:3.4.1:generate -DarchetypeGroupId=org.apache.maven.archetypes -DarchetypeArtifactId=maven-archetype-quickstart -DarchetypeVersion=1.5 -DgroupId={group} -DartifactId={artifact} -Dpackage={package} -Dversion=0.1.0-SNAPSHOT -DjavaCompilerVersion={version}` | yes (Maven Central) | yes (the plugin and the archetype, pinned) | no | no | no in batch mode (`-B`) |
| Go | `go mod init {module}`, then `go mod edit -go={version}` | no | no | no | no | no |
| Python, none | `uv init --app --name {name} --vcs none --no-workspace --author-from none --python {version}` | no (`UV_PYTHON_DOWNLOADS=never`; `uv init` needs no interpreter, but the `uv add` of component (a) needs the chosen version installed, T052) | no | no (`--vcs none`) | no | no |
| Django | `uv init --bare --name {name} --vcs none --no-workspace --author-from none --python {version}`, then `uvx --from django=={framework_version} django-admin startproject {package} .`, then `uv add --frozen django=={framework_version}` | yes (uvx fetches Django, pinned; the closing `uv add --frozen` needs the chosen version installed, T052) | yes (Django, pinned) | no | `uvx` caches Django outside the project; the project's environment is not created | no |
| create-vite | `npm exec --yes --package=create-vite@9.4.0 -- create-vite {dir} --template {template} --no-interactive --no-immediate` | yes (npm registry) | yes (create-vite, pinned) | no (its source never runs `git init`) | no (`--no-immediate`) | no (`--no-interactive`) |
| Spec Kit | in its own staging folder that holds only the base constitution: `specify init --here --force --non-interactive --integration {agent} --script sh --ignore-agent-tools`, then `specify integration install {agent} --script sh` for each further agent (Phase 4 decision; `--force` only skips the not-empty confirmation, `command_init.py:435-482`) | no (templates bundled, per `specify init --help`, 1.0.13.dev0) | no | no (Git is an optional extension, not passed) | no | no (`--non-interactive`) |

Notes:
- `create-vite` silently falls back to `vanilla-ts` for an unknown `--template`; the catalog's template names are fixed, and a test checks each against the documented list.
- `--yes` on `npm exec` accepts only npm's prompt to download the pinned `create-vite@9.4.0` (npm-exec docs: "a prompt is printed, which can be suppressed by providing either `--yes` or `--no`"; when stdin is not a TTY `--yes` is assumed anyway). It is the only automatic acceptance in the catalog (F017-FR-022), and the plan shows it with its warning.
- `gradle init` and `spring init` cannot pin the generator itself: they are the developer's installed tools. The plan records the step and the warning "uses the installed Gradle" or "uses the installed Spring Boot CLI and start.spring.io"; what they pin is the project's versions (`--java-version`, `--boot-version`).
- Spec Kit's version is the developer's installed `specify`; the plan says so. Its integration keys for the catalog agents, from `specify integration list`: `claude`, `codex`, `droid`, `gemini`, `kiro-cli`, `vibe`, `opencode`, `qwen`, all "Multi-install Safe: yes".
- **Prompt-disabling options are not automatic acceptances** (after `/speckit-analyze`, 2026-11-30). `gradle init --use-defaults` and `mvn -B` make the tool use defaults instead of asking. Every option relevant to the project is passed explicitly, so a default applies only to what the catalog does not choose. They are how F017-FR-004's "without asking questions" is met, as `--non-interactive` (`specify`) and `--no-interactive` (`create-vite`) are. F017-FR-022 forbids options that answer "yes" to a prompt: `--yes`, `-y`, `--assume-yes`, `--force`. The only such option is `npm exec --yes`, for npm's download prompt.
- Django's `startproject` formats generated files with `black` when it is on `PATH` (Django 6.1 docs); this changes only generated content, which the digest does not cover (spec Edge Cases).

**Initial dependencies:** only Spring Boot takes them, through `--dependencies`, from a closed list of start.spring.io identifiers in the catalog: `web`, `webflux`, `data-jpa`, `validation`, `actuator`, `security`, `devtools`. Other stacks offer none in this version; the developer adds them with the project's own tools afterwards.

**Alternatives considered:** calling start.spring.io with an HTTP client (re-implements the official CLI); `gonew` for Go (experimental, and downloads a template module).

## R-04: Metadata patterns (F017-FR-005)

**Decision:**

| Field | Pattern | Used by |
|---|---|---|
| `name` | `^[a-z][a-z0-9-]{0,62}$` | every stack; default: the target directory's base name when it matches |
| `group` | `^[a-z][a-z0-9]*(\.[a-z][a-z0-9]*){1,7}$` | JVM |
| `artifact` | same as `name` | JVM |
| `package` | `^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*){0,7}$` for JVM; `^[a-z][a-z0-9_]{0,62}$` for Python | JVM, Django |
| `module` | `^[a-z0-9][a-z0-9.-]*(/[a-z0-9][a-z0-9._-]*){0,7}$`, at most 200 bytes | Go |

No value can start with `-`, contain a space, a quote, `=`, `/` (except in `module`), `\`, `$` or a control character. Values are passed as their own argument or after a fixed `--option=`, never through a shell (SC-003). A JVM `package` defaults to `{group}.{artifact with - removed}`.

## R-05: The generator environment (F017-FR-007)

**Decision:** generators inherit the developer's environment, as agents do (002), plus fixed variables from the catalog:

| Stack | Variables |
|---|---|
| every step | `NO_COLOR=1` |
| uv | `UV_PYTHON_DOWNLOADS=never`, `UV_NO_PROGRESS=1` |
| npm | `npm_config_update_notifier=false`, `npm_config_fund=false`, `npm_config_audit=false` |

None of the catalog's generators documents telemetry, so no telemetry variable is needed; Gradle gets `--console=plain` as an option instead of a variable. A fixed variable replaces an inherited one of the same name. Nothing from the environment is read into the plan or shown.

**Implementation note:** `system.Spec` gains an `Env []string` field: when set, the child's environment is the parent's with these entries added or replaced. The zero value keeps today's behaviour for every existing caller.

## R-06: Harness components without merging (F017-FR-010, FR-011, FR-023)

**Finding:** a test runner, linter or formatter for TypeScript, JavaScript and Python must be a development dependency in the generated `package.json` or `pyproject.toml`, and a JVM linter or formatter is normally a plugin in the generated build file. F017-FR-023 forbids ai-dev from writing into a generated file.

**Decision:**
- **Edits to generated manifests are generator steps.** Only each ecosystem's own editing command is used, run in staging after the generators, listed in the plan and covered by its digest:
  - npm: `npm pkg set devDependencies.vitest=<pinned> …` and `npm pkg set scripts.test="vitest run" …`;
  - uv: `uv add --dev --frozen pytest==<pinned> ruff==<pinned>`.

  The keys set are only keys the pinned template does not define (for example, the React templates already define `lint` with oxlint, so the catalog does not set it there). ai-dev writes no generated file itself.
- **JVM linting and formatting need no edit to the generated build:**
  - **Gradle:** a harness file `gradle/ai-dev-quality.init.gradle`, a Groovy init script (Groovy, so it can configure the Kotlin compile tasks without their classes on its classpath). It applies Spotless (pinned) with google-java-format or ktlint for `spotlessApply`, and defines `aiDevLint`: Checkstyle for Java, the Kotlin compiler with warnings as errors for Kotlin. It configures every project that applies the Java or Kotlin plugin (`allprojects`), not only the root, and finds Checkstyle's configuration from the root directory: `gradle init` puts the code in `:app`, under a root with no build file, while `spring init` puts it at the root (Phase 9, F3, T059). The command file runs `./gradlew --init-script gradle/ai-dev-quality.init.gradle aiDevLint` and `… spotlessApply`; asked for by name from the root, Gradle runs the task in every project that has it.
  - **Maven:** fully qualified, pinned plugin goals: `com.spotify.fmt:fmt-maven-plugin:<version>:check` (google-java-format, no configuration) and `org.apache.maven.plugins:maven-checkstyle-plugin:<version>:check -Dcheckstyle.config.location=config/checkstyle/checkstyle.xml`, with the configuration file from the harness.
- **Go** needs no dependency: `gofmt -l .`, `go vet ./...` and `go test ./...`. Framework none produces only `go.mod`, so component (a) adds `internal/example/example.go` and `internal/example/example_test.go`: the one example test and the code it tests.
- **Formatter and linter per stack:**

| Stack | Test | Lint | Format | Files added by the harness |
|---|---|---|---|---|
| Go | `go test ./...` | `go vet ./...` | `gofmt` | `internal/example/example.go`, `example_test.go` |
| Java / Gradle | JUnit (generated) | Checkstyle (`aiDevLint`) | google-java-format via Spotless | `gradle/ai-dev-quality.init.gradle`, `config/checkstyle/checkstyle.xml` |
| Java / Maven | JUnit (generated) | Checkstyle | fmt-maven-plugin | `.gitignore` (no framework), `config/checkstyle/checkstyle.xml` |
| Kotlin / Gradle | JUnit (generated) | compiler warnings as errors (`aiDevLint`) | ktlint via Spotless | `gradle/ai-dev-quality.init.gradle` |
| Python | pytest | ruff check | ruff format | `.gitignore`, `ruff.toml`, `tests/test_example.py` |
| TypeScript, JavaScript | Vitest | oxlint (template's, or added) | Prettier | `.prettierrc.json`, `src/example.test.{ts,js}` |

  Python's `.gitignore` (Phase 9, T055) belongs to component (a): the generator runs with `--vcs none` and writes none, and the harness gives the one `uv init --vcs git` writes (uv 0.12.19), plus `db.sqlite3` for Django. It holds no `.pytest_cache/` or `.ruff_cache/`, which pytest and ruff already ignore with a `.gitignore` of their own; the other stacks get none (create-vite writes its own, Go produces no artifacts), except Java with Maven and no framework.

  Java with Maven and no framework gets a `.gitignore` of `target/`, Maven's build output (Phase 9, T057), also in component (a): the quickstart archetype writes none (Maven 3.10.2, 2026-12-04), so `target/` was left untracked after `make build`. `gradle init` writes its own (`.gradle`, `build`, `.kotlin`), and so does `spring init` (Spring Boot CLI 4.2.0) with Gradle and with Maven, so those stacks get none: the harness's would be a `harness_collision`.

  The tool versions (Vitest, Prettier, oxlint, pytest, ruff, Spotless, google-java-format, ktlint, fmt-maven-plugin, Checkstyle and the CI setup actions) are not fixed here. Each is verified from its official source when the tasks build the catalog, and recorded there with the date, like every catalog entry.

**Pinned harness tool versions (T025, verified 2026-11-30, read-only metadata, nothing installed or run):**

| Tool | Version | Source | Compatibility checked |
|---|---|---|---|
| Vitest | 5.1.2 | registry.npmjs.org/vitest/latest | `engines.node` `^22.12.0 \|\| ^24.0.0 \|\| >=26.0.0`: Node 22, 24, 26 |
| Prettier | 3.10.1 | registry.npmjs.org/prettier/latest | `engines.node` `>=14` |
| oxlint | 1.96.0 | registry.npmjs.org/oxlint/latest | `engines.node` `^20.19.0 \|\| >=22.12.0` |
| pytest | 9.2.0 | pypi.org/pypi/pytest/json | `requires_python` `>=3.10`: Python 3.14, 3.15 |
| ruff | 0.17.6 | pypi.org/pypi/ruff/json | `requires_python` `>=3.7` |
| Spotless Gradle plugin | 8.12.0 | plugins.gradle.org and Maven Central `com.diffplug.spotless` metadata | not verified against Gradle 9.9.3 |
| google-java-format | 2.0.0 | Maven Central `com.google.googlejavaformat:google-java-format` metadata | its minimum JDK not verified |
| ktlint | 1.8.0 | Maven Central `com.pinterest.ktlint:ktlint-cli` metadata | |
| fmt-maven-plugin | 2.29 | Maven Central `com.spotify.fmt:fmt-maven-plugin` metadata | |
| maven-checkstyle-plugin | 3.6.0 | Maven Central metadata | |
| Checkstyle | 14.5.0 | Maven Central `com.puppycrawl.tools:checkstyle` metadata | |
| actions/checkout | v7.0.1, `3d3c42e5aac5ba805825da76410c181273ba90b1` | GitHub latest release, `git ls-remote` | |
| actions/setup-java | v6.3.0, `d1374f8ac74474200d16ef8ecee22c7ae7a51880` | same | |
| actions/setup-go | v7.1.0, `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` | same | |
| astral-sh/setup-uv | v10.4.0, `1db35dd8eee11c5894872e0b383ae6c406cf738d` | same | |
| actions/setup-node | v7.1.0, `949feb2413d6458794dcd2491c4babbbce0c15c1` | same | |

**Lint is a linter, not a format check** (owner decision, 2026-11-30, during Phase 4: "Lint sin formato"). The generated code does not follow the formatters' styles: Spring Initializr indents with tabs, `gradle init` with four spaces (google-java-format wants two), the Vite templates use single quotes and no semicolons (Prettier's defaults differ), and Django uses single quotes (ruff format uses double). So `make lint` runs only a linter: Checkstyle with rules that do not depend on layout (Java, Gradle and Maven), the Kotlin compiler's warnings as errors (from the init script), `ruff check` (Python) and oxlint (TypeScript and JavaScript). `make format` applies the formatter: Spotless with google-java-format or ktlint, fmt-maven-plugin, `ruff format` or Prettier. CI runs build, test and lint, never a format check. No build file is edited (owner decision 4 otherwise unchanged).
- **CI and command file (component (b)):** the hosting is GitHub Actions only in this version (F017-FR-011 asks for at least it); there is no hosting choice. `.github/workflows/ci.yml`, one job on `ubuntu-latest` that installs the chosen language version with the official setup action (`actions/setup-java`, `actions/setup-go`, `astral-sh/setup-uv`, `actions/setup-node`), each pinned to a full commit SHA, and runs build, test and lint; and a `Makefile` with the targets `build`, `test`, `lint` and `format`. `make` is present on macOS and Linux.

**Rationale:** the developer's own tools edit their own files, the digest covers every command, and ai-dev writes only files that did not exist. The init script and fully qualified goals are documented Gradle and Maven mechanisms.

**Alternatives considered:**
- ai-dev patching generated build files (rejected by the owner's decision 7);
- JVM stacks without a linter or formatter (contradicts F017-FR-010);
- installing tools globally (contradicts F017-FR-006 and the spec's assumptions).

## R-07: The agent harness on implied signals (F017-FR-012)

**Decision:** the plan evaluates 016's rules with `advise.Evaluate` over a synthetic read-only tree (`fstest.MapFS`) that holds exactly:
- the manifest the chosen stack's generator creates (`go.mod`, `pyproject.toml`, `package.json`, `build.gradle.kts` or `pom.xml`), empty;
- the harness files of the chosen components (so `ruff.toml` and `.prettierrc.json` produce 016's `config.ruff` and `config.prettier` signals);
- `.specify/` and the base constitution, when component (d) is chosen;
- `.github/workflows/`, when component (b) is chosen.

There are no remotes and no Git repository. The targets are the chosen agents (016's `agent_option` source). Every `missing` and selectable recommendation is selected, and `advise.BuildPlan` produces the files, which are all creates.

Consequences, accepted as 016 publishes them:
- `hosting-mcp` and `commit-message-skill` are not recommended (no remote, no repository yet).
- JVM stacks get no `format-on-edit` or `tests-skill`, because 016 has no JVM manifest signal.
- `speckit-skills` is advice only in 016; Spec Kit's own integration installs them (R-03).

## R-08: Staging, verification and the single rename (F017-FR-008, FR-016)

**Decision:**
1. **Target checks:** `--project-dir` is resolved to an absolute physical path; its parent must exist and be a directory; the target must be absent, or a directory with no entries (a `.git` entry counts). Re-checked at apply.
2. **Staging:** `os.MkdirTemp(parent, ".ai-dev-new-*")`, mode 0700, in the target's parent: outside the target and on its filesystem. The generators write into `staging/project`, which becomes the target.
3. **Order** (as changed in Phase 4): the generator steps run in plan order, then the manifest-editing steps (R-06), and the project is verified. For component (d), Spec Kit then runs in its own staging folder, `.speckit`, which holds only the base constitution: `specify init` refuses a non-empty folder without `--force` (`command_init.py:435-482`) and keeps an existing constitution (`command_init.py:224`). Its output is verified, the constitution must be byte-identical to the plan's, and the output is moved into the project; a path the project already has is `harness_collision`, nothing is merged. The project is verified again, then the other harness files are written.
4. **Verification (`os.Root` on staging):** a walk with `Lstat`; refused on a `.git` entry at any depth, a symbolic link, a device, socket or FIFO, more than 20,000 entries, more than 256 MiB in total, or a single file over 64 MiB. A generator writing outside staging cannot be prevented by a walk: generators run with the developer's permissions, as agents do; the plan says so.
5. **Harness:** each harness file is created with `O_EXCL` inside the `os.Root`; an existing path is a collision (F017-FR-023), refused with its path.
6. **Move:** `rename(staging/project, target)`. On macOS and Linux, `rename(2)` replaces an empty directory atomically and fails with `ENOTEMPTY` or `EEXIST` if it is no longer empty, which is reported as `target_not_empty`. The staging directory is then removed.
7. **Failure:** any failure removes the staging directory (`os.RemoveAll` on the staging path, never on the target) and leaves the target as it was.
8. **Time limit:** 10 minutes per step, through the context; on expiry the step is interrupted as agent runs are (002), and the apply fails with `generator_timeout`.

Other platforms: `new apply` and the assistant's apply refuse with `platform_unsupported` before any step (F017-FR-016).

## R-09: Plan file, digest and location (F017-FR-015)

**Decision:** the plan file is `ai-dev.new-plan/v1`, written as one canonical JSON line plus a newline, like `ai-dev.advise-plan/v1`:
- `plan`: `catalog_version`; `choices` (with the `target`, an absolute physical path, and the `agents`); `project_dir`; `steps[]` (each with `kind`, `program`, `argv`, `env`, `workdir`, `network`, `third_party_code`, `auto_accept`); `harness[]` (each with `path`, `component`, `content`, `content_digest`, `before_generators`); and `warnings`, as in [contracts/new.md](contracts/new.md);
- `plan_digest`: the SHA-256 of the canonical bytes of `plan`.

The file is written with `planoutput.Write` (016), whose prohibited area is the target. When the target is inside a Git work tree, the 008 Git areas are prohibited too, read with the same `git rev-parse` and `git worktree list --porcelain` as `advise plan`. No staging area is prohibited: staging does not exist when planning, and apply creates a fresh one with `os.MkdirTemp`. The assistant writes no plan file: it shows the plan and applies the same plan from memory.

Apply re-derives the plan from its choices against the built-in catalog and refuses with `plan_not_reproduced` unless every step and harness file is identical, as `advise apply` does since its review (016 H1). So a plan file can only run what the catalog would plan.

## R-10: Contracts and text format

**Decision:** three JSON documents, canonical like 016's:
- `ai-dev.new-options/v1` from `new options`;
- `ai-dev.new-plan/v1`, the plan file;
- `ai-dev.new-result/v1` from `new plan` and `new apply`, with `outcome`, `plan_digest`, `output`, `target`, `steps[]` (exit status of each step run), `reason`, `subject`.

The text format quotes every value that comes from the developer or a generator with `report.ShellInertQuote`, and shows plan content lines like 016's plan text. Details in [contracts/new.md](contracts/new.md).

## R-11: The assistant (F017-FR-017, FR-019)

**Decision:** a line-based wizard on the pattern of `ai-dev setup` (011): it reads lines from the terminal, offers numbered choices, accepts the number or the identifier, and requires a terminal on stdin and stdout (exit 2 otherwise). Steps: target (unless `--project-dir`), language, language version, framework, framework version, build tool, metadata (with defaults), dependencies (Spring Boot only), harness components, agents (default: the 003 built-in assignment, claude-code and codex-cli), then the plan text and "Type the plan digest to create the project:".

**Rationale:** the existing wizards are line-based and tested through a pseudo-terminal; Bubble Tea is used only by the cockpit (012). Typing the whole digest, as `ai-dev init` (008) asks before applying, is a deliberate confirmation bound to that plan; a different text cancels.

**Offers (F017-FR-019):** after a successful apply, "Initialise Git now with ai-dev init? [y/N]" and "Configure the project's agents with ai-dev setup? [y/N]". Each runs the same `ai-dev` binary (`os.Executable`) as a child, with the target as its working directory and the terminal handed over through the launcher, exactly as typed: `ai-dev init --project-dir <target>` and `ai-dev setup`. `ai-dev new` itself never imports `gitmanager` writers, `configstore` or `gatestore`.

## R-12: Help, completion and usage (A1–A3)

**Decision:** catalog entries `new`, `new options`, `new plan`, `new apply`. Completion offers `--lang` from the catalog's languages, `--framework` and `--build` from all frameworks and build tools, `--harness` from `tests-lint-format`, `ci-commands`, `agent-harness`, `speckit-constitution`, `--agent` from the agent catalog, `--dependency` from the closed Spring Boot list, `--format` text and json; `--project-dir`, `--output` and `--plan` complete file names; `--confirm-plan`, `--version`, `--framework-version`, `--name`, `--group`, `--artifact`, `--package` and `--module` complete nothing. The usage line gains `new` after `advise`, and the general help lists it after `advise`.

## R-13: Packages and boundaries

**Decision:**
- **`internal/stack`** (new; pure): the catalog as data, compatibility rules, metadata validation, harness templates (`embed`), and `BuildPlan(choices) (Plan, *Refusal)`, `ParsePlan`, the canonical encoding and the digest. It imports `internal/advise` (for R-07) and the standard library only; it cannot write or start processes (the `go list -deps` and source-scan structural tests of 016, via `internal/testutil/sourcecheck`).
- **`internal/stackapply`** (new; the only writer): staging, running steps through `system.Launcher`, verification, harness writes in an `os.Root`, the rename and cleanup. It imports `internal/stack`, `internal/system` and the standard library only.
- **`internal/app/new.go`** (new): options, the wizard, the plan output through `planoutput`, apply, exit codes, the offers.
- A structural test checks that `internal/stack` and `internal/stackapply` import none of `gitmanager`, `gitprocess`, `gitstore`, `configstore`, `gatestore`, `workflow` (SC-006).

## R-14: Threats and controls

| Threat | Control |
|---|---|
| Metadata injected into a generator's options or a shell | Strict patterns (R-04); argument vectors with fixed words; no shell (SC-003) |
| A generator downloads moving code | Pinned versions where downloaded (R-03, F017-FR-022); the plan names the network and third-party code |
| Generated output with links, `.git`, special files or huge trees | Verification walk before anything reaches the target (R-08) |
| A plan file not produced by `new plan` | Canonical bytes, digest, and re-derivation against the catalog (R-09) |
| A target filled between plan and apply | Re-check at apply, and `rename(2)` fails on a non-empty target (R-08) |
| Harness relaxing an agent's safety | 016's templates and deny list; the harness templates checked with the same deny list (SC-005) |
| Credentials in the environment | Inherited, never read or shown; the plan holds only catalog variables (R-05) |
| A generator acting outside staging | Not preventable without a sandbox; generators run with the developer's permissions, which the plan states (spec Assumptions) |
