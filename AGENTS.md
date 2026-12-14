# Notes for AI coding agents

## Principles come first

[`docs/principles.md` in Regulus](https://github.com/Stellatinus/Regulus/blob/main/docs/principles.md) is binding on this repository too: it is the single source of truth for the whole Regulus ecosystem (Regulus, Regulus-Apps, Regulus-Automations, Regulus-Plugins). Read it before anything else.

- Nothing here (an automation, a workflow, a script, a decision) may contradict it. Cite the principles you apply by id (for example `ECO-3`) in the decision and the pull request.
- If a task cannot be done without contradicting a principle, stop and ask the maintainer; do not work around it or add a local exception.
- It is changed only in Regulus, and only with the maintainer's explicit approval (Stellatinus/Regulus#980). Never propose an edit of it from this repository.

## This repository

This repository holds **only automations** and what builds and releases them. The automation engine, the designer, the store client and the manifest parser are in [Stellatinus/Regulus](https://github.com/Stellatinus/Regulus); do not add them here.

Read before starting, in Regulus: `AGENTS.md`, `CONTRIBUTING.md`, `docs/ui-and-apps-direction.md` and `docs/design-system.md` (the Automations page), and issues #475 and #476 (the repository and the designer, both still open designs). Then this repository's `README.md`.

- **The format of an automation is provisional.** Do not add keys, trigger names or action names beyond what `tools/autoctl/manifest.go` checks until Regulus designs them (#476); an automation that needs one is a reason to open or update that design issue, not to invent it here. The only proposed keys are `requires` and `transfers` ([`docs/manifest.md`](docs/manifest.md), issue #6, for Regulus#803): they are proposals, marked so, and change with that design.
- One pull request per issue, `Closes #N`, English only, Conventional Commits. Issues about the engine, the designer or the store belong in Regulus; issues about an automation or this repository's CI belong here.
- Never delete or move a release or a tag. Do not say a part is verified unless it ran: the workflows have not run on GitHub, and **no hub can run an automation yet**.
- Before pushing, run `make test`, `make check` and `make lint`. `scripts/check-github-settings.sh` (read-only) says which repository settings are in place. Every action in a workflow is pinned to a commit (`scripts/pin-actions.sh --check`).
- **A new automation directory, a draft too, needs these in the same pull request:** a row in `automations/README.md` (`scripts/check-automation-list.sh` fails without it), its own `README.md`, `CHANGELOG.md` and `decisions.md`, and a label and a milestone named after its id (`scripts/setup-github.sh`; list what is missing in the pull request if you cannot run it).
- Write decisions down where they apply (`automations/<id>/decisions.md`, `docs/decisions.md`; design decisions in Regulus). If you learn something that matters and it is not written down, add it in the same pull request.
- An automation never carries a secret and never grants itself a permission: it lists `permissions` and the administrator approves them.
