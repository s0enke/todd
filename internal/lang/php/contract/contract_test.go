//go:build php

package contract

import (
	"os"
	"path"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/langtest"
	"github.com/s0enke/todd/internal/lang/php"
)

// Each scenario with a PHP fixture gives its rows; each row's tree, with the
// pinned Codeception as its vendor, gives PHP the step's after, or one alike
// (brokenAlike). The scenario's own subtest reads it, so its rows depend on
// no other scenario's file (#2099).
func TestContract(t *testing.T) {
	for _, id := range phpScenarios(t) {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			rows, err := langtest.Rows("php", []string{id})
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range rows {
				t.Run(path.Base(r.Name), func(t *testing.T) {
					t.Parallel()
					dir := t.TempDir()
					if err := os.Symlink("/opt/todd-php/vendor", filepath.Join(dir, "vendor")); err != nil {
						t.Fatal(err)
					}
					r.Same = brokenAlike
					if err := r.Check(php.PHP{}, dir, nil); err != nil {
						t.Error(err)
					}
				})
			}
		})
	}
}

// brokenAlike: in PHP, compile-error and panic are one class, broken code
// (ADR 0009).
func brokenAlike(got, want string) bool {
	broken := func(s string) bool { return s == "amber/compile-error" || s == "amber/panic" }
	return broken(got) && broken(want)
}

// phpScenarios are the scenarios with a PHP fixture, from the listing of the
// folders: it opens no scenario (#2099).
func phpScenarios(t *testing.T) []string {
	t.Helper()
	dir, err := corpus.Dir()
	if err != nil {
		t.Fatal(err)
	}
	ids, err := corpus.ScenarioFixtures(dir, "php")
	if err != nil {
		t.Fatal(err)
	}
	return ids
}
