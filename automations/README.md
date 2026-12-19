# The automations

Every directory under `automations/` is an automation, and every automation is listed here, **drafts included** (a draft is a directory with no tag: it is in no index). `scripts/check-automation-list.sh` fails CI when a directory is missing from this table or the table names one that does not exist.

| Automation | What it is | State | Label |
|---|---|---|---|
| [app-auto-update](app-auto-update/README.md) | Updates the apps an administrator chose, inside the maintenance window the administrator chose. Installed the first time automatic updates are turned on for an app (the administrator is told). Issue #2 | draft, `0.1.0-alpha.1`, manifest only, no tag; **no hub can run it** (the engine and the format are not designed) | `app-auto-update` |
| [disk-smart-tests](disk-smart-tests/README.md) | Starts the S.M.A.R.T. tests of the disks of the servers on a schedule, keeps the results with the disk's identity and raises an alert when one fails. **Requires the Disks plugin**; offered when the plugin is installed, never installed silently. Issue #5 | draft, `0.1.0-alpha.1`, manifest only, no tag; **no hub can run it** (the engine, the format, node commands and the S.M.A.R.T. collection are not built) | `disk-smart-tests` |
| [docker-image-prune](docker-image-prune/README.md) | Removes unused Docker images on a schedule on Docker nodes, never volumes or containers, and keeps images needed by installed apps and rollbacks. Issue #11 | draft, `0.1.0-alpha.1`, manifest only, no tag; **no hub can run it** (the engine, the format, and the node image list are not built) | `docker-image-prune` |

To add an automation: create `automations/<id>/` with `automation.yaml`, `README.md`, `CHANGELOG.md` and `decisions.md`, add its row here, and create its label and milestone (`scripts/setup-github.sh`).
