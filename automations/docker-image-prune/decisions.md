# Decisions of docker-image-prune

Each entry: **what was decided, why, and what follows from it.** Newest at the end. "Maintainer" means Giacomo Marra. **Proposed** means an agent wrote it and the maintainer has not agreed yet.

### Images only, never volumes or containers, and dry run first (2026-12-19, proposed)
**Decision:** `docker-image-prune` removes only unused Docker images; it never touches volumes, containers, `apt`/system packages, or build cache. `dry_run` defaults to `true` so the first run only reports what would be removed and how much space would be freed until the administrator confirms. **Why:** removing data or an image needed for a running app or rollback is destructive; this applies `SEC-4` (destructive actions need confirmation and a record), `UX-7` (confirm in proportion), `ECO-5` (never remove data by default or touch unmanaged workloads), and `UPD-8` (no unattended disruption). **Consequence:** an administrator must explicitly switch `dry_run` off (or confirm after reviewing the dry-run report) before images are deleted.

### The core owns what counts as "unused" (2026-12-19, proposed)
**Decision:** the automation asks the core (the apps manager) which images are needed by installed apps and by their previous versions when `keep_previous` is `true` (default), and never guesses from `docker ps`. `keep_days` defaults to `7` so recently pulled images are not removed. **Why:** `ARCH-6` / `ARCH-7` (one authoritative source per fact: the apps manager owns app and rollback state, not `docker ps`), `ECO-1` (core holds trust and runtime logic), and `docs/apps.md` (rollback requires the previous version's image). **Open:** the exact API/operation between the automation engine and the apps manager belongs to Regulus (#741, #288, #476).

### Targets nodes with Docker via `requires` and `when-off: fail` (2026-12-19, proposed)
**Decision:** `requires` names `kind: service`, `id: docker`, `on: docker`, `when-off: fail`, and `nodes` (`node-list`) defaults to empty (meaning every node with Docker). An error on one node does not stop the others (`NODE-8`). **Why:** `on: docker` uses a node kind rather than an address (`docs/manifest.md`, #6), and `when-off: fail` ensures the automation never starts Docker if the administrator stopped it (`UPD-6`). **Open:** if #803 defines a dedicated node capability requirement without naming `service: docker`, this entry changes.

### The action and permission names are placeholders (2026-12-19)
**Decision:** `docker.prune-images` is a placeholder action and permission name. **Why:** Regulus has not defined the automation actions or permissions (#476). **Consequence:** it changes when Regulus defines them; no hub can run this draft until then (`ENG-1`).
