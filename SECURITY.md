# Security policy

**English** · [Español](SECURITY.es.md)

## Supported versions

Vulnerabilities are fixed only in the latest published release (currently the 0.7.x series) and in the `dev` branch, the active development line. While the major version is 0, a fix ships in a new release and is not backported to earlier versions.

Supported platforms: macOS and Linux, and from v0.8.0 native Windows (10 22H2 or later, 11, Server 2022 or later, on local NTFS), amd64 and arm64 ([020](docs/features/020-windows-native.md)).

## Reporting a vulnerability

**Do not open a public issue or pull request to report a vulnerability.**

Report it privately with the **Report a vulnerability** form on the repository's [Security](https://github.com/germanmunozs/ai-dev/security) tab (GitHub private vulnerability reporting).

If you can, include:
- the affected version (`ai-dev version --format json`), the operating system and the filesystem;
- the minimal steps to reproduce it;
- the impact you observed or expect.

Do not include real credentials, tokens or personal data in the report.

The maintainer will acknowledge the report and coordinate the fix and the disclosure date with you. The project is maintained by one person, so there are no guaranteed response times.

## Scope

Of particular interest are failures of the guarantees described in the [security model](docs/security-model.md#security-model):
- an automatic signal that grants authority, approves or mutates without an explicit human approval;
- a Git mutation without the confirmed plan and its issued authorization (`MutationPermit`);
- running hooks, a shell or network access from the Git invocations;
- credentials or secrets that appear in the output or in the durable records;
- paths that follow symbolic links, or writes outside the project or the state store;
- text reports that, pasted into a shell, run or expand anything;
- a partial success reported as success, instead of a typed refusal;
- in the cockpit (`ai-dev tui`), an escape sequence, OSC or bidirectional control that reaches the terminal unescaped, or an action that runs without the review and explicit confirmation;
- in Neovim (`ai-dev open` and the plugin in `nvim/`), a file name, selection or instruction that is expanded by Ex or by a shell, read as an option or split; a `$NVIM` endpoint that is not a socket of the user and is still used; text that reaches the screen unescaped; or an agent run or decision without the preview and explicit confirmation;
- in `ai-dev watch`, a write, lock or rename in the project, or a process other than the doctor check's `git rev-parse`; an event that carries a Human Gate outcome, or presents a change without a recorded decision as one; the content of an artifact in an event; or, in text format, a name that reaches the terminal unescaped;
- in `ai-dev advise`, a write outside `advise apply`, or a process other than its Git reads and the `--ask` agent; a remote URL or credential in any output or plan; a template that copies project text, relaxes an agent's permissions or fetches an unpinned package; or an `advise apply` that writes without the confirmed digest, outside the project, inside `.git`, through a symbolic link, or to a target that changed since the plan;
- in `ai-dev new`, a write before the plan digest is typed other than the plan file, or into the target other than the final rename; a generated `.git`, link or special file that reaches the target; a harness file that replaces or merges with a generated one; a metadata value read as an option or by a shell; an automatic acceptance other than the two the plan shows; or a Git repository, agent configuration or Workflow record created by `ai-dev new` itself;
- in `ai-dev update` and the new-version notice, a request to a host other than GitHub's release hosts or over plain HTTP; a request that carries a credential, cookie, path or environment value; a release source changed by the environment; an installed file replaced before the checksum, the attestation (when `gh` is installed) and the version are verified, or left partial; response text that reaches the terminal unescaped; or a command whose output or exit code changes because of the notice;
- on Windows, an instruction or value that reaches `cmd.exe` parsing; a per-person state directory that another user can open, or one that is accepted although it grants another user access; a junction or other reparse point that is followed where a symbolic link is refused; a `$NVIM` pipe that is not the user's and is still used; or a process an interrupted command started that keeps running;
- a vulnerability in a third-party dependency (Bubble Tea, Lip Gloss and their modules) that is reachable from ai-dev.

Out of scope are the [known limitations](docs/known-limitations.md#known-limitations) and the accepted residual risks documented in the specifications (for example REC-06, REC-07 and DUR-01 in [`specs/008-git-management`](specs/008-git-management/)).

**`$NVIM` trust model (Feature 014).** `ai-dev open` trusts `$NVIM` only as far as these checks go: an absolute path whose `Lstat` reports a socket owned by the current user, and a peer that answers Neovim's API with version 0.11.7 or later. A process that can change `$NVIM` already runs as the user. The peer's credentials after connecting are not checked, since the standard library has no portable call for them on macOS; replacing the socket between the check and the connection needs write access to the user's own socket directory ([R-03](specs/014-neovim-integration/research.md)). The file is opened with a constant Lua chunk that receives the path as an argument and calls `nvim_cmd` with file-name expansion off, so `%`, `#` and backquotes in a name are never expanded or run ([R-02](specs/014-neovim-integration/research.md)). On Windows, `$NVIM` must be a local `\\.\pipe\…` path; the pipe is opened at identification level, and both its owner and the process serving it must be the current user ([R-16](specs/020-windows-native/research.md)).

**Agent extensions (Feature 016).** The templates of `ai-dev advise` are closed tables: their parameters come from fixed sets, never from project text. `advise apply` writes only the files of a plan whose digest the developer confirmed, made for the directory it runs in, and only targets the built-in rules plan again for the project as it is; it writes inside an `os.Root` of the project and stages nothing. A process running in the project at the same time that swaps a directory for a link between apply's last check and its write is an accepted residual risk ([R-09](specs/016-agent-extension-advisor/research.md)): such a process can already write anywhere in the project. A hook or MCP entry it creates runs with the developer's permissions every time the agent triggers it, and the authority-files hook guards only the agent's edit tools, not its shell commands. What an agent does under `--ask` is outside ai-dev's control.

**Project generators (Feature 017).** `ai-dev new` runs each ecosystem's official generator, which you install yourself, with your permissions and your environment plus fixed variables that disable colour and prompts, as agents run (002). Its output is untrusted: before anything reaches the target, ai-dev refuses a `.git` directory, a symbolic link, a special file or an output over its size limits, and a harness file that collides with a generated one. What a generator does outside its staging folder cannot be prevented without a sandbox; read the plan's command lines before you type its digest. Generators downloaded at run time are pinned (`create-vite@9.4.0`, Django through `uvx`, Maven's archetype plugin), and only two prompts are accepted automatically, each shown in the plan: npm's download prompt for the pinned create-vite, and Spec Kit's not-empty confirmation in a staging folder that holds only the base constitution ([R-03](specs/017-project-initializer/research.md)).

## Third-party dependencies

Dependencies are pinned by version and checksum in `go.mod` and `go.sum`. The newest version published at least 14 days earlier is chosen, and govulncheck runs on every CI run. The full policy is in the [README](docs/development.md#third-party-dependencies).
