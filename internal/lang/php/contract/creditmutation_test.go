//go:build php

package contract

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang/php"
)

// A mutant of a line only a data provider runs is run against the named
// tests using the provider (#857): testMultiplies kills some, those it
// lets through escape, none is listed uncovered.
func TestTestsMutationRunsProviderLines(t *testing.T) {
	dir := vendored(t, providers)
	argv, report := php.PHP{}.TestsMutation("src", nil, []string{"testMultiplies"}, 30*time.Second)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	b, err := os.ReadFile(filepath.Join(dir, report))
	if err != nil {
		t.Fatal(err)
	}
	var r struct{ Log map[string]json.RawMessage }
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	var statuses []string // of the provider line's mutants
	for status, raw := range r.Log {
		var entries []logEntry
		_ = json.Unmarshal(raw, &entries) // stats: no mutants
		for _, e := range entries {
			if e.Mutator.OriginalStartLine == 18 {
				statuses = append(statuses, status)
			}
		}
	}
	if !slices.Contains(statuses, "killed") || slices.Contains(statuses, "uncovered") {
		t.Errorf("line 18's mutants %v, want some killed, none uncovered", statuses)
	}
}
