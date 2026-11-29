# Decisions of app-auto-update

Each entry: **what was decided, why, and what follows from it.** Newest at the end. "Maintainer" means Giacomo Marra. **Proposed** means an agent wrote it and the maintainer has not agreed yet.

### It is an automation, installed on first use, and the administrator is told (2026-11-29, maintainer)
**Decision:** automatic updates of apps are this automation, not code in the apps manager. It is installed when automatic updates are first turned on for any app, after a warning to the administrator. **Why:** one visible, removable mechanism for what runs by itself. **Consequence:** Regulus needs to install an automation from the store as a side effect of an Apps setting (Stellatinus/Regulus issue "Apps: turn automatic updates on, and install app-auto-update after a warning"); until then there is nothing to install.

### Its two parameters are the whole configuration (2026-11-29, proposed)
**Decision:** `apps` (an app list) and `window` (a cron expression) are the only settings; the Apps page writes them and the per-app `automatic` mode of `docs/apps.md` is "the app is in `apps`". **Why:** one source of truth; see Regulus-Apps' `docs/decisions.md`. **Open:** one window for all apps, or one per app (this manifest has one; a per-app window is a list of pairs and a different parameter type).

### What it never does (2026-11-29, proposed)
**Decision:** no new digest of the same version, no less stable channel, no update that asks for a new permission or resource, no retry loop. **Why:** the rules of `docs/apps.md` ("a new digest of an old tag is a notice, not an install") and the principle that an update must not widen what an app may do without an administrator. **Consequence:** these are behaviours of the engine that runs the `apps.update` action, not of the manifest: the manifest cannot express them, so Regulus must implement them and the verification list must test them.

### The action and permission names are placeholders (2026-11-29)
**Decision:** `apps.update` is a name chosen here so the manifest has one. **Why:** Regulus has not defined the actions an automation can call. **Consequence:** it changes when Regulus designs them (#476); this is the only place that names it.
