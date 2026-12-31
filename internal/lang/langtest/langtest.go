// Package langtest is the shared contract suite (Q100, #772): each
// adapter's test reads the Rows of its language and checks each with
// itself, in its own package, as the callers of fstest.TestFS do. A row
// runs a catalogue step's tree through the adapter directly, its test
// command and Parse, with no git and no check, and compares the result
// with the step's after.
package langtest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// Row is one catalogue step of a scenario in a language.
type Row struct {
	Name    string                      // scenario/step<n>
	Want    string                      // the step's after: result or result/cause
	Files   map[string]string           // the fixture's base with its own files
	Changes []corpus.Change             // the changes up to this step that land (Step.Lands)
	Same    func(got, want string) bool // nil: got must equal Want
	Mutants corpus.Mutants              // the step's mutation fact (#922); "": none to check
	Before  []corpus.Change             // the changes before this step that land (Step.Lands)
	Step    corpus.Change               // this step's own change
	Reach   map[string][]string         // the step's reach fact (#1409); nil: none to check
	Built   *bool                       // the step's built fact (#1409); nil: none to check
	Layout  corpus.Layout               // the step's layout fact (#1648); "": none to check
	Package string                      // the step's package fact (#1917); "": none to check
	Changed corpus.Changed              // the step's changed fact (#1582); "": none to check
	Beside  corpus.Beside               // the step's beside fact (#1957); "": none to check
	Binding corpus.Binding              // the step's binding fact (#2228); "": none to check
	Order   corpus.Order                // the step's order fact (#2230); "": none to check
	Caught  corpus.Caught               // the step's caught fact (#2133); "": none to check
	Calls   corpus.Calls                // the step's calls fact (#2069); nil: none to check
	Runs    string                      // the step's runs fact (#2201); "": none to check
	Reads   map[string][]string         // the step's reads fact (#2197); nil: none to check
}

// Rows are the rows of each step of the scenarios ids in language, from
// the corpus dir of the module the working dir is in. An outside step
// builds no row (#1425).
func Rows(language string, ids []string) ([]Row, error) {
	dir, err := corpus.Dir()
	catalogue, _, readErr := corpus.Catalogue(dir) // with no dir, no catalogue either
	if err := errors.Join(err, readErr); err != nil {
		return nil, err
	}
	var rows []Row
	for _, id := range ids {
		var fx corpus.Fixture
		readErr := corpus.ReadYAML(corpus.FixturePath(dir, language, id), &fx)
		files, err := corpus.Files(dir, language, fx) // with no fixture, no base either
		if err := errors.Join(readErr, err); err != nil {
			return nil, err
		}
		var changes []corpus.Change
		for i, step := range catalogue[id].Steps {
			before := slices.Clone(changes)
			if step.Lands() {
				for ch := &fx.Steps[i]; ch != nil; ch = ch.More { // a bash step's files, one call (#1545)
					changes = append(changes, *ch)
				}
			}
			if step.Kind == "outside" { // no check judged it (#1425)
				continue
			}
			rows = append(rows, Row{Name: fmt.Sprintf("%s/step%d", id, i+1), Want: step.After, Files: files, Changes: slices.Clone(changes), Mutants: step.Mutants, Reach: step.Reach, Built: step.Built, Layout: step.Layout, Package: step.Package, Changed: step.Changed, Beside: step.Beside, Binding: step.Binding, Order: step.Order, Caught: step.Caught, Calls: step.Calls, Runs: step.Runs, Reads: step.Reads, Before: before, Step: fx.Steps[i]})
		}
	}
	return rows, nil
}

// Check writes the row's tree into dir, runs l's test command there behind
// the exec prefix (TODD_EXEC) with env added, and compares what l parses
// with Want: equal, or alike by Same when it is set. Then it checks the
// row's Mutants, if any (checkMutants), its reach and built facts
// (checkListing), its calls fact (checkCalls), its runs fact (checkRuns), its reads
// fact (checkReads), its layout fact (checkLayout), its changed fact (checkChanged), its beside fact (checkBeside), its
// binding fact (checkBinding), its order fact (checkOrder) and its caught fact (checkCaught). Those facts are about
// the tree after the step, a denied step's too (layout, changed, beside, binding
// and order: against the tree before it); after keeps its meaning, the tree as the catalogue leaves
// it, which a denied step does not change. Last, its package fact
// (checkPackage), in that tree.
func (r Row) Check(l lang.Language, dir string, env []string) error {
	if err := tree(dir, r.Files, r.Changes); err != nil {
		return err
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: env}
	out, _, timedOut, err := e.Run(dir, time.Minute, l.TestCommand(time.Minute))
	if err != nil {
		return err
	}
	result, cause := l.Parse(out)
	got := result.String()
	if cause != "" {
		got += "/" + cause
	}
	if same := r.Same; got != r.Want && (same == nil || !same(got, r.Want)) {
		return fmt.Errorf("%s: after %q (timed out: %v), want %q", r.Name, got, timedOut, r.Want)
	}
	if err := r.checkMutants(l, dir, env); err != nil {
		return err
	}
	if err := r.checkListing(l, dir, env); err != nil {
		return err
	}
	if err := r.checkCalls(l, dir, env); err != nil {
		return err
	}
	if err := r.checkRuns(l, dir, env); err != nil {
		return err
	}
	if err := r.checkReads(l, dir, env); err != nil {
		return err
	}
	if err := r.checkLayout(l, dir, env); err != nil {
		return err
	}
	if err := r.checkChanged(l, dir); err != nil {
		return err
	}
	if err := r.checkBeside(l, dir); err != nil {
		return err
	}
	if err := r.checkBinding(l, dir, env); err != nil {
		return err
	}
	if err := r.checkOrder(l, dir, env); err != nil {
		return err
	}
	if err := r.checkCaught(l, dir, env); err != nil {
		return err
	}
	return r.checkPackage(l, dir, env, l.UnitResults(out))
}

// write writes content to path, making its dir.
func write(path, content string) error {
	return errors.Join(os.MkdirAll(filepath.Dir(path), os.ModePerm), os.WriteFile(path, []byte(content), os.ModePerm))
}
