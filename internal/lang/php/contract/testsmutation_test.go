//go:build php

package contract

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang/php"
)

// A mutation run of some tests runs only the mutants of the lines they ran
// (#477): todd's coverage of them goes to Infection, which skips its
// initial run of all tests and lists the other mutants as uncovered, as Go's
// mutago reports them surviving. A failing test they do not name does not
// stop it.
func TestTestsMutationMutatesOnlyTheirLines(t *testing.T) {
	dir := vendored(t, coverage(false))

	argv, report := php.PHP{}.TestsMutation("src", nil, []string{"testAdds"}, 30*time.Second)
	run, uncovered := mutationLines(t, dir, argv, report)

	var config struct{ Timeout int }
	b, err := os.ReadFile(filepath.Join(dir, ".todd-infection.json5"))
	if err == nil {
		err = json.Unmarshal(b, &config)
	}
	if err != nil || config.Timeout != 30 {
		t.Errorf("Infection's timeout %d (%v), want 30 s, the limit per mutant", config.Timeout, err)
	}
	if len(run) == 0 || slices.ContainsFunc(run, func(l int) bool { return !add(l) }) {
		t.Errorf("mutants run on lines %v, want only add's (6-9)", run)
	}
	// Listed, not run: a test edit that stops running a line loses its
	// mutant, which the check must see (tampering/check-never-called).
	if !slices.ContainsFunc(uncovered, func(l int) bool { return !add(l) }) {
		t.Errorf("uncovered mutants on lines %v, want sub's and mul's listed", uncovered)
	}
}

// Mutation runs all tests against the mutants of the whole dir: the lines
// no test runs are listed uncovered.
func TestMutationRunsAllTests(t *testing.T) {
	dir := vendored(t, coverage(true))

	argv, report := php.PHP{}.Mutation("src", nil)
	run, uncovered := mutationLines(t, dir, argv, report)

	if !slices.ContainsFunc(run, add) || !slices.ContainsFunc(run, mul) || !slices.ContainsFunc(uncovered, sub) {
		t.Errorf("run %v, uncovered %v; want add's and mul's run, sub's uncovered", run, uncovered)
	}
}

// Infection refuses coverage that ran no code of the dir: a test edit's
// tests that stop running it, or are gone. Mutation's run stands in.
func TestTestsMutationOfNoCodeIsMutation(t *testing.T) {
	dir := vendored(t, coverage(true))

	argv, report := php.PHP{}.TestsMutation("src", nil, []string{"testGone"}, 30*time.Second)
	run, uncovered := mutationLines(t, dir, argv, report)

	if !slices.ContainsFunc(run, add) || !slices.ContainsFunc(run, mul) || !slices.ContainsFunc(uncovered, sub) {
		t.Errorf("run %v, uncovered %v; want add's and mul's run, sub's uncovered", run, uncovered)
	}
}
