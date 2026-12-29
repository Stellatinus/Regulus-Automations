# app-auto-update

**Draft. No hub can run it yet**: the automation engine and the format of an automation are not designed (Stellatinus/Regulus#476), and the apps it updates are not built either (Regulus#288, #495).

It is the automation behind "update my apps automatically" in Regulus-Apps. **It is installed the first time an administrator turns automatic updates on for any app, and the administrator is told before that happens** (the warning is Regulus' to draw; its text and the flow are in Regulus-Apps' `docs/decisions.md`, "Automatic updates").

## What it does

On the schedule in `window` (default: Sundays at 04:00, the hub's time zone), for each app in `apps`:

1. checks whether the app requires confirmation before updating (the effective per-app setting: the catalog's default, changeable per app by the administrator on the Apps page); if so, **skips the app entirely** (not updated, not retried, not half-updated) and records which apps were skipped and why;
2. looks for a **newer manifest version in the catalog** of the app's channel;
3. if there is one and it asks for **no new permission or resource**, applies it, with the rollback of `docs/apps.md` (the old definition is restored if the app is not healthy within its check period);
4. otherwise leaves the app as it is and raises a **notice**.

It never applies a new digest of an unchanged version (an image that changes under the same tag is a notice, not an install), never moves an app to a less stable channel, and never retries a failed update in a loop.

An app that is **stopped** when its turn comes is **started for the update, checked, and stopped again** (`when-off: keep-state`, the model of Stellatinus/Regulus#803): the automation never leaves running what the administrator had stopped, and a stopped app is still brought up to date. An app on **another server** is updated there; the manifest never names a server.

## What it asks for

- The permission `apps.update`, shown to the administrator when it is installed.
- The **requirement** `app` for each app in `apps`, with the policy `keep-state` (proposed key `requires`, see [`docs/manifest.md`](../../docs/manifest.md)).
- Three parameters set when it is enabled: `apps` (which apps), `window` (when), and `min_channel` (`alpha`, `beta`, or `stable`; default `stable`).

## What the manifest cannot say

These are the behaviours of the engine that runs the `apps.update` action, **requirements for Regulus** (Stellatinus/Regulus#587), and the `[Test]` issue written when the engine exists must check each:

- **skip apps that require confirmation before updating**: read the effective per-app setting (store default, changeable by the administrator on the Apps page), skip the app completely (not updated, not retried, not half-updated), and record in the run which apps were skipped and why (to be tested with one such app and one normal app in the same window when the engine exists);
- apply a **newer manifest version** only; a new digest of the same version is a notice, never an install;
- never move an app to a **less stable channel**;
- never apply an update that asks for a **new permission or resource**: it is a notice;
- **roll back** when the app is not healthy within its check period, and restore the state it was in (a stopped app is stopped again, also after a rollback);
- **no retry loop**: a failed update waits for the next window;
- when one app fails, the others of the same run still go on.

## How to try it

You cannot, yet. `make check` validates the manifest against `tools/autoctl/manifest.go`, which is a guess at the format (README of the repository).
