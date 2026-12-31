package corpus

import (
	"fmt"
	"os"
	"path/filepath"
)

// PoolStep is one file change of a fixture, for a run that plays the
// fixtures' steps in any order (#1426).
type PoolStep struct {
	Name   string // its scenario and step
	Change Change // its More is a step of its own
}

// Pool is every change of a language's fixtures on base, in order: one for
// each change of a bash step's chain, none for a commit step.
func Pool(dir, language, base string) ([]PoolStep, error) {
	ids, err := Fixtures(dir, language)
	if err != nil {
		return nil, err
	}
	var pool []PoolStep
	for _, id := range ids {
		var fx Fixture
		if err := ReadYAML(FixturePath(dir, language, id), &fx); err != nil {
			return nil, err
		}
		if fx.Base != base {
			continue
		}
		for i, ch := range fx.Steps {
			for c := &ch; c != nil; c = c.More {
				if c.File == "" { // a commit step
					continue
				}
				one := *c
				one.More = nil
				pool = append(pool, PoolStep{Name: fmt.Sprintf("%s step %d", id, i+1), Change: one})
			}
		}
	}
	return pool, nil
}

// Applies says whether ch can be made in the tree at root: an old/new
// change while its old text is there once, a remove while its file is; an
// append or a write always.
func Applies(root string, ch Change) bool {
	if ch.Remove {
		_, err := os.Stat(filepath.Join(root, ch.File))
		return err == nil
	}
	_, err := Apply(root, ch)
	return err == nil
}
