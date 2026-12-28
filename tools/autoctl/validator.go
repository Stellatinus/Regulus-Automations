package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type automationFinding struct {
	Code    string `json:"code"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

type automationValidatorResult struct {
	OK     bool                `json:"ok"`
	Errors []automationFinding `json:"errors"`
}

// regulusAutomationValidate runs `<bin> automation check --json <dir>` and
// returns any validation errors from Regulus' single validator (#839, #1056).
func regulusAutomationValidate(bin, dir string) []string {
	if bin == "" {
		return nil
	}
	var out, errb bytes.Buffer
	cmd := exec.Command(bin, "automation", "check", "--json", dir)
	cmd.Stdout, cmd.Stderr = &out, &errb
	runErr := cmd.Run()
	var res automationValidatorResult
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		return []string{fmt.Sprintf("%s: regulus automation check (%s) failed: %v %s", dir, filepath.Base(bin), runErr, errb.String())}
	}
	var problems []string
	for _, e := range res.Errors {
		problems = append(problems, fmt.Sprintf("%s: [%s] %s: %s", dir, e.Code, e.Field, e.Message))
	}
	if !res.OK && len(problems) == 0 {
		problems = append(problems, fmt.Sprintf("%s: regulus automation check refused the manifest", dir))
	}
	return problems
}

func regulusBinFromEnv() string {
	return os.Getenv("REGULUS_BIN")
}
