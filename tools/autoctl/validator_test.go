package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegulusAutomationValidateMock(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "regulus")
	script := "#!/bin/sh\necho '{\"ok\":false,\"errors\":[{\"code\":\"bad_trigger\",\"field\":\"trigger\",\"message\":\"invalid trigger\"}]}'\nexit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	problems := regulusAutomationValidate(bin, dir)
	if len(problems) != 1 || !strings.Contains(problems[0], "[bad_trigger]") {
		t.Fatalf("got %v, want [bad_trigger]", problems)
	}
}

func TestRegulusAutomationValidateLive(t *testing.T) {
	bin := os.Getenv("REGULUS_BIN")
	if bin == "" {
		t.Skip("REGULUS_BIN is not set")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "automation.yaml"), []byte(goodManifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if problems := regulusAutomationValidate(bin, dir); len(problems) != 0 {
		t.Fatalf("expected goodManifest to pass regulus automation check, got: %v", problems)
	}
}
