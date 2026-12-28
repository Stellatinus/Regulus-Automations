package main

// The rules of automation.yaml, written here ONLY because Regulus has no
// command that checks one and has not designed automations yet: the dashboard's
// designer keeps drafts in the browser that do not run (Stellatinus/Regulus#476),
// and the repository and the store are #475.
//
// THE FORMAT IS PROVISIONAL. It is the smallest structure the first automation
// (app-auto-update, which Regulus-Apps needs) cannot do without: an id, a
// version, texts in both languages, the Regulus versions it works with, the
// parameters an administrator sets when enabling it, one trigger, an optional
// condition and a list of actions, and the permissions it asks for. The names of
// triggers, actions and permissions are NOT checked against a list: that list
// is Regulus' to define. Change this file when the design is agreed; until
// then an automation of this repository cannot be installed by any hub.
//
// PROPOSED KEYS (Stellatinus/Regulus-Automations#6, for Stellatinus/Regulus#803,
// not agreed): `requires` says what the automation touches and needs (an app, a
// container, a service or a plugin, and on which KIND of node), and what to do
// when it is off; `transfers` says what it moves between two of those. The core
// holds the logic; this file only checks that a package says it in a form the
// store can show before an install. See docs/manifest.md.

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

const maxManifest = 64 << 10

const (
	maxTitle       = 40
	maxDescription = 200
)

type text struct {
	EN string `yaml:"en"`
	IT string `yaml:"it"`
}

type manifest struct {
	ID          string               `yaml:"id"`
	Version     string               `yaml:"version"`
	Title       text                 `yaml:"title"`
	Description text                 `yaml:"description"`
	Regulus     string               `yaml:"regulus"`
	Parameters  map[string]parameter `yaml:"parameters"`
	Trigger     map[string]any       `yaml:"trigger"`
	Condition   map[string]any       `yaml:"condition"`
	Requires    []requirement        `yaml:"requires"`
	Transfers   []transfer           `yaml:"transfers"`
	Actions     []action             `yaml:"actions"`
	Permissions []permission         `yaml:"permissions"`
}

// requirement is one thing the automation touches and needs. PROPOSED (see the
// top of this file). On is a KIND of node, never an address: the core chooses
// the node. WhenOff is what to do when the thing is stopped.
type requirement struct {
	Name    string `yaml:"name" json:"name,omitempty"`
	Kind    string `yaml:"kind" json:"kind"`
	ID      string `yaml:"id" json:"id"`
	On      string `yaml:"on" json:"on,omitempty"`
	WhenOff string `yaml:"when-off" json:"when_off,omitempty"`
}

// transfer is something moved between two named requirements. PROPOSED.
type transfer struct {
	What string `yaml:"what" json:"what"`
	From string `yaml:"from" json:"from"`
	To   string `yaml:"to" json:"to"`
}

// parameter is a value the administrator sets when the automation is enabled
// (which apps, when). The type says which control the dashboard draws.
type parameter struct {
	Type        string `yaml:"type"`
	Default     any    `yaml:"default"`
	Description text   `yaml:"description"`
}

type action struct {
	Do   string         `yaml:"do"`
	With map[string]any `yaml:"with"`
}

type permission struct {
	ID          string `yaml:"id" json:"id"`
	Description text   `yaml:"description" json:"description"`
}

var parameterTypes = []string{"string", "boolean", "number", "schedule", "app-list", "node-list"}

// The proposed vocabulary of `requires` and `transfers`.
var (
	requirementKinds = []string{"app", "container", "service", "plugin"}
	whenOffPolicies  = []string{"start", "keep-state", "fail"}
	transferKinds    = []string{"file", "result"}
)

const maxRequires = 16

var (
	idRE     = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	permRE   = regexp.MustCompile(`^[a-z][a-z0-9-]*(\.[a-z][a-z0-9-]*)+$`)
	actionRE = regexp.MustCompile(`^[a-z][a-z0-9-]*(\.[a-z][a-z0-9-]*)+$`)
	paramRE  = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	paramUse = regexp.MustCompile(`\{\{\s*param\.([a-z0-9_]+)\s*\}\}`)
	anyTplRE = regexp.MustCompile(`\{\{[^}]*\}\}`)
	// A node is named by its kind: any, one with Docker, one with a role.
	onRE = regexp.MustCompile(`^(any|docker|role:[a-z][a-z0-9]*(-[a-z0-9]+)*)$`)
	// The id of a container or a service, as the thing is named on the node.
	thingRE = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,62}$`)
	tplOnly = regexp.MustCompile(`^\{\{\s*param\.([a-z0-9_]+)\s*\}\}$`)
)

func parseManifest(r io.Reader) (manifest, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxManifest+1))
	if err != nil {
		return manifest{}, err
	}
	if len(data) > maxManifest {
		return manifest{}, fmt.Errorf("automation.yaml is larger than %d KiB", maxManifest>>10)
	}
	var m manifest
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&m); err != nil {
		if errors.Is(err, io.EOF) {
			return manifest{}, errors.New("automation.yaml is empty")
		}
		return manifest{}, fmt.Errorf("automation.yaml: %v", err)
	}
	if err := m.validate(string(data)); err != nil {
		return manifest{}, err
	}
	return m, nil
}

func checkText(what string, t text, max int) error {
	if strings.TrimSpace(t.EN) == "" || strings.TrimSpace(t.IT) == "" {
		return fmt.Errorf("%s needs both en and it (the dashboard is bilingual)", what)
	}
	for lang, s := range map[string]string{"en": t.EN, "it": t.IT} {
		if utf8.RuneCountInString(s) > max {
			return fmt.Errorf("%s.%s is longer than %d characters", what, lang, max)
		}
		for _, r := range s {
			if unicode.IsControl(r) {
				return fmt.Errorf("%s.%s must not contain control characters", what, lang)
			}
		}
	}
	return nil
}

func (m manifest) validate(raw string) error {
	if len(m.ID) < 2 || len(m.ID) > 40 || !idRE.MatchString(m.ID) {
		return fmt.Errorf("id %q must be 2 to 40 lower-case letters, digits and single hyphens, starting with a letter", m.ID)
	}
	if _, err := parseVersion(m.Version); err != nil || strings.HasPrefix(m.Version, "v") {
		return fmt.Errorf("version %q must be a SemVer version without a leading v, such as 0.1.0", m.Version)
	}
	if err := checkText("title", m.Title, maxTitle); err != nil {
		return err
	}
	if err := checkText("description", m.Description, maxDescription); err != nil {
		return err
	}
	if strings.TrimSpace(m.Regulus) == "" {
		return errors.New("regulus must name the Regulus versions the automation works with, such as \">=0.5.0\"")
	}
	if err := rangeOK(m.Regulus); err != nil {
		return fmt.Errorf("regulus: %w", err)
	}
	for name, p := range m.Parameters {
		if !paramRE.MatchString(name) {
			return fmt.Errorf("parameter %q must be lower-case letters, digits and underscores", name)
		}
		ok := false
		for _, t := range parameterTypes {
			ok = ok || t == p.Type
		}
		if !ok {
			return fmt.Errorf("parameter %q: type must be one of %s", name, strings.Join(parameterTypes, ", "))
		}
		if err := checkText("parameter "+name+" description", p.Description, maxDescription); err != nil {
			return err
		}
	}
	if len(m.Trigger) != 1 {
		return errors.New("trigger must have exactly one key: schedule or event")
	}
	for k, v := range m.Trigger {
		if k != "schedule" && k != "event" {
			return fmt.Errorf("trigger.%s: a trigger is schedule or event", k)
		}
		if s, ok := v.(string); !ok || strings.TrimSpace(s) == "" {
			return fmt.Errorf("trigger.%s must be a non-empty string (a cron expression, an event name, or a {{ param.<name> }})", k)
		}
	}
	if len(m.Actions) == 0 {
		return errors.New("actions must have at least one action")
	}
	for i, a := range m.Actions {
		if !actionRE.MatchString(a.Do) {
			return fmt.Errorf("actions[%d].do %q must look like apps.update", i, a.Do)
		}
	}
	if err := m.checkRequires(); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, p := range m.Permissions {
		if !permRE.MatchString(p.ID) {
			return fmt.Errorf("permission %q must look like apps.update", p.ID)
		}
		if seen[p.ID] {
			return fmt.Errorf("permission %q is listed twice", p.ID)
		}
		seen[p.ID] = true
		if err := checkText("permission "+p.ID+" description", p.Description, maxDescription); err != nil {
			return err
		}
	}
	// Every {{ ... }} is a parameter that exists: nothing else is filled in.
	for _, tpl := range anyTplRE.FindAllString(raw, -1) {
		sub := paramUse.FindStringSubmatch(tpl)
		if sub == nil {
			return fmt.Errorf("%s is not a template Regulus fills in (only {{ param.<name> }})", tpl)
		}
		if _, ok := m.Parameters[sub[1]]; !ok {
			return fmt.Errorf("%s refers to a parameter that is not declared", tpl)
		}
	}
	return nil
}

func oneOf(v string, list []string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// checkRequires checks the proposed `requires` and `transfers`. What it refuses
// is what the store could not show before an install, or what a core could not
// act on without guessing: a node's address, a policy that does not exist, a
// transfer between things that are not declared.
func (m manifest) checkRequires() error {
	if len(m.Requires) > maxRequires {
		return fmt.Errorf("requires lists %d things, at most %d", len(m.Requires), maxRequires)
	}
	names := map[string]requirement{}
	seen := map[string]bool{}
	for i, r := range m.Requires {
		at := fmt.Sprintf("requires[%d]", i)
		if !oneOf(r.Kind, requirementKinds) {
			return fmt.Errorf("%s.kind %q must be one of %s", at, r.Kind, strings.Join(requirementKinds, ", "))
		}
		// The id is the thing's own id, or a parameter that holds it (the apps
		// the administrator chose).
		if sub := tplOnly.FindStringSubmatch(r.ID); sub != nil {
			p, ok := m.Parameters[sub[1]]
			switch {
			case !ok:
				return fmt.Errorf("%s.id refers to a parameter that is not declared", at)
			case r.Kind == "app" && p.Type != "app-list" && p.Type != "string":
				return fmt.Errorf("%s.id: an app comes from a parameter of type app-list or string, not %s", at, p.Type)
			case r.Kind != "app" && p.Type != "string":
				return fmt.Errorf("%s.id: a %s comes from a parameter of type string, not %s", at, r.Kind, p.Type)
			}
		} else {
			ok := false
			switch r.Kind {
			case "app", "plugin":
				ok = len(r.ID) >= 2 && len(r.ID) <= 40 && idRE.MatchString(r.ID)
			default:
				ok = thingRE.MatchString(r.ID)
			}
			if !ok {
				return fmt.Errorf("%s.id %q is not a valid %s id", at, r.ID, r.Kind)
			}
		}
		if r.Kind == "plugin" {
			// Plugins live on hubs only (Regulus#496): there is no node to start
			// one on, and the core does not switch a plugin on by itself.
			if r.On != "" {
				return fmt.Errorf("%s: a plugin is on the hub, it has no node (remove on)", at)
			}
			if r.WhenOff != "" && r.WhenOff != "fail" {
				return fmt.Errorf("%s.when-off: a plugin that is not installed or not enabled can only fail (%q)", at, r.WhenOff)
			}
		} else {
			if r.On != "" && !onRE.MatchString(r.On) {
				return fmt.Errorf("%s.on %q must be any, docker or role:<name>: a kind of node, never an address", at, r.On)
			}
			if r.WhenOff != "" && !oneOf(r.WhenOff, whenOffPolicies) {
				return fmt.Errorf("%s.when-off %q must be one of %s", at, r.WhenOff, strings.Join(whenOffPolicies, ", "))
			}
		}
		key := r.Kind + " " + r.ID + " " + r.On
		if seen[key] {
			return fmt.Errorf("%s repeats %s %s", at, r.Kind, r.ID)
		}
		seen[key] = true
		if r.Name != "" {
			if !paramRE.MatchString(r.Name) {
				return fmt.Errorf("%s.name %q must be lower-case letters, digits and underscores", at, r.Name)
			}
			if _, dup := names[r.Name]; dup {
				return fmt.Errorf("%s.name %q is used twice", at, r.Name)
			}
			names[r.Name] = r
		}
	}
	for i, t := range m.Transfers {
		at := fmt.Sprintf("transfers[%d]", i)
		if !oneOf(t.What, transferKinds) {
			return fmt.Errorf("%s.what %q must be one of %s", at, t.What, strings.Join(transferKinds, ", "))
		}
		from, okFrom := names[t.From]
		to, okTo := names[t.To]
		if !okFrom || !okTo {
			return fmt.Errorf("%s: from and to must be the name of a requirement (give it a name: in requires)", at)
		}
		if t.From == t.To {
			return fmt.Errorf("%s moves something from %s to itself", at, t.From)
		}
		if from.Kind == "plugin" || to.Kind == "plugin" {
			return fmt.Errorf("%s: a plugin is on the hub, nothing is moved to or from it", at)
		}
	}
	return nil
}

// checkAutomation checks one automation directory and returns every problem
// found. release is the version a release is being made for ("" for a plain CI
// run).
func checkAutomation(dir, release string) []string {
	var problems []string
	add := func(format string, a ...any) {
		problems = append(problems, fmt.Sprintf("%s: %s", dir, fmt.Sprintf(format, a...)))
	}

	f, err := os.Open(filepath.Join(dir, "automation.yaml"))
	if err != nil {
		add("no automation.yaml")
		return problems
	}
	m, err := parseManifest(f)
	f.Close()
	if err != nil {
		add("%v", err)
		return problems
	}
	if bin := regulusBinFromEnv(); bin != "" {
		problems = append(problems, regulusAutomationValidate(bin, dir)...)
	}
	if m.ID != filepath.Base(filepath.Clean(dir)) {
		add("the directory is not named after the id %q", m.ID)
	}
	for _, name := range []string{"README.md", "CHANGELOG.md", "decisions.md"} {
		if st, err := os.Stat(filepath.Join(dir, name)); err != nil || !st.Mode().IsRegular() {
			add("%s is missing", name)
		}
	}
	if release != "" {
		if m.Version != release {
			add("automation.yaml says version %s, the release is %s", m.Version, release)
		} else if _, err := changelogSection(filepath.Join(dir, "CHANGELOG.md"), release); err != nil {
			add("%v", err)
		}
	}
	return problems
}

// manifestVersion returns the version an automation.yaml says (for the workflows).
func manifestVersion(dir string) (string, error) {
	f, err := os.Open(filepath.Join(dir, "automation.yaml"))
	if err != nil {
		return "", err
	}
	defer f.Close()
	m, err := parseManifest(f)
	if err != nil {
		return "", err
	}
	return m.Version, nil
}

// changelogSection returns the text under the "## <version>" heading of a
// CHANGELOG.md, up to the next "## " heading. It fails when there is none or
// it is empty: a release without notes is refused.
func changelogSection(file, ver string) (string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("CHANGELOG.md is missing")
	}
	head := regexp.MustCompile(`^## \[?` + regexp.QuoteMeta(ver) + `\]?(\s.*)?$`)
	var out []string
	in := false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		switch {
		case head.MatchString(line):
			in = true
		case in && strings.HasPrefix(line, "## "):
			in = false
		case in:
			out = append(out, line)
		}
	}
	text := strings.TrimSpace(strings.Join(out, "\n"))
	if text == "" {
		return "", fmt.Errorf("CHANGELOG.md has no notes under a \"## %s\" heading", ver)
	}
	return text, nil
}
