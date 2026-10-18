package main

import (
	"encoding/json"
	"os"
)

func main() {
	deny("no failing test: write a failing test before changing production code")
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
