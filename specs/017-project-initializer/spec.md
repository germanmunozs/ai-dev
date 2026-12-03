# Feature Specification: Project Initializer

**Feature Branch**: `feature/017-project-initializer`

**Feature ID**: `017`

**Created**: 2026-11-26

**Status**: Implemented, released in v0.5.0. History: approved for planning. Derived from the owner's draft "Feature Specification: Project Initializer" (created 2026-11-26, with a session of 2026-11-26), after a review against the repository on 2026-11-30. The owner asked for this capability on 2026-11-26 ("la posibilidad de tener un inicializador de proyectos, como el de Spring … que me dé la opción primero de en qué lenguaje quiero construir mi app … después la versión, el framework, etc., y la ayuda para construir el harness de ese proyecto"), chose the scope from proposals presented with alternatives, and authorized drafting this specification on 2026-11-30 ("si, apruebo las doce, abre la rama y escribe la especificación"). The owner approved it as written, including Required Amendments A1–A3, the same day ("si, apruebo, haz el commit y ejecuta /speckit-plan"). This is a declared, unauthenticated assertion. The real-toolchain verification (SC-002, T050) and the owner's manual check (T051) are pending.

**Input**: ai-dev helps once a project exists: it diagnoses the environment, initialises Git (008), configures agents (011) and advises on agent extensions (016). It does not help create the project itself. Starting a new application means choosing a language and its version, a framework and its version, a build tool and dependencies, and then assembling by hand everything that lets humans and agents work on it reproducibly: tests, linting and formatting, CI, standard commands, agent instructions and extensions, and Spec Kit with a constitution. Spring Initializr shows how much a guided choice of stack helps, but it stops at the skeleton and knows only one ecosystem. This feature adds a guided, multi-language project initializer that creates the skeleton through each ecosystem's official generator and adds the project's harness, under the same human-authority rules as every other ai-dev mutation.

## Clarifications

### Session 2026-11-26

- **Authority record.** German Munoz, repository owner, chose the options below on 2026-11-26, from proposals presented with alternatives. This is a declared, unauthenticated assertion.
- Q: Inside the Agent Extension Advisor or a separate feature? → A: **A separate feature**, reusing the Advisor's plan and apply pattern and its agent-harness templates. (The draft called the Advisor "Feature 014"; it is Feature 016.)
- Q: How is the skeleton generated? → A: **Hybrid.** The base skeleton comes from the framework's or language's official generator, with the exact command shown before it runs; ai-dev adds the harness from its own built-in templates.
- Q: What does the harness include? → A: **All four components**: tests, linting and formatting; CI and standard commands; the agent harness of 016; and Spec Kit with a constitution. Each is chosen per project.
- **Naming note.** `ai-dev init` already belongs to Git Management (008), which never creates project content. The initializer therefore uses `ai-dev new`; the plan may refine the name.

### Session 2026-11-30

- **Authority record.** German Munoz, repository owner, accepted the twelve decisions below on 2026-11-30 ("si, apruebo las doce, abre la rama y escribe la especificación"), after the review findings were presented with a proposal for each. This is a declared, unauthenticated assertion.
- **Review findings that shaped this specification.**
  - The draft named the Agent Extension Advisor "Feature 014" and its requirements `F014-FR-…`; Feature 014 is Neovim Integration, and the Advisor is Feature 016, implemented and released in v0.4.0. The draft's dependency ("cannot be planned before 014 is approved") no longer applies.
  - Adding a command changes the top-level usage line and the general help, as Features 015 and 016 did through amendments to 009 and 010. The draft amended only 010's help and completion.
  - ai-dev's process boundary does not sanitise the environment of the programs it starts; only its Git process adapter (008) does. Agents (002) run with the developer's environment.
  - The draft's commands do not name the target directory.
  - Moving a result into place "as one step" is only possible within one filesystem.
  - Feature 016's add-only rule requires the existing file to be unchanged since planning; a generated file does not exist when the plan is made, so its merged content could not be covered by the plan digest.
  - Several ecosystems' generators are packages downloaded at run time, sometimes behind a confirmation prompt that the package manager can accept automatically.
  - Feature 016's rules are triggered by files found in an existing project; at planning time the new project has no files.
  - A verification with real toolchains needs the network and every toolchain installed, which the ordinary test suite has neither of.
  - The doctor's constitution check (001) requires a version and a ratification date, and 016's review-subagent rule is triggered by "cross-agent review" in the constitution.
- Q: Which Advisor requirements does 017 rely on? → A: **F016-FR-004, F016-FR-011 and F016-FR-019**, the Advisor's matrix restriction, its no-relaxing rule and its template rule. Its add-only rule (F016-FR-023) is not used, see below.
- Q: Which specifications are amended? → A: **010** (help, completion and the usage line) and **009** (general help and usage). 016, 008, 011 and 012 are unchanged; SC-008 covers 001–016.
- Q: What environment do generators run with? → A: **The developer's own**, as agents do in 002, plus only fixed variables from the catalog that disable prompts and telemetry. No sanitised environment is claimed.
- Q: Where is the project created? → A: **In `--project-dir PATH`** (default `.`), as in `ai-dev init` (008). The target must be absent or an empty directory, and its parent must exist.
- Q: How does the result reach the target in one step? → A: **Staging is a hidden directory next to the target**, in the target's parent: outside the target and on the same filesystem. The complete result is moved by one rename onto the absent or empty target. Only macOS and Linux are supported, as for `advise apply`; other platforms are refused with `platform_unsupported`.
- Q: What if a harness file collides with a generated file? → A: **The apply is refused** before anything reaches the target, naming the file. Nothing is merged, so the plan digest covers everything ai-dev itself writes.
- Q: May a generator be downloaded at run time, and may a prompt be accepted automatically? → A: **Only with a pinned version.** An option that accepts automatically is admitted only for the package manager's own prompt to download the pinned generator, and the plan shows it with its warning.
- Q: How is the agent harness computed before the project exists? → A: **By evaluating 016's rules on the signals the catalog choices imply**: the language's manifest, Spec Kit when chosen, the base constitution when chosen, and the CI hosting when chosen. The result is deterministic and covered by the plan digest.
- Q: How is SC-002 verified? → A: **By the owner, manually**, with real toolchains, and recorded in the feature's tasks. The ordinary test suite uses fake generators only (SC-007).
- Q: What does the base constitution contain? → A: **What the doctor's constitution check requires** (a version and a ratification date) and the phrase "cross-agent review", so the doctor passes and 016's review-subagent rule applies to the new project.
- Q: Which release? → A: **v0.5.0.**

### Session 2026-11-30 (implementation, Phase 4)

- **Authority record.** German Munoz, repository owner, chose the two options below on 2026-11-30 during Phase 4, from findings presented with alternatives. This is a declared, unauthenticated assertion.
- **Findings.**
  - Spec Kit's own source (`specify_cli/command_init.py`, 1.0.13.dev0, lines 435–482) refuses `specify init --here --non-interactive` in a directory that is not empty; the only way through is `--force`, which skips that confirmation. It keeps an existing `.specify/memory/constitution.md` (line 226).
  - The generated code does not follow the formatters' styles (Spring Initializr tabs, `gradle init` four spaces, the Vite templates' quotes and semicolons, Django's quotes).
- Q: How does Spec Kit run, given it refuses a non-empty directory without `--force`? → A: **In its own folder in staging, which holds only the base constitution, with `--force`.** Its output is then moved into the project, and any path that collides with a generated file refuses the apply (no merging), and the constitution is checked byte for byte. F017-FR-022 is amended to admit this one further automatic acceptance.
- Q: What does the lint command run? → A: **A linter only, never a format check;** the format command applies the formatter (research R-06).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Create a new project by choosing its stack step by step (Priority: P1)

A developer runs `ai-dev new` and the assistant asks for the target folder, or takes `--project-dir`. It then asks, in order, for the language (for example Java, Kotlin, Go, Python, TypeScript or JavaScript), the language version, the framework and its version (for example Spring Boot for Java, Django for Python, React with Vite for TypeScript, or none), the build tool, the project metadata and any initial dependencies. Each step offers only the options compatible with the previous choices. It then shows the plan: the exact generator command, every harness file, and the plan's digest. After the developer confirms, the project is created.

**Why this priority**: This is the capability the owner asked for. A project skeleton chosen step by step is valuable on its own, even without the harness.

**Independent Test**: With fake generator executables on `PATH` that record their arguments and write a fixed tree, drive the assistant through a pseudo-terminal choosing Java, a version, Spring Boot and Gradle. The fake receives exactly the catalog's invocation for those choices, the target folder contains exactly the generated tree, and nothing is written before the confirmation.

**Acceptance Scenarios**:

1. **Given** an absent or empty target and the assistant, **When** the developer chooses a language, **Then** the next step offers only that language's catalog versions, and the framework step offers only frameworks compatible with the chosen version.
2. **Given** a complete set of choices, **When** the assistant shows the plan, **Then** it shows the exact generator command, a warning when that command downloads or runs third-party code or uses the network, every harness file, and the plan digest, and it writes nothing until the developer confirms.
3. **Given** the developer cancels at any step, **When** the assistant exits, **Then** no file has been written.
4. **Given** a target folder that is not empty, **When** the developer runs `ai-dev new` for it, **Then** the assistant refuses and explains that the target must be absent or empty.
5. **Given** the generator of the chosen framework is not installed, **When** the plan is built, **Then** the assistant says which program is missing and where its official installation instructions are, and creates nothing; ai-dev never installs it.

---

### User Story 2 - Get a ready harness with the project (Priority: P1)

In the same assistant, the developer chooses which harness components to add: tests, linting and formatting; CI and standard commands; the agent harness for the chosen agents; and Spec Kit with a base constitution. The created project builds, its example test passes with its own test command, its lint command passes, CI is defined, agents find their instructions and extensions, and Spec Kit is ready for the first specification.

**Why this priority**: The harness is what distinguishes this initializer from generic generators, and it is what makes the project ready for agent-assisted SDD from the first minute.

**Independent Test**: In the ordinary test suite, with fake generators, check that the harness files are exactly the built-in templates for those choices. In the owner's verification run with the real toolchains of each catalog default combination, create the project with every harness component and run its own build, test and lint commands: all pass (SC-002).

**Acceptance Scenarios**:

1. **Given** tests, linting and formatting are chosen, **When** the project is created, **Then** it contains the catalog's test framework, linter and formatter for the stack, with one example test, and the standard commands to run them.
2. **Given** CI and standard commands are chosen, **When** the project is created, **Then** it contains a CI definition for the chosen hosting that runs build, test and lint with the chosen language version, and one command file that exposes the same commands.
3. **Given** the agent harness is chosen for some catalog agents, **When** the project is created, **Then** it contains, for each agent and only for the extension kinds supported in 016's capability matrix, the project instruction file and the extensions 016's rules recommend for the signals the chosen stack and components imply, built from 016's templates.
4. **Given** Spec Kit and a constitution are chosen, **When** the project is created, **Then** Spec Kit is initialised for the chosen agents and a base constitution is present, and `ai-dev doctor` passes its Spec Kit and constitution checks in the created project.
5. **Given** any harness component is not chosen, **When** the project is created, **Then** none of its files are present.

---

### User Story 3 - Create a project without the assistant (Priority: P2)

For automation or a team template, the developer runs `ai-dev new plan --project-dir PATH --lang … --version … --framework … --build … --harness … --output FILE` and later `ai-dev new apply --plan FILE --confirm-plan sha256:…`, with the same result as the assistant.

**Why this priority**: Every ai-dev mutation has a non-interactive form with a digest-confirmed plan; it also makes the assistant testable through the same path.

**Independent Test**: Plan and apply the same choices non-interactively and through the assistant: both plans have the same digest and produce the same tree with the same fake generator.

**Acceptance Scenarios**:

1. **Given** an incompatible combination (for example a framework version that requires a newer language version), **When** the developer runs `ai-dev new plan`, **Then** it is refused with the incompatibility and no plan is written.
2. **Given** a plan, **When** it is applied with a wrong digest, after the plan was modified, or after the target stopped being absent or empty, **Then** the apply is refused and nothing is written.
3. **Given** `ai-dev new options --format json`, **When** it runs, **Then** it lists every language, version, framework, framework version, build tool and harness component of the catalog with their compatibility rules.

---

### User Story 4 - Continue into Git and agent setup (Priority: P3)

After the project is created, the assistant offers the next existing steps: initialise Git with `ai-dev init` (008) and configure the project's agents with `ai-dev setup` (011). Each runs only if the developer accepts it, with its own confirmation as today.

**Why this priority**: Convenience that joins existing features; it adds no new authority.

**Independent Test**: After a created project, accept both offers in the pseudo-terminal: the 008 and 011 assistants start unchanged and still ask for their own confirmations. Decline both: nothing else happens.

**Acceptance Scenarios**:

1. **Given** a created project, **When** the developer accepts the Git offer, **Then** `ai-dev init` runs for the created project exactly as when typed, including its plan digest confirmation.
2. **Given** a created project, **When** the developer declines the offers, **Then** no repository is created and no agent configuration is written.

---

### Edge Cases

- A generator initialises its own Git repository, installs dependencies, or asks interactive questions by default: the catalog's invocation disables those behaviours where the generator allows it; a generator that cannot be run without them is not admitted.
- A generator is a package that the package manager downloads at run time and asks before downloading: the invocation pins the generator's version, and the only automatic acceptances admitted are that download prompt and Spec Kit's not-empty confirmation in its own staging folder, each shown in the plan with its warning (F017-FR-022).
- A generator's output contains a `.git` directory, a symbolic link, a path outside its output folder, a device or special file, or exceeds the size limit: the apply is refused and nothing reaches the target.
- A generator fails, is interrupted or times out: nothing reaches the target, the staging folder is removed, and the outcome reports the generator's exit status.
- A harness file collides with a file the generator created: the apply is refused before anything reaches the target, naming the file. Nothing is merged.
- The generator fetches the latest template or dependency versions from the network, so the same plan can produce different content on different days: the plan states this per generator, and the plan digest covers the commands and the harness, not the generated content.
- The target folder exists but contains only a Git repository with no commits: treated as not empty, and refused (008 owns that repository).
- The target's parent does not exist, or is on a different filesystem from where the staging folder can be made: refused before any generator runs.
- The platform is neither macOS nor Linux: `new apply` and the assistant's apply are refused with `platform_unsupported`; `new options` and `new plan` still work.
- No network: generators that need it fail and are reported as in the failure case; the catalog marks which generators need the network.
- The chosen language version is not installed locally: ai-dev warns when the plan is shown, and does not block planning. When a step of the plan needs the version (Python's `uv add`, which runs with Python downloads off), the warning says that creation needs it and how to install it, and creation fails with `generator_failed`, leaving nothing; otherwise the warning says that the project's own commands will need it, and creation goes ahead.

## Requirements *(mandatory)*

### Functional Requirements

**Stack catalog**

- **F017-FR-001**: ai-dev MUST contain a built-in, versioned stack catalog of languages, language versions, frameworks (including the option "none"), framework versions, build tools and the compatibility rules among them. Each entry MUST record its official source, the version verified and the date, as F013-FR-004 does for agents.
- **F017-FR-002**: The catalog MUST cover at least Java, Kotlin, Go, Python, TypeScript and JavaScript, with at least one framework per language where an official generator meets F017-FR-004, including Spring Boot for Java and Kotlin and React for TypeScript and JavaScript. The plan fixes the full catalog through its research.
- **F017-FR-003**: Each choice offered MUST be compatible with all previous choices under the catalog's rules; an incompatible combination given non-interactively MUST be refused with the rule it breaks.

**Generators**

- **F017-FR-004**: A generator MUST be admitted only when it is the official generator or starter of that language or framework; it has a documented non-interactive invocation; that invocation can pin the chosen versions, or the catalog records that it cannot; it can run without initialising version control, installing dependencies or asking questions, or the catalog records which of these it does unavoidably; and it runs on macOS and Linux. Every admission and exclusion MUST be recorded with evidence, as F013-FR-004 requires.
- **F017-FR-005**: Each generator invocation MUST be a fixed argument vector from the catalog, parameterised only with values from the catalog and with project metadata validated against a strict pattern (for example lowercase identifiers for group, artifact and package). No metadata value MAY be interpreted by a shell or read as an option.
- **F017-FR-006**: Generators MUST be found by executable lookup only, never installed, updated or configured by ai-dev. A missing generator MUST be reported with its official installation reference.
- **F017-FR-007**: Generators MUST run in the staging folder (F017-FR-016), with a time limit, the developer's own environment and network access, as agents do in 002, plus only fixed variables from the catalog that disable prompts and telemetry. The plan MUST state, per generator, whether it uses the network and whether it downloads and runs third-party code.
- **F017-FR-008**: Generated output MUST be treated as untrusted: before anything reaches the target, ai-dev MUST verify that it contains no `.git` directory, no symbolic link, no special file, nothing outside the staging folder, and stays within size and file-count limits.
- **F017-FR-022**: A generator that the package manager downloads at run time MUST be invoked with its version pinned in the catalog. An option that accepts a prompt automatically MUST be admitted only for the package manager's own prompt to download that pinned generator, and, for Spec Kit, for `specify init --force` in a staging folder that holds only the base constitution (Session 2026-11-30, Phase 4); the plan MUST show each with a warning; no other automatic acceptance MAY be passed to a generator.

**Harness**

- **F017-FR-009**: The developer MUST be able to choose, independently, four harness components: (a) tests, linting and formatting; (b) CI and standard commands; (c) the agent harness; (d) Spec Kit and a constitution.
- **F017-FR-010**: Component (a) MUST add the catalog's test framework, linter and formatter for the stack, configured to pass on the created project, with one example test.
- **F017-FR-011**: Component (b) MUST add a CI definition for a chosen hosting (at least GitHub Actions) that runs build, test and lint with the chosen language version, and one command file exposing the same build, test, lint and format commands.
- **F017-FR-012**: Component (c) MUST add, for each chosen catalog agent, the project instruction file and the extensions that 016's rules recommend, built from 016's templates, only for kinds `supported` in 016's capability matrix (F016-FR-004), and subject to F016-FR-011 and F016-FR-019. The rules MUST be evaluated at planning time on the signals the choices imply: the chosen language's manifest, Spec Kit when component (d) is chosen, the base constitution when component (d) is chosen, and the CI hosting when component (b) is chosen. No other signal MAY be assumed.
- **F017-FR-013**: Component (d) MUST initialise Spec Kit for the chosen agents through its own official command, admitted as a generator under F017-FR-004, and add a base constitution from a built-in template. The base constitution MUST pass the doctor's constitution check (001) and contain the phrase "cross-agent review".
- **F017-FR-014**: Harness content MUST come only from built-in templates parameterised with catalog values; it MUST NOT contain anything that relaxes an agent's approvals, permissions, trust or sandbox (F016-FR-011).
- **F017-FR-023**: A harness file MUST NOT replace or merge with a file the generators produced. A collision MUST refuse the apply before anything reaches the target, naming the file, so the plan digest covers everything ai-dev itself writes.

**Plan, apply and assistant**

- **F017-FR-015**: `ai-dev new plan … --output FILE` MUST write a deterministic plan with the target, the choices, the exact generator invocations in order, every harness file with its content, the network and third-party-code warnings, and the plan digest. The plan file MUST be written outside the target, under the location rules of `ai-dev init plan --output` (008).
- **F017-FR-016**: `ai-dev new apply --plan FILE --confirm-plan sha256:…` MUST proceed only when the digest matches and the target, given by `--project-dir PATH` (default `.`) when planning, is still absent or an empty directory whose parent exists. It MUST run the generators in a hidden staging folder in the target's parent, verify the output (F017-FR-008), add the harness (F017-FR-023), and only then move the complete result onto the target with one rename. On any failure nothing MUST reach the target, and the staging folder MUST be removed. Apply MUST be supported on macOS and Linux and refused with `platform_unsupported` elsewhere.
- **F017-FR-017**: `ai-dev new` MUST be an interactive assistant that requires a terminal, asks for the target unless `--project-dir` is given, then for the choices in the order language, language version, framework, framework version, build tool, metadata and dependencies, harness components, and agents, shows the plan as F017-FR-015 defines it, and applies it only after the developer confirms. It MUST produce the same plan digest as `new plan` for the same target and choices.
- **F017-FR-018**: `ai-dev new options` MUST list the catalog with its compatibility rules, in text and JSON.
- **F017-FR-019**: After a successful apply, the assistant MAY offer to run `ai-dev init` (008) and `ai-dev setup` (011) in the created project. Each MUST run only on the developer's acceptance and exactly as when typed, with its own confirmation. `ai-dev new` MUST NOT create a Git repository, write `.ai-dev/agents.json`, or record Workflow or Human Gate state itself.
- **F017-FR-020**: Every `new` command MUST support `--format text|json` with a published, stable JSON contract and the uniform exit codes: 0 for a produced report or a successful apply, 1 for a domain refusal or a generator failure, 2 for usage errors or when the assistant has no terminal.

**Help**

- **F017-FR-021**: Help and shell completion (010) MUST include the `new` commands and derive languages, frameworks, build tools and harness components from the catalog. The top-level usage line and the general help (009) MUST list `new`; the usage line becomes `Usage: ai-dev <doctor|agents|agent|workflow|init|git|setup|tui|open|watch|advise|new|version|help|completion> [options]`.

### Required Amendments

**Approved and applied (2026-11-30)** with this specification. Each amended specification records the decision in a Clarifications session dated 2026-11-30. Until Feature 017 is implemented, the amended features behave as before.

| # | Specification | Change |
|---|---|---|
| A1 | 010 Command Help and Shell Completion | The `new` commands and their options join the catalog, help and completion, with languages, frameworks, build tools and harness components derived from the stack catalog (F017-FR-021). |
| A2 | 010 Command Help and Shell Completion | F010-FR-010: the top-level usage line gains `new` (F017-FR-021). |
| A3 | 009 CLI Help and Version | F009-FR-003 and F009-FR-005: the general help and the top-level usage list `new` (F017-FR-021). |
| — | 016 Agent Extension Advisor | No requirement change: 017 consumes its capability matrix, rules and templates as published. |
| — | 008, 011 | No requirement change: 008's plan location rules are reused, and `init` and `setup` are only offered and run unchanged (F017-FR-019). |
| — | 012 Terminal Cockpit | No change in this feature; a cockpit action for `ai-dev new` would be a later amendment, since the cockpit works inside an existing project. |
| — | 001–007, 013–015 | No requirement change. |

### Key Entities

- **Stack Catalog**: languages, versions, frameworks, framework versions, build tools and their compatibility rules, each with source, verified version and date.
- **Generator Entry**: for one framework or language, the executable, the fixed non-interactive invocation, what it pins, the fixed environment variables it needs, and whether it uses the network, downloads code, initialises version control or installs dependencies.
- **Harness Component**: one of tests-lint-format, ci-commands, agent-harness, speckit-constitution, with its built-in templates per stack.
- **Project Plan**: the target, the choices, the generator invocations, the harness files, the warnings and the digest.
- **Staging Output**: the generator's untrusted result, in a hidden folder next to the target, before verification and the move onto the target.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A developer creates a new project with all four harness components in one assistant session, answering only the stack questions and one confirmation.
- **SC-002**: In the owner's verification run with real toolchains, recorded in the feature's tasks, 100% of the catalog's default combinations per language produce a project whose own build, test and lint commands pass immediately after creation.
- **SC-003**: For 100% of catalog generators, a test with a fake executable shows the exact catalog invocation, metadata that starts with `-` never read as an option, and no shell interpretation.
- **SC-004**: For every refusal and failure case (wrong digest, modified plan, non-empty target, generator failure, unsafe generated output, harness collision, unsupported platform), 0 files reach the target and no staging folder remains.
- **SC-005**: 0 harness templates contain an option or setting that relaxes an agent's approvals, permissions, trust or sandbox.
- **SC-006**: 0 Git repositories, agent configurations or Workflow records are created by `ai-dev new` itself.
- **SC-007**: The ordinary test suites start 0 real generators and 0 real agents, and need no network.
- **SC-008**: The regression suites of Features 001–016 pass with only the expectations the Required Amendments name updated.

## Assumptions

- Language toolchains, generators, package managers and network access are the developer's own concern, as agents are in 002; ai-dev reports what is missing and never installs it.
- The stack catalog fixes the versions it offers when it is verified, so it can lag behind new releases; updating it is ordinary maintenance through the same verification rules. Fetching version lists from the network at run time is out of scope, to keep the catalog verifiable and the plans deterministic.
- Content the generators produce is the generator's responsibility; ai-dev verifies its shape and safety (F017-FR-008), not its code.
- Generators that exist only as hosted services (for example the web form of an initializer) are used only through their official command-line program or documented non-interactive invocation, never by scraping a web page.
- The generators run with the developer's environment, which may hold credentials for package registries; ai-dev neither reads nor shows it, and the plan never contains it.
- Mobile, desktop and monorepo templates, adding a module to an existing project, and upgrading an existing project's stack are out of scope for this version.
- The notch companion app (NEO) may consume `ai-dev new options --format json`; no requirement here depends on it.
- Target release: v0.5.0.
