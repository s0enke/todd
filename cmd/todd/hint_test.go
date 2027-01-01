package main

import (
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
)

// pass2 is the event of a pass-2 mutant.
func pass2(file string, line int, id, pkg, test string, ms int) domainevent.Event {
	return domainevent.MutantNeededPassTwo{File: file, Line: line, Mutator: "branch/if", ID: id, Package: pkg, Test: test, Took: time.Duration(ms) * time.Millisecond}
}

// otherKind is an event of a kind that no hint knows, also if it holds the
// fields of one that a hint knows.
type otherKind struct{ domainevent.Event }

// When the check ran pass 2, an allow's hint lists those mutants, costliest
// first, and says a unit test in their own package would catch them in
// pass 1 (#250). It takes them from the events of the check by their type
// (#1874).
func TestPass2Hint(t *testing.T) {
	for _, c := range []struct {
		name   string
		events []domainevent.Event
		want   string
	}{
		{"no event", nil, ""},
		{"no pass 2", []domainevent.Event{otherKind{}, mapRun}, ""},
		{"pass 2, costliest first", []domainevent.Event{pass2("a/a.go", 3, "a", "", "", 2000), otherKind{pass2("c/c.go", 9, "c", "", "", 5)}, pass2("b/b.go", 7, "b", "example.com/m", "TestB", 480000)},
			"\ntodd: 2 mutant(s) needed pass 2 (8m2s): their own package's tests miss them.\n" +
				"  b/b.go:7 branch/if: caught by TestB (example.com/m, 8m0s)\n" +
				"  a/a.go:3 branch/if: no test catches it (2s)\n" +
				"A unit test in the mutant's own package would catch it in pass 1, in seconds."},
		{"the same mutant twice", []domainevent.Event{pass2("a/a.go", 3, "a", "example.com/m", "TestA", 3000), pass2("a/a.go", 3, "a", "", "", 1000)},
			"\ntodd: 1 mutant(s) needed pass 2 (4s): their own package's tests miss them.\n" +
				"  a/a.go:3 branch/if: caught by TestA (example.com/m, 4s)\n" +
				"A unit test in the mutant's own package would catch it in pass 1, in seconds."},
		{"two mutants on one line", []domainevent.Event{pass2("a/a.go", 3, "a1", "example.com/m", "TestA", 3000), pass2("a/a.go", 3, "a2", "", "", 1000)},
			"\ntodd: 2 mutant(s) needed pass 2 (4s): their own package's tests miss them.\n" +
				"  a/a.go:3 branch/if: caught by TestA (example.com/m, 3s)\n" +
				"  a/a.go:3 branch/if: no test catches it (1s)\n" +
				"A unit test in the mutant's own package would catch it in pass 1, in seconds."},
		{"whole milliseconds", []domainevent.Event{domainevent.MutantNeededPassTwo{File: "a/a.go", Line: 3, Mutator: "branch/if", Took: 1500*time.Millisecond + 700*time.Microsecond}},
			"\ntodd: 1 mutant(s) needed pass 2 (1.5s): their own package's tests miss them.\n" +
				"  a/a.go:3 branch/if: no test catches it (1.5s)\n" +
				"A unit test in the mutant's own package would catch it in pass 1, in seconds."},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := pass2Hint(c.events); got != c.want {
				t.Errorf("got\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}

// The list keeps the ten costliest; a line counts the rest, if any.
func TestPass2HintCapped(t *testing.T) {
	var events []domainevent.Event
	for i := 1; i <= 12; i++ {
		events = append(events, pass2("a/a.go", i, "", "", "", i*1000))
		got := pass2Hint(events)
		if i == 10 && strings.Contains(got, "more") {
			t.Errorf("ten mutants: got\n%s\nwant no line for more", got)
		}
		if i == 11 && !strings.Contains(got, "  … and 1 more\n") {
			t.Errorf("eleven mutants: got\n%s\nwant 1 more", got)
		}
		if i == 12 && (!strings.Contains(got, "  a/a.go:12 ") || !strings.Contains(got, "  a/a.go:3 ") || strings.Contains(got, "  a/a.go:2 ") || !strings.Contains(got, "  … and 2 more\n")) {
			t.Errorf("twelve mutants: got\n%s\nwant lines 12 down to 3, and 2 more", got)
		}
	}
}
