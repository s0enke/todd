package start

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// results are the units of a tree, as "package test", and whether each
// passes.
type results map[string]bool

// telling is toy whose coverage run gives now's results of the units it is
// asked for, or says that the tree does not build if now is nil. A unit ran
// line 2 of its package's calc.toy. It counts its runs and lists no packages.
type telling struct {
	toy.Toy
	now  *results
	runs *int
}

func (l telling) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	*l.runs++
	out := ""
	if *l.now == nil {
		out = noBuild
	}
	for _, name := range slices.Sorted(maps.Keys(*l.now)) {
		pkg, test, _ := strings.Cut(name, " ")
		u := lang.Unit{Package: pkg, Test: test}
		if only != nil && !slices.ContainsFunc(only, func(a lang.Unit) bool { return covermap.Covers(a, u) }) {
			continue
		}
		result := "fail"
		if (*l.now)[name] {
			result = "pass"
		}
		out += "package " + pkg + "\nran " + pkg + "/calc.toy 2\n" + result + " " + test + "\n"
	}
	return &lang.Analysis{Argv: []string{"printf", "%s", out}}
}

func (telling) DepsCommand() []string { return []string{"true"} }

// onDisk makes fs the only files of root, and gives a VCS without a repo
// there.
func onDisk(t *testing.T, root string, fs files) vcstest.Memory {
	t.Helper()
	left, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range left {
		if err := os.RemoveAll(filepath.Join(root, e.Name())); err != nil {
			t.Fatal(err)
		}
	}
	fixture.WriteFiles(t, root, fs)
	return vcstest.Memory{T: t, Top: root, NoRepo: true, Paths: slices.Sorted(maps.Keys(fs))}
}

// logged are the coverage map lines and the tool runs of c's metrics file, a
// tool run by its program, without telling's DepsCommand.
func logged(t *testing.T, c runner.Config) (lines []string) {
	t.Helper()
	b, err := os.ReadFile(c.Metrics)
	if err != nil {
		t.Fatal(err)
	}
	for l := range strings.Lines(string(b)) {
		var line struct {
			Msg  string
			Argv []string
		}
		if err := json.Unmarshal([]byte(l), &line); err != nil {
			t.Fatal(err)
		}
		switch {
		case line.Msg == "coverage map":
			lines = append(lines, line.Msg)
		case line.Msg == "tool run" && line.Argv[0] != "true":
			lines = append(lines, line.Argv[0])
		}
	}
	return lines
}

// A test that failed in the kept map runs again at each start, also when the
// change does not touch it: an old failure whose cause is gone, or whose test
// is, does not decide the result, and one that is still there does. Each
// start makes one run (#2095).
func TestBeforeOfAnOldFailure(t *testing.T) {
	const (
		stays = ". ./b/calc.toy\ntest_stays() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n"
		old   = stays + "test_old() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n"
		table = stays + "test_table() {\n\trows ok bad\n}\n"
	)
	disk := func(test string) files {
		return files{"a/calc.toy": add, "a/calc_test.toy": addTest, "b/calc.toy": add, "b/calc_test.toy": test}
	}
	// but is fs with content in file, or without file if content is "".
	but := func(fs files, file, content string) files {
		fs = maps.Clone(fs)
		fs[file] = content
		if content == "" {
			delete(fs, file)
		}
		return fs
	}
	elsewhere := but(disk(old), "a/more.toy", unused) // no test runs it
	failing := results{"a test_add": true, "b test_stays": true, "b test_old": false}
	repairedOld := results{"a test_add": true, "b test_stays": true, "b test_old": true}
	without := results{"a test_add": true, "b test_stays": true}
	type step struct {
		disk  files
		now   results // nil: it does not build
		want  lang.Result
		cause string
	}
	first := step{disk(old), failing, lang.Red, ""}
	broken := step{but(disk(old), "a/more.toy", doesNotBuild), nil, lang.Amber, "compile-error"}
	for _, tc := range []struct {
		name  string
		steps []step
	}{
		{"its cause is gone", []step{first, {elsewhere, repairedOld, lang.Green, ""}}},
		{"it is still there", []step{first, {elsewhere, failing, lang.Red, ""}, {but(elsewhere, "a/more.toy", repaired), failing, lang.Red, ""}}},
		{"it is still there, then its cause is gone", []step{first, {elsewhere, failing, lang.Red, ""}, {but(elsewhere, "a/more.toy", repaired), repairedOld, lang.Green, ""}}},
		{"its test is deleted", []step{first, {disk(stays), without, lang.Green, ""}}},
		{"its file is deleted", []step{first, {but(disk(old), "b/calc_test.toy", ""), results{"a test_add": true}, lang.Green, ""}}},
		{"its package is deleted", []step{first, {but(but(disk(old), "b/calc_test.toy", ""), "b/calc.toy", ""), results{"a test_add": true}, lang.Green, ""}}},
		{"its test is renamed and repaired", []step{first,
			{disk(stays + "test_new() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"), results{"a test_add": true, "b test_stays": true, "b test_new": true}, lang.Green, ""}}},
		{"only its row of a table test is gone", []step{
			{disk(table), results{"a test_add": true, "b test_stays": true, "b test_table/ok": true, "b test_table/bad": false}, lang.Red, ""},
			{disk(strings.Replace(table, " bad", "", 1)), results{"a test_add": true, "b test_stays": true, "b test_table/ok": true}, lang.Green, ""}}},
		{"production code repairs it", []step{first, {but(disk(old), "b/calc.toy", sub), repairedOld, lang.Green, ""}}},
		{"the build breaks, then its cause is gone", []step{first, broken, {elsewhere, repairedOld, lang.Green, ""}}},
		{"the build breaks, then it is still there", []step{first, broken, {elsewhere, failing, lang.Red, ""}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, root := ownCache(t), t.TempDir()
			var now results
			var runs int
			l := telling{now: &now, runs: &runs}
			for i, s := range tc.steps {
				vcs := onDisk(t, root, s.disk)
				now = s.now
				want := map[lang.UnitID]bool{}
				for name, passes := range s.now {
					pkg, test, _ := strings.Cut(name, " ")
					want[lang.UnitID{pkg, test}] = passes
				}

				got, started, problem := Before(runwire.Broker, runwire.Kept, vcs, l, c, root)

				if !started || problem != "" || got.Result != s.want || got.Cause != s.cause || !maps.Equal(got.Units, want) {
					t.Errorf("step %d: got %+v, started %v, problem %q; want a start: %v %q of %v", i, got, started, problem, s.want, s.cause, want)
				}
				if k := keptOf(root); !maps.Equal(k.units(), want) {
					t.Errorf("step %d: the map's units %v, want %v", i, k.units(), want)
				}
				if log := logged(t, c); runs != i+1 || !slices.Equal(log, slices.Repeat([]string{"printf", "coverage map"}, i+1)) {
					t.Errorf("step %d: %d coverage runs, log %q; want one run for each start and no other", i, runs, log)
				}
			}
		})
	}
}

// The accepted gap (maintainer, Q152): a test that fails only under coverage
// makes each start red, though it passes in a plain run. The fix is in the
// test, as in #1634 (#2095).
func TestBeforeOfATestThatFailsOnlyUnderCoverage(t *testing.T) {
	c, root := ownCache(t), t.TempDir()
	fs := calc(add)
	fs["calc_test.toy"] = addTest + "test_plain() {\n\t[ -z \"$toy_trace\" ]\n}\n"
	for _, more := range []string{unused, repaired} {
		fs["more.toy"] = more
		vcs := onDisk(t, root, fs)

		got, started, problem := Before(runwire.Broker, runwire.Kept, vcs, toy.Toy{}, c, root)

		if !started || problem != "" || got.Result != lang.Red || got.Units[lang.UnitID{".", "test_plain"}] || !got.Units[lang.UnitID{".", "test_add"}] {
			t.Errorf("got %+v, started %v, problem %q; want a start, red by test_plain alone", got, started, problem)
		}
		if plain := runner.Results(vcs, toy.Toy{}, c).Units(testrun.UnitsQ{Root: root}); plain.Result != lang.Green {
			t.Errorf("a plain run gives %+v, want green", plain)
		}
	}
}
