package result

import (
	"os"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
)

// A run that reports a table test only as its data sets, as Go's does, ran
// the table a check asked for: every test need not run (#277, #1768). A test
// whose name only starts alike is another one.
func TestCoverageResultOfATableAskedForWhole(t *testing.T) {
	for _, c := range []struct {
		name, cov string
		runs      []string
	}{
		{"its data set ran", "pass test_tab/a\n", []string{"deps", "map"}},
		{"a test named alike ran", "pass test_table\n", []string{"deps", "map", "all"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			root, log := toyProject(t)
			files := map[string]string{"calc.toy": toySub}
			shadow, problem := runner.ShadowWith(git.Adapter{}, root, files)
			if problem != "" {
				t.Fatal(problem)
			}
			defer func() { _ = os.RemoveAll(shadow) }()
			l := toyCanned{all: toyGreen, cov: c.cov, log: log}
			units := []lang.Unit{{Package: ".", Test: "test_tab"}}

			ran, timedOut, failed := coverageRun(git.Adapter{}, l, config(), root, files, units)
			r, _, _, problem := coverageResult(git.Adapter{}, l, config(), root, files, shadow, units, ran, timedOut, failed)

			if got := runs(t, log); problem != "" || r != lang.Green || !slices.Equal(got, c.runs) {
				t.Errorf("got %v %q, runs %v; want green, runs %v", r, problem, got, c.runs)
			}
		})
	}
}

// AfterGreen takes a table's data sets as the table's run too: its map has
// the table as the affected test, and the run reports a data set of it.
func TestAfterGreenOfATableAskedForWhole(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root, log := toyProject(t)
	l := toyCanned{dirty: toyNone, all: toyGreen, cov: "pass test_tab/a\n", log: log}
	head, err := staleness.Scan(git.Adapter{}, root, l)
	if err != nil {
		t.Fatal(err)
	}
	head.Environment = runner.MapEnvironment(l, config(), root)
	if err := runwire.Kept.SaveHead(root, covermap.Taken{Tree: head, Map: lang.CoverageMap{
		Units:    []lang.Unit{{Package: ".", Test: "test_tab", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}}},
		Packages: map[string]string{".": "."},
	}}); err != nil {
		t.Fatal(err)
	}

	s, problem := AfterGreen(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc.toy": toySub})

	if got := runs(t, log); problem != "" || s.Result != lang.Green || slices.Contains(got, "all") {
		t.Errorf("got %v %q, runs %v; want green without the run of every test", s.Result, problem, got)
	}
}
