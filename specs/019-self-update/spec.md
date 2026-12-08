# Feature Specification: Self-Update and New-Version Notice

**Feature Branch**: `feature/019-self-update`

**Feature ID**: `019`

**Created**: 2026-12-07

**Status**: Implemented (PRs #109–#117), released in v0.7.0. The independent review (T037) is recorded in tasks.md, and the owner's manual check (T038) passed on 2026-12-07 ("hice la comprobación manual, todo funciona bien"). History: approved for planning. The owner asked for this capability on 2026-12-07 ("agreguemos un feature nuevo para que el usuario pueda actualizar ai-dev a la ultima versión ejecutando por ejemplo ai-dev --update, tambien dejemos alguna manera de avisarle al usuario cuando este ocupando ai-dev ejecute algun comando o entre al tui de que existe una nueva version") and chose the scope the same day from proposals presented with alternatives (see Clarifications), and approved it as written, including Required Amendments A1–A3, the same day ("si, apruebo la 019, haz el commit y ejecuta /speckit-plan"). This is a declared, unauthenticated assertion.

**Input**: Today a person learns of a new ai-dev release only by visiting the repository, and updates by downloading and running `scripts/install.sh` again. Nothing tells them, while they use ai-dev, that the build they run is behind. This feature adds a command that replaces the installed ai-dev with the latest release, verified as the install script verifies it, and a short notice, on the commands a person runs in a terminal and in the cockpit, that a newer release exists. It is the first time the ai-dev binary itself contacts the network; the contact is limited to reading the project's public releases.

## Clarifications

### Session 2026-12-07

- **Authority record.** German Munoz, repository owner, chose the options below on 2026-12-07, from proposals presented with alternatives. This is a declared, unauthenticated assertion.
- Q: How is the update invoked? → A: **A command, `ai-dev update`, with `ai-dev --update` as an alias**, as `--version` is for `version`; `ai-dev update --check` only reports.
- Q: How is the downloaded build verified before it replaces the installed one? → A: **As `scripts/install.sh` does**: always the checksum from the release's `SHA256SUMS`; in addition, the signed provenance attestation when the GitHub CLI (`gh`) is installed; without `gh`, a warning that only the checksum was verified. No new dependency.
- Q: How is the person told that a new version exists? → A: **Automatically, at most once a day**: the latest release is looked up at most once every 24 hours, with a local cache, a short time limit and without holding the command up; the notice goes to standard error only when it is a terminal, never into JSON output or a pipe, and to the cockpit's bottom line. An environment variable turns it off.
- **Review notes that shaped this specification.**
  - F009-FR-001 forbids `ai-dev version` from contacting the network. `version`, `help` and `completion` therefore never look up the latest release and never show the notice; that requirement is unchanged.
  - F012-FR-017 forbids the cockpit from keeping state between runs, and its boundary forbids it from using the network or files. The cockpit therefore only displays what the CLI found; the lookup and its cache belong to the CLI.
  - `scripts/install.sh` lets an environment variable change where releases are downloaded from, for its tests. A binary that replaces itself must not offer that: anyone able to set the variable could install an arbitrary build that only matches its own checksum file. The release source is fixed in the build; tests replace it without an environment variable.
  - A build whose version is not a release (`vX.Y.Z-dev+<commit>` from `scripts/install-dev.sh`, `unknown` from a plain `go build`) cannot be compared with a release; it neither updates nor shows the notice.

### Session 2026-12-07 (after `/speckit-analyze`)

- **Authority record.** German Munoz, repository owner, asked on 2026-12-07 for the analysis findings C1, U1, A1 and the LOW findings to be applied as proposed ("si, aplícalas todas y haz el commit"). This is a declared, unauthenticated assertion.
- **U1:** a `platform_unsupported` refusal names WSL2, not the install script (FR-009).
- **A1:** FR-018 restricts the network rule to the ai-dev process itself; programs it runs keep their own network use.
- **I2:** help requests never show the notice (FR-016).
- **C1, I1, I3, G1, G2, T1, E1** change the plan, research, data model and tasks only: a rollback and recovery section in the plan, `Version` in `UpdateDependencies`, the 15 s limit of the lookup in `update`, a concurrency test, the evidence of SC-006, one name for the cache, and the lookup on usage errors.

### Session 2026-12-08 (amended by Feature 020, A6)

- Feature 020 (`specs/020-windows-native/spec.md`), approved by the owner on 2026-12-08 ("si, apruebo la spec, haz commit, push y abre el PR"), amends this feature. This is a declared, unauthenticated assertion. Until the part of Feature 020 that covers this feature ships, ai-dev behaves as before.
  - **Windows releases:** each release also carries `.zip` archives for Windows amd64 and arm64, with `ai-dev.exe`, listed in `SHA256SUMS` and attested (F020-FR-017); `scripts/install.ps1` is the Windows counterpart of `scripts/install.sh` (F020-FR-018).
  - **Replacement on Windows:** `ai-dev update` replaces the running `ai-dev.exe` so that on every failure or interruption the previous build stays installed and working, and a later start removes any file left by a completed replacement (F020-FR-019). The `platform_unsupported` refusal no longer applies to supported Windows (F020-FR-001).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Update to the latest release with one command (Priority: P1)

A developer runs `ai-dev update` (or `ai-dev --update`) and the ai-dev they run is replaced by the latest release, verified before anything changes.

**Why this priority**: It is the request itself; it removes the manual download and rerun of the install script.

**Independent Test**: Against a local stand-in for the release host that serves a newer release, run the command from an installed older build and check that the installed file now reports the newer version, that the messages say which verifications were done, and that nothing else changed.

**Acceptance Scenarios**:

1. **Given** the installed build is v0.6.0 and the latest release is v0.7.0, **When** the person runs `ai-dev update`, **Then** ai-dev downloads the v0.7.0 archive for its platform and the release's checksum list, verifies the checksum, verifies the provenance attestation if `gh` is installed, checks that the new binary reports v0.7.0, replaces the installed file atomically, says which version it installed and where, and exits 0.
2. **Given** `gh` is not installed, **When** the update succeeds, **Then** the output says that only the checksum was verified, not the signed provenance, as the install script does.
3. **Given** the installed build is already the latest release, **When** the person runs `ai-dev update`, **Then** ai-dev says it is up to date, downloads nothing, changes nothing and exits 0.
4. **Given** any verification fails or the download is cut short, **When** the update stops, **Then** the installed ai-dev is exactly as before, no partial or staged file remains, the reason is stated, and the exit code is 1.
5. **Given** the person presses Ctrl-C at any moment of the update, **Then** either the old build or the new one is installed, never a partial file, and no staged file remains.

---

### User Story 2 - Check without changing anything (Priority: P1)

A developer runs `ai-dev update --check` to learn whether a newer release exists, in text or JSON.

**Why this priority**: It lets a person, or a script, decide before replacing anything.

**Independent Test**: Against the local release stand-in, run the check with a current and an older installed build, in both formats, and check the report and the exit code, and that nothing was written except the update-check cache.

**Acceptance Scenarios**:

1. **Given** a newer release exists, **When** the person runs `ai-dev update --check`, **Then** the report names the installed and the latest version and says an update is available and how to apply it, and the exit code is 0.
2. **Given** the installed build is the latest, **Then** the report says it is up to date, with exit 0.
3. **Given** `--format json`, **Then** the report is one JSON object with its schema version, the installed version, the latest version and whether an update is available.
4. **Given** the release host cannot be reached, **Then** the report says so and the exit code is 1.

---

### User Story 3 - Learn of a new release while working (Priority: P2)

A developer running ai-dev commands in a terminal, or the cockpit, sees a one-line notice that a newer release exists, without the commands being slowed down or their output changed.

**Why this priority**: Without it, people stay on old builds unknowingly; it depends on the lookup of User Story 2.

**Independent Test**: With a cache that names a newer release, run commands in a pseudo-terminal and through pipes, in text and JSON, with and without the opt-out variable, and check where the notice appears; with an unreachable or slow release host, check that every command's output, exit code and duration are unaffected beyond the stated bound.

**Acceptance Scenarios**:

1. **Given** a newer release is known and both standard output and standard error are terminals, **When** the person runs a command such as `ai-dev doctor` in text format, **Then** after the command's own output one line on standard error names the installed and the newer version and says to run `ai-dev update`.
2. **Given** the same, **When** the output is JSON, or standard output or standard error is not a terminal, or the opt-out variable is set, or the environment is a CI run, **Then** no notice is written anywhere.
3. **Given** the last lookup was less than 24 hours ago, **When** any command runs, **Then** no network contact is made and the notice, if any, comes from the cache.
4. **Given** a lookup is due and the network is down or slow, **When** a command runs, **Then** its output and exit code are unchanged, it ends at most 1 second later than it would have, and the next lookup waits another 24 hours.
5. **Given** a newer release is known, **When** the person opens the cockpit, **Then** its bottom line shows that an update is available and the newer version, in words, usable without colour; no stderr notice is written when the cockpit exits.

### Edge Cases

- The latest release's tag is not `vX.Y.Z`, or the release has no archive for this platform or no entry in `SHA256SUMS`: the update refuses with that reason and changes nothing; the notice is not shown for a malformed version.
- The installed build is newer than the latest release (for example a release later withdrawn): it is reported as up to date; ai-dev never installs an older version.
- The running ai-dev was started through a symbolic link: the file the link resolves to is the one replaced, and the link is left as it is.
- The directory of the installed file is not writable by the person (for example a system directory): the update refuses, says why and names the install script with a prefix the person can write, and never asks for or uses elevated privileges.
- Two `ai-dev update` run at the same time: each replacement is atomic, so the installed file is always one complete verified build.
- Other ai-dev processes, such as `watch` or the cockpit, are running during the update: they keep running the build they started with; the next start uses the new one.
- The cache file is missing, unreadable, corrupt or from a future format: it is treated as absent and replaced; no notice and no error result from it.
- Release metadata contains terminal control sequences or very long values: nothing reaches the terminal unless it is a valid `vX.Y.Z` version, and responses are read up to a fixed size.
- Native Windows and other unsupported platforms: `update` refuses with `platform_unsupported`, and no lookup or notice happens, as for the other stateful operations.
- A build that is not a release (`-dev+<commit>`, `unknown`): `update` refuses and names `scripts/install.sh` and `scripts/install-dev.sh`; `update --check` reports the installed version as not comparable, with exit 1; no notice.

## Requirements *(mandatory)*

### Functional Requirements

**The update command**

- **FR-001**: `ai-dev update [--check] [--format text|json]` MUST exist, and `ai-dev --update` MUST be equivalent to `ai-dev update`. It MUST appear in the help, the per-command help with its exit codes, and the shell completions (Features 009 and 010).
- **FR-002**: The latest release MUST be the newest published, non-pre-release release of the official ai-dev repository whose tag is `vX.Y.Z`. It MUST be found without credentials. The release source MUST be fixed in the build and MUST NOT be changeable through the environment, configuration or arguments.
- **FR-003**: `ai-dev update --check` MUST report the installed version, the latest version and whether an update is available, and MUST change nothing except the update-check cache (FR-013). It exits 0 when the report was obtained, whether or not an update is available, and 1 when the latest release could not be determined or the installed build is not a release.
- **FR-004**: `ai-dev update` MUST, when a newer release exists, download that release's archive for the current platform and its `SHA256SUMS`, and MUST stop before any change if the archive's checksum is missing from the list or differs from it.
- **FR-005**: When the GitHub CLI (`gh`) is available, ai-dev MUST verify the archive's signed provenance attestation for the official repository and MUST stop before any change if it does not verify. When `gh` is not available, the output MUST say that only the checksum was verified, not the signed provenance. ai-dev MUST NOT pass, read or store any credential for this.
- **FR-006**: ai-dev MUST check that the archive holds a regular file named `ai-dev` and that this binary reports the expected version, and MUST stop before any change otherwise.
- **FR-007**: The replacement MUST be atomic: the new binary is staged next to the installed file and renamed over it, with the permissions of an executable. On every failure or interruption, the installed file MUST be unchanged, and no staged or downloaded file MUST remain.
- **FR-008**: ai-dev MUST NOT install a version older than or equal to the installed one; in that case it reports that it is up to date, downloads nothing and exits 0.
- **FR-009**: `ai-dev update` MUST refuse with exit 1, stating the reason and changing nothing, when: the installed build is not a release (FR-010); the platform is not supported (`platform_unsupported`); or the directory of the installed file is not writable by the person. It MUST NEVER ask for or use elevated privileges. A `not_a_release` or `not_writable` refusal MUST name `scripts/install.sh` as the alternative; a `platform_unsupported` refusal MUST name WSL2, as the other stateful operations do.
- **FR-010**: A build is a release only when its version is exactly `vX.Y.Z`. Development builds (`vX.Y.Z-dev+<commit>`), builds reporting `unknown` and any other form MUST be treated as not comparable.
- **FR-011**: The text output MUST state each step as the install script does (download, checksum verified, attestation verified or not, installed path and version). The JSON output MUST be one object with a schema version, the installed and latest versions, the outcome (`up_to_date`, `update_available`, `updated`, `refused` or `failed`), which verifications were done, the installed path when one was replaced, and the reason of a refusal or failure. Exit codes follow the uniform convention: 0 positive result, 1 refusal or failure, 2 usage.
- **FR-012**: The update MUST change only the installed ai-dev file and the update-check cache: no shell startup file, configuration, credential, project file or other program.

**The new-version notice**

- **FR-013**: ai-dev MUST keep, per person and outside any project, a cache holding the latest release version it saw and the time of the last lookup attempt, written atomically and readable only by the person. A missing, unreadable or invalid cache MUST be treated as absent.
- **FR-014**: A command eligible for the notice (FR-016) MUST look up the latest release only when the last attempt is 24 hours old or more. A failed attempt counts as an attempt. The lookup MUST run alongside the command; the command's output and exit code MUST NOT depend on it, and the command MUST end at most 1 second later than without it. Otherwise no network contact is made.
- **FR-015**: When the cache names a release newer than the installed build, an eligible command MUST write, after all of its own output, exactly one line to standard error naming the installed and the newer version and `ai-dev update`. Network, cache and parse failures MUST produce no output and MUST NOT change the exit code.
- **FR-016**: A command is eligible for the notice only when all hold: it is not `version`, `help`, `completion`, `update` or `tui` (FR-017), nor a help request (`--help`, `-h` or `help <command>`); its format is text; standard output and standard error are both terminals; the variable `AI_DEV_NO_UPDATE_CHECK` is unset or empty; the variable `CI` is unset or empty; the installed build is a release (FR-010); and the platform is supported. An ineligible command MUST neither look up nor write a notice.
- **FR-017**: `ai-dev tui` MUST follow the same lookup rules (FR-013, FR-014, FR-016 except the format and the command name), and when a newer release is known, the cockpit's bottom line MUST say that an update is available and name the version, in words. If the lookup finishes after the cockpit opened, the cockpit MAY show the result once it arrives; it MUST NOT poll. The cockpit itself MUST NOT contact the network or read or write files (F012-FR-017 unchanged). No stderr notice follows the cockpit.

**Network and trust**

- **FR-018**: The only network contact of the ai-dev process itself MUST be HTTPS requests for the official repository's public release information and assets, on GitHub's hosts, with redirects followed only to HTTPS GitHub hosts. Requests MUST carry no credential, cookie, project data, path, environment value or identifier of the person or machine, and ai-dev MUST NOT send telemetry. Programs that ai-dev runs (`gh` in FR-005, agents in 002, generators in 017) use the network on their own account, as before.
- **FR-019**: Every response MUST be treated as untrusted: read up to a fixed size, with a time limit; a version MUST be used or displayed only if it is a valid `vX.Y.Z`; no other text from a response MUST reach the terminal.
- **FR-020**: Every requirement of Features 001–018 not listed in the Required Amendments MUST hold unchanged. In particular, `ai-dev version` still never contacts the network (F009-FR-001), and the standard output, JSON output and exit code of every existing command are unchanged.

### Required Amendments

**Approved and applied (2026-12-07)** with this specification. The specifications of Features 009, 010 and 018 record the decision in a Clarifications session dated 2026-12-07; A3 is recorded here only, since it is a rule over every command. Until Feature 019 is implemented, ai-dev behaves as before.

| # | Specification | Change |
|---|---|---|
| A1 | 009 CLI Help and Version, 010 Command Help and Shell Completion | The top-level usage line, the help, the per-command help and the completions include `update`; `--update` is an alias of `update`, as `--version` is of `version` (F019-FR-001). F009-FR-001 is unchanged |
| A2 | 012 Terminal Cockpit, 018 TUI Multipanel Layout | F018-FR-001: the bottom line may also say that an update is available and name the version (F019-FR-017). F012-FR-006 and F012-FR-017 are unchanged: the cockpit neither polls, nor uses the network or files |
| A3 | 001–018, every command's "no other change" clauses | A command may write one notice line to standard error after its own output, only under F019-FR-016; standard output, JSON output and exit codes are unchanged |

### Key Entities

- **Release**: a published, non-pre-release version of ai-dev with tag `vX.Y.Z`, one archive per platform, a checksum list and a signed provenance attestation per archive.
- **Installed Build**: the ai-dev file the running process was started from, after resolving symbolic links, and the version it reports.
- **Update-Check Cache** (`update-check.json`): per person, outside any project: the latest release version seen and the time of the last lookup attempt. It holds nothing else.
- **Update Outcome**: up to date, update available, updated, refused or failed, with the verifications done and the reason.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: From an installed older release, one command leaves the installed ai-dev reporting the latest release, in 100% of runs against the local release stand-in, on macOS and Linux.
- **SC-002**: For every tampering and failure case (checksum mismatch, missing checksum entry, attestation failure, binary reporting another version, archive without a regular `ai-dev` file, download cut short, interruption at each step), the installed file is byte-for-byte unchanged and 0 staged or downloaded files remain, in 100% of runs.
- **SC-003**: With the release host unreachable, slow or returning malformed data, every eligible command's standard output and exit code are identical to a run with the check disabled, and it ends at most 1 second later.
- **SC-004**: Over any number of commands within 24 hours, at most one lookup is attempted; 0 notices appear in JSON output, through pipes, in CI, with `AI_DEV_NO_UPDATE_CHECK` set, or for non-release builds.
- **SC-005**: For a hostile metadata fixture set (non-version tags, terminal control sequences, oversized responses, redirects to other hosts), 0 control sequences reach the terminal, 0 updates are installed and 0 requests go to a non-GitHub host.
- **SC-006**: The regression suites of Features 001–018 pass, with only the expectations named in the Required Amendments updated, and the ordinary test suites make 0 real network connections.

## Assumptions

- The official repository is `germanmunozs/ai-dev` on GitHub, as in the install script and the release workflow; its releases keep the archive names, `SHA256SUMS` and attestations that `release.yml` produces today.
- The latest release is found as the install script finds it, without GitHub's rate-limited API and without credentials; the plan confirms the exact requests.
- The 1-second bound applies only to the run that performs the lookup, at most once a day; every other run reads the cache only. The plan chooses the time limits of `update` and `update --check`, which may wait longer because the person asked for them.
- The cache lives in ai-dev's per-person state directory (the one Git Management uses on macOS and Linux), outside any project; the plan names the file.
- `CI` set to a non-empty value is the common convention of CI services for "non-interactive run"; honouring it avoids notices in logs.
- `gh` is used, when present, with the person's own GitHub CLI configuration, as the install script does; ai-dev does not inspect it.
- Messages stay in English, like the rest of the CLI.
- Out of scope: installing a chosen or older version (the install script does it), updating `gh`, Git or agents, automatic updates without the person's command, pre-releases, update channels, an update action inside the cockpit, package-manager installations, and native Windows.
- Release: a minor version after v0.6.x, because the CLI gains a command and its first network use; the plan confirms it.
