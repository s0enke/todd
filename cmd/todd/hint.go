package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
)

// listed is how many pass-2 mutants an allow's hint names; a line counts
// the rest.
const listed = 10

// pass2Hint lists the pass-2 mutants among a check's events on lines of
// their own, costliest first (#250): each reached pass 2 because its own
// package's tests missed it. "" with none.
func pass2Hint(events []domainevent.Event) string {
	type mutant struct {
		at, pkg, test string
		took          time.Duration
	}
	var mutants []*mutant
	seen := map[string]*mutant{}
	var total time.Duration
	for _, e := range events {
		ran, ok := e.(domainevent.MutantNeededPassTwo)
		if !ok {
			continue
		}
		// One mutant, run in more than one pass, is one entry: by its ID, as
		// two mutants on one line can share file, line and mutator.
		at := fmt.Sprintf("%s:%d %s", ran.File, ran.Line, ran.Mutator)
		m := seen[at+" "+ran.ID]
		if m == nil {
			m = &mutant{at: at}
			seen[at+" "+ran.ID] = m
			mutants = append(mutants, m)
		}
		if ran.Test != "" {
			m.pkg, m.test = ran.Package, ran.Test
		}
		took := ran.Took.Truncate(time.Millisecond) // as its line in the log
		m.took += took
		total += took
	}
	if len(mutants) == 0 {
		return ""
	}
	slices.SortStableFunc(mutants, func(a, b *mutant) int { return cmp.Compare(b.took, a.took) })
	var s strings.Builder
	fmt.Fprintf(&s, "\ntodd: %d mutant(s) needed pass 2 (%s): their own package's tests miss them.\n", len(mutants), total)
	for _, m := range mutants[:min(listed, len(mutants))] {
		by := "no test catches it (" + m.took.String() + ")"
		if m.test != "" {
			by = "caught by " + m.test + " (" + m.pkg + ", " + m.took.String() + ")"
		}
		fmt.Fprintf(&s, "  %s: %s\n", m.at, by)
	}
	if n := len(mutants) - listed; n > 0 {
		fmt.Fprintf(&s, "  … and %d more\n", n)
	}
	s.WriteString("A unit test in the mutant's own package would catch it in pass 1, in seconds.")
	return s.String()
}
