package langtest

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// checkCaught checks the row's caught fact (#2133) in the tree after its
// step, a denied one's too, in a dir of its own under dir: l mutates the
// package of the step's file against all its tests, and its report names
// the test that caught each caught mutant, or none of them. A test that is
// named catches the mutant alone too, as the core keeps the answer on that
// test (Q94). An l that names no test skips the field.
func (r Row) checkCaught(l lang.Language, dir string, env []string) error {
	n, ok := l.(lang.CatchNamer)
	if !ok || r.Caught == "" {
		return nil
	}
	fail := func(format string, a ...any) error {
		return fmt.Errorf("%s: caught: "+format, append([]any{r.Name}, a...)...)
	}
	one, ok := l.(lang.TestsMutator)
	if !ok {
		return fail("the adapter can't run one test against a mutant")
	}
	dir = filepath.Join(dir, ".todd-caught")
	if err := tree(dir, r.Files, append(slices.Clone(r.Before), r.Step)); err != nil {
		return fail("the tree: %v", err)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: env}
	// names are the caught mutants of a run, each with its test, "" for none.
	names := func(argv []string, report string) (map[string]string, error) {
		b, err := mutationReport(e, dir, argv, report)
		if err != nil {
			return nil, err
		}
		caught, err := l.ParseMutation(b)
		by, names := n.CaughtBy(b), map[string]string{}
		for _, m := range caught {
			names[m.ID] = by[m.ID]
		}
		return names, err
	}
	pkg := filepath.Dir(r.Step.File)
	all, err := names(l.Mutation(pkg, nil))
	if err != nil {
		return fail("%v", err)
	}
	if len(all) == 0 {
		return fail("no mutant")
	}
	type answer struct {
		caught map[string]string
		err    error
	}
	alone := map[string]answer{} // each named test's own run, for all its mutants
	var errs []error
	for _, id := range slices.Sorted(maps.Keys(all)) {
		test := all[id]
		switch {
		case r.Caught == "unnamed" && test != "":
			errs = append(errs, fail("%s by %s, want unnamed", id, test))
		case r.Caught == "named" && test == "":
			errs = append(errs, fail("%s by no named test, want named", id))
		case r.Caught == "named":
			a, ran := alone[test]
			if !ran {
				a.caught, a.err = names(one.TestsMutation(pkg, nil, []string{test}, runner.LoadConfig().TestTimeout))
				alone[test] = a
			}
			if a.err != nil {
				errs = append(errs, fail("%s by %s alone: %v", id, test, a.err))
			} else if _, catches := a.caught[id]; !catches {
				errs = append(errs, fail("%s by %s, which alone does not catch it", id, test))
			}
		}
	}
	return errors.Join(errs...)
}
