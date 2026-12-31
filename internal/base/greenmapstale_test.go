package base

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// noRepoAt is the in-memory adapter for a project at root that no repo holds.
func noRepoAt(t *testing.T, root string) vcstest.Memory {
	return vcstest.Memory{T: t, Top: root, NoRepo: true}
}

// greenMapOf is a map of the files mapped, with these units, against the
// record of the files green, for a project in a directory of its own.
func greenMapOf(t *testing.T, green, mapped map[string]string, units []lang.Unit) GreenMap {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir()
	m := covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{}, Tests: map[string]covermap.TestFile{}},
		Map:  lang.CoverageMap{Units: units},
	}
	for f, src := range mapped {
		m.Tree.Files[f] = covermap.FileHash([]byte(src))
		if (toy.Toy{}).Classify(f) == lang.Test {
			tests, err := toy.Toy{}.Tests([]byte(src))
			if err != nil {
				t.Fatal(err)
			}
			m.Tree.Tests[f] = covermap.TestFile{Tests: tests}
		}
	}
	if err := runwire.Kept.SaveHead(root, m); err != nil {
		t.Fatal(err)
	}
	record, _ := Next(toy.Toy{}, Record{}, green, Step{})
	return MapAgainst(runwire.Kept, toy.Toy{}, runner.Config{}, root, record)
}

// The map is of another version than its record if a production file it ran
// is (#560, #1187). A test file may differ, as a green test edit moves the
// record and not the map (#1315), and a file the record does not have (e.g.
// gitignored) says nothing. The first by name is given.
func TestGreenMapStale(t *testing.T) {
	ran := []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{
		{File: "z.toy", From: 1, To: 1}, {File: "calc.toy", From: 1, To: 1}, {File: "calc_test.toy", From: 1, To: 1},
	}}}
	for _, tc := range []struct {
		name          string
		green, mapped map[string]string
		want          string
	}{
		{"the record's versions", map[string]string{"calc.toy": add, "z.toy": sub}, map[string]string{"calc.toy": add, "z.toy": sub}, ""},
		{"a production file at another version", map[string]string{"calc.toy": add, "z.toy": sub}, map[string]string{"calc.toy": add, "z.toy": mul}, "z.toy"},
		{"two of them", map[string]string{"calc.toy": add, "z.toy": sub}, map[string]string{"calc.toy": mul, "z.toy": mul}, "calc.toy"},
		{"a test file at another version", map[string]string{"calc.toy": add, "calc_test.toy": tested}, map[string]string{"calc.toy": add, "calc_test.toy": "# older\n" + tested}, ""},
		{"a file the record does not have", map[string]string{"calc.toy": add}, map[string]string{"calc.toy": add, "z.toy": mul}, ""},
		{"a file the map did not run", map[string]string{"calc.toy": add, "other.toy": sub}, map[string]string{"calc.toy": add, "other.toy": mul}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := greenMapOf(t, tc.green, tc.mapped, ran)
			if got := g.Stale(noRepoAt(t, g.root)); got != tc.want {
				t.Errorf("Stale = %q, want %q", got, tc.want)
			}
		})
	}
}
