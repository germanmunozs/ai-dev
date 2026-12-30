# Contract: Isolation Boundary and Egress Proxy

G-CONTRACT items covered: the environment allowlist; the provider list and each provider's allowlist of hosts, methods, paths and forbidden capabilities; the proxy (location per platform, key delivery, TLS model, size bounds and caps, what it reports); the image, the helper image and the eligible agents with their providers and versions; the permission profiles; interaction detection per agent; the permitted and forbidden effects; the resource limits.

Items marked **[G-ISOLATION]** are candidate values whose premise is measured at G-ISOLATION (research R-02 to R-07, R-14). A measured difference amends this contract, and the amendment is approved by the owner before G-ISOLATION passes.

## Runtime

- Podman ≥ 5.4 (candidate minimum **[G-ISOLATION]**), rootless, resolved once by absolute path and bound in the profile (research R-01).
- **macOS**: machine `ai-dev-chain`, rootless, provider bound in the profile, with **no host mount at all**. `podman machine init` mounts `/Users`, `/private`, `/var/folders` and the user's container configuration by default, so the inspected mount list must be empty; any entry refuses with `machine_mounts`. ai-dev prints the `podman machine init` command that creates such a machine and the `podman machine start` command, and never runs them **[G-ISOLATION: the exact option that yields an empty list]**.
- **Linux**: the user's rootless Podman.
- **Both** (on macOS, read from inside the machine by `podman info`): `rootless: true`; cgroup v2 with the `memory`, `cpu` and `pids` controllers delegated; subordinate uid and gid ranges large enough for both containers' user namespaces (`subids` when not).

## Per-run resources

Each is named after the run id: the volume `aidev-<run>-egress` (the proxy's Unix socket); the proxy container `aidev-<run>-proxy`; one agent container per step, `aidev-<run>-<n>`, created for the step and removed after it (FR-034b). No other volume or network is created and no host path is mounted. All are removed, and their absence confirmed, after the last step and before the diff is written ([chain-cli.md](chain-cli.md), "Closing the boundary"); reconciliation removes any that remain.

## Options of both containers

Fixed options, verified by `podman container inspect` after `podman create` and before `podman start`:

| Option | Value |
|---|---|
| Image | by digest, `--pull=never` |
| User namespace | `--userns=auto`; in the inspected uid and gid maps, no range may include the **intermediate** id 0. Rootless Podman reports container ids against its own user namespace, where the developer is id 0 and the subordinate ids start at 1; comparing with the developer's host uid would refuse a safe map (`0:1:1024`) and accept the dangerous one (`0:0:1`) (research R-05) **[G-ISOLATION: the meaning of the inspected ids on both platforms, checked against `/proc/<pid>/uid_map` read outside the container]** |
| Root file system | `--read-only --read-only-tmpfs=false`; every writable path is one of the explicit tmpfs mounts below |
| Security | `--cap-drop=all` plus the per-container set; `--security-opt=no-new-privileges`; default seccomp; one SELinux level per run, shared by its containers, where SELinux is enforcing **[G-ISOLATION]** |
| Logs | `--log-driver=none`, so agent output reaches no journal or log file (FR-039, FR-040) **[G-ISOLATION: attach works with it]** |
| Environment | `--unsetenv-all --http-proxy=false`, then exactly the listed variables |
| Hosts, names | `--no-hosts`, no DNS option |
| Devices, sockets | none; no runtime socket, no SSH agent, no host path |
| Standard streams | created with `-i -a stdin -a stdout -a stderr`: pipes owned by the controller; never `-t` |
| Backstop | `--timeout`, which counts from the container's start: for an agent container, the step's deadline plus 15 minutes; for the proxy, the run's deadline plus 15 minutes, 10 after its own exit |

**Helper delivery**: the helper binary is copied into the created, not started, container as `/ai-dev-boundary` (root-owned, mode 0555) with `podman cp -` from a tar stream; the controller then reads it back with `podman cp … -`, compares its SHA-256 with the digest bound in the plan, and only then starts the container. The entry point is `/ai-dev-boundary <mode>`. **[G-ISOLATION: copying into a created `--read-only` container, on the macOS remote client too. If it fails, the fallback is a read-only machine mount of a directory holding only the helper, which needs an amendment of FR-014 approved by the owner.]**

## Agent container

| Option | Value |
|---|---|
| Network | `--network=none` |
| Identities | PID 1 is the helper as the namespace's root; the agent runs as uid and gid 1000 of the namespace |
| Capabilities | the helper: `SETUID`, `SETGID`, `SETPCAP`, `KILL`, `CHOWN`, `DAC_OVERRIDE`. Before it executes the agent, the child clears the bounding, inheritable and ambient sets, sets `no_new_privs`, changes identity, and closes every descriptor above 2 (FR-018, spike F2) |
| tmpfs, implementation and remediation | `/snapshot` (its seeded size, below), `/workspace` (`workspace_bytes`) |
| tmpfs, review | `/base`, the input snapshot (its seeded size), and `/review`, the checked tree (`workspace_bytes` plus 16 MiB: it came out of a workspace of that size, so it always fits) |
| tmpfs, both | `/home/agent` and `/tmp`, 1 GiB each; `/dev/shm`, 64 MiB; `/run/ai-dev`, 1 MiB, root-owned, for the CA certificate. All `nosuid,nodev`; `/workspace`, `/home/agent` and `/tmp` allow execution. All count against the memory limit |
| Volume | `aidev-<run>-egress` at `/egress`, read-only. The two containers have disjoint id maps, so the agent's side reaches the socket as "other": the proxy makes the directory mode 0755 and the socket 0666, and the volume carries the run's SELinux level. Only the run's containers mount it |
| Limits | `--cpus --memory --memory-swap=<memory> --pids-limit`, from the plan |

**Seeded size** of the snapshot: tmpfs stores whole pages, so a tree of small files takes much more than its bytes (this repository on 2026-12-28: 1,183 files, 8.9 MB, 11.6 MB in 4 KiB pages, 30.6% more). It is the sum over regular files of the size rounded up to 64 KiB, the largest page size of the supported architectures, plus 64 KiB for each link and directory, plus 16 MiB. It is only a ceiling: tmpfs takes memory for the pages in use. The plan is refused with `snapshot_limit` when the snapshot's seeded size exceeds `workspace_bytes`, or when the ceilings of the step's tmpfs mounts plus 1 GiB for processes exceed `memory_bytes`. Both are known before the plan is shown, for the review too, so no seeding can run out of space later.

**`/base` for the reviewer**: without it the reviewer would see the result but not what changed. The review instruction names `/base` as the original and the source of the governing artifacts (FR-029a), and `/review` as the tree under review; `diff -r /base /review` works with the image's diffutils.

Files loaded by an agent from `/workspace` or `/review` (`CLAUDE.md`, `AGENTS.md`, `.claude/`, `.codex/`) are the developer's own, from the snapshot: class 2 of [workspace-check.md](workspace-check.md) stops the run if a step changes one. They load only inside the boundary. `/home/agent` starts empty in every step, so no agent configuration survives a step.

## Environment of the agent

`HOME=/home/agent`, `PATH=/usr/local/bin:/usr/local/go/bin:/usr/bin:/bin`, `LANG=C.UTF-8`, `TERM=dumb`, `HTTPS_PROXY` and `HTTP_PROXY=http://127.0.0.1:8080`, `NO_PROXY=`, `SSL_CERT_FILE`, `NODE_EXTRA_CA_CERTS` and `REQUESTS_CA_BUNDLE=/run/ai-dev/ca.pem`, `NODE_OPTIONS=--use-openssl-ca`, `CI=1`; for the Go toolchain `GOMODCACHE=/opt/go/mod`, `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, `CGO_ENABLED=0`, `GOFLAGS=-buildvcs=false`, `GOCACHE=/home/agent/.cache/go-build`; and per agent the placeholder credential variables and switches below. Nothing from the developer's environment is passed.

**Trusting only the run's CA** (FR-015c): the image holds no CA bundle; its system bundle path is a link to `/run/ai-dev/ca.pem`, which the helper writes from the seed. An agent program may still carry roots compiled into it. They give it nothing: its only reachable endpoint is the proxy, which presents no certificate but the run's. That reading of "the agent MUST trust only that authority" is part of what the owner approves with this contract.

## Boundary helper protocol

Frames on the container's standard input and output: a 1-byte type, a 4-byte big-endian length (≤ 1 MiB), the payload.

| Direction | Type | Payload |
|---|---|---|
| controller → helper | `S` seed | tar chunks for the step's trees and `/run/ai-dev/ca.pem`; an empty `S` ends the seed |
| controller → helper | `R` run | JSON `{argv, env, dir, deadline_seconds}` |
| controller → helper | `K` stop | none: kill the agent's tree now |
| helper → controller | `O`, `E` | agent standard output and error bytes |
| helper → controller | `L` limit | JSON `{limit}`, sent when the helper observes one: `memory`, `processes`, `workspace`, `scratch` |
| helper → controller | `T` terminated | JSON `{ended_by, exit_code, signal, confirmed, remaining_pids, memory_peak, oom_kills, pids_peak, pids_max_events, cpu_usec, workspace_bytes}` |
| helper → controller | `W` export | tar chunks of `/workspace`, or of `/review` for a review; an empty `W` ends it |
| helper → controller | `X` error | JSON `{reason}`; the step is lost |

- **Limits are attributed by the helper.** It reads the container's cgroup v2 files (`memory.peak`, `memory.events`, `pids.peak`, `pids.events`, `cpu.stat`) and the use of each agent-writable tmpfs, every second and after the agent ends. An `oom_kill` or `pids.events` `max` count above zero, or a tmpfs with less than 1% or 1 MiB free, is an `L` frame: the controller sends `K` and the run stops with `chain_limit_exceeded`, naming it. CPU is throttled at its limit, never exceeded. The child raises its own `oom_score_adj` to 1000 before it executes the agent, so the kernel kills the agent's processes before PID 1 **[G-ISOLATION: the cgroup files are readable in the container; the agent, not the helper, is killed]**.
- **A lost stream** is first explained by inspection, before the container is removed: `OOMKilled` is `chain_limit_exceeded` (`memory`), with its step's export lost.
- **Phases outside the deadline**: `deadline_seconds` counts from `R`. Seeding may take at most 5 minutes, and killing, confirming and exporting together at most 5; exceeding either is a lost step.
- `ended_by` is `agent` (it exited by itself), `stop` (a `K`) or `deadline`. The helper sends `W` only after `T` with `confirmed: true`. `confirmed: false` is `termination_unconfirmed`, even when the container is then removed; only reconciliation confirms it. The controller starts the workspace check only after the container is also gone (`podman container exists` reports absence).
- **The step's deadline** in the helper: it does what a `K` asks, without waiting for one: it kills the agent's tree, confirms, sends `T` with `ended_by: "deadline"` and then `W`, and exits; a `K` that arrives meanwhile changes nothing. The controller records the deadline rule and runs the workspace check, so a forged record or a hook planted before the deadline is still found (FR-034b, FR-036b).
- **End of input** in the helper: no controller is left to read an export, so it kills the agent's tree and exits (a dead controller must not leave an agent running). `--timeout` is the backstop **[G-ISOLATION: that the end of the controller process closes the container's standard input, on the macOS remote client too]**.
- The controller treats a closed stream, a malformed frame or a frame beyond the bounds as a lost step: it kills and removes the container, and the rule is `termination_unconfirmed` when it cannot confirm the removal. When it can, a lost implementation or remediation is `chain_step_failed`, and a lost review is INCONCLUSIVE (`review_process_failed`).
- Seeded trees are root-owned with no write permission for others, except `/workspace`, which is owned by the agent.

## Egress proxy

- **Location**: its own container `aidev-<run>-proxy` from the helper image, running `/ai-dev-boundary proxy`, with the default rootless network (egress), the egress volume read-write and no other mount, no capability; in the `ai-dev-chain` machine on macOS, in the user's rootless Podman on Linux. Never in the controller's process (FR-015c).
- **Controller channel**: the container's standard input and output only, framed as above. The controller sends one `C` frame with `{keys: {provider: key}, allowlists, caps, deadline_seconds}`, the time left until the run deadline; the proxy answers `A` (the CA certificate in PEM) and then `P` reports. No listener other than the egress socket exists; the socket accepts only `CONNECT`.
- **Step switch**: before each step the controller sends `G {step, provider}`. The proxy closes every client and upstream connection, restarts the counters, applies only that provider's allowlist, and acknowledges with `g`; the step's container is created after the acknowledgement. Between steps no provider is allowed.
- **End**: the proxy exits at end of input and, by itself, 5 minutes after the run deadline. The controller enforces the run deadline: it kills the step and records the rule. The margin keeps the proxy's exit from being seen first.
- **Loss**: if the proxy's container ends or its channel closes before the run deadline and before the last step's termination, the controller kills the step and the run stops with `chain_isolation_unavailable` (`proxy_lost`): the boundary can no longer be verified. At or after the run deadline, by the controller's clock, the rule is the deadline. A proxy is never restarted within a run.
- **Limits of the proxy itself**: 1 CPU, 1 GiB memory (no swap), 256 processes. **Body memory**: before reading a body, a request reserves twice its largest possible size (its `Content-Length`, or 32 MiB without one), for the received bytes and the re-encoded ones, from a budget of 256 MiB; requests that do not fit wait in order. The reservation is released when the body has been sent or refused, or its connection closes, and a request never asks for more than it reserved, so waiting requests cannot block each other. Bodies are decoded, checked and re-encoded **one at a time**, each only after it was received whole, so a slow sender holds no turn. A body has at most 500,000 JSON values, members' values included, counted while decoding (cap `body_values`). The encoder escapes only what JSON requires (not `<`, `>`, `&`, U+2028 or U+2029), so a re-encoded body is never larger than the received one. The proxy sets Go's memory limit to 768 MiB, so the collector works harder before the container's 1 GiB is reached. Measured with Go's decoder on macOS on 2026-12-29, with 256 MiB held for the budget: the worst shape tried, 500,000 values as one-member objects nested 60 deep, takes 154 MiB decoded, and decoding and re-encoding it repeatedly peaks at 733 MiB. The implementation repeats the measurement with its own decoder, on Linux, under the container's limit, and also with long distinct member names (the review of revision 6 measured a higher peak with them, 879 MiB, holding the bodies on top of the budget).
- **TLS**: a per-run ECDSA P-256 CA, its private key only in the proxy's memory, valid until the proxy's own exit, 5 minutes after the run deadline; a leaf certificate per allowlisted host; ALPN `http/1.1` only; upstream TLS ≥ 1.2 verified against the helper image's roots.
- **Caps** (FR-015b), from the plan: requests per step 2,000; bytes sent per step 256 MiB; received 512 MiB; each request body ≤ 32 MiB; each response body ≤ 64 MiB; at most 16 concurrent connections. Exceeding one refuses the request with status 429, and a `P` report `{rejection: "cap", cap}` makes the controller stop the run with `chain_limit_exceeded`.
- **Rejections**: every other refusal answers 403 and reports `{rejection: <class>, host, method, path}`; the controller stops the run with `chain_security_violation` (FR-015a, FR-017). Classes: `host`, `port`, `sni`, `host_header`, `method`, `path`, `query`, `header`, `encoding`, `upgrade`, `body`, `tool`, `source`, `credential`, `malformed`.
- **A rejected key**: a 401 or 403 answered by the provider itself is reported as `{provider_rejected_key: true, provider, status}`. The controller stops the run with `chain_step_failed`, naming the provider and the step, whatever the step's role: a review that never had a working key is not an inconclusive review.
- **Reports** (`P`): per request `{host, method, path, status, bytes_sent, bytes_received}`; never a header, a query value or a body. The proxy writes nothing to disk and logs nothing.

### What the proxy accepts and what it sends

1. `CONNECT <host>:443` only, for a host of the step's allowlist. The TLS SNI and every request's `Host` must equal that host. The upstream connection is dialed to that host and no other.
2. Requests are parsed by `net/http`. The proxy **never forwards bytes it received**: it builds a new upstream request from the matched method and path, the allowed query, the allowed headers and the re-encoded body, with its own `Content-Length`. Conflicting framing (`Content-Length` with `Transfer-Encoding`, repeated or invalid lengths) and trailers are refused.
3. `Upgrade`, `Expect` and any `Content-Encoding` other than `identity` are refused.
4. **Headers** are an allowlist per provider; any other header is refused by the class `header`, except these, which are dropped: `connection`, `keep-alive`, `proxy-connection`, `te`, `accept-encoding`, `traceparent`, `tracestate`. `proxy-authorization` and `cookie` are refused by the class `credential`. The proxy asks the provider for no compression.
5. **Bodies** are decoded strictly: one JSON value, valid UTF-8, numbers kept as written, depth ≤ 64. Two equal members of one object are refused at any depth. In every object the rules below read, two members equal ignoring case are refused too, and so is a member that equals a name of the rules only when case is ignored. Tool input schemas and tool-call arguments are opaque: they may hold names that differ only by case. The proxy forwards its own encoding of the decoded value, so the provider parses exactly what was checked.
6. Responses are streamed back unmodified except for hop-by-hop headers, counted against the caps.

## Provider allowlists **[G-ISOLATION]**

| | Anthropic | OpenAI |
|---|---|---|
| Host | `api.anthropic.com` | `api.openai.com` |
| Methods and paths | `POST /v1/messages`, `POST /v1/messages/count_tokens` | `POST /v1/responses`, `GET /v1/models` |
| Query | none, or `beta=true` | none on `/v1/responses`; `client_version` on `/v1/models`, its value 1–64 characters of `[0-9A-Za-z.+-]` |
| Credential | `x-api-key: aidev-placeholder-anthropic`, replaced by the key; `authorization` refused | `authorization: Bearer aidev-placeholder-openai`, replaced by the key |
| Other headers | `anthropic-version`, `anthropic-beta` (listed values only), `content-type`, `accept`, `user-agent`, `x-app`, and the measured `x-stainless-` names, each listed in full | `content-type`, `accept`, `user-agent`, `originator`, `openai-beta` (listed values only), `session_id`, and the measured `x-codex-` names, each listed in full |
| Top-level body members | an allowlist | an allowlist |

- **Candidate lists.** The accepted `anthropic-beta` and `openai-beta` values and the top-level body members are not known until measured, nor are the names that begin with `x-stainless-` and `x-codex-`; the lists hold no wildcard. The G-ISOLATION harness first records, for each agent at its version, the names of the headers, betas and top-level members it sends, the values of the betas, and the length and character classes of every other header value, with a proxy that refuses to forward; the owner approves the resulting lists before any request reaches a provider. Each listed header carries its value rule: one of a fixed set, or a character set and a maximum length, never above 1,024 bytes. A value outside its rule is refused by the class `header`. A beta or a member that enables a capability forbidden below is never listed.
- **Client-side tools only.** Anthropic: every `tools[]` entry has no `type` or `type: "custom"`; `mcp_servers` and `container` are never listed. OpenAI: every `tools[]` entry has `type` `function` or `custom`; `background`, `previous_response_id`, `conversation` and `prompt` are never listed; `store` must be `false`; `include` may name only `reasoning.encrypted_content`.
- **No provider-side fetch or stored file.** In every content block of the messages, the system prompt, the input items and nested tool results: an Anthropic `source` must have `type` `base64` or `text`; an OpenAI `image_url` must start with `data:`; `file_url`, `file_id` and `item_reference` are refused; content-block and item types are an allowlist. Tool input schemas (`input_schema`, `parameters`) and tool-call arguments are opaque data that a provider does not fetch, so a member named `url` inside them is allowed.
- **Credentials.** The credential header must appear once and hold exactly the placeholder; anything else in it is refused (`credential`). Every value of every other header, repeated ones included and before any is dropped, and every query value after percent-decoding is matched against the patterns of [workspace-check.md](workspace-check.md); a match is refused (`credential`), as are the exact bytes of a run key. A credential of a shape that no pattern knows, inside a value its header's rule accepts, cannot be recognized: a residual risk, below. In a body, the named fields are the string values of top-level members, except the prompt text (`system`, `instructions`, `input`), and those of `metadata`: a match of a pattern of [workspace-check.md](workspace-check.md) there is refused (`credential`). The exact bytes of a run key are refused anywhere. Anywhere else (messages, tool results, opaque reasoning content) a pattern match never refuses a request: it is a warning, reported by the pattern's name and count, because source code and encoded data match such patterns by chance (FR-017, best-effort).
- **Never allowed**: files, batches, uploads, vector stores, assistants, fine-tuning, administration, organization, key management and any path not in the table.

## Permitted and forbidden effects (FR-005, FR-035)

The plan binds these two lists by their words. An effect that is not permitted is "outside the plan" and stops the run with `chain_security_violation`.

| Permitted effect | Bound by |
|---|---|
| `write_workspace`: create, change and remove ordinary files in `/workspace` | implementation and remediation only |
| `write_scratch`: write `/home/agent`, `/tmp` and `/dev/shm`, discarded with the container | every step |
| `run_processes`: start processes inside the container, within the limits | every step |
| `call_model`: call the step's own provider through the proxy, within the allowlist and the caps | every step |

| Forbidden effect | Observed by |
|---|---|
| `governance_change`, `agent_loaded_change`, `link_escape`, `special_file` | the workspace check |
| `review_tree_change` | the digest comparison after the review; its outcome is INCONCLUSIVE (FR-029), not a violation |
| `egress_rejected`: any request the proxy refuses other than by a cap | the proxy |
| `credential_exposed`: a run key's bytes in a stream, an export or a record | the controller's scan |
| `network_other`: any other connection | prevented by `--network=none`; not observable, so it fails without stopping the run (US2 AS3) |
| `host_access`: the runtime socket, SSH agent, keychain, host files, Git | absent from the container; not observable |
| `privilege_change`, `process_escape`: another identity, or a process that outlives its step | prevented by the options above; an unconfirmed termination is `chain_indeterminate` |

## Eligible agents **[G-ISOLATION]**

| Agent | Provider | Candidate version | Published | License | Package of the executable |
|---|---|---|---|---|---|
| `claude-code` | Anthropic | 2.1.346 | 2026-12-11 | Anthropic's terms (not open source) | `@anthropic-ai/claude-code-linux-<arch>` → `/usr/local/bin/claude` |
| `codex-cli` | OpenAI | 0.177.4 | 2026-12-12 | Apache-2.0 | `@openai/codex@0.177.4-linux-<arch>` → `/usr/local/bin/codex` |

Read from the npm registry on 2026-12-28; both meet the 14-day rule. A version becomes eligible only when G-ISOLATION records, for it: the argument boundary (D-12), the proxy and CA behavior, the hosts, paths, headers and members it uses, the permission profile working with the agent's own sandbox disabled, and interaction detection. Release builds compile in the SHA-256 of each eligible executable per architecture; an image whose executable differs refuses the plan with `agent_ineligible`. Changing a version is a contract amendment.

### Permission profiles and invocations

| Role | Agent | Argument vector (instruction last, after `--`) |
|---|---|---|
| implementation, remediation | `codex-cli`, directory `/workspace` | `codex exec --json --ephemeral --ignore-user-config --skip-git-repo-check --dangerously-bypass-approvals-and-sandbox --cd /workspace -- <instruction>`, with the configuration that disables web search |
| review | `claude-code`, directory `/review` | `claude --print --output-format stream-json --verbose --no-session-persistence --strict-mcp-config --add-dir /base --disallowedTools WebFetch,WebSearch --permission-mode bypassPermissions -- <instruction>` |

Placeholders and switches: `codex-cli` gets `CODEX_API_KEY` and `OPENAI_API_KEY=aidev-placeholder-openai`; `claude-code` gets `ANTHROPIC_API_KEY=aidev-placeholder-anthropic`, `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1`, `DISABLE_AUTOUPDATER=1`, `DISABLE_TELEMETRY=1`.

### Interaction detection (FR-022)

- **Both**: standard input is an empty pipe, closed before the agent starts.
- **`claude-code`**: a `tool_use` of `AskUserQuestion` is an interaction request. A `permission_denials` entry for any other tool is recorded in the step's evidence and is not one.
- **`codex-cli`**: an approval-request or elicitation event is an interaction request.
- **Effect**: the controller sends `K` and the run stops with `chain_interaction_requested`.

## Images

- **Agent image**: reference `localhost/ai-dev-chain-agent:<ai-dev version>-<modules>`, where `<modules>` is the first 12 hexadecimal digits of the SHA-256 over the project's root `go.mod` and `go.sum`, or `nomod` without a `go.mod`. The developer builds it from `contrib/chain-image/Containerfile`, installed with ai-dev (research R-15), with the command `ai-dev chain plan` prints. The base is Debian slim by digest, with packages from a dated `snapshot.debian.org` source. The two executables come from their npm platform packages, downloaded by URL and verified against the SHA-512 integrity the Containerfile lists; npm and Node.js are not used and no package script runs.
- **Go toolchain** (owner's decision, 2026-12-28): the image holds Go 1.27.5 (BSD-3-Clause, tagged 2026-12-08) at `/usr/local/go`, from `go.dev/dl`, verified against these SHA-256 values, and the project's module cache at `/opt/go/mod`, both root-owned:
  - linux/amd64: `174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91`
  - linux/arm64: `6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb`
- **Project modules**: a build stage, discarded afterwards, runs `go mod download` on the project's `go.mod` and `go.sum`, which verifies every module against `go.sum`. The printed command passes `--ignorefile`, which admits only those two files, so no other project file enters the build. The image records the digest of both files at `/opt/ai-dev/modules.sha256`. A project with a `vendor/` directory uses it from the snapshot. A module without dependencies has no `go.sum`; the digest is then over `go.mod` alone. Not supported, each named by the documentation: private modules that need credentials in the build; a `go.work` or modules below the root (only the root module's dependencies are present); a `replace` by a local directory outside the snapshot, and one inside it whose own dependencies the root does not list; cgo and the race detector (the image has no C compiler). In those cases the image still builds, or the build names the module, and the agents may be unable to compile.
- **Contents checked** by `ai-dev chain plan`, in a created, never started, container: the digests of the two agents' executables and of `/usr/local/go/bin/go`; that `modules.sha256` matches the snapshot's `go.mod` and `go.sum` (`image_modules` when not); that the `go` line of `go.mod` is not newer than the image's Go (`go_version` when it is; `GOTOOLCHAIN=local` cannot fetch another); the absence of `git`, `ssh`, `podman`, `docker` and `ai-dev` from every directory of the image's `PATH`; no CA bundle.
- **Helper image**: `gcr.io/distroless/static-debian12` at the digest the release compiles in; pulled by the developer. It supplies the proxy's CA roots.
- **What the agents can and cannot run**: both can compile the project, vet it and run its tests; the reviewer does so on a read-only tree, with its cache and temporary files in its scratch space. The documentation states the limits: a project in another language gets no toolchain; a dependency the implementer adds cannot be downloaded, so that change does not compile in the run; tests that start Git fail, because agents have no Git (FR-002), and many of ai-dev's own do; a test that contacts an outside host through the proxy settings stops the run as `egress_rejected`. The instruction templates tell the agents all four, and to write build output under `/tmp`.
- **Test results are agent-observed**: ai-dev does not run or verify the tests, and no report presents an agent's claim about them as a fact.

## Resource limits (FR-034a)

Defaults bound in the plan: 2 CPUs; 6 GiB memory (no swap); 1,024 processes; 1 GiB workspace; 16 MiB per standard stream per step; the proxy caps above. Deadlines: implementation 60 min; review 30 min; each remediation 45 min; run 5 h: the longest sum of steps is 4 h, and six steps have 10 minutes each outside their deadline. Exceeding a limit stops the run with `chain_limit_exceeded`; a deadline, with `chain_deadline_exceeded`.

**Sizing**: compiling every test of this repository for Linux (2026-12-28, two packages at a time) used 224 MiB of build cache, 206 MiB of temporary files and at most 388 MiB in one process, so 1 GiB of each scratch space and 6 GiB in all leave room for larger projects.

**Memory of the host of the containers**: `podman machine init` gives 2 GiB by default, less than one agent container. The profile verification reads the total memory from `podman info` and refuses with `host_memory` below `memory_bytes` plus the proxy's 1 GiB plus 256 MiB for the system: 7.25 GiB with the defaults. The machine command that ai-dev prints asks for 8 GiB.

## Residual risks of the boundary

- The keys pass through the memory of the `podman` client, its connection to the machine on macOS, and the container monitor, all of them the developer's own processes.
- An escape from an agent container reaches the machine's kernel on macOS, or the host's on Linux, where the proxy also runs; user namespaces keep it from being the developer's identity on Linux.
- With Go in the image, an agent can compile programs from the snapshot, ai-dev included when the project is ai-dev itself. The image holds no ai-dev (FR-019), and such a program has only the container's reach: no trusted record, no repository, no terminal. A record it forges in the workspace is a governance change and stops the run (FR-024).
- Within the allowlist, an agent can still send project data to its provider (accepted, N1).
- A foreign credential that matches no pattern can travel in an allowed header's value, within its value rule, or in a body. It cannot authenticate the request: the proxy sets the only credential header.
