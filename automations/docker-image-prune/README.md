# docker-image-prune

**Draft. No hub can run it yet**: the automation engine and the format of an automation are not designed (Stellatinus/Regulus#476, #803), and the node operation and apps-manager image inventory are not built yet (Regulus#741, #288). Nothing here has run on a node.

Images of old app versions pile up on a node after updates and fill the disk. This automation removes **unused Docker images** on a schedule on nodes with Docker. **Images only: never volumes, never containers, never an image an installed app (or a rollback) still needs.**

## What it does

On `schedule` (default: Sundays at 03:00, the hub's time zone), on each node in `nodes` (none chosen: every node with Docker):

1. asks the core (the apps manager) for the list of images that installed apps — and, when `keep_previous` is true, their previous versions for rollback (`docs/apps.md`) — still need;
2. skips any image needed by an installed app, needed for rollback, used by a container, or younger than `keep_days` days (default `7`);
3. if `dry_run` is true (default `true` for the first run until the administrator confirms), only reports which images would be removed and how much space would be freed;
4. otherwise removes only those unused images and reports the space freed per node.

An error on one node does not stop the others. It is not an `apt` or system cleanup, and it does not prune build cache.

## What it asks for

- The **requirement** `service docker` on `on: docker` with `when-off: fail` (proposed key `requires`, see [`docs/manifest.md`](../../docs/manifest.md)): it only targets nodes with Docker and never starts Docker if it is stopped.
- The permission `docker.prune-images` (a placeholder name), shown to the administrator when it is installed.
- Five parameters set when it is enabled: `schedule`, `nodes`, `keep_days`, `keep_previous`, and `dry_run`.

## What the manifest cannot say

These are the behaviours of the engine and of the core's `docker.prune-images` operation, **requirements for Regulus**, and the `[Test]` issue written when the engine exists must check each:

- **the core owns the definition of "unused"**: the automation must ask the apps manager which images are needed (installed apps and rollback targets), never guess from `docker ps`;
- **images only**: never remove volumes, never remove containers, and never prune `apt`/system packages or build cache;
- **dry run first**: the first run only reports what it would remove and how much space it would free, until the administrator confirms;
- **per-node reporting and isolation**: report the space freed per node; an error on one node does not stop the others;
- **unmanaged containers**: respect `ECO-5` (containers Regulus did not create are never modified, and their images are never removed).

## How to try it

You cannot, yet. `make check` validates the manifest against `tools/autoctl/manifest.go`, which is a guess at the format (README of the repository).
