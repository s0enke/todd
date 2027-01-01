package cached

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/testrun"
)

// Reports answers for the reports of mutation runs from those Check has
// stored: Run does only the rest.
type Reports struct {
	Run   func(q testrun.ReportQ) testrun.ReportA
	Check Check
}

// Report asks Run for the runs without a stored report and stores what it
// gives, as far as q keeps it. Nothing runs if a stored report is one that q
// does not keep: the caller has a problem with it.
func (r Reports) Report(q testrun.ReportQ) testrun.ReportA {
	kept := r.Check.reports(q)
	a := make(testrun.ReportA, len(q.Runs))
	var left []int
	var runs []testrun.MutationRun
	for i, run := range q.Runs {
		if a[i] = kept.take(run); !a[i].Stored {
			left, runs = append(left, i), append(runs, run)
		} else if !q.Keep(a[i].Bytes) {
			return a
		}
	}
	if len(left) == 0 {
		return a
	}
	q.Runs = runs
	for j, ran := range r.Run(q) {
		a[left[j]] = ran
		if ran.Problem == "" && ran.Bytes != nil && q.Keep(ran.Bytes) {
			kept.store.PutReport(kept.files, storeKey(reportKey(runs[j])), ran.Bytes)
		}
	}
	return a
}

// reports is the store as the keys of a question for reports see it: files
// are those of the edit, without the ones that the view leaves out.
type reports struct {
	check Check
	store *outcomes.Check // nil: it may not answer, nor keep the answer
	files map[string]string
}

func (c Check) reports(q testrun.ReportQ) reports {
	r := reports{check: c, store: c.store(testrun.UnitsQ{Root: q.Root}), files: q.Files}
	if q.View != nil {
		r.store = r.store.Production(q.View.Without)
		r.files = maps.Clone(q.Files)
		maps.DeleteFunc(r.files, func(path, _ string) bool { return q.View.Without(path) })
	}
	return r
}

// take is the stored report of run, if there is one and the check may take it
// (Q89). It logs a hit or a miss (#698).
func (r reports) take(run testrun.MutationRun) testrun.Report {
	if r.store == nil || r.check.Confirm {
		return testrun.Report{}
	}
	keys := [][]string{reportKey(run)}
	if h, ok := run.(testrun.HelperRun); ok && len(h.Kept)+len(h.Only) > 0 {
		h.Kept, h.Only = nil, nil
		keys = [][]string{reportKey(h), keys[0]} // the whole run has each mutant of it too (#2135)
	}
	for _, key := range keys {
		if b, whose, ok := r.store.ReportFrom(r.files, storeKey(key)); ok {
			r.check.Events.Emit(hitOf(run, key, whose))
			return testrun.Report{Bytes: b, Stored: true}
		}
	}
	r.check.Events.Emit(missOf(run))
	return testrun.Report{}
}

// hitOf is the event of a stored report of run under key: it names the run by
// the key or by its package.
func hitOf(run testrun.MutationRun, key []string, whose savedby.Clone) domainevent.Event {
	if c, ok := run.(testrun.CaughtRun); ok {
		return domainevent.StoreHitOfPackage{Store: "pass one caught", Package: c.Package, Clone: whose}
	}
	return domainevent.StoreHitOfRun{Store: "report", Argv: key, Clone: whose}
}

// missOf is the event of a run without a stored report.
func missOf(run testrun.MutationRun) domainevent.Event {
	if c, ok := run.(testrun.CaughtRun); ok {
		return domainevent.StoreMissOfPackage{Store: "pass one caught", Package: c.Package}
	}
	return domainevent.StoreMissOfRun{Store: "report", Argv: reportKey(run)}
}

// storeKey is key as a command of the store.
func storeKey(key []string) outcomes.Command {
	return func(func([]lang.Unit) time.Duration) []string { return key }
}

// reportKey is the key of run in the store, beside the tree. No key holds a
// time limit: that comes anew in each check (#1743, #2058).
func reportKey(run testrun.MutationRun) []string {
	switch run := run.(type) {
	case testrun.ToolRun:
		if run.Parts == 0 {
			return run.Argv
		}
		return with(run.Argv, fmt.Sprintf("part %d/%d deal 2", run.Part, run.Parts)) // deal 2: no phantom checksum (#980)
	case testrun.HelperRun:
		helper := "pass-one helper " + run.Fingerprint
		if run.Planned {
			helper += " planned"
		}
		key := with(run.Argv, helper)
		if len(run.Kept)+len(run.Only) > 0 {
			b, _ := json.Marshal([]any{run.Kept, run.Only}) // sorted keys; strings and bools: no error
			key = append(key, fmt.Sprintf("spared %x", sha256.Sum256(b)))
		}
		return key
	case testrun.CheckRun:
		return with(run.Argv, "pass-one check "+run.Fingerprint)
	}
	caught := run.(testrun.CaughtRun)
	key := []string{"pass-one caught", caught.Fingerprint, caught.Package}
	for _, id := range slices.Sorted(maps.Keys(caught.Tests)) {
		key = append(key, id, strings.Join(slices.Sorted(slices.Values(caught.Tests[id])), " "))
	}
	return key
}

// with is argv with word after it; argv stays as it is.
func with(argv []string, word string) []string { return append(slices.Clone(argv), word) }
