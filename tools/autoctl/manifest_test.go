package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// goodManifest is the automation Regulus-Apps needs: update the apps the
// administrator chose, on the schedule the administrator chose.
const goodManifest = `id: app-auto-update
version: 0.1.0-alpha.1
title: { en: App auto-update, it: Aggiornamento automatico app }
description:
  en: Updates the chosen apps inside the chosen maintenance window.
  it: Aggiorna le app scelte nella finestra di manutenzione scelta.
regulus: ">=0.5.0"
parameters:
  apps:
    type: app-list
    description: { en: The apps to update, it: Le app da aggiornare }
  window:
    type: schedule
    default: "0 4 * * 0"
    description: { en: When updates may be applied, it: Quando si possono applicare gli aggiornamenti }
trigger:
  schedule: "{{ param.window }}"
actions:
  - do: apps.update
    with: { apps: "{{ param.apps }}" }
permissions:
  - id: apps.update
    description: { en: Update the apps you chose, it: Aggiornare le app scelte }
`

func TestManifestRules(t *testing.T) {
	m, err := parseManifest(strings.NewReader(goodManifest))
	if err != nil {
		t.Fatalf("the example automation is refused: %v", err)
	}
	if m.ID != "app-auto-update" || len(m.Parameters) != 2 || len(m.Actions) != 1 {
		t.Fatalf("%+v", m)
	}
	for name, c := range map[string]struct{ from, to, want string }{
		"bad id":           {"id: app-auto-update", "id: App", "id"},
		"bad version":      {"version: 0.1.0-alpha.1", "version: v0.1", "SemVer"},
		"no italian title": {"title: { en: App auto-update, it: Aggiornamento automatico app }", "title: { en: App auto-update }", "both en and it"},
		"no regulus range": {`regulus: ">=0.5.0"`, `regulus: ""`, "regulus must name"},
		"bad range":        {`">=0.5.0"`, `"0.5.0"`, "operator"},
		"unknown key":      {"trigger:", "kind: integration\ntrigger:", "kind"},
		"parameter type":   {"type: app-list", "type: colour", "type must be one of"},
		"parameter name":   {"  apps:\n    type", "  Apps:\n    type", "parameter"},
		"two triggers":     {`schedule: "{{ param.window }}"`, "schedule: \"0 4 * * 0\"\n  event: node.offline", "exactly one"},
		"unknown trigger":  {`schedule: "{{ param.window }}"`, `cron: "0 4 * * 0"`, "schedule or event"},
		"empty trigger":    {`schedule: "{{ param.window }}"`, `schedule: ""`, "non-empty"},
		"no actions":       {"actions:\n  - do: apps.update\n    with: { apps: \"{{ param.apps }}\" }\n", "actions: []\n", "at least one"},
		"bad action":       {"do: apps.update", "do: Update", "must look like"},
		"duplicate perm":   {"permissions:\n", "permissions:\n  - id: apps.update\n    description: { en: x, it: y }\n", "twice"},
		"permission text":  {"description: { en: Update the apps you chose, it: Aggiornare le app scelte }", "description: { en: Update }", "both en and it"},
		"undeclared param": {`{{ param.apps }}`, `{{ param.nothing }}`, "not declared"},
		"other template":   {`{{ param.apps }}`, `{{ node.name }}`, "only {{ param"},
		"parameter text":   {"description: { en: The apps to update, it: Le app da aggiornare }", "description: { en: The apps to update }", "both en and it"},
	} {
		src := strings.Replace(goodManifest, c.from, c.to, 1)
		if src == goodManifest {
			t.Fatalf("%s: the mutation did not apply", name)
		}
		if _, err := parseManifest(strings.NewReader(src)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error with %q", name, err, c.want)
		}
	}
	if _, err := parseManifest(strings.NewReader("")); err == nil {
		t.Error("an empty file was accepted")
	}
}

func writeAutomation(t *testing.T, root, id, manifestYAML string, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(root, id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if manifestYAML != "" {
		files["automation.yaml"] = manifestYAML
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestCheckAutomation(t *testing.T) {
	root := t.TempDir()
	docs := func() map[string]string {
		return map[string]string{"README.md": "x", "CHANGELOG.md": "## 0.1.0-alpha.1\n\nFirst.\n", "decisions.md": "x"}
	}
	good := writeAutomation(t, root, "app-auto-update", goodManifest, docs())
	if p := checkAutomation(good, ""); len(p) != 0 {
		t.Fatalf("a good automation has problems: %v", p)
	}
	if p := checkAutomation(good, "0.1.0-alpha.1"); len(p) != 0 {
		t.Fatalf("release: %v", p)
	}
	if p := checkAutomation(good, "0.2.0"); len(p) == 0 {
		t.Fatal("a release that is not the manifest's version was accepted")
	}
	renamed := filepath.Join(root, "other")
	os.Rename(good, renamed)
	if p := checkAutomation(renamed, ""); len(p) == 0 || !strings.Contains(p[0], "not named after") {
		t.Fatalf("a directory that is not the id: %v", p)
	}
	noDocs := writeAutomation(t, root, "app-auto-update", goodManifest, map[string]string{})
	if p := checkAutomation(noDocs, ""); len(p) != 3 {
		t.Fatalf("README, CHANGELOG and decisions are required: %v", p)
	}
	if v, err := manifestVersion(renamed); err != nil || v != "0.1.0-alpha.1" {
		t.Fatalf("manifestVersion = %q %v", v, err)
	}
}

func TestChangelogSection(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "CHANGELOG.md")
	os.WriteFile(file, []byte("# Changelog\n\n## 1.4.0\n\nNew.\n\n## [1.3.0] - 2026-01-01\n\nOld.\n\n## 1.2.0\n\n"), 0o644)
	if s, err := changelogSection(file, "1.4.0"); err != nil || s != "New." {
		t.Fatalf("%q %v", s, err)
	}
	if s, err := changelogSection(file, "1.3.0"); err != nil || s != "Old." {
		t.Fatalf("%q %v", s, err)
	}
	for _, v := range []string{"1.2.0", "9.9.9"} {
		if _, err := changelogSection(file, v); err == nil {
			t.Errorf("notes for %s were accepted", v)
		}
	}
	if _, err := changelogSection(filepath.Join(dir, "none.md"), "1.0.0"); err == nil {
		t.Error("a missing CHANGELOG was accepted")
	}
}

// withRequires is the example automation with the proposed `requires` and
// `transfers` keys added, as the app-auto-update and the file-moving examples
// of Stellatinus/Regulus#803 would write them.
func withRequires(extra string) string {
	return strings.Replace(goodManifest, "actions:\n", extra+"actions:\n", 1)
}

func TestRequiresAndTransfers(t *testing.T) {
	good := withRequires(`requires:
  - kind: app
    id: "{{ param.apps }}"
    when-off: keep-state
  - name: source
    kind: app
    id: downloader
    on: docker
    when-off: start
  - name: sink
    kind: container
    id: indexer
    on: role:storage
  - kind: plugin
    id: disks
transfers:
  - what: file
    from: source
    to: sink
`)
	m, err := parseManifest(strings.NewReader(good))
	if err != nil {
		t.Fatalf("a good requires block is refused: %v", err)
	}
	if len(m.Requires) != 4 || len(m.Transfers) != 1 || m.Requires[0].WhenOff != "keep-state" {
		t.Fatalf("%+v", m)
	}
	one := func(r string) string { return withRequires("requires:\n" + r) }
	for name, c := range map[string]struct{ src, want string }{
		"unknown kind":     {one("  - kind: node\n    id: abc\n"), "kind"},
		"bad app id":       {one("  - kind: app\n    id: Ntfy\n"), "not a valid app id"},
		"address as node":  {one("  - kind: app\n    id: ntfy\n    on: 192.168.1.20\n"), "never an address"},
		"host name":        {one("  - kind: app\n    id: ntfy\n    on: server1.lan\n"), "never an address"},
		"unknown policy":   {one("  - kind: app\n    id: ntfy\n    when-off: restart\n"), "when-off"},
		"plugin on a node": {one("  - kind: plugin\n    id: disks\n    on: docker\n"), "no node"},
		"plugin started":   {one("  - kind: plugin\n    id: disks\n    when-off: start\n"), "can only fail"},
		"undeclared param": {one("  - kind: app\n    id: \"{{ param.nothing }}\"\n"), "not declared"},
		"app from window":  {one("  - kind: app\n    id: \"{{ param.window }}\"\n"), "app-list or string"},
		"duplicate":        {one("  - kind: app\n    id: ntfy\n  - kind: app\n    id: ntfy\n"), "repeats"},
		"bad name":         {one("  - name: Src\n    kind: app\n    id: ntfy\n"), "lower-case"},
		"name twice":       {one("  - name: a\n    kind: app\n    id: ntfy\n  - name: a\n    kind: app\n    id: other\n"), "used twice"},
		"transfer no name": {one("  - kind: app\n    id: ntfy\ntransfers:\n  - what: file\n    from: a\n    to: b\n"), "name of a requirement"},
		"transfer kind":    {one("  - name: a\n    kind: app\n    id: ntfy\n  - name: b\n    kind: app\n    id: other\ntransfers:\n  - what: database\n    from: a\n    to: b\n"), "what"},
		"transfer itself":  {one("  - name: a\n    kind: app\n    id: ntfy\ntransfers:\n  - what: file\n    from: a\n    to: a\n"), "to itself"},
		"transfer plugin":  {one("  - name: a\n    kind: app\n    id: ntfy\n  - name: p\n    kind: plugin\n    id: disks\ntransfers:\n  - what: file\n    from: a\n    to: p\n"), "plugin"},
		"unknown key":      {one("  - kind: app\n    id: ntfy\n    address: 10.0.0.1\n"), "address"},
	} {
		if _, err := parseManifest(strings.NewReader(c.src)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error with %q", name, err, c.want)
		}
	}
	var many strings.Builder
	many.WriteString("requires:\n")
	for i := 0; i < maxRequires+1; i++ {
		fmt.Fprintf(&many, "  - kind: app\n    id: app-%c\n", 'a'+i)
	}
	if _, err := parseManifest(strings.NewReader(withRequires(many.String()))); err == nil || !strings.Contains(err.Error(), "at most") {
		t.Errorf("too many requirements: %v", err)
	}
}
