# app-auto-update

**Draft. No hub can run it yet**: the automation engine and the format of an automation are not designed (Stellatinus/Regulus#476), and the apps it updates are not built either (Regulus#288, #495).

It is the automation behind "update my apps automatically" in Regulus-Apps. **It is installed the first time an administrator turns automatic updates on for any app, and the administrator is told before that happens** (the warning is Regulus' to draw; its text and the flow are in Regulus-Apps' `docs/decisions.md`, "Automatic updates").

## What it does

On the schedule in `window` (default: Sundays at 04:00, the hub's time zone), for each app in `apps`:

1. looks for a **newer manifest version in the catalog** of the app's channel;
2. if there is one and it asks for **no new permission or resource**, applies it, with the rollback of `docs/apps.md` (the old definition is restored if the app is not healthy within its check period);
3. otherwise leaves the app as it is and raises a **notice**.

It never applies a new digest of an unchanged version (an image that changes under the same tag is a notice, not an install), never moves an app to a less stable channel, and never retries a failed update in a loop.

## What it asks for

The permission `apps.update`, shown to the administrator when it is installed. It sets two parameters: `apps` (which apps) and `window` (when).

## How to try it

You cannot, yet. `make check` validates the manifest against `tools/autoctl/manifest.go`, which is a guess at the format (README of the repository).
