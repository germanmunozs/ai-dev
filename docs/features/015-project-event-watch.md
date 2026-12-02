# 015 · Project Event Watch

**English** · [Español](015-project-event-watch.es.md)

**`ai-dev watch [--format text|json] [--feature ID]… [--debounce D] [--heartbeat D] [--environment-interval D] [--once]`** observes the project and reports each change as it happens. It is read-only and runs until it is stopped. A graphical client, an editor or a script keeps it running instead of polling the other commands.

- **The first event is a snapshot:** every feature with its state, artifacts and next step, the agents and the role assignment, and the environment checks. Its `state`, `next`, `setup` and `environment` objects are exactly what `workflow state`, `workflow next`, `setup show` and `doctor` print with `--format json`.
- **Then one event for each result that changes,** after a debounce of `--debounce` (250 ms by default, 50 ms to 5 s) that starts at the first change:
  - `workflow_state_changed`, `artifacts_changed` and `next_step_changed`, for a feature;
  - `feature_added` and `feature_removed`, for a directory under `specs/`;
  - `agents_config_changed`, when `.ai-dev/agents.json` or an agent's availability changes;
  - `environment_changed`, with only the checks that changed, evaluated again every `--environment-interval` (60 s by default; `0` never);
  - `heartbeat`, every `--heartbeat` (15 s by default).
- **Events inform; they never approve.** `workflow_state_changed` reports the new state with the outcome of `workflow state`, never a Human Gate outcome. It carries the decision as recorded (`human_gate`) only when a new history entry appeared and leads to that state. A state changed by hand, by `git checkout` or by `git pull` carries `"human_gate": null`.
- **Contract `ai-dev.watch/v1`:** one JSON object per line, with `schema_version`, `seq` (1, 2, 3… for each emitted event), `type`, `time` (UTC), `project` and `data`. New members and event types may be added within v1, and clients must ignore what they do not know. The complete contract is in [`specs/015-watch/contracts/watch.md`](../../specs/015-watch/contracts/watch.md).

  ```json
  {"schema_version":"ai-dev.watch/v1","seq":3,"type":"workflow_state_changed","time":"2026-11-26T10:02:08.120Z","project":"/Users/ana/dev/app","data":{"feature":"004-login","from":"implemented","to":"approved","outcome":"state_reported","state":{"feature_id":"004-login","state":"approved","terminal":true,"outcome":"state_reported"},"human_gate":{"decision":"approval","approver":"ana@example.com","from_state":"implemented","to_state":"approved","decided_at":"2026-11-25T14:32:07Z","reason":"Revisado"}}}
  ```

- **Recovery:** after `resync_required`, or after starting `watch` again, replace all the state you hold with the snapshot that follows. While the client does not read, at most 1,000 events wait; beyond that they are discarded, and once it reads again `resync_required` and a new snapshot follow.
- **Detecting support:** `ai-dev watch --help` succeeds only in versions that include Feature 015 (`ai-dev version`). With older versions, clients keep polling.
- **Ending:**

  | Event or case | Exit code |
  |---|---|
  | `SIGINT` or `SIGTERM`: `watch_stopped` with `signal` (waiting at most 2 s for a client that does not read) | 0 |
  | `--once`: the snapshot only, on any platform | 0 |
  | `watch_stopped` with `project_gone` (the project directory was removed or moved) or `watch_unavailable` | 1 |
  | `watch_stopped` with `internal_error`; standard output closed | 2 |

- **Platforms and limits:** kqueue on macOS and inotify on Linux, through Go's standard library; other platforms report `watch_unavailable`. When Linux's `fs.inotify.max_user_watches` or `fs.inotify.max_user_instances`, or the open-file limit on macOS, is reached, `watch_stopped` names the limit and how to raise it.
- **Read-only:** `watch` writes, locks and renames nothing, and the only process it starts is the doctor check's `git rev-parse --is-inside-work-tree`. Events carry metadata only (presence, size and modification time), never the content of an artifact. In text format, every name that comes from the project is quoted as in the other reports.
