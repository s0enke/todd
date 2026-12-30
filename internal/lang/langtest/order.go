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

// checkOrder checks the row's order fact (#2230): whether a test package that
// is in the tree before the step and in the tree after it has another order of
// initialization after it. The tree after it has all changes of a bash step,
// and a denied step's too. It fails closed: if no test package is in both
// trees, or if one of a tree has no order, neither value holds. An l without
// the capability skips the field.
func (r Row) checkOrder(l lang.Language, dir string, env []string) error {
	o, ok := l.(lang.InitOrderer)
	if !ok || r.Order == "" {
		return nil
	}
	changes := slices.Clone(r.Before)
	for ch := &r.Step; ch != nil; ch = ch.More { // a bash step's files, one call (#1545)
		changes = append(changes, *ch)
	}
	was, err1 := r.orders(l, o, filepath.Join(dir, ".todd-order-before"), r.Before, env)
	is, err2 := r.orders(l, o, filepath.Join(dir, ".todd-order-after"), changes, env)
	if err := errors.Join(err1, err2); err != nil {
		return fmt.Errorf("%s: order: %w", r.Name, err)
	}
	got := corpus.Order("none to compare")
	for pkg, order := range was {
		if is[pkg] == nil {
			continue
		}
		if !slices.Equal(order, is[pkg]) {
			got = "changed"
			break
		}
		got = "kept"
	}
	if got != r.Order {
		return fmt.Errorf("%s: order: %s, want %s", r.Name, got, r.Order)
	}
	return nil
}

// orders are o's answers for the test packages of the row's tree after changes,
// written to dir. The map run of l gives the test packages.
func (r Row) orders(l lang.Language, o lang.InitOrderer, dir string, changes []corpus.Change, env []string) (map[string][]string, error) {
	if err := tree(dir, r.Files, changes); err != nil {
		return nil, fmt.Errorf("the tree: %w", err)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: env}
	m, err := mapRun(l, dir, e, func(format string, a ...any) error { return fmt.Errorf(format[len(": "):], a...) })
	if err != nil {
		return nil, err
	}
	found := map[string][]string{}
	for _, u := range m.Units {
		found[u.Package] = nil
	}
	for pkg := range maps.Clone(found) {
		if found[pkg], err = order(o, dir, pkg, e); err != nil {
			return nil, fmt.Errorf("%s: %w", pkg, err)
		}
	}
	return found, nil
}

// order is o's answer for the test package pkg of the tree in dir.
func order(o lang.InitOrderer, dir, pkg string, e runner.Exec) ([]string, error) {
	a := o.InitOrderCommand(pkg)
	var err error
	for name, content := range a.Files {
		err = errors.Join(err, write(filepath.Join(dir, name), string(content)))
	}
	stdout, exit, _, runErr := e.Run(dir, time.Minute, a.Argv)
	if exit != 0 { // it printed something: without output, runErr has the exit code
		runErr = fmt.Errorf("exit %d", exit)
	}
	if err := errors.Join(err, runErr); err != nil {
		return nil, fmt.Errorf("the command: %w", err)
	}
	return o.ParseInitOrder(stdout)
}
