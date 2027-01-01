package cached

import (
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/testrun"
)

// Outcomes answers for the outcomes of whole runs of units from those Check has
// stored: Run does only the rest.
type Outcomes struct {
	Run     func(q testrun.OutcomeQ) testrun.OutcomeA
	Command func(units []lang.Unit) outcomes.Command // the key of a run, beside the tree
	Argv    func(units []lang.Unit) []string         // the command of a run, for its line
	Check   Check
}

// Stored is the stored outcome of q, if the check may take it: a confirmation
// run takes none (Q89). It logs a hit (#698). It logs no miss, as no run
// follows.
func (o Outcomes) Stored(q testrun.OutcomeQ) testrun.OutcomeA {
	store := o.store(q)
	if store == nil || o.Check.Confirm {
		return testrun.OutcomeA{}
	}
	kept, whose, ok := store.GetFrom(q.Files, o.Command(q.Units))
	if !ok {
		return testrun.OutcomeA{}
	}
	o.Check.Events.Emit(o.hitOf(q, whose))
	return testrun.OutcomeA{Result: kept.Result, Cause: kept.Cause, Units: kept.Units, Stored: true}
}

// Outcome is the stored outcome of q, or that of Run, which it stores with its
// cause, also an amber one (Q74, #707) and that of a confirmation run. The
// store itself keeps no timeout. It logs a hit or a miss.
func (o Outcomes) Outcome(q testrun.OutcomeQ) testrun.OutcomeA {
	if a := o.Stored(q); a.Stored {
		return a
	}
	store := o.store(q)
	if store != nil && !o.Check.Confirm {
		o.Check.Events.Emit(o.missOf(q))
	}
	a := o.Run(q)
	store.Put(q.Files, o.Command(q.Units), outcomes.Outcome{Result: a.Result, Cause: a.Cause, Units: a.Units})
	return a
}

func (o Outcomes) store(q testrun.OutcomeQ) *outcomes.Check {
	return o.Check.store(testrun.UnitsQ{Root: q.Root})
}

// hitOf is the event of a stored outcome: it names the mutant whose run it is,
// or the command of the run.
func (o Outcomes) hitOf(q testrun.OutcomeQ, whose savedby.Clone) domainevent.Event {
	if q.Mutant != nil {
		return domainevent.StoreHitOfMutant{Store: "mutant", File: q.Mutant.File, Mutant: q.Mutant.ID, Clone: whose}
	}
	return domainevent.StoredRunTaken{Argv: o.Argv(q.Units), Clone: whose}
}

// missOf is the event of an outcome that is not stored.
func (o Outcomes) missOf(q testrun.OutcomeQ) domainevent.Event {
	if q.Mutant != nil {
		return domainevent.StoreMissOfMutant{Store: "mutant", File: q.Mutant.File, Mutant: q.Mutant.ID}
	}
	return domainevent.StoreMissOfRun{Store: "units run", Argv: o.Argv(q.Units)}
}
