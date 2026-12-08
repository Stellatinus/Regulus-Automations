# disk-smart-tests

**Draft. No hub can run it yet**: the automation engine and the format of an automation are not designed (Stellatinus/Regulus#476, #803), the disks' S.M.A.R.T. data is not collected (Regulus#149) and a hub cannot yet send a command to a node (Regulus#673). Nothing here has run on a disk.

It starts the **S.M.A.R.T. tests of the disks** of your servers on a schedule and keeps their results, so a disk that is going bad is seen before it fails. It **requires the Disks plugin** ([Regulus-Plugins](https://github.com/Stellatinus/Regulus-Plugins), id `disks`): the plugin knows the disks and is the one that starts a test; this automation only decides **when**.

It is **offered when the Disks plugin is installed** (an *Add* button; never installed silently, Regulus#689). A person can also start a test by hand from the Disks tab: both ways use the **same operation**, so one place decides what a test is and what is never allowed.

## What it does

On the `schedule` (default: Sundays at 03:00, the hub's time zone), for each disk of the chosen `servers` (none chosen: all):

1. starts a **short** test, or an **extended** one on every `extended_every`-th run (default 4: about once a month; `0`: never), at most `max_parallel` disks at a time on one server (default 1);
2. when a test ends, stores the result with the disk's **identity** (so it follows the disk when it moves between servers);
3. raises an **alert** when a test fails.

## What it skips, and what it never does

It **skips**, and says so in the run's log: a disk that is not present now, a virtual disk with no S.M.A.R.T., a disk already under test, and a server that is down.

It **never** starts a destructive test (the selective and the conveyance tests that write, or any test that is not read-only), never starts more than `max_parallel` on a server, and never retries a failed start in a loop.

These are behaviours of the engine and of the Disks plugin's operation, **not of the manifest**: it cannot say them. They are requirements for Regulus (and the `[Test]` issue written when the engine exists must check each).

## What it asks for

- The **requirement** `plugin disks` (proposed key `requires`, see [`docs/manifest.md`](../../docs/manifest.md)): it cannot be enabled, or stay enabled, without the plugin; the store says so before the plugin is removed.
- The permission `disks.smart-test` (a placeholder name), shown to the administrator when it is installed.
- Four parameters set when it is enabled: `servers`, `schedule`, `extended_every`, `max_parallel`.

## How to try it

You cannot, yet. `make check` validates the manifest against `tools/autoctl/manifest.go`, which is a guess at the format (README of the repository).
