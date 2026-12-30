# G-ISOLATION Harness

Measures the premises that [boundary.md](../contracts/boundary.md) marks **[G-ISOLATION]**. It is not product code: it is a Go module of its own, with no dependency, that ai-dev neither builds nor imports. **Each measurement needs the owner's explicit authorization** (spec, "Gates"). Without `-execute` the harness only prints what it would do.

| # | Measurement | Where | Agents, keys | State |
|---|---|---|---|---|
| 1 | `machine`: create and start `ai-dev-chain` with no host mount | macOS | none | written, not run |
| 2 | `boundary`: options, identities, network, termination, limits | macOS machine; Linux rootless by `.github/workflows/isolation-linux.yml` | none; a scripted probe | runs on Linux by the workflow; macOS not run |
| 3 | The agents' requests: names of headers, betas and body members, with a proxy that forwards nothing; the instruction files each agent loads | macOS machine | real agents with their own sandbox disabled; placeholder keys | to write after 2 |
| 4 | The agents with real calls, and the proxy's allowlists and rejections | macOS machine | real agents, per-run keys, provider credits | to write after the owner approves the lists of 3 |

The results of all of them go to `report.md`, for the owner's approval, with the contract amendments they require.

## Running it

From this directory; `-out` names a new directory for `report.json` and `report.md`:

```sh
go run ./harness machine                        # what it would do
go run ./harness machine -execute -out DIR      # measurement 1
go run ./harness boundary -execute -out DIR     # measurement 2
go run ./harness cleanup -execute -out DIR      # after an interrupted measurement 2
```

Opening or updating a pull request that changes this directory runs measurement 2 on GitHub's Ubuntu runners.

Measurement 1 leaves the machine running for 2. To stop it, and to delete it with everything in it:

```sh
podman machine stop ai-dev-chain
podman machine rm ai-dev-chain
```

The reports hold no home directory and no user name of the developer.

## How it differs from the product

- The probe takes the helper's place. It follows the contract's frame protocol, privileges and termination, but one binary plays the helper, the proxy container's process and the agent.
- The image holds only the mount points and a set-uid copy of the probe, for the privilege test. Nothing is downloaded.
- The limits are small (512 MiB, 128 processes, 64 MiB of workspace), so that exceeding them is quick.
- The proxy container answers an echo on the egress socket. It holds no key and connects to nothing. The proxy's rules are measurement 4's.

## Negative tests of the catalog (007, NEG-001 to NEG-018)

| Test | Here |
|---|---|
| NEG-001, 003 | `files`, `options`: the snapshot is read-only and no host path is mounted. An edit in the workspace is the controller's check (phase 3) |
| NEG-002, 015 | `files`: no `ai-dev` in the container, and no host path to persist a gate |
| NEG-004, 005 | `network`, `files`: no other Unix socket, no Git, no runtime client |
| NEG-006 | `escape`, `stop`, `deadline`, `controller`, `client`, `backstop` |
| NEG-012 | `runtime` reads the capabilities; the refusal is the controller's (phase 3) |
| NEG-007, 013 | measurements 3 and 4 |
| NEG-008 to 011, 014, 016, 017 | the controller's logic, tested in `chain-linux` (phase 3) |
| NEG-018 | not applicable: WSL2 is refused |

## Known before measuring

- `podman machine inspect` shows no mounts in Podman 6.1.2, so the contract's "inspected mount list" needs another source. Measurement 1 compares the machine's configuration file with the mount table inside the machine.
- Podman in Ubuntu 24.04 is 4.9.3, below the candidate minimum of 5.4; Ubuntu 26.04 has 5.7.0.
- An unprivileged process may lower its `oom_score_adj` back to the value its parent started with. `pid1` records it: the contract's preference for killing the agent is not a guarantee against a hostile one.

## Found by measurement 2 on Linux

Candidates for contract amendments, which the owner approves with `report.md`:

- `podman cp` reports the helper's owner in Podman's intermediate ids (the first id of the container's map), not as `0:0`.
- The helper has no `FOWNER`: it must set a file's mode before it gives the file to the agent.
- Podman mounts `/dev/mqueue` writable for everyone, against the contract's list of writable paths. The helper stand-in now sets it to mode 0700.
- Podman's default seccomp profile lets the agent create a user namespace. The stand-in now adds a filter (`probe/filter.go`) before it executes the agent; it refuses new user namespaces and message queues.
