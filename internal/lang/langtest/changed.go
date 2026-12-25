package langtest

import (
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
)

// checkChanged checks the row's changed fact (#1582): the number of tests
// that l's diff of the step's file names, from the tree before the step to
// the tree after it, a denied step's too, each in a dir of its own under
// dir; all, if the diff names each test. An l without the diff gives all.
func (r Row) checkChanged(l lang.Language, dir string) error {
	if r.Changed == "" {
		return nil
	}
	old, content, err := r.versions(filepath.Join(dir, ".todd-changed"))
	if err != nil {
		return err
	}
	names, all := lang.DiffTestFile(l, old, content).ChangedTests()
	got := corpus.Changed(strconv.Itoa(len(names)))
	if all {
		got = "all"
	}
	if got != r.Changed {
		return fmt.Errorf("%s: changed: %s, want %s", r.Name, got, r.Changed)
	}
	return nil
}
