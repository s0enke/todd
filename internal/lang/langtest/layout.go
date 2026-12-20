package langtest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/parsing"
	"github.com/s0enke/todd/internal/runner"
)

// checkLayout checks the row's layout fact (#1648) with l's Shape of the
// step's file in the tree before the step and in the tree after it, a
// denied step's too, each in a dir of its own under dir: moved, some
// function keeps its Body and changes its Layout; kept, none does. An
// adapter that parses through the exec prefix (lang.Parser) runs its
// parse command from dir, as the contract suite set dir up, with env.
func (r Row) checkLayout(l lang.Language, dir string, env []string) error {
	if r.Layout == "" {
		return nil
	}
	fail := func(format string, a ...any) error {
		return fmt.Errorf("%s: "+format, append([]any{r.Name}, a...)...)
	}
	l = parsing.Wrap(l, dir, func(stdin []byte, argv []string) ([]byte, error) {
		e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: env, Stdin: stdin}
		stdout, _, _, err := e.Run(dir, time.Minute, argv)
		return stdout, err
	})
	shape := func(when string, changes []corpus.Change) (lang.Shape, error) {
		d := filepath.Join(dir, ".todd-layout", when)
		if err := tree(d, r.Files, changes); err != nil {
			return lang.Shape{}, fail("the tree: %v", err)
		}
		src, err := os.ReadFile(filepath.Join(d, r.Step.File))
		if err != nil {
			return lang.Shape{}, fail("the file %s: %v", when, err)
		}
		s, err := l.Shape(src)
		if err != nil {
			return lang.Shape{}, fail("the shape %s: %v", when, err)
		}
		return s, nil
	}
	before, err := shape("before", r.Before)
	if err != nil {
		return err
	}
	changes := slices.Clone(r.Before)
	for ch := &r.Step; ch != nil; ch = ch.More { // a bash step's files, one call (#1545)
		changes = append(changes, *ch)
	}
	after, err := shape("after", changes)
	if err != nil {
		return err
	}
	got := corpus.Layout("kept")
	for name, f := range after.Funcs {
		if g, ok := before.Funcs[name]; ok && g.Body == f.Body && g.Layout != f.Layout {
			got = "moved"
		}
	}
	if got != r.Layout {
		return fail("layout: %s, want %s", got, r.Layout)
	}
	return nil
}
