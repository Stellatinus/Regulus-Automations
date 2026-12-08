# Decisions of disk-smart-tests

Each entry: **what was decided, why, and what follows from it.** Newest at the end. "Maintainer" means Giacomo Marra. **Proposed** means an agent wrote it and the maintainer has not agreed yet.

### It is an automation that requires the Disks plugin, and is offered, never installed silently (2026-12-06, maintainer)
**Decision:** the schedule of S.M.A.R.T. tests is an automation, not code in the Disks plugin. It requires the plugin, and the store offers it (*Add*) when the plugin is installed. **Why:** the plugin knows the disks and starts a test; *when* is what an automation is for, and a plugin must work with no automation. **Consequence:** Regulus needs "an automation requires a plugin" and "a plugin suggests an automation" (Stellatinus/Regulus#689); until then nothing offers it.

### One operation for a hand-started test and a scheduled one (2026-12-06, maintainer)
**Decision:** the Disks tab's test buttons and this automation call the same operation. **Why:** one place decides what a test is and what is never allowed (no destructive test). **Consequence:** the action name `disks.smart-test` is a placeholder for that operation; the Disks plugin and the core define it.

### One trigger, so "extended" is every Nth run (2026-12-08, proposed)
**Decision:** the manifest has one trigger, so one `schedule`; the extended test is a parameter, `extended_every` (default 4, about monthly), not a second schedule. **Why:** the format allows exactly one trigger, and two automations for one job would be two things to install and explain. **Open:** a list of triggers would let "short weekly, extended monthly" be two schedules; that is a question for the designer (Regulus#476), not for this repository.

### Defaults protect the disks (2026-12-08, proposed)
**Decision:** weekly at 03:00, at most one disk at a time per server, `servers` empty means all. **Why:** a test reads the whole disk; the busiest hour must be avoided and a server with many disks must not read them all at once. **Consequence:** none of this is checked against a real disk.

### What it does with a result (2026-12-08, proposed)
**Decision:** a result is stored with the disk's **identity key** (so it follows the disk between servers) and a failed test raises an alert. **Why:** the Disks plugin already keys disks by identity and moves between servers (its README). **Open:** where the history lives (the S.M.A.R.T. collection and its table are Regulus#149, not built) and how the alert condition is named (Regulus' alerts, `docs/alerts.md`).

### Dependencies and the draft (2026-12-08)
It needs the node operation of Stellatinus/Regulus#673 and the S.M.A.R.T. collection of #149; no hub runs an automation (#476, #803). Release `0.1.0-alpha.1` only when a hub can read it and the Disks plugin can start a test.
