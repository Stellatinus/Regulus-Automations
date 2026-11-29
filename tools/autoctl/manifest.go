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
	Actions     []action             `yaml:"actions"`
	Permissions []permission         `yaml:"permissions"`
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

var (
	idRE     = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	permRE   = regexp.MustCompile(`^[a-z][a-z0-9-]*(\.[a-z][a-z0-9-]*)+$`)
	actionRE = regexp.MustCompile(`^[a-z][a-z0-9-]*(\.[a-z][a-z0-9-]*)+$`)
	paramRE  = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	paramUse = regexp.MustCompile(`\{\{\s*param\.([a-z0-9_]+)\s*\}\}`)
	anyTplRE = regexp.MustCompile(`\{\{[^}]*\}\}`)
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
