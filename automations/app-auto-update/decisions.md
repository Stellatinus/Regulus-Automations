# Decisions of app-auto-update

Each entry: **what was decided, why, and what follows from it.** Newest at the end. "Maintainer" means Giacomo Marra. **Proposed** means an agent wrote it and the maintainer has not agreed yet.

### It is an automation, installed on first use, and the administrator is told (2026-11-29, maintainer)
**Decision:** automatic updates of apps are this automation, not code in the apps manager. It is installed when automatic updates are first turned on for any app, after a warning to the administrator. **Why:** one visible, removable mechanism for what runs by itself. **Consequence:** Regulus needs to install an automation from the store as a side effect of an Apps setting (Stellatinus/Regulus issue "Apps: turn automatic updates on, and install app-auto-update after a warning"); until then there is nothing to install.

### Its two parameters are the whole configuration (2026-11-29, proposed)
**Decision:** `apps` (an app list) and `window` (a cron expression) are the only settings; the Apps page writes them and the per-app `automatic` mode of `docs/apps.md` is "the app is in `apps`". **Why:** one source of truth; see Regulus-Apps' `docs/decisions.md`. **Open:** *(closed below, 2026-12-08)*.

### What it never does (2026-11-29, proposed)
**Decision:** no new digest of the same version, no less stable channel, no update that asks for a new permission or resource, no retry loop. **Why:** the rules of `docs/apps.md` ("a new digest of an old tag is a notice, not an install") and the principle that an update must not widen what an app may do without an administrator. **Consequence:** these are behaviours of the engine that runs the `apps.update` action, not of the manifest: the manifest cannot express them, so Regulus must implement them and the verification list must test them.

### The action and permission names are placeholders (2026-11-29)
**Decision:** `apps.update` is a name chosen here so the manifest has one. **Why:** Regulus has not defined the actions an automation can call. **Consequence:** it changes when Regulus designs them (#476); this is the only place that names it.

### One window for all apps (2026-12-08, proposed)
**Decision:** one `window` for every app in `apps`. **Why:** the Apps page as written in Stellatinus/Regulus#587 has "an automatic-update switch per app and **one window**"; a window per app is a list of pairs, a different parameter type the format does not have, and a reason to need the designer (#476) first. **Consequence:** a person who wants an app updated at another hour cannot, for now; if that is wanted it is a new parameter type and a new version of this automation. Closes the open point of the first draft.

### A stopped app is started for the update and put back (2026-12-08, proposed)
**Decision:** the `requires` of this automation names the chosen apps with `when-off: keep-state`. **Why:** Stellatinus/Regulus#803 (2026-12-06) says an automation that starts or restarts apps while updating is a case of its model, and the rollback of `docs/apps.md` needs the app running to judge whether it is healthy; the other policies are worse here: `start` would leave running an app the administrator stopped, and `fail` would never update a stopped app. **Consequence:** the manifest declares it; the core does the start and the restore (a restart of the hub in the middle must not leave the app running; that is #803's to design). If #803 chooses other names or another default, this entry changes.

### The behaviours the manifest cannot say are listed in the README (2026-12-08)
**Decision:** the README has a section "What the manifest cannot say" with each rule the engine must implement. **Why:** so the `[Test]` issue and Regulus#587 have one list to check; nothing here enforces them. **Consequence:** a rule that is not in that list is not a requirement.

### Apps that require confirmation before updating are skipped entirely (2026-12-19)
**Decision:** an app whose effective per-app setting is "ask for confirmation before updating" (the store entry's default, overridable by the administrator on the Apps page) is skipped completely by `app-auto-update` — not updated, not retried, not half-updated — and the run records which apps were skipped and why. **Why:** maintainer decision of 2026-12-08 (Stellatinus/Regulus `docs/decisions/ecosystem/automations/0588-apps-automations-repositories-exist.md`, "Automatic updates"), applying `UPD-6` (never override the administrator), `UPD-8` (no unattended disruption), and `ECO-4` (nothing grants itself anything). **Consequence:** this is an engine behaviour of `apps.update` (`ECO-1`), listed under "What the manifest cannot say" in `README.md`; the runtime implementation and the test with one confirmation-required app and one normal app in the same window belong in Regulus (#845, #587) once the automation engine exists (#476, `ENG-1`).

### Minimum stability channel parameter `min_channel` (2026-12-29, maintainer)
**Decision:** add `min_channel` (`type: string`, default `"stable"`) to `parameters` and pass it to `apps.update`, so administrators can choose whether automatic updates accept `alpha`, `beta`, or only `stable` releases. **Why:** maintainer requirement applying `UPD-6` and `UPD-8`: if an administrator sets `min_channel` to `stable`, pre-release (`alpha`/`beta`) updates are not installed automatically until a `stable` version is published. **Consequence:** `Regulus` (`AppsAutoUpdateManager`) enforces `min_channel` on candidate checks (Stellatinus/Regulus#1414).
