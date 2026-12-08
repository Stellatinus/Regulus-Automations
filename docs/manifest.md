# The manifest of an automation (provisional)

`automation.yaml`, as `tools/autoctl/manifest.go` checks it. **The format is provisional** and **Regulus' design wins** (Stellatinus/Regulus#476, #803): everything here is what this repository can check today, not what a hub can run (none can). Keys marked **proposed** are not agreed by the maintainer; they exist so a package can say what it needs and the store can show it.

## Keys

| Key | Required | What it is |
|---|---|---|
| `id`, `version` | yes | the id (directory name) and a SemVer version without a leading `v` |
| `title`, `description` | yes | `{en, it}`, at most 40 and 200 characters |
| `regulus` | yes | the Regulus versions it works with, such as `">=0.5.0"` |
| `parameters` | no | what the administrator sets when enabling it; typed: `string`, `boolean`, `number`, `schedule`, `app-list`, `node-list` |
| `requires` | no, **proposed** | what the automation touches and needs, below |
| `transfers` | no, **proposed** | what it moves between two of those, below |
| `trigger` | yes | exactly one of `schedule` or `event`, a non-empty string |
| `condition` | no | free for now |
| `actions` | yes | at least one `do: <area>.<name>` with a `with` map (names are placeholders: not checked against a list) |
| `permissions` | no | `id` and `{en, it}` description of each permission asked; the administrator approves them |

The only template is `{{ param.<name> }}` and the name must be declared. Unknown keys are refused.

## `requires` (proposed, Regulus-Automations#6, for Regulus#803)

The core holds the logic (the check when it is enabled and again when it runs, the start and the restore, the audit); this repository is only the store of packages, so a package **says** what it touches and the core **acts**. Each entry:

| Key | Values | Meaning |
|---|---|---|
| `kind` | `app`, `container`, `service`, `plugin` | the kind of thing |
| `id` | the thing's id, or `{{ param.<name> }}` | an `app` may come from a parameter of type `app-list` (one requirement per app chosen) or `string`; any other kind from a `string` parameter |
| `on` | `any` (default), `docker`, `role:<name>` | **a kind of node, never an address or a host name**: the core picks the node. Not allowed for a `plugin`: plugins are on the hubs only (Regulus#496) |
| `when-off` | `start` (default), `keep-state`, `fail` | what to do when the thing is stopped: start it and leave it running; start it, do the work and put it back as it was; fail the step with a message. A `plugin` can only `fail` (the core does not switch a plugin on by itself) |
| `name` | lower-case, digits, `_` | optional; needed only for a `transfers` entry to refer to it |

At most 16 entries, none repeated. **An unknown key is refused**, so a package cannot slip in an address.

## `transfers` (proposed)

What is moved between two named requirements, so the store can show it **before** an install:

```yaml
transfers:
  - what: file        # file or result
    from: downloader  # the name of a requires entry
    to: indexer
```

`from` and `to` must be different names declared in `requires`, and neither may be a plugin. The operation that moves data, its permission, step-up, size limits and audit are the core's (Regulus#803, point 3); nothing here says how.

## What the index carries

Each version in `index.json` has `requires` and `transfers` as lists (empty, never null), in the same words (`when_off` in JSON). The store can write "touches: app X, a node with Docker" from them. The index format is still a proposal (Regulus#475).

## Examples

- [`app-auto-update`](../automations/app-auto-update/automation.yaml): every chosen app, `keep-state`.
- [`disk-smart-tests`](../automations/disk-smart-tests/automation.yaml): the plugin `disks`.
- The file-moving case of Regulus#803 (an invented example) would read:

```yaml
requires:
  - { name: downloader, kind: app, id: file-downloader, on: any }
  - { name: indexer, kind: app, id: file-indexer, on: role:storage, when-off: keep-state }
transfers:
  - { what: file, from: downloader, to: indexer }
```

## What is not here

How the core finds a node of a kind, what it does when the restore fails, the remembered previous state, and the action and permission names: Regulus#803 and #476. When they are agreed, `manifest.go` changes to match, or to call Regulus' own check (the lesson of Stellatinus/Regulus-Apps#21: a copy of a design drifts from the parser).
