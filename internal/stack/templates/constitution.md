# {{.Name}} Constitution

This constitution governs how people and AI coding agents work on {{.Name}}.
It was created by `ai-dev new`; amend it to fit the project.

## Core Principles

### I. Specification First

Every significant change proceeds through specification, plan, tasks and
implementation, kept in this repository and aligned with each other.

### II. Testable by Design

Every change comes with automated tests of its behavior and of its important
failure cases. The project's build, test and lint commands pass before a
change is merged.

### III. Cross-Agent Review

Work produced by an AI coding agent gets a cross-agent review before it is
merged: another agent, or a person, reviews it against the specification,
plan, tasks and this constitution, and the review records the implementing
and the reviewing agents.

### IV. Security by Design

Secrets, credentials and private keys are never committed. Inputs are
validated at trust boundaries, and dependencies are pinned and kept current.

### V. Human Authority

People decide on scope, architecture, merges and releases. Agents surface
assumptions, risks and irreversible actions for a person to decide.

## Governance

This constitution is amended through version-controlled changes that a
person approves; each amendment raises the version.

**Version**: 1.0.0 | **Ratified**: {{.CreatedOn}} | **Last Amended**: {{.CreatedOn}}
