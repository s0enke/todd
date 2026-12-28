package langtest

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// checkMutants checks the row's mutation fact (#922) in the tree after its
// step, a denied one's too, in a dir of its own under dir: l's diff mode
// mutates the lines the step changed against the tree before it (the base
// repo, runner.BaseRepo); each survivor then meets the whole project, l's
// test command, detected as pass 2 tells (mutation.Detected).
func (r Row) checkMutants(l lang.Language, dir string, env []string) error {
	if r.Mutants == "" {
		return nil
	}
	fail := func(format string, a ...any) error {
		return fmt.Errorf("%s: mutants %s: "+format, append([]any{r.Name, r.Mutants}, a...)...)
	}
	d, ok := l.(lang.DiffMutator)
	if !ok {
		return fail("the adapter has no diff mode")
	}
	dir = filepath.Join(dir, ".todd-mutants")
	err := tree(dir, r.Files, r.Before)
	old, _ := os.ReadFile(filepath.Join(dir, r.Step.File)) // a new file: empty in the base
	base := map[string]string{filepath.Join(".todd-base", r.Step.File): string(old)}
	if err := errors.Join(err, tree(dir, base, []corpus.Change{r.Step})); err != nil {
		return fail("the tree: %v", err)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: env}
	argv, report := d.DiffMutation(filepath.Dir(r.Step.File))
	b, err := mutationReport(e, dir, runner.BaseRepo(argv), report)
	if err != nil {
		return fail("%v", err)
	}
	survivors, err1 := l.ParseSurvivors(b)
	detected, err2 := l.ParseMutation(b)
	if err := errors.Join(err1, err2); err != nil {
		return fail("the report: %v", err)
	}
	var found []string
	for _, m := range detected {
		found = append(found, fmt.Sprintf("%s:%d detected", m.File, m.Line))
	}
	left := 0
	for _, m := range survivors {
		hit, err := meets(l, e, dir, m)
		if err != nil {
			return fail("%s:%d: %v", m.File, m.Line, err)
		}
		state := "detected"
		if !hit {
			state = "survived"
			left++
		}
		found = append(found, fmt.Sprintf("%s:%d %s", m.File, m.Line, state))
	}
	if len(found) == 0 || (left > 0) != (r.Mutants == "survived") {
		return fail("got %s", cmp.Or(strings.Join(found, ", "), "no mutant"))
	}
	return nil
}

// mutationReport runs the mutation argv in dir and gives its report: the
// file report, or stdout without one (Q149).
func mutationReport(e runner.Exec, dir string, argv []string, report string) ([]byte, error) {
	b, exit, timedOut, err := e.Run(dir, runner.LoadConfig().MutationTimeout, argv) // as todd's (TODD_MUTATION_TIMEOUT)
	if err != nil {
		return nil, fmt.Errorf("the mutation run failed: %w", err)
	}
	if timedOut {
		return nil, errors.New("the mutation run timed out")
	}
	if exit != 0 {
		return nil, fmt.Errorf("the mutation run failed: exit %d", exit)
	}
	if report == "" {
		return b, nil
	}
	b, err = os.ReadFile(filepath.Join(dir, report))
	if err != nil {
		return nil, fmt.Errorf("the report: %w", err)
	}
	return b, nil
}

// meets runs l's test command in dir with mutant m in place, then puts the
// file back: whether the run detected m.
func meets(l lang.Language, e runner.Exec, dir string, m lang.Mutant) (bool, error) {
	path := filepath.Join(dir, m.File)
	src, _ := os.ReadFile(path) // the run reported it: it is there
	mutated, err := judge.ApplyDiff(string(src), m.Diff)
	if err != nil {
		return false, err
	}
	werr := write(path, mutated)
	defer func() { _ = write(path, string(src)) }()
	limit := runner.LoadConfig().TestTimeout // as todd's (TODD_TEST_TIMEOUT)
	out, _, _, err := e.Run(dir, limit, l.TestCommand(limit))
	r, cause := l.Parse(out)
	return mutation.Detected(r, cause), errors.Join(werr, err)
}

// tree writes files into dir, then applies changes.
func tree(dir string, files map[string]string, changes []corpus.Change) error {
	var err error
	for name, content := range files {
		err = errors.Join(err, write(filepath.Join(dir, name), content))
	}
	for _, ch := range changes {
		if ch.Remove {
			err = errors.Join(err, os.Remove(filepath.Join(dir, ch.File)))
			continue
		}
		content, applyErr := corpus.Apply(dir, ch)
		err = errors.Join(err, applyErr, write(filepath.Join(dir, ch.File), content))
	}
	return err
}
