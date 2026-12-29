# Implementation Plan: Autonomous Mode

**Branch**: `feature/021-plan` | **Date**: 2026-12-28 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/021-autonomous-mode/spec.md` (revision 5, G-SPEC approved by the owner by merging PR #148 on 2026-12-28).

**Approval**: Pending. Revision 2 (2026-12-28): the independent review of revision 1 returned NO-GO (C1–C13); every finding is applied. Revision 3 (2026-12-28): the review of revision 2 returned NO-GO (D1–D9); every finding is applied, with the owner's approval, plus Go in the agent image. Revision 4 (2026-12-29): the review of revision 3 returned NO-GO, narrowly (E1–E11, none high); every finding is applied, with the owner's approval. Revision 5 (2026-12-29): the review of revision 4 returned NO-GO, narrowly (F1–F7, none high); every finding is applied, with the owner's approval. Revision 6 (2026-12-29): the review of revision 5 returned NO-GO, narrowly (G1–G4, one medium, none high); every finding is applied under the same approval. The review of revision 6 returned **GO** with two low findings (H1, H2), both applied (section "Reviews"). This plan, with its research, data model, contracts and quickstart, is the G-CONTRACT proposal: the owner's approval of the pull request that adds it passes G-CONTRACT. Approving it authorizes no measurement (G-ISOLATION) and no implementation (G-IMPLEMENT).

## Summary

`ai-dev chain run <feature>` builds a plan, shows it, takes a typed authorization and one per-run API key per provider, and runs implement → review → at most two remediations. Each step runs in its own rootless Podman container (a dedicated Podman machine on macOS) with no network but a Unix socket to a per-run egress proxy. The proxy holds the keys, terminates TLS with a CA that lives only in its memory, and allows only each provider's hosts, methods, paths and client-side tools. A small static Linux helper built from this repository, `ai-dev-boundary`, is the proxy and the containers' PID 1: it seeds the workspace through the container's pipes, runs the agent under another identity, kills and confirms the whole process tree, and exports the workspace as a tar stream. The controller checks that stream without ever touching an agent-written tree on the host, then classifies every path and produces the diff, which the human applies. Records live in a trusted-record root that is never mounted anywhere; run data lives in a separate root, and neither is ever mounted in a container or in the machine. No new Go module; Podman and two images are new dependencies of this command only.

## Technical Context

**Language/Version**: Go 1.27.5 (`go.mod`)

**Primary Dependencies**: standard library only for ai-dev and `ai-dev-boundary`; no new module. External, user-installed and only for `chain`: Podman ≥ 5.4 (rootless), the helper image `gcr.io/distroless/static-debian12` by digest, and an agent image with `claude-code` 2.1.346 and `codex-cli` 0.177.4 (candidates), Go 1.27.5 and the project's modules, that the developer builds from `contrib/chain-image/Containerfile` (research R-01, R-06).

**Storage**: canonical JSON records in the trusted-record root (`…/ai-dev/state/chain`) with 008's durability discipline; run data in a separate run-data root (`…/ai-dev/chain-runs`) (research R-08, R-09; [data-model.md](data-model.md)).

**Testing**: portable unit and fuzz tests on every runner; a new `chain-linux` CI job with rootless Podman running every NEG test with a scripted fake agent and a fake provider; macOS evidence by script on the owner's machine with authorization; real agents only at G-ISOLATION and before release (research R-17; [quickstart.md](quickstart.md)).

**Target Platform**: macOS 14+ (arm64, amd64) with a Podman machine; Linux (amd64, arm64) with rootless Podman and cgroup v2. Native Windows, WSL and every other platform refuse (FR-004).

**Project Type**: CLI (one new command group; one new helper binary)

**Performance Goals**: controller overhead per step within the bound of [chain-cli.md](contracts/chain-cli.md) (SC-004).

**Constraints**: nothing an agent writes is read from a host directory (research R-05, R-11); no Git command and no configured command runs (FR-002); no host path is mounted in a container or in the macOS machine (FR-014, FR-038); every existing command's behavior is unchanged except the usage, help and completion listings (SC-008).

**Scale/Scope**: about 9,000–12,000 lines of Go with tests: `internal/chain` (domain), `internal/chainsnapshot`, `internal/chainstore`, `internal/chaincheck`, `internal/boundary` and `cmd/ai-dev-boundary`, `internal/isolation` (Podman driver), `internal/chainrun` (controller) and `internal/app/chain*.go`; plus the Containerfile, the CI job and the evidence script. The proxy and the tar parser are the largest security-relevant units.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status |
|---|---|
| I. Specification First | PASS: spec revision 5 passed G-SPEC (five independent reviews, owner approval in PR #148). This plan is the G-CONTRACT proposal; G-ISOLATION and G-IMPLEMENT follow in the spec's order |
| II. Architecture Before Framework | PASS: the boundary is designed from the spec's guarantees (no host tree written by agents, no network but one socket, keys only in the proxy), not from a runtime's features; Podman is driven through a narrow interface (`internal/isolation`) that tests replace |
| III. Simplicity and YAGNI | PASS with tracked items: no new Go module; the images follow the 14-day and license rules, with `claude-code`'s non-open license put to the owner (research R-06); one helper binary and two images are justified by FR-014–FR-019 (Complexity Tracking). No cockpit, watch or Neovim surface (A8 is optional and not taken) |
| IV. Testable by Design | PASS: every FR has a portable test or a `chain-linux` test; macOS boundary evidence is scripted and recorded; what only real agents can show is a G-ISOLATION measurement, listed |
| V. Security by Design | PASS: the spec's "Threats and data exposure" plus the design threats below; G-IMPLEMENT-REVIEW requires an independent security review of the implementation |
| VI. Observability by Design | PASS: every step's evidence (resources, proxy counts, rejections, workspace classes) is recorded as metadata; every refusal has a closed reason word |
| VII. Reproducibility | PASS: the agent image from a committed Containerfile with a dated package source and verified downloads; images and the helper bound by digest; reproducible release archives with the helper (research R-15); CI from version-controlled workflows with pinned actions |
| VIII. AI-Assisted Engineering | PASS: implemented by Claude Code; G-IMPLEMENT-REVIEW records the implementing and reviewing agents, findings and resolution, and the reason if the reviewer is of the same vendor |
| IX. Human Authority | PASS: the owner approves this plan (G-CONTRACT), authorizes each G-ISOLATION measurement, G-IMPLEMENT, each phase PR and the release; the chain itself never records an approval; exception E-021-1 is the owner's |

### Threats of the design (Constitution V)

| Threat | Mitigation |
|---|---|
| An agent plants a link, special file or race in the workspace that the controller follows on the host | no host directory is writable by agents; the workspace comes back as a bounded tar stream the controller parses (R-05, R-11) |
| An agent escapes through the network: DNS, direct IP, IPv6, gateway, metadata address, another socket | `--network=none`; the only reachable endpoint is the egress socket; probes in `chain-linux` and at G-ISOLATION (R-03) |
| An agent exfiltrates through the provider's own API (fetch tools, MCP connectors, files, batches) | allowlists of host, method, path, header, member, tool and content-block type; inline data only, no provider-side URL or stored file; rejections stop the run |
| The provider reads a request differently from the proxy (duplicate or case-variant members, encodings, smuggling, SNI or `Host` mismatch, a connection kept across steps) | strict decoding; the proxy sends only requests and bodies it builds itself; connections closed at each step switch; differential fuzzing (R-04) |
| An agent uses its own key, or extracts the run's key | keys only in the proxy's memory, the agent holds a placeholder; foreign credentials rejected; exact-match scanning of every stream, export and record (FR-017) |
| An agent reaches the proxy's controller channel to reset caps or read state | the channel is the proxy container's stdio pipes; the agent sees only the egress socket (P3) |
| A process outlives its step and changes the workspace after the check | PID 1 kills the namespace and confirms by `/proc` before exporting; the container is removed before the check; otherwise indeterminate (FR-034b) |
| An agent tampers with PID 1 | the agent runs as another identity with every capability set empty, `no_new_privs` and only three descriptors; the helper is non-dumpable (R-05) |
| A dead controller leaves agents spending on the keys | the helper and the proxy exit at end of input and, by themselves, at a deadline of their own; `--timeout` as backstop (contract "Boundary helper protocol") |
| Agent output or a key survives in a container log | `--log-driver=none`, inspected (FR-040) |
| A container escape reaches the developer's files | rootless runtime with user namespaces that exclude the developer's uid; on macOS a dedicated machine with no host mount (R-02, R-05) |
| Something changes a checked tree or the stored snapshot on the host before it seeds a step or the diff | its digest is compared with the trusted records before each use |
| A forged approval or a hook reaches the human through the diff | the protected classes stop the run and no diff is produced (contract "Protected classes") |
| The implementer weakens the spec it is reviewed against | the reviewer receives the input snapshot, with the governing artifacts as they were, beside the reviewed tree (R-12) |
| The project's own dependencies or test code run inside the boundary | they run as the agent does: no network, no key, no host path; modules are verified against `go.sum` when the image is built (R-06) |
| The run reports a PASS without a usable diff | the verdict becomes the outcome only after the diff is written and read back and the plan's bindings are rechecked (contract "How the outcome is decided") |
| A replayed or copied verdict | per-review nonce in the verdict line (R-13) |
| A substituted helper, image or agent executable | digests bound in the plan and verified before each step; the helper's digest compiled into release builds (R-15) |
| The run key visible on the developer's side | read with echo off from the terminal; documentation of pseudo-terminal visibility and per-run keys with spend limits (FR-016) |

Residual risks, documented in `docs/known-limitations(.es).md` and the feature page: the authorization is not human authentication (FR-009); delimiting does not prevent prompt injection, and a PASS can be injected (FR-028, FR-031); pattern redaction is best-effort; the snapshot is sent to the plan's providers (owner's acceptance, N1); the boundary's strength is the container runtime's and, on macOS, the VM's; macOS evidence is not produced in CI; the keys pass through the `podman` client and its connection; an escape reaches the kernel the proxy also runs on; the agents can compile and test only Go projects, without cgo, new dependencies or tests that need Git or the network; an agent's claim about test results is not verified.

Post-design re-check: PASS. Complexity items tracked below.

### Reviews

- **Revision 1**, 2026-12-28, by a separate Claude Code subagent with a fresh context, read-only; author: Claude Code. Same vendor at the owner's choice, as in the spec's reviewer note. Verdict: **NO-GO**, three high (C1–C3), seven medium (C4–C10), three low (C11–C13). The owner approved applying them (2026-12-28).
- **C1** machine mount → no host mount at all, stricter than the proposed read-only mount, which remains the fallback (R-02, R-05). **C2** user namespace → `--userns=auto`, inspected (R-05). **C3** proxy parsing and provider-side fetches → contract "What the proxy accepts", "Provider allowlists". **C4** expiry and reconciliation → data-model `start_by`, `expires_at`, "Run states". **C5** dead controller → helper protocol. **C6** container options → contract tables. **C7** logs → `--log-driver=none`. **C8** image identity → contract "Eligible agents", "Images". **C9** dependency policy → R-06. **C10** effects → contract "Permitted and forbidden effects". **C11** CA trust → contract "Environment of the agent". **C12** betas and denials → contract. **C13** consistency items → the CLI, check and data contracts, and the quickstart.

- **Revision 2**, 2026-12-28, by another separate read-only Claude Code subagent. Verdict: **NO-GO**, two high (D1, D2), six medium (D3–D8), one group of low (D9); nine of C1–C13 fixed and four partial, whose remainders are D1, D3, D4 and D6. The owner approved applying them, with an integration branch and Go in the image (2026-12-28).
- **D1** tmpfs sizes → contract "Seeded size". **D2** merges before the security review → "Delivery phases". **D3** outcome of a failed diff and of a reconciled crash → contract "How the outcome is decided", data-model "Run states". **D4** user-namespace ids → contract "Options of both containers". **D5** what the reviewer sees → `/base`, R-12. **D6** rejected key → contract "Egress proxy", outcome table. **D7** attributing limits and the machine's memory → contract "Boundary helper protocol", "Resource limits". **D8** `AGENTS.override.md` and similar → contract "Protected classes". **D9** rejected exports, socket modes, `--timeout`, dropped headers, opaque tool data, reconciliation's tree, R-04, R-13 and R-18 → where each is defined.
- **Revision 3**, 2026-12-28, by a third separate read-only Claude Code subagent. Verdict: **NO-GO**, narrowly: five medium (E1–E5), six low (E6–E11); eight of D1–D9 fixed, D3 partial. The owner approved applying them (2026-12-29).
- **E1–E3** when a diff is owed, rules without an outcome, the recheck after the last review → contract "How the outcome is decided". **E4** lost steps and the proxy's loss and limits → contracts "Boundary helper protocol", "Egress proxy". **E5** credential patterns → contracts "Provider allowlists", "Secret patterns". **E6** build output → contract "Ignored paths in the export". **E7** a variable without effect → removed. **E8** module limits and Go's place in the dependency policy → contract "Images", R-06. **E9** ai-dev compiled inside → "Residual risks of the boundary". **E10** entry limit → 15,000. **E11** depth of class 2 → contract "Protected classes".
- **Revision 4**, 2026-12-29, by a fourth separate read-only Claude Code subagent. Verdict: **NO-GO**, narrowly: three medium (F1–F3), four low (F4–F7); nine of E1–E11 fixed, E4 and E5 partial, whose remainders are F2–F4. The owner approved applying them and continuing the reviews until a GO (2026-12-29).
- **F1** the diff's header stated an outcome not yet decided → data-model "Checked Diff". **F2** the proxy's own exit at the run deadline → contract "Egress proxy". **F3** credentials in header and query values, wildcards → contract "Provider allowlists". **F4** the proxy's memory → contract "Egress proxy", "Body memory". **F5** ignored paths left out → reported and kept, contract "Ignored paths in the export". **F6** the stored snapshot's digest → contract "Order of the check". **F7** the proxy closed before the verdict counts → contract "How the outcome is decided", "Closing the boundary".
- **Revision 5**, 2026-12-29, by a fifth separate read-only Claude Code subagent. Verdict: **NO-GO**, narrowly: one medium (G1), three low (G2–G4); five of F1–F7 fixed, F4 and F6 partial, whose remainders are G2 and G1. Applied under the owner's approval of 2026-12-29.
- **G1** a changed stored snapshot is a scope change → `snapshot_changed`, contract "How the outcome is decided". **G2** the proxy's worst body, measured again → contract "Egress proxy", "Body memory". **G3** a revocation at any time of the run is a cancellation → data-model "Revocation". **G4** the helper exports at the step's deadline → contract "Boundary helper protocol".
- **Revision 6**, 2026-12-29, by a sixth separate read-only Claude Code subagent. Verdict: **GO**, with two low findings and none that needs a decision; G1–G4 fixed. Both were applied afterwards, one sentence each, and were not reviewed again.
- **H1** a termination the helper cannot confirm → contract "Boundary helper protocol". **H2** an earlier `diff.patch` at reconciliation → data-model "Run states".

## Design

### Architecture

```text
cmd/ai-dev-boundary/             (new; linux only; static; standard library)
  main.go          modes: proxy, step
internal/boundary/               (new; portable code, linux-only entry points)
  frame.go         the stdio frame protocol (both sides use it)
  proxy.go         CONNECT on the egress socket, per-run CA, allowlists, caps, reports   R-04
  allowlist.go     provider rules: hosts, methods, paths, credential set, body rules
  step.go          PID 1: seed, forwarder, run agent as uid 1000, kill and confirm, export   R-05
internal/chain/                  (new; pure domain; no I/O)
  plan.go          plan model, canonical form, digest                                     data-model
  outcome.go       outcomes, run states, stop rules, precedence (FR-036b), exit codes
  budget.go        reservation logic
  templates/       implement.txt, review.txt, remediate.txt (embedded)                    R-13
  verdict.go       verdict line parser with nonce
internal/chainsnapshot/          (new)
  index.go         Git index v2–v4 reader, stage 0                                         R-10
  snapshot.go      content set, NFC/case collision check, canonical tree, tar seed
internal/chainstore/             (new; darwin, linux)
  store.go         roots, records, CAS on run.json, checkpoints, flock locks               R-08, R-09
internal/chaincheck/             (new; portable)
  tar.go           bounded tar parser                                                      R-11
  classify.go      protected classes and precedence
  diff.go          unified diff, links, binaries, modes, escaping
  secrets.go       exact key matcher across boundaries; best-effort patterns
internal/isolation/              (new; darwin, linux)
  podman.go        CLI driver behind an interface; machine and container inspection       R-01, R-02
  profile.go       isolation profile, verification before each step
internal/chainrun/               (new)
  controller.go    the chain: steps, stop rules, revocation watch, reconciliation
internal/app/
  chain.go, chain_run.go, chain_status.go, …   the command group, reports, terminal prompts
contrib/chain-image/
  Containerfile, containerignore                                                         R-06
internal/testutil/chainagent/    scripted fake agent for chain-linux                      R-17
internal/testutil/fakeprovider/  fake Anthropic and OpenAI endpoints behind the proxy
```

Dependencies point inward: `app` → `chainrun` → (`chain`, `chainsnapshot`, `chainstore`, `chaincheck`, `isolation`, `boundary/frame`); `chain` imports nothing of ai-dev's; `cmd/ai-dev-boundary` imports only `internal/boundary`. Structural tests enforce both, and that nothing outside `chainrun` and `app` imports `isolation`.

### Key decisions

1. **One socket, no network** (R-03): removes the IP path class instead of filtering it.
2. **Pipes, not mounts, for the workspace** (R-05, R-11): the controller never reads an agent-controlled host tree.
3. **Our own proxy** (R-04): the trust component is small, standard-library-only and reviewed in full; no third-party proxy holds the keys.
4. **Podman CLI, dedicated machine** (R-01, R-02): no runtime socket in ai-dev; the developer's own Podman setup untouched.
5. **Two agents first** (R-07): `codex-cli` writes, `claude-code` reviews, matching 003.
6. **Exit codes per command** ([chain-cli.md](contracts/chain-cli.md)).

### Delivery phases

The spec's gates order everything. The spec requires G-IMPLEMENT-REVIEW **before the implementation is merged into `dev`**, so phases 1–5 go, one pull request each, into the branch `feature/021-integration`, created from `dev` at G-IMPLEMENT; CI runs on every one of them. `dev` is merged into that branch when it advances. After phase 5 the review covers the whole branch against `dev`, and one pull request takes it to `dev` with the review's record; its merge is the owner's approval. G-CONTRACT and G-ISOLATION contain no product code and go to `dev` directly.

| Phase | Content | Ends with |
|---|---|---|
| G-CONTRACT | this plan, research, data model, contracts, quickstart | owner's approval of this PR |
| G-ISOLATION | a measurement harness that is not product code (`specs/021-autonomous-mode/isolation/`: scripts, a Containerfile, a probe agent), run on the owner's authorization for each measurement: the boundary's NEG and network probes on Linux rootless and on the `ai-dev-chain` machine; an empty machine mount list; the user-namespace maps; the helper's delivery; attach with no log; the end of input when the controller is killed; the shared Unix socket; termination confirmation; inherited descriptors; the resource limits, with the cgroup files the helper reads and which process the kernel kills; the instruction files each agent loads; then the real agents inside the boundary with per-run keys (first recording the names of the headers, betas and body members they send, and the shape of the header values, with nothing forwarded, for the owner to approve the lists; then invocations, proxy behavior, hosts and paths, interaction events). Results in `isolation/report.md`; contract amendments if any | owner's approval of the report |
| G-IMPLEMENT | the owner's separate authorization to implement | recorded in tasks.md |
| 1 | `internal/chain` (plan, digest, outcomes, precedence, budget, verdict, templates), `internal/chaincheck` (tar parser, classifier, diff, secrets), `internal/chainsnapshot`; fuzz targets | portable tests green on every runner |
| 2 | `internal/boundary` and `cmd/ai-dev-boundary` (frames, proxy, step), `internal/testutil/fakeprovider`; proxy tests in process | proxy and helper tests green |
| 3 | `internal/chainstore`, `internal/isolation`, `internal/chainrun`; `internal/testutil/chainagent`; the `chain-linux` CI job | every NEG test green in `chain-linux` |
| 4 | `internal/app` command group, reports, help, completion, usage line (A6); Windows and WSL refusals; `contrib/chain-image` | US1–US5 green in `chain-linux`; SC-002 on Windows runners; dependency policy docs and Dependabot entry (R-06) |
| 5 | release archives with the helper and the image's build files (R-15), `install.sh`, `update`, `install-dev.sh`; docs EN and ES; the macOS evidence script and its report | macOS evidence report approved by the owner |
| G-IMPLEMENT-REVIEW | independent security review of `feature/021-integration` against `dev` (phases 1–5) | findings resolved; the owner's approval in the pull request to `dev`, and its merge |
| G-RELEASE | NEG, boundary and proxy tests on the release candidate on macOS and Linux; E-021-1 reviewed; release | owner's approval; release |

### Changes outside the new code

- `internal/app/catalog.go`, `help.go`, `completion.go`: the `chain` group (A6), and the top-level usage line, with the tests that assert it: `workflowguide_test.go` (in `internal/app` and `cmd/ai-dev`), `help_test.go`, `gitmanagement_regression_test.go` and `workflowstate_test.go`.
- Amendment notes in the specs of 002, 003, 004, 005, 006, 007, 009, 010 and 011 (A1–A7), and of 012, 015 and 018 (A8, recorded as permitted and not taken), each a "Feature 021" line like the existing amendments.
- `.github/dependabot.yml`: the `docker` ecosystem for `contrib/chain-image`; `docs/development(.es).md`: the image rules of R-06.
- `.github/workflows/ci.yml`: the `chain-linux` job; `release.yml`: the helper in darwin and linux archives.
- `scripts/install.sh`, `scripts/install-dev.sh`, `internal/update`: install the helper beside the binary.
- Docs: new `docs/features/021-autonomous-mode(.es).md`; `docs/commands`, `docs/security-model`, `docs/known-limitations`, `docs/architecture`, `docs/development` (EN and ES); README status row; CHANGELOG `[Unreleased]`.

### Rollback and recovery

- **Nothing outside `chain` changes behavior** (SC-008): reverting the single merge into `dev` removes the command group; no existing record format changes, and the chain's roots are separate directories the developer can delete.
- **A defective boundary or proxy after release**: a patch release that makes `chain plan` refuse with `chain_isolation_unavailable` on every platform disables the feature without touching anything else; `install.sh --version` reinstalls the previous release.
- **A run gone wrong**: `chain revoke`, `chain reconcile`, then `chain remove`; per-run keys are revoked at the provider; the repository was never written.

## Quality Gates

| Gate | How | Pass condition |
|---|---|---|
| Format, vet, build | existing steps on every runner, including `cmd/ai-dev-boundary` for linux/amd64 and linux/arm64 | no output; exit 0 |
| Tests | `go test -count=1 ./...` on macOS, Linux, `windows-latest`, `windows-11-arm` | exit 0 |
| Race | `go test -race` for `chainstore`, `chainrun`, `boundary` on macOS and Linux | exit 0 |
| Fuzz | `FuzzPlanCanonical`, `FuzzIndexReader`, `FuzzWorkspaceTar`, `FuzzClassify`, `FuzzProxyRequest`, `FuzzProxyBodyDifferential`, `FuzzFrame`, `FuzzVerdict` | no failure in 20 s each |
| Boundary | `chain-linux` job: every NEG test, FR-023–FR-026 variant, network probe and proxy class through the real controller, helper and rootless Podman | 100% expected outcomes (SC-001, SC-005, SC-009) |
| Refusals | Windows runners and a WSL-signal test | 100% `chain_isolation_unavailable`, nothing written (SC-002) |
| Crash and interruption | kill at each checkpoint; Ctrl-C and revocation per step | SC-006 |
| Overhead | `chain-linux` measurement | within the contract's bound (SC-004) |
| Static analysis | staticcheck (linux, darwin, windows), govulncheck | exit 0 |
| Dependencies | `git diff main -- go.mod go.sum` | unchanged |
| Unchanged elsewhere | existing suites; `workflow guide` golden files | pass; only usage, help and completion listings differ (SC-008) |
| macOS evidence | `specs/021-autonomous-mode/evidence/run.sh` on the owner's machine | report approved by the owner |
| Review | G-IMPLEMENT-REVIEW | findings resolved, recorded in tasks.md |

## Project Structure

### Documentation (this feature)

```text
specs/021-autonomous-mode/
├── spec.md              # revision 5, G-SPEC passed
├── plan.md              # this file
├── research.md          # R-01–R-18
├── data-model.md        # records, states, snapshot encoding
├── quickstart.md        # validation scenarios
├── contracts/
│   ├── chain-cli.md       # commands, outputs, outcomes, exit codes
│   ├── boundary.md        # runtime, containers, proxy, providers, agents, limits
│   └── workspace-check.md # snapshot, limits, protected classes, verdict, secrets, records
├── checklists/requirements.md
├── isolation/           # G-ISOLATION harness and report (later)
├── evidence/            # macOS evidence script and reports (phase 5)
└── tasks.md             # /speckit-tasks, after G-ISOLATION and G-IMPLEMENT
```

### Source Code (repository root)

```text
cmd/ai-dev-boundary/          new
internal/boundary/            new
internal/chain/               new
internal/chainsnapshot/       new
internal/chainstore/          new
internal/chaincheck/          new
internal/isolation/           new
internal/chainrun/            new
internal/app/chain*.go        new; catalog, help and completion amended
internal/testutil/chainagent/ new
internal/testutil/fakeprovider/ new
contrib/chain-image/          new
```

**Structure Decision**: new packages beside the existing ones, one per concern of the spec (domain, snapshot, records, check, boundary, runtime, controller), following the repository's flat `internal/` layout; no existing package gains chain logic except `internal/app`'s command registration.

## Complexity Tracking

| Item | Why Needed | Simpler Alternative Rejected Because |
|---|---|---|
| A second binary, `ai-dev-boundary` | the image must not contain ai-dev (FR-019) and the proxy must not run in the controller's process (FR-015c); seeding and exporting through pipes needs a PID 1 we control | a third-party proxy and init (larger trust base, keys in its configuration); host-mounted workspaces (agent-controlled tree on the host) |
| Podman and two images as dependencies of `chain` | the owner's isolation decision (option B) | host sandboxes (out of scope; spike F3–F7) |
| Eight new packages | each holds one security-relevant concern with its own tests and import rules | fewer, larger packages would mix the proxy, the tar parser and the controller, which the review must read separately |
