//go:build php

package contract

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/langtest"
	"github.com/s0enke/todd/internal/lang/php"
)

// Every PHP base tree is green: its tests pass under the PHP adapter, with
// the pinned Codeception as its vendor.
func TestBases(t *testing.T) {
	dir, err := corpus.Dir()
	if err != nil {
		t.Fatal(err)
	}
	bases, err := filepath.Glob(filepath.Join(dir, "php", "base", "*.yaml"))
	if err != nil || len(bases) == 0 {
		t.Fatalf("no PHP base trees (%v)", err)
	}
	for _, path := range bases {
		name := strings.TrimSuffix(filepath.Base(path), ".yaml")
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			files, err := corpus.Files(dir, "php", corpus.Fixture{Base: name})
			if err != nil {
				t.Fatal(err)
			}
			tree := t.TempDir()
			if err := os.Symlink("/opt/todd-php/vendor", filepath.Join(tree, "vendor")); err != nil {
				t.Fatal(err)
			}
			r := langtest.Row{Name: name, Want: "green", Files: files}
			if err := r.Check(php.PHP{}, tree, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
