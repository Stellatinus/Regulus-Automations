package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

const sum1 = "1111111111111111111111111111111111111111111111111111111111111111"
const sum2 = "2222222222222222222222222222222222222222222222222222222222222222"

// fixture writes the small files of one release into the assets directory and
// returns the release as the GitHub API would list it.
func fixture(t *testing.T, assets, id, ver string) release {
	t.Helper()
	tag := "automation/" + id + "/v" + ver
	dir := assetDir(assets, tag)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mf := strings.Replace(strings.Replace(goodManifest, "version: 0.1.0-alpha.1", "version: "+ver, 1), "id: app-auto-update", "id: "+id, 1)
	write(fmt.Sprintf("%s_%s_automation.yaml", id, ver), mf)
	pkg := fmt.Sprintf("%s_%s.tar.gz", id, ver)
	write(pkg+".sha256", sum1+"  "+pkg+"\n")
	return release{Tag: tag, Prerelease: strings.Contains(ver, "-"), Published: "2026-11-30T10:00:00Z",
		Assets: []asset{{Name: pkg, Size: 1000, URL: "https://example.test/" + pkg}, {Name: pkg + ".sha256", Size: 90, URL: "https://example.test/" + pkg + ".sha256"}}}
}

func opts(assets string, rels ...release) buildOptions {
	return buildOptions{releases: rels, assets: assets, yanked: map[string]string{}, repo: "Stellatinus/Regulus-Automations", now: t0, validFor: 21 * 24 * time.Hour}
}

func TestBuildIndex(t *testing.T) {
	a := t.TempDir()
	rels := []release{
		fixture(t, a, "app-auto-update", "1.4.0-alpha.1"),
		fixture(t, a, "app-auto-update", "1.4.0"),
		fixture(t, a, "app-auto-update", "1.5.0-beta.1"),
		fixture(t, a, "disk-alert", "1.0.0-alpha.1"),
		{Tag: "v1.0.0"},                                // a Regulus tag: not ours
		{Tag: "plugin/disks/v0.1.0"},                   // a plugin: not ours
		{Tag: "automation/radarr/v9.9.9", Draft: true}, // a draft is not published
	}
	ix, err := buildIndex(opts(a, rels...))
	if err != nil {
		t.Fatal(err)
	}
	if ix.Format != 1 || ix.Source != "regulus-automations" || ix.IssuedAt != "2026-12-01T09:00:00Z" || ix.Expires != "2026-12-22T09:00:00Z" {
		t.Fatalf("header = %+v", ix)
	}
	if len(ix.Automations) != 2 || ix.Automations[0].ID != "app-auto-update" || ix.Automations[1].ID != "disk-alert" {
		t.Fatalf("apps = %+v", ix.Automations)
	}
	r := ix.Automations[0]
	if len(r.Versions) != 3 || r.Versions[0].Version != "1.5.0-beta.1" || r.Versions[1].Version != "1.4.0" || r.Versions[2].Version != "1.4.0-alpha.1" {
		t.Fatalf("versions must be newest first: %+v", r.Versions)
	}
	if r.Versions[0].Channel != "beta" || r.Versions[1].Channel != "stable" || r.Versions[2].Channel != "alpha" {
		t.Fatalf("channels = %+v", r.Versions)
	}
	if r.Title.IT != "Aggiornamento automatico app" || r.Description.EN == "" {
		t.Fatalf("texts = %+v", r)
	}
	if r.Homepage != "https://github.com/Stellatinus/Regulus-Automations/tree/main/automations/app-auto-update" {
		t.Fatalf("homepage = %q", r.Homepage)
	}
	stable := r.Versions[1]
	if stable.Artifact.SHA256 != sum1 || stable.Artifact.Size != 1000 || !strings.HasPrefix(stable.Artifact.URL, "https://") {
		t.Fatalf("artifact = %+v", stable.Artifact)
	}
	if stable.Regulus != ">=0.5.0" || strings.Join(stable.Parameters, ",") != "apps,window" || len(stable.Permissions) != 1 {
		t.Fatalf("manifest fields = %+v", stable)
	}
	data, _ := json.Marshal(ix)
	for _, want := range []string{`"yanked":false`, `"format":1`, `"parameters":["apps","window"]`} {
		if !bytes.Contains(data, []byte(want)) {
			t.Errorf("index.json lacks %s", want)
		}
	}
	if err := verifyIndex(data, t0.Add(time.Minute), time.Hour); err != nil {
		t.Fatalf("a fresh index is refused: %v", err)
	}
}

func TestYankedVersionsStayListed(t *testing.T) {
	a := t.TempDir()
	r1 := fixture(t, a, "app-auto-update", "1.4.0")
	o := opts(a, r1)
	o.yanked = map[string]string{"app-auto-update 1.4.0": "removed from the catalog"}
	ix, err := buildIndex(o)
	if err != nil {
		t.Fatal(err)
	}
	v := ix.Automations[0].Versions[0]
	if !v.Yanked || v.YankReason != "removed from the catalog" || v.Artifact.URL == "" {
		t.Fatalf("a yanked version must stay listed and downloadable: %+v", v)
	}
	// A typo in yanked.txt is an error, not a silently ignored line.
	o = opts(a, r1)
	o.yanked = map[string]string{"app-auto-update 1.4.1": ""}
	if _, err := buildIndex(o); err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("an unknown yanked version: %v", err)
	}
}

func TestBuildIndexRefusesInconsistentReleases(t *testing.T) {
	good := func(a string) release { return fixture(t, a, "app-auto-update", "1.4.0") }
	pkgSum := func(a string, r release) string {
		return filepath.Join(assetDir(a, r.Tag), "app-auto-update_1.4.0.tar.gz.sha256")
	}
	t.Run("manifest of another version", func(t *testing.T) {
		a := t.TempDir()
		r := good(a)
		other := fixture(t, a, "app-auto-update", "1.4.1")
		os.Rename(filepath.Join(assetDir(a, other.Tag), "app-auto-update_1.4.1_automation.yaml"), filepath.Join(assetDir(a, r.Tag), "app-auto-update_1.4.0_automation.yaml"))
		if _, err := buildIndex(opts(a, r)); err == nil || !strings.Contains(err.Error(), "automation.yaml says") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("prerelease flag disagrees with the version", func(t *testing.T) {
		a := t.TempDir()
		r := good(a)
		r.Prerelease = true
		if _, err := buildIndex(opts(a, r)); err == nil || !strings.Contains(err.Error(), "prerelease") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("no package", func(t *testing.T) {
		a := t.TempDir()
		r := good(a)
		r.Assets = nil
		if _, err := buildIndex(opts(a, r)); err == nil || !strings.Contains(err.Error(), "no app-auto-update_1.4.0.tar.gz") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("missing checksum", func(t *testing.T) {
		a := t.TempDir()
		r := good(a)
		os.Remove(pkgSum(a, r))
		if _, err := buildIndex(opts(a, r)); err == nil || !strings.Contains(err.Error(), "no checksum") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("checksum of another file", func(t *testing.T) {
		a := t.TempDir()
		r := good(a)
		os.WriteFile(pkgSum(a, r), []byte(sum1+"  other.tar.gz\n"), 0o644)
		if _, err := buildIndex(opts(a, r)); err == nil || !strings.Contains(err.Error(), ".sha256 is not") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("missing manifest asset", func(t *testing.T) {
		a := t.TempDir()
		r := good(a)
		os.Remove(filepath.Join(assetDir(a, r.Tag), "app-auto-update_1.4.0_automation.yaml"))
		if _, err := buildIndex(opts(a, r)); err == nil || !strings.Contains(err.Error(), "automation.yaml") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("a manifest the rules refuse", func(t *testing.T) {
		a := t.TempDir()
		r := good(a)
		f := filepath.Join(assetDir(a, r.Tag), "app-auto-update_1.4.0_automation.yaml")
		raw, _ := os.ReadFile(f)
		os.WriteFile(f, []byte(strings.Replace(string(raw), "do: apps.update", "do: Update", 1)), 0o644)
		if _, err := buildIndex(opts(a, r)); err == nil || !strings.Contains(err.Error(), "must look like") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("two releases of one version", func(t *testing.T) {
		a := t.TempDir()
		r := good(a)
		if _, err := buildIndex(opts(a, r, r)); err == nil || !strings.Contains(err.Error(), "two releases") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("a tag that is not a version", func(t *testing.T) {
		a := t.TempDir()
		if _, err := buildIndex(opts(a, release{Tag: "automation/radarr/vlatest"})); err == nil || !strings.Contains(err.Error(), "not a version") {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestEmptyIndexIsValid(t *testing.T) {
	ix, err := buildIndex(opts(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(ix)
	if !bytes.Contains(data, []byte(`"automations":[]`)) {
		t.Fatalf("an index with no app must say apps: [] and not null: %s", data)
	}
}

func TestVerifyIndex(t *testing.T) {
	a := t.TempDir()
	ix, _ := buildIndex(opts(a, fixture(t, a, "app-auto-update", "1.4.0")))
	data, _ := json.Marshal(ix)
	now := t0.Add(10 * time.Minute)
	if err := verifyIndex(data, now, time.Hour); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		now time.Time
		mod func(string) string
		max time.Duration
	}{
		"issued too long ago":  {now: t0.Add(3 * time.Hour), max: time.Hour},
		"issued in the future": {now: t0.Add(-time.Hour), max: time.Hour},
		"expired":              {now: t0.Add(22 * 24 * time.Hour), max: 30 * 24 * time.Hour},
		"valid for too long":   {now: now, max: time.Hour, mod: func(s string) string { return strings.Replace(s, "2026-12-22T09:00:00Z", "2027-12-22T09:00:00Z", 1) }},
		"wrong format":         {now: now, max: time.Hour, mod: func(s string) string { return strings.Replace(s, `"format":1`, `"format":2`, 1) }},
		"no source":            {now: now, max: time.Hour, mod: func(s string) string { return strings.Replace(s, `"source":"regulus-automations"`, `"source":""`, 1) }},
		"insecure url":         {now: now, max: time.Hour, mod: func(s string) string { return strings.Replace(s, "https://example.test", "http://example.test", 1) }},
		"not json":             {now: now, max: time.Hour, mod: func(string) string { return "{" }},
	} {
		d := string(data)
		if c.mod != nil {
			d = c.mod(d)
		}
		if err := verifyIndex([]byte(d), c.now, c.max); err == nil {
			t.Errorf("%s: the index was accepted", name)
		}
	}
}

func TestReadYanked(t *testing.T) {
	dir := t.TempDir()
	write := func(s string) string {
		f := filepath.Join(dir, "y.txt")
		os.WriteFile(f, []byte(s), 0o644)
		return f
	}
	got, err := readYanked(write("# comment\n\napp-auto-update 1.4.0 removed, test only\nother 1.0.0-beta.1\n"))
	if err != nil || got["app-auto-update 1.4.0"] != "removed, test only" || got["other 1.0.0-beta.1"] != "" || len(got) != 2 {
		t.Fatalf("got %v, %v", got, err)
	}
	for _, bad := range []string{"radarr\n", "App 1.4.0\n", "app-auto-update v1.4.0\n", "app-auto-update 1.0\n", "a-b 0.1.0\na-b 0.1.0\n"} {
		if _, err := readYanked(write(bad)); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	if got, err := readYanked(filepath.Join(dir, "absent.txt")); err != nil || len(got) != 0 {
		t.Fatalf("an absent file means nothing yanked: %v %v", got, err)
	}
}

func TestRunCommands(t *testing.T) {
	root := t.TempDir()
	var out, errb bytes.Buffer
	dir := writeAutomation(t, root, "app-auto-update", goodManifest, map[string]string{"README.md": "x", "CHANGELOG.md": "## 0.1.0-alpha.1\n\nFirst.\n", "decisions.md": "x"})
	if code := run([]string{"check", dir}, &out, &errb); code != 0 {
		t.Fatalf("check = %d: %s", code, errb.String())
	}
	if code := run([]string{"check", "-release", "0.1.0-alpha.1", dir}, &out, &errb); code != 0 {
		t.Fatalf("check -release = %d: %s", code, errb.String())
	}
	out.Reset()
	if code := run([]string{"version", dir}, &out, &errb); code != 0 || strings.TrimSpace(out.String()) != "0.1.0-alpha.1" {
		t.Fatalf("version = %d %q", code, out.String())
	}
	out.Reset()
	if code := run([]string{"notes", dir, "0.1.0-alpha.1"}, &out, &errb); code != 0 || strings.TrimSpace(out.String()) != "First." {
		t.Fatalf("notes = %d %q", code, out.String())
	}
	errb.Reset()
	bad := writeAutomation(t, root, "bad", "id: bad\n", map[string]string{})
	if code := run([]string{"check", dir, bad}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "bad:") {
		t.Fatalf("a bad app must fail the run: %d %s", code, errb.String())
	}
	if code := run(nil, &out, &errb); code != 2 {
		t.Fatalf("no arguments = %d", code)
	}
	if code := run([]string{"nothing"}, &out, &errb); code != 2 {
		t.Fatalf("unknown command = %d", code)
	}

	// index end to end through the command line, with a fixed time.
	a := t.TempDir()
	r := fixture(t, a, "app-auto-update", "1.4.0")
	rj, _ := json.Marshal([]release{r})
	rf := filepath.Join(t.TempDir(), "releases.json")
	os.WriteFile(rf, rj, 0o644)
	yf := filepath.Join(t.TempDir(), "yanked.txt")
	os.WriteFile(yf, []byte("# nothing\n"), 0o644)
	of := filepath.Join(t.TempDir(), "index.json")
	if code := run([]string{"index", "-releases", rf, "-assets", a, "-repo", "Stellatinus/Regulus-Automations", "-yanked", yf, "-now", "2026-12-01T09:00:00Z", "-o", of}, &out, &errb); code != 0 {
		t.Fatalf("index = %d: %s", code, errb.String())
	}
	data, _ := os.ReadFile(of)
	if err := verifyIndex(data, t0.Add(time.Minute), time.Hour); err != nil {
		t.Fatalf("the index the command wrote is refused: %v", err)
	}
	if code := run([]string{"check-yanked", yf}, &out, &errb); code != 0 {
		t.Fatalf("check-yanked = %d", code)
	}
}

func TestIndexCarriesRequiresAndTransfers(t *testing.T) {
	a := t.TempDir()
	rel := fixture(t, a, "app-auto-update", "1.0.0")
	// A package without the proposed keys lists empty arrays, never null.
	ix, err := buildIndex(opts(a, rel))
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(ix)
	if !bytes.Contains(data, []byte(`"requires":[]`)) || !bytes.Contains(data, []byte(`"transfers":[]`)) {
		t.Fatalf("empty requires and transfers must be lists: %s", data)
	}
	// One that has them carries them as the store will show them.
	b := t.TempDir()
	rel = fixture(t, b, "app-auto-update", "1.0.0")
	file := filepath.Join(assetDir(b, rel.Tag), "app-auto-update_1.0.0_automation.yaml")
	raw, _ := os.ReadFile(file)
	withReq := strings.Replace(string(raw), "actions:\n", "requires:\n  - kind: app\n    id: \"{{ param.apps }}\"\n    when-off: keep-state\n  - kind: plugin\n    id: disks\nactions:\n", 1)
	if err := os.WriteFile(file, []byte(withReq), 0o644); err != nil {
		t.Fatal(err)
	}
	ix, err = buildIndex(opts(b, rel))
	if err != nil {
		t.Fatal(err)
	}
	v := ix.Automations[0].Versions[0]
	if len(v.Requires) != 2 || v.Requires[0].WhenOff != "keep-state" || v.Requires[1].Kind != "plugin" {
		t.Fatalf("%+v", v.Requires)
	}
	data, _ = json.Marshal(v)
	if !strings.Contains(string(data), `"when_off":"keep-state"`) {
		t.Fatalf("the index spells the policy when_off: %s", data)
	}
}
