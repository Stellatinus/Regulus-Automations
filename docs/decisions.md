# Decisions about the automations

Decisions that concern **every automation** of this repository, or the repository itself. A decision about **one** automation is in its own `automations/<id>/decisions.md`. The design of automations is Regulus' (#475, #476); this file only records what was decided *here*. If a decision here contradicts Regulus, one of them is a bug.

Each entry: **what was decided, why, and what follows.** "Maintainer" means Giacomo Marra. **Proposed** means an agent wrote it and the maintainer has not agreed.

## The repository

### The repository copies the structure of Regulus-Plugins (2026-11-29, maintainer)
**Decision:** the same layout, rules, workflows and release model: a directory per automation, a tag per release (`automation/<id>/v<version>`), a signed index on GitHub Pages, `main` the only long-lived branch. **Why:** one way to publish things; each repository keeps its own signing identity. **Consequence:** the tool is `autoctl`; the scripts and workflows are the plugins' renamed. An automation is text, so nothing is built and there is one package for every architecture.

### The format of an automation is provisional (2026-11-29)
**Decision:** `tools/autoctl/manifest.go` checks the smallest structure the first automation needs: `id`, `version`, `title` and `description` in English and Italian, `regulus` (a version range), `parameters` (typed: `string`, `boolean`, `number`, `schedule`, `app-list`, `node-list`), exactly one `trigger` (`schedule` or `event`, a non-empty string), an optional `condition`, at least one `action` (`do: <area>.<name>` and `with`) and `permissions` with texts in both languages. The only template is `{{ param.<name> }}` and the name must be declared. Unknown keys are refused. **Why:** the repository needs something to check, but Regulus has designed none: its designer keeps drafts that do not run (#476). **Consequence:** names of triggers, events, actions and permissions are **not** checked against a list, because the list is Regulus' to define; the format will change, and every automation here is a draft until then. No hub can run any of them.

### Automations may touch several nodes; the logic is in Regulus, this repository is only the store (2026-12-06, proposed)
**Decision (maintainer, proposed):** an automation can touch nodes it does not run on, and for each thing it needs (an app, a container, a service, a plugin) the package states what to do when it is off: **start it**, **keep the state** (start, work, put it back) or **fail**. **The runtime, the checks and the audit are in Regulus** (Stellatinus/Regulus#803, with the designer #476); **nothing of a runtime lives here**: a package only *declares* what it touches and needs, so one place holds trust and audit. **Open:** the manifest keys, how `autoctl` validates them against the core's rules and how the index carries them: [#6](https://github.com/Stellatinus/Regulus-Automations/issues/6). An automation made in Regulus's designer may be **proposed** to this repository as a prepared issue the person submits (Regulus#798).

## Open

- **The format, the engine, the actions and the permission names** (Regulus#476, #475): everything above.
- **Repository settings** (Stellatinus/Regulus-Automations#1): not set.
- **Who may publish an automation, and what an installed automation may do**, the trust question: an automation acts on servers, as a plugin does, so the third-party question of Regulus-Plugins#3 applies; none is designed.
- **Features go in the verification lists** (`docs/verified-systems.md` in Regulus) when the engine exists.
