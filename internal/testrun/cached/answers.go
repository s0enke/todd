package cached

import (
	"encoding/json"
	"maps"
	"sync"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/testrun"
)

// Answers is the port for the answers of the detection map over the store of a
// check. It makes the tree of each view once, so the questions of one view
// share the pointer to it.
type Answers struct {
	check Check
	mu    sync.Mutex
	views map[*testrun.View]*outcomes.Check
}

// NewAnswers is Answers over c.
func NewAnswers(c Check) *Answers {
	return &Answers{check: c, views: map[*testrun.View]*outcomes.Check{}}
}

// PassOne logs nothing: only the caller knows whether the answer still holds.
func (a *Answers) PassOne(q testrun.PassOneQ) testrun.PassOneA {
	b, whose, _ := a.store(q.Root, q.View).ReportFrom(seen(q.View, q.Files), passOneKey(q))
	return testrun.PassOneA{Bytes: b, Whose: whose}
}

func (a *Answers) KeepPassOne(q testrun.PassOneQ, answer []byte) {
	a.store(q.Root, q.View).PutReport(seen(q.View, q.Files), passOneKey(q), answer)
}

func passOneKey(q testrun.PassOneQ) outcomes.Command {
	return storeKey(append(q.Name(), q.Code...))
}

// PassTwo logs a hit or a miss (#698). A confirmation run (Q89) takes nothing.
func (a *Answers) PassTwo(q testrun.PassTwoQ) (ids []string) {
	store := a.store(q.Root, q.View)
	if store == nil || a.check.Confirm {
		return nil
	}
	b, whose, ok := store.ReportFrom(seen(q.View, q.Files), passTwoKey(q))
	if !ok {
		a.check.Events.Emit(domainevent.StoreMissOfMutant{Store: "map pass two", File: q.File, Mutant: q.Mutant})
		return nil
	}
	a.check.Events.Emit(domainevent.StoreHitOfMutant{Store: "map pass two", File: q.File, Mutant: q.Mutant, Clone: whose})
	_ = json.Unmarshal(b, &ids) // a report todd wrote: a list of strings
	return ids
}

func (a *Answers) KeepPassTwo(q testrun.PassTwoQ, ids []string) {
	b, _ := json.Marshal(ids) // strings: no error
	a.store(q.Root, q.View).PutReport(seen(q.View, q.Files), passTwoKey(q), b)
}

// store is the store whose keys see the tree of root as view does; nil: it may
// not answer, nor keep the answer.
func (a *Answers) store(root string, view *testrun.View) *outcomes.Check {
	a.mu.Lock()
	defer a.mu.Unlock()
	store := a.check.store(testrun.UnitsQ{Root: root})
	if store == nil {
		return nil
	}
	if a.views[view] == nil {
		a.views[view] = store.Production(view.Without)
	}
	return a.views[view]
}

// seen are the files that view does not leave out.
func seen(view *testrun.View, files map[string]string) map[string]string {
	files = maps.Clone(files)
	maps.DeleteFunc(files, func(path, _ string) bool { return view.Without(path) })
	return files
}

func passTwoKey(q testrun.PassTwoQ) outcomes.Command {
	return storeKey([]string{"detection map, pass two", q.File, q.Mutant})
}
