//go:build php

package contract

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/langtest"
	"github.com/s0enke/todd/internal/lang/php"
)

// Each catalogue scenario that applies to PHP and has a PHP fixture gives
// its rows; each row's tree, with the pinned Codeception as its vendor,
// gives PHP the step's after, or one alike (brokenAlike).
func TestContract(t *testing.T) {
	rows, err := langtest.Rows("php", phpScenarios(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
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
}

// brokenAlike: in PHP, compile-error and panic are one class, broken code
// (ADR 0009).
func brokenAlike(got, want string) bool {
	broken := func(s string) bool { return s == "amber/compile-error" || s == "amber/panic" }
	return broken(got) && broken(want)
}

// phpScenarios are the catalogue's scenarios that apply to PHP and have a
// PHP fixture.
func phpScenarios(t *testing.T) []string {
	t.Helper()
	dir, err := corpus.Dir()
	if err != nil {
		t.Fatal(err)
	}
	catalogue, ids, err := corpus.Catalogue(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, id := range ids {
		if _, err := os.Stat(corpus.FixturePath(dir, "php", id)); err == nil && catalogue[id].AppliesTo("php") {
			out = append(out, id)
		}
	}
	return out
}
