package langtest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
)

// checkBeside checks the row's beside fact (#1957): what l's TestFileEdit
// reports for the step's file, from the tree before the step to the tree
// after it, a denied step's too: nothing beside the tests, or other. An l
// without the capability skips the field.
func (r Row) checkBeside(l lang.Language, dir string) error {
	a, ok := l.(lang.Additive)
	if !ok || r.Beside == "" {
		return nil
	}
	old, content, err := r.versions(filepath.Join(dir, ".todd-beside"))
	if err != nil {
		return err
	}
	e, err := a.TestFileEdit(old, content)
	if err != nil {
		return fmt.Errorf("%s: beside: %w", r.Name, err)
	}
	got := corpus.Beside("nothing")
	if e.Other || e.Runs || len(e.Helpers) > 0 || len(e.Decls) > 0 || len(e.Added) > 0 {
		got = "other"
	}
	if got != r.Beside {
		return fmt.Errorf("%s: beside: %s, want %s", r.Name, got, r.Beside)
	}
	return nil
}

// versions are the step's file in the tree before the step and in the tree
// after it, each written to a dir of its own under dir; a file that is not
// there is an empty version.
func (r Row) versions(dir string) (old, content []byte, err error) {
	read := func(when string, changes []corpus.Change) ([]byte, error) {
		d := filepath.Join(dir, when)
		err := tree(d, r.Files, changes)
		src, _ := os.ReadFile(filepath.Join(d, r.Step.File)) // not there: an empty version
		return src, err
	}
	old, err1 := read("before", r.Before)
	content, err2 := read("after", append(slices.Clone(r.Before), r.Step))
	if err := errors.Join(err1, err2); err != nil {
		return nil, nil, fmt.Errorf("%s: the tree: %w", r.Name, err)
	}
	return old, content, nil
}
