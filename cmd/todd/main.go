package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
)

func main() {
	var in struct {
		Cwd string `json:"cwd"`
	}
	json.NewDecoder(os.Stdin).Decode(&in)

	if testFailed(in.Cwd) {
		return // allow: empty stdout
	}
	deny("no failing test: write a failing test before changing production code")
}

// testFailed runs `go test -json ./...` in dir and reports whether a test failed.
func testFailed(dir string) bool {
	cmd := exec.Command("go", "test", "-json", "./...")
	cmd.Dir = dir
	out, _ := cmd.Output()
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		var ev struct{ Action, Test string }
		if json.Unmarshal(sc.Bytes(), &ev) == nil && ev.Action == "fail" && ev.Test != "" {
			return true
		}
	}
	return false
}

// deny writes a Claude PreToolUse deny decision. Exit code stays 0.
func deny(reason string) {
	json.NewEncoder(os.Stdout).Encode(map[string]any{
		"hookSpecificOutput": map[string]string{
			"hookEventName":            "PreToolUse",
			"permissionDecision":       "deny",
			"permissionDecisionReason": reason,
		},
	})
}
