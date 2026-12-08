# Regulus automations

The automations of [Regulus](https://github.com/Stellatinus/Regulus), and **nothing else**: their manifests, their CI, their releases, and the CI that writes and signs the official automation index. The **store**, the automation engine (what runs a trigger and its actions) and the dashboard's designer are part of Regulus, not of this repository.

> **Status (2026-11-29): the repository is set up, and **the format of an automation is provisional**.** Regulus has not designed automations yet: its designer keeps drafts in the browser that do not run ([Stellatinus/Regulus#476](https://github.com/Stellatinus/Regulus/issues/476)), and the repository and its store are an open design ([#475](https://github.com/Stellatinus/Regulus/issues/475)). The tooling (`tools/autoctl`, `scripts/`, the four workflows) was copied from [Regulus-Plugins](https://github.com/Stellatinus/Regulus-Plugins) and adapted; the manifest `tools/autoctl` checks is the **smallest structure the first automation needs** (see `tools/autoctl/manifest.go` for what it does and does not check). **No workflow has run on GitHub, nothing has been released, no hub reads this index, and no hub can run what is here.** Two automations exist, both drafts: [`app-auto-update`](automations/app-auto-update/README.md), the one [Regulus-Apps](https://github.com/Stellatinus/Regulus-Apps) needs, and [`disk-smart-tests`](automations/disk-smart-tests/README.md), which requires the Disks plugin. **The Regulus store does not read this repository's index yet**: it is not a source of any hub. If this file and Regulus' design disagree, the design in Regulus wins, and one of them is a bug.

## Layout

```
automations/
  README.md           the list of all automations, drafts included
  <id>/               one directory per automation, named after its id
    automation.yaml   the manifest: parameters, one trigger, a condition, actions, permissions
    README.md         what it does, what it asks for, how to try it
    CHANGELOG.md      one section per released version
    decisions.md      the decisions of this automation's development
tools/autoctl/        the Go tool CI uses: check manifests, print release notes, write and check the index
docs/                 README.md (index), manifest.md (the keys) and decisions.md: the decisions that concern every automation
scripts/              change detection, versions, packaging, pinned actions, and their tests
.github/workflows/    ci, publish-automation, release-automation, publish-index
yanked.txt            versions that are yanked (hidden from installs, still listed and downloadable)
```

## Rules

- **A directory is an automation.** Every automation, a draft included, is listed in [`automations/README.md`](automations/README.md) and has its own `README.md`, `CHANGELOG.md` and `decisions.md` (CI checks the list and the files). Each is versioned and released alone.
- **`main` is the only long-lived branch.** Work goes in by pull request, one issue each, in English, with Conventional Commits.
- **Decisions are written down where they apply:** about one automation in its `decisions.md`; about several or about this repository in [`docs/decisions.md`](docs/decisions.md).
- **Pushing is not publishing. Only a tag publishes.**
- **Every automation has an issue label and a milestone named after its id**, from the day its directory is created. `scripts/setup-github.sh` creates them.
- **A tag is `automation/<id>/v<version>`**, equal to `version` in `automation.yaml`, on a commit of `main` where CI passed. Pre-releases are `-alpha.N` and `-beta.N`, from 1, one at a time; the channel comes from the version (the same rules as the plugins).
- **An automation asks, it does not grant itself.** What it needs is a list of `permissions` the administrator sees and approves when it is installed; its `parameters` are what the administrator sets when it is enabled. Texts are in English and Italian.
- **A yanked version stays downloadable.** Never delete a release or a tag.

## What the workflows do

The same four as in Regulus-Plugins, renamed: **CI** (what changed, tooling, manifests and a trial package, **All checks** as the one required result), **Release an automation** (by hand, on `main`: checks the version is the next one and tags `automation/<id>/v<version>`), **Release automation** (on the tag: verify, build the package and checksums, publish with provenance) and **Publish index** (writes, checks and signs `index.json` with Sigstore and publishes it on GitHub Pages; valid 21 days; also every Monday). See [Regulus-Plugins' README](https://github.com/Stellatinus/Regulus-Plugins/blob/main/README.md) for the full table. To know the version to write for the next release:

```sh
git tag -l 'automation/<id>/v*' | sh scripts/automation-version.sh next <id> alpha minor
```

Run what CI runs with `make test`, `make check` and (needs actionlint and shellcheck) `make lint`.

## Repository settings these need (not files; Stellatinus/Regulus-Automations#1)

Protect `main` (All checks required) and restrict who creates `automation/*` tags; the `automation-release` environment with required reviewers (used by publishing and signing); Pages with "GitHub Actions" as its source and the `github-pages` environment; the signature names `publish-index.yml` at `refs/heads/main`; labels and milestones with `scripts/setup-github.sh`. **None is set** (checked on 2026-12-08 with `scripts/check-github-settings.sh`, which changes nothing; environments and Pages could not be read with the token used). The same script lists labels and milestones that are missing; `scripts/setup-github.sh` creates them from the directories of `automations/`.

## What is verified

Run locally, on Go 1.24 and Linux: the unit tests of `tools/autoctl` (manifest rules on the example automation, the proposed `requires` and `transfers` rules, the index, `yanked.txt`, the index check, under `-race`), the tests of `scripts/changes.sh`, `scripts/automation-version.sh` and `scripts/package-automation.sh`, `actionlint` v1.7.7 and `scripts/pin-actions.sh --check`. ShellCheck and actionlint were not available where the 2026-12-08 changes were written, so `make lint` was not run on them.

**Not verified:** the workflows on GitHub, signing, Pages, any hub reading the index, and **the manifest itself**: it is a guess at what Regulus will accept, written only so the first automation can be checked. The index format is a proposal too.
