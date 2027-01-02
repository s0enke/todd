package mutation

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/savedby"
)

// hear makes c emit its events to the memory that it returns, and to no file
// that TODD_METRICS names (#1881).
func hear(c *runner.Config) *domaineventtest.Memory {
	heard := &domaineventtest.Memory{}
	c.Events, c.Metrics = heard, ""
	return heard
}

// storeHit is an event of a store hit: its store, and whose each answer is.
type storeHit struct {
	store  string
	clones []savedby.Clone
}

// storeHitsOf are the store hits that heard has, one for each event, in the
// order heard (#1881).
func storeHitsOf(heard *domaineventtest.Memory) []storeHit {
	var hits []storeHit
	for _, e := range heard.Events() {
		switch hit := e.(type) {
		case domainevent.StoreHits:
			hits = append(hits, storeHit{hit.Store, hit.Hits})
		case domainevent.StoreHitOfRun:
			hits = append(hits, storeHit{hit.Store, []savedby.Clone{hit.Clone}})
		case domainevent.StoreHitOfPackage:
			hits = append(hits, storeHit{hit.Store, []savedby.Clone{hit.Clone}})
		case domainevent.StoreHitOfMutant:
			hits = append(hits, storeHit{hit.Store, []savedby.Clone{hit.Clone}})
		case domainevent.DetectionMapHit:
			hits = append(hits, storeHit{"map pass one", []savedby.Clone{hit.Clone}})
		}
	}
	return hits
}

// storesHit are the stores of storeHitsOf.
func storesHit(heard *domaineventtest.Memory) []string {
	var stores []string
	for _, hit := range storeHitsOf(heard) {
		stores = append(stores, hit.store)
	}
	return stores
}

// passTwoIDs are the ids of the mutants that heard says needed pass two, in
// the order heard.
func passTwoIDs(heard *domaineventtest.Memory) []string {
	var ids []string
	for _, m := range eventsOf[domainevent.MutantNeededPassTwo](heard) {
		ids = append(ids, m.ID)
	}
	return ids
}

// runsFailed counts the tool runs that heard has with an exit code other than
// zero.
func runsFailed(heard *domaineventtest.Memory) int {
	n := 0
	for _, run := range eventsOf[domainevent.ToolRan](heard) {
		if run.Exit != 0 {
			n++
		}
	}
	return n
}

// storedRuns counts the runs that heard says were taken from the store.
func storedRuns(heard *domaineventtest.Memory) int {
	return len(eventsOf[domainevent.StoredRunTaken](heard))
}

// mapsAsked are the questions for the detection map that heard has.
func mapsAsked(heard *domaineventtest.Memory) []mapLine {
	var asked []mapLine
	for _, e := range eventsOf[domainevent.DetectionMapAsked](heard) {
		asked = append(asked, mapLine{e.Package, e.Kept, e.Again, e.Unnamed})
	}
	return asked
}

// sparedAsked are the questions of mapsAsked with the count of the mutants
// that ran against the changed and new tests only (#2135).
func sparedAsked(heard *domaineventtest.Memory) []sparedLine {
	var asked []sparedLine
	for _, e := range eventsOf[domainevent.DetectionMapAsked](heard) {
		asked = append(asked, sparedLine{e.Kept, e.Again, e.NewOnly})
	}
	return asked
}

// keysTold gives the key lines of c's events: each call gives those since the
// call before. A line is "hit functions add", "miss tree add", or "functions
// not used add calc.toy:2 why" (#2069).
func keysTold(c *runner.Config) func() []string {
	return linesTold(c, func(e domainevent.DetectionMapKeyNotUsed) []string {
		return []string{strings.Join([]string{e.Key, "not used", e.Function, e.Mutant, e.Why}, " ")}
	})
}

// answersTold is keysTold for checks of the package calc that ask only why the
// key of the reach is not used: "not used add calc/calc.toy:2 file x" (#2068).
func answersTold(t *testing.T, c *runner.Config) func() []string {
	return linesTold(c, func(e domainevent.DetectionMapKeyNotUsed) []string {
		if e.Key != "reach" {
			return nil
		}
		if e.Package != "calc" {
			t.Errorf("an event of package %q, want calc", e.Package)
		}
		return []string{"not used " + e.Function + " " + e.Mutant + " " + e.Why}
	})
}

// linesTold is keysTold with the lines that notUsed gives for a key that is
// not used.
func linesTold(c *runner.Config, notUsed func(domainevent.DetectionMapKeyNotUsed) []string) func() []string {
	heard, seen := hear(c), 0
	return func() []string {
		events := heard.Events()
		lines := []string{}
		for _, e := range events[seen:] {
			switch e := e.(type) {
			case domainevent.DetectionMapHit:
				lines = append(lines, "hit "+e.Key+" "+e.Argv[2])
			case domainevent.DetectionMapMissed:
				lines = append(lines, "miss "+e.Key+" "+e.Argv[2])
			case domainevent.DetectionMapKeyNotUsed:
				lines = append(lines, notUsed(e)...)
			}
		}
		seen = len(events)
		return lines
	}
}
