package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/judge"
)

// listed is how many pass-2 mutants an allow's hint names; a line counts
// the rest.
const listed = 10

// allowContext is the hint an allow gives the agent (#173): its cause and
// the tests' result after the edit, then the pass-2 mutants.
func allowContext(v judge.Verdict, log []byte) string {
	return "todd allow: " + v.Cause + " · after: " + v.After + pass2Hint(log)
}

// pass2Hint lists the pass-2 mutants of a check's log on lines of their
// own, costliest first (#250): each reached pass 2 because its own
// package's tests missed it. "" with none.
func pass2Hint(log []byte) string {
	type mutant struct {
		at, pkg, test string
		took          time.Duration
	}
	var mutants []*mutant
	seen := map[string]*mutant{}
	var total time.Duration
	for d := json.NewDecoder(bytes.NewReader(log)); d.More(); {
		var rec struct {
			Msg, File, Mutator, Package, Test, ID string
			Line                                  int
			Ms                                    int64
		}
		if d.Decode(&rec) != nil {
			break // a torn line ends what can be read
		}
		if rec.Msg != "pass 2 mutant" {
			continue
		}
		// One mutant, run in more than one pass, is one entry: by its ID, as
		// two mutants on one line can share file, line and mutator.
		at := fmt.Sprintf("%s:%d %s", rec.File, rec.Line, rec.Mutator)
		m := seen[at+" "+rec.ID]
		if m == nil {
			m = &mutant{at: at}
			seen[at+" "+rec.ID] = m
			mutants = append(mutants, m)
		}
		if rec.Test != "" {
			m.pkg, m.test = rec.Package, rec.Test
		}
		took := time.Duration(rec.Ms) * time.Millisecond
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
