# 011 · Agent Detection and Role Configuration

**English** · [Español](011-agent-detection-and-role-configuration.es.md)

Detects the catalog's agents installed on the machine (only by looking for their executable, without starting them), lets you choose which ones the project works with and which agent each role uses, and saves that in `.ai-dev/agents.json`. That file is meant to be versioned with the project, so the whole team uses the same assignment and its changes are reviewed in pull requests; ai-dev never adds or commits it.

```sh
ai-dev setup show                    # detected agents and current assignment (built_in or project)
ai-dev setup                         # wizard: choose agents, assign roles, confirm with "yes"
ai-dev setup apply --agent claude-code --agent codex-cli \
  --role specification=claude-code --role planning=claude-code \
  --role implementation=codex-cli --role review=claude-code --role remediation=codex-cli
```

- With a valid configuration, `ai-dev agent select` and `ai-dev workflow guide` use its assignment and report `source=project`. Without a configuration they behave as before, with `source=built_in`.
- An invalid configuration (malformed JSON, unknown fields, an agent outside the catalog, a role without an agent, a symbolic link…) gives `configuration_invalid` with each reason in `ai-dev setup show`, and there is never a silent fallback to the built-in assignment.
- The file arrives with cloned repositories, so it is treated as untrusted input: at most 64 KiB, strict JSON and only catalog identifiers and role names. It cannot name any executable, path or argument.
- Choosing agents does not restrict `ai-dev agent run`, which still runs any catalog agent named explicitly.
- `.ai-dev/config.json` belongs to 008 (Git strategy), and 011 neither reads nor writes it.
