package langtest

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// checkReads checks the reads fact of the row (#2197) in the tree after its
// step, with all changes of a bash step and those of a denied step too, in a dir
// of its own under dir. For each package dir that the fact names, l mutates the
// package against all its tests, and the report has a record of what each mutant
// read (readsReport). The names of these records that the tests do not read in the map run of
// l are the fact. A mutant that the type check removed ran no test and needs no
// record. An adapter without the fact skips the field.
func (r Row) checkReads(l lang.Language, dir string, env []string) error {
	mr, ok := l.(lang.MutantReader)
	if !ok || r.Reads == nil {
		return nil
	}
	fail := func(format string, a ...any) error {
		return fmt.Errorf("%s: reads"+format, append([]any{r.Name}, a...)...)
	}
	changes := slices.Clone(r.Before)
	for ch := &r.Step; ch != nil; ch = ch.More { // a bash step's files, one call (#1545)
		changes = append(changes, *ch)
	}
	dir = filepath.Join(dir, ".todd-reads")
	if err := tree(dir, r.Files, changes); err != nil {
		return fail(": the tree: %v", err)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: env}
	m, err := mapRun(l, dir, e, fail)
	if err != nil {
		return err
	}
	for _, pkg := range slices.Sorted(maps.Keys(r.Reads)) {
		tests := map[string]bool{}
		for _, u := range m.Units {
			if m.Packages[u.Package] != pkg {
				continue
			}
			if u.Read == nil || u.Read.All {
				return fail(" of %q: %s does not tell what it read", pkg, u.Test)
			}
			for _, name := range namesOf(u.Read) {
				tests[name] = true
			}
		}
		b, removed, err := readsReport(l, e, dir, pkg)
		mutants, parseErr := ranMutants(l, b, removed)
		if err := errors.Join(err, parseErr); err != nil {
			return fail(" of %q: %v", pkg, err)
		}
		if len(mutants) == 0 {
			return fail(" of %q: no mutant", pkg)
		}
		reads, fresh := mr.MutantReads(b), map[string]bool{}
		for _, mutant := range mutants {
			read := reads[mutant.ID]
			if read == nil || read.All {
				return fail(" of %q: no record of the mutant %s", pkg, mutant.ID)
			}
			addFresh(read, tests, fresh)
		}
		if got, want := slices.Sorted(maps.Keys(fresh)), slices.Sorted(slices.Values(r.Reads[pkg])); !slices.Equal(got, want) {
			return fail(" of %q: %v, want %v", pkg, got, want)
		}
	}
	return nil
}

// ranMutants is the mutants of the report b that ran the tests: the survivors,
// the detected and the unconfirmed ones, without those that the type check removed.
func ranMutants(l lang.Language, b []byte, removed map[string]bool) ([]lang.Mutant, error) {
	detected, err1 := l.ParseMutation(b)
	survivors, err2 := l.ParseSurvivors(b)
	var unconfirmed []lang.Mutant
	var err3 error
	if u, ok := l.(lang.Unconfirmer); ok {
		unconfirmed, err3 = u.ParseUnconfirmed(b)
	}
	mutants := slices.DeleteFunc(slices.Concat(survivors, detected, unconfirmed), func(m lang.Mutant) bool { return removed[m.ID] })
	parseErr := errors.Join(err1, err2, err3)
	return mutants, parseErr
}

// addFresh adds to fresh each name of read that is not in tests.
func addFresh(read *lang.Reads, tests map[string]bool, fresh map[string]bool) {
	for _, name := range namesOf(read) {
		if !tests[name] {
			fresh[name] = true
		}
	}
}

// readsReport is the report that tells what the mutants of pkg read in dir: of
// l's pass-one helper, as only that one tells it, with the mutants that its type
// check removed. An l without a helper tells it in the report of its own
// mutation run.
func readsReport(l lang.Language, e runner.Exec, dir, pkg string) (report []byte, removed map[string]bool, err error) {
	po, ok := l.(lang.PassOner)
	if !ok {
		argv, file := l.Mutation(pkg, nil)
		report, err = mutationReport(e, dir, argv, file)
		return report, nil, err
	}
	argv, file := l.MutantList(pkg, nil)
	listing, err := mutationReport(e, dir, argv, file)
	mutants, parseErr := l.ParseMutation(listing)
	err = errors.Join(err, parseErr)
	mutated := map[string]string{}
	for _, m := range mutants {
		src, _ := os.ReadFile(filepath.Join(dir, m.File)) // the run listed it: it is there
		content, applyErr := judge.ApplyDiff(string(src), m.Diff)
		mutated[m.ID], err = content, errors.Join(err, applyErr)
	}
	helper := po.PassOneFor(lang.PassOneRun{Listing: listing, Limit: time.Minute, CPULimit: time.Minute, Mutated: mutated})
	files := helper.(interface {
		MutationFiles(pkg string, funcs []string) map[string][]byte
	}).MutationFiles(pkg, nil)
	writeErr := runner.WriteFiles(dir, files)
	argv, file = helper.Mutation(pkg, nil)
	if sm, ok := helper.(interface {
		MutationStdin(pkg string, funcs []string) []byte
	}); ok {
		e.Stdin = sm.MutationStdin(pkg, nil)
	}
	report, runErr := mutationReport(e, dir, argv, file)
	if _, ok := helper.(interface{ StreamsEvents() }); ok && runErr == nil {
		report, runErr = streamReport(report)
	}
	removed = map[string]bool{}
	for _, m := range po.PassOneStats(report).TypeCheckRemovedMutants {
		removed[m.ID] = true
	}
	return report, removed, errors.Join(err, writeErr, runErr)
}

// namesOf are the names of each kind in r.
func namesOf(r *lang.Reads) []string {
	return slices.Concat(r.Files, r.Dirs, r.Stats, r.Programs)
}
