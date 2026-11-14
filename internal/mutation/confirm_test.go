package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// chance is Go whose run with the add mutant fails while marker is
// missing, and makes it: a detection by chance under load, which a run
// again does not repeat.
type chance struct {
	golang.Go
	marker string
}

func (k chance) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"sh", "-c", `if grep -q 'a - b' calc.go && [ ! -e "$1" ]; then touch "$1"; echo fail; else echo pass; fi`, "sh", k.marker}
}

// FirstFailureCommand is UnitsCommand: a run that stops at the first
// failing test fails the same (Q80).
func (k chance) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.UnitsCommand(limit, units)
}

func (chance) Parse(stdout []byte) (lang.Result, string) {
	if string(stdout) == "fail\n" {
		return lang.Red, ""
	}
	return lang.Green, ""
}

// A confirmation run of Caught (Q89, #549) takes no stored mutant run: the
// mutant caught by chance before runs again and is not caught.
func TestCaughtConfirmRunsPastTheStore(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":  "module example.com/calc\n\ngo 1.24\n",
		"calc.go": "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
	})
	k := chance{marker: filepath.Join(t.TempDir(), "ran")}
	c := runner.LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
	add := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}
	units := func(lang.Mutant) []lang.Unit { return []lang.Unit{{Package: "example.com/calc", Test: "TestAdd"}} }

	first, _ := Caught(k, c, root, nil, []lang.Mutant{add}, units)
	c.Confirm = true
	confirmed, _ := Caught(k, c, root, nil, []lang.Mutant{add}, units)

	if len(first) != 1 || !first[0] || len(confirmed) != 1 || confirmed[0] {
		t.Errorf("caught %v, then confirmed %v; want caught by chance, then not", first, confirmed)
	}
}

// Confirming is Caught as a confirmation run (Q89), for lost.Confirmed:
// the mutant caught by chance before, and stored, is not caught.
func TestConfirming(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":  "module example.com/calc\n\ngo 1.24\n",
		"calc.go": "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
	})
	k := chance{marker: filepath.Join(t.TempDir(), "ran")}
	c := runner.LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
	add := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}
	units := func(lang.Mutant) []lang.Unit { return []lang.Unit{{Package: "example.com/calc", Test: "TestAdd"}} }

	first, _ := Caught(k, c, root, nil, []lang.Mutant{add}, units)
	confirmed, _ := Confirming(k, c, root, nil)([]lang.Mutant{add}, units)

	if len(first) != 1 || !first[0] || len(confirmed) != 1 || confirmed[0] {
		t.Errorf("caught %v, then confirmed %v; want caught by chance, then not", first, confirmed)
	}
}

// UnitOf is the unit that detected each mutant (DetectedBy's), as a run
// takes it; none for a mutant whose unit can't be told, so its catch
// stands (lost.Confirmed).
func TestUnitOf(t *testing.T) {
	m, n := lang.Mutant{ID: "m"}, lang.Mutant{ID: "n"}
	units := UnitOf(map[lang.Mutant][2]string{m: {"example.com/calc", "TestAdd"}})

	if got := units(m); len(got) != 1 || got[0].Package != "example.com/calc" || got[0].Test != "TestAdd" {
		t.Errorf("m: got %v, want TestAdd of example.com/calc", got)
	}
	if got := units(n); got != nil {
		t.Errorf("n: got %v, want none", got)
	}
}
