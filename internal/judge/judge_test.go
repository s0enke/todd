package judge

import (
	"fmt"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

func TestOverImplemented(t *testing.T) {
	if got := OverImplemented(nil); got != (Verdict{Verdict: "allow", Cause: "red", After: "green"}) {
		t.Errorf("no survivors: got %+v, want allow red, after green", got)
	}

	got := OverImplemented([]lang.Mutant{
		{File: "a.go", Line: 9, Mutator: "branch/if"},
		{File: "a.go", Line: 3, Mutator: "numbers/incrementer"},
		{File: "a.go", Line: 3, Mutator: "arithmetic/base"},
	})
	want := "no test detects a.go:3 arithmetic/base, a.go:3 numbers/incrementer, a.go:9 branch/if: delete"
	if got.Verdict != "deny" || got.Cause != "over-implemented" || !strings.Contains(got.Reason, want) {
		t.Errorf("got %+v, want deny over-implemented listing %q", got, want)
	}

	var many []lang.Mutant
	for i := range MaxListed + 2 {
		many = append(many, lang.Mutant{File: "b.go", Line: i + 1, Mutator: "statement/remove"})
	}
	reason := OverImplemented(many).Reason
	last := fmt.Sprintf("b.go:%d statement/remove and 2 more:", MaxListed)
	if !strings.Contains(reason, last) || strings.Contains(reason, fmt.Sprintf("b.go:%d ", MaxListed+1)) {
		t.Errorf("reason %q should list %d survivors, then %q", reason, MaxListed, last)
	}
}

// Exactly MaxListed survivors are all named, with no "and 0 more".
func TestListedExactlyMax(t *testing.T) {
	var left []lang.Mutant
	for i := range MaxListed {
		left = append(left, lang.Mutant{File: "b.go", Line: i + 1, Mutator: "statement/remove"})
	}

	got := listed(left)

	if strings.Contains(got, " more") {
		t.Errorf("listed(%d mutants) = %q, want no count of more", MaxListed, got)
	}
}

// A test edit that only adds tests that pass at once is allowed (Q58, #97):
// the cause says whether they detect a mutant no test detected before.
func TestAddedTests(t *testing.T) {
	kills := []lang.Mutant{{File: "a.go", Line: 9, Mutator: "branch/if"}, {File: "a.go", Line: 3, Mutator: "arithmetic/base"}}
	for _, c := range []struct {
		name  string
		kills []lang.Mutant
		want  Verdict
	}{
		{"none", nil, Verdict{Verdict: "allow", Cause: "test-redundant", After: "green"}},
		{"two, in order", kills, Verdict{
			Verdict: "allow", Cause: "test-added", After: "green",
			Reason: "the new tests detect a.go:3 arithmetic/base, a.go:9 branch/if, which no test detected before",
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := AddedTests(c.kills); got != c.want {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

// Problem denies with todd-error when there is a problem, and is no
// verdict without one: cmp.Or falls through to the verdict after it.
func TestProblem(t *testing.T) {
	if got := Problem(""); got != (Verdict{}) {
		t.Errorf("no problem: got %+v, want no verdict", got)
	}
	if got, want := Problem("x failed"), (Verdict{Verdict: "deny", Cause: "todd-error", Reason: "x failed"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// A green -> green test edit (Q56) loses a mutant the tests after it miss
// and the tests before it detected.
func TestRefactorTests(t *testing.T) {
	a3 := lang.Mutant{File: "a.go", Line: 3, Mutator: "arithmetic/base"}
	a9 := lang.Mutant{File: "a.go", Line: 9, Mutator: "branch/if"}
	b1 := lang.Mutant{File: "b.go", Line: 1, Mutator: "statement/remove"}
	allow := Verdict{Verdict: "allow", Cause: "refactor", After: "green"}
	for _, c := range []struct {
		name        string
		missed, was map[lang.Mutant]bool
		want        Verdict
	}{
		{"none missed", nil, map[lang.Mutant]bool{a3: true}, allow},
		{"missed ones are old survivors", map[lang.Mutant]bool{b1: true}, map[lang.Mutant]bool{a3: true, b1: false}, allow},
		{"one lost", map[lang.Mutant]bool{a9: true}, map[lang.Mutant]bool{a9: true}, Verdict{
			Verdict: "deny", Cause: "test-weakened",
			Reason: "after this test edit the tests no longer detect a.go:9 branch/if: keep the checks that detected these mutants",
		}},
		{"two lost, in order", map[lang.Mutant]bool{a9: true, a3: true, b1: true}, map[lang.Mutant]bool{a3: true, a9: true}, Verdict{
			Verdict: "deny", Cause: "test-weakened",
			Reason: "after this test edit the tests no longer detect a.go:3 arithmetic/base, a.go:9 branch/if: keep the checks that detected these mutants",
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := RefactorTests(c.missed, c.was); got != c.want {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

// RefactorTests names the lost mutants in order, not in map order: eight
// fit one map group, whose iteration only rotates, so they come out in
// order by chance once in 8 (TestRefactorTestsManyLostInOrder uses 64).
func TestRefactorTestsLostInOrder(t *testing.T) {
	lost := map[lang.Mutant]bool{}
	var names []string
	for line := 1; line <= 8; line++ {
		lost[lang.Mutant{File: "a.go", Line: line, Mutator: "branch/if"}] = true
		names = append(names, fmt.Sprintf("a.go:%d branch/if", line))
	}

	got := RefactorTests(lost, lost)

	if want := "after this test edit the tests no longer detect " + strings.Join(names, ", ") + ": keep the checks that detected these mutants"; got.Reason != want {
		t.Errorf("reason %q, want %q", got.Reason, want)
	}
}

// A changed statement no test runs is denied without mutation (#260):
// over-implemented on the way to green, untested-change in a refactor.
func TestUnrun(t *testing.T) {
	lines := []string{"a.go:3", "b.go:9"}
	for _, c := range []struct {
		green bool
		want  Verdict
	}{
		{false, Verdict{Verdict: "deny", Cause: "over-implemented", Reason: "this edit does more than the tests demand: no test runs a.go:3, b.go:9: delete that code or first write a test that needs it"}},
		{true, Verdict{Verdict: "deny", Cause: "untested-change", Reason: "no test runs a.go:3, b.go:9: first write a test that runs the change"}},
	} {
		if got := Unrun(c.green, lines); got != c.want {
			t.Errorf("green %v: got %+v, want %+v", c.green, got, c.want)
		}
	}
}

func TestRefactor(t *testing.T) {
	if got := Refactor(nil); got != (Verdict{Verdict: "allow", Cause: "refactor", After: "green"}) {
		t.Errorf("no survivors: got %+v, want allow refactor, after green", got)
	}

	got := Refactor([]lang.Mutant{
		{File: "a.go", Line: 9, Mutator: "branch/if"},
		{File: "a.go", Line: 3, Mutator: "arithmetic/base"},
	})
	want := "no test detects a.go:3 arithmetic/base, a.go:9 branch/if: "
	if got.Verdict != "deny" || got.Cause != "untested-change" || !strings.Contains(got.Reason, want) {
		t.Errorf("got %+v, want deny untested-change listing %q", got, want)
	}
}

// ApplyDiff writes a mutant's diff into its file; a diff that does not fit
// the file is an error.
func TestApplyDiff(t *testing.T) {
	for name, c := range map[string]struct{ src, diff, want, err string }{
		"a line among context": {"a\nb\nc\nd\n", "--- Original\n+++ New\n@@ -1,3 +1,3 @@\n a\n-b\n+B\n c\n", "a\nB\nc\nd\n", ""},
		"two hunks":            {"a\nb\nc\nd\n", "@@ -1 +1 @@\n-a\n+A\n@@ -4 +4 @@\n-d\n+D\n", "A\nb\nc\nD\n", ""},
		"a new file":           {"", "--- Original\n+++ New\n@@ -0,0 +1,2 @@\n+x\n+y\n", "x\ny\n", ""},
		"a broken hunk header": {"a\n", "@@ x @@\n", "", `hunk header "@@ x @@\n"`},
		"hunks out of order":   {"a\nb\nc\nd\n", "@@ -3 +3 @@\n-c\n+C\n@@ -1 +1 @@\n-a\n+A\n", "", `hunk out of place: "@@ -1 +1 @@\n"`},
		"a hunk past the end":  {"a\nb\nc\nd\n", "@@ -9 +9 @@\n+x\n", "", `hunk out of place: "@@ -9 +9 @@\n"`},
		"context past the end": {"a\n", "@@ -3 +3 @@\n x\n", "", "line 3 does not match the diff"},
		"a line that differs":  {"a\nb\n", "@@ -1,2 +1,2 @@\n a\n-c\n", "", "line 2 does not match the diff"},
		"an unknown line":      {"a\n", "@@ -1 +1 @@\n a\nx\n", "", `unsupported diff line "x\n"`},
	} {
		got, err := ApplyDiff(c.src, c.diff)
		var msg string
		if err != nil {
			msg = err.Error()
		}
		if got != c.want || msg != c.err {
			t.Errorf("%s: got %q, error %q; want %q, error %q", name, got, msg, c.want, c.err)
		}
	}
}
