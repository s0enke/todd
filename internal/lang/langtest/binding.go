package langtest

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// checkBinding checks the row's binding fact (#2228): whether a declaration of
// the step's file that has bindings in the tree before the step and in the
// tree after it has other ones after it. The tree after it has all changes of
// a bash step, and a denied step's too. If no declaration has bindings in both
// trees, neither value holds. An l without the capability skips the field.
func (r Row) checkBinding(l lang.Language, dir string, env []string) error {
	b, ok := l.(lang.Binder)
	if !ok || r.Binding == "" {
		return nil
	}
	changes := slices.Clone(r.Before)
	for ch := &r.Step; ch != nil; ch = ch.More { // a bash step's files, one call (#1545)
		changes = append(changes, *ch)
	}
	before, err1 := r.bindings(b, filepath.Join(dir, ".todd-binding-before"), r.Before, env)
	after, err2 := r.bindings(b, filepath.Join(dir, ".todd-binding-after"), changes, env)
	if err := errors.Join(err1, err2); err != nil {
		return fmt.Errorf("%s: binding: %w", r.Name, err)
	}
	was, is := before[r.Step.File], after[r.Step.File]
	notIn := func(decls map[string][]lang.Binding) func(string, []lang.Binding) bool {
		return func(name string, _ []lang.Binding) bool { return decls[name] == nil }
	}
	maps.DeleteFunc(was, notIn(is))
	maps.DeleteFunc(is, notIn(was))
	got := corpus.Binding("changed")
	if maps.EqualFunc(was, is, slices.Equal[[]lang.Binding]) {
		got = "kept"
	}
	if len(was) == 0 {
		got = "none to compare"
	}
	if got != r.Binding {
		return fmt.Errorf("%s: binding: %s, want %s", r.Name, got, r.Binding)
	}
	return nil
}

// bindings are b's answer for the row's tree after changes, written to dir.
func (r Row) bindings(b lang.Binder, dir string, changes []corpus.Change, env []string) (lang.Bindings, error) {
	a := b.BindingsCommand()
	err := tree(dir, r.Files, changes)
	for name, content := range a.Files {
		err = errors.Join(err, write(filepath.Join(dir, name), string(content)))
	}
	if err != nil {
		return nil, fmt.Errorf("the tree: %w", err)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: env}
	stdout, exit, _, err := e.Run(dir, time.Minute, a.Argv)
	if err != nil || exit != 0 {
		return nil, fmt.Errorf("the command: exit %d, %v", exit, err)
	}
	return b.ParseBindings(stdout)
}
