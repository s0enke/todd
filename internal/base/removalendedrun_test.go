package base

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/staleness"
	"github.com/s0enke/todd/internal/testrun/cached"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A removal of fee's guard: test_fee ran only the guard and runs base
// after it; test_fee_cap is trimmed of its line the removal broke, and
// test_fee_free deleted, at the removal's end.
const (
	feeGuarded = "fee() {\n\tif [ $1 -gt 100 ]; then\n\t\techo 0\n\t\treturn\n\tfi\n\tbase $1\n}\nbase() {\n\techo $(($1 / 10))\n}\n"
	feeRemoved = "fee() {\n\tbase $1\n}\nbase() {\n\techo $(($1 / 10))\n}\n"
	feeTests   = ". ./fee.toy\ntest_fee() {\n\t[ -n \"$(fee 200)\" ]\n}\ntest_fee_cap() {\n\t[ -n \"$(fee 300)\" ]\n\t[ \"$(fee 300)\" = 0 ]\n}\ntest_fee_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n"
	feeEnd     = ". ./fee.toy\ntest_fee() {\n\t[ -n \"$(fee 200)\" ]\n}\ntest_fee_cap() {\n\t[ -n \"$(fee 300)\" ]\n}\n"
)

// feeRepo is the in-memory adapter for feeStarted's root: a repo with
// feeGuarded, feeTests and a file that is no code committed.
func feeRepo(t *testing.T, root string) vcstest.Memory {
	t.Helper()
	m, _ := vcstest.State{
		Tracked: []string{"docs/fee.txt", "fee.toy", "fee_test.toy"},
		Content: map[string]string{"docs/fee.txt": "a tenth\n", "fee.toy": feeGuarded, "fee_test.toy": feeTests},
	}.Memory(t, root)
	return m
}

// feeStarted is a root at a last green of feeGuarded and feeTests, with
// its map, after the removal's production step; and that map's units
// moved through the step's deletion: they ran none of the guard's lines.
// The file that is no code is in a dir with no package: a map that lost it
// would be stale.
func feeStarted(t *testing.T) (root string, last covermap.Taken, moved lang.CoverageMap) {
	t.Helper()
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root = t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "docs", "fee.txt"), "a tenth\n")
	fixture.WriteFile(t, filepath.Join(root, "fee.toy"), feeGuarded)
	fixture.WriteFile(t, filepath.Join(root, "fee_test.toy"), feeTests)
	r, _ := Next(toy.Toy{}, Record{}, map[string]string{"fee.toy": feeGuarded, "fee_test.toy": feeTests}, Step{Allowed: true, Green: true, Judged: true})
	if err := Save(root, r); err != nil {
		t.Fatal(err)
	}
	tree, err := staleness.Scan(feeRepo(t, root), root, toy.Toy{})
	if err != nil {
		t.Fatal(err)
	}
	guard := []lang.Block{{File: "fee.toy", From: 2, To: 2}, {File: "fee.toy", From: 3, To: 3}, {File: "fee.toy", From: 4, To: 4}}
	last = covermap.Taken{Tree: tree, Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_fee", Ran: guard},
		{Package: ".", Test: "test_fee_cap", Ran: guard},
		{Package: ".", Test: "test_fee_free", Ran: guard},
	}}}
	if err := cachedir.Write(root, mapFile, last); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "fee.toy"), feeRemoved)
	moved = lang.CoverageMap{Packages: last.Map.Packages, Units: []lang.Unit{{Package: ".", Test: "test_fee"}, {Package: ".", Test: "test_fee_cap"}, {Package: ".", Test: "test_fee_free"}}}
	return root, last, moved
}

// feeEnded is root after the removal end of feeStarted: the map beside
// the record, and the tree with the end on disk.
func feeEnded(t *testing.T, root string) (covermap.Taken, covermap.Tree) {
	t.Helper()
	saved, _ := cachedir.Read[covermap.Taken](root, mapFile)
	fixture.WriteFile(t, filepath.Join(root, "fee_test.toy"), feeEnd)
	now, err := staleness.Scan(feeRepo(t, root), root, toy.Toy{})
	if err != nil {
		t.Fatal(err)
	}
	return saved, now
}

// deniedGreen is a deny of a step whose tests end green.
func deniedGreen() judge.Verdict {
	v := judge.Denied("weakened", "a mutant survives")
	v.After = lang.Green.String()
	return v
}

// noStanding is a tree with no standing lines.
func noStanding([]lang.Line) (map[lang.Line]lang.Stand, error) { return nil, nil }

// A kept test that ran a line the removal deleted runs other code now
// (#1384): the end runs it again, so the map lists the code it runs, and
// an edit there makes it stale.
func TestRemovalEndedRunListsTheNewCode(t *testing.T) {
	root, _, moved := feeStarted(t)
	repo := feeRepo(t, root)

	RemovalEndedRun(repo, toy.Toy{}, runner.LoadConfig(), root, "fee_test.toy", feeEnd, judge.Allowed("refactor", judge.State{Result: lang.Green}), moved, map[string]string{"fee.toy": feeRemoved})

	saved, _ := feeEnded(t, root)
	fixture.WriteFile(t, filepath.Join(root, "fee.toy"), "fee() {\n\tbase $1\n}\nbase() {\n\techo $(($1 / 5))\n}\n")
	edited, err := staleness.Scan(repo, root, toy.Toy{})
	if err != nil {
		t.Fatal(err)
	}
	stale, all := staleness.StaleThrough(saved, edited, root, noStanding)
	if all || !slices.ContainsFunc(stale, func(u lang.Unit) bool { return u.Test == "test_fee" }) {
		t.Errorf("stale %v (all %v), want test_fee", stale, all)
	}
}

// The end's re-run units replace their moved ones, and its tests' shapes
// are the tree's (#1384): the map is exact for the tree, none of it
// stale. A deleted test's unit leaves.
func TestRemovalEndedRunReplacesTheMovedUnits(t *testing.T) {
	root, _, moved := feeStarted(t)
	// The latest map is of the tree at the end: only the units the end
	// asks for run.
	end, endRepo := vcstest.Committed(t, map[string]string{"docs/fee.txt": "a tenth\n", "fee.toy": feeRemoved, "fee_test.toy": feeEnd})
	tree, err := staleness.Scan(endRepo, end, toy.Toy{})
	if err != nil {
		t.Fatal(err)
	}
	tree.Environment = runner.MapEnvironment(toy.Toy{}, runner.LoadConfig(), root)
	line2 := []lang.Block{{File: "fee.toy", From: 2, To: 2}}
	if err := cached.Save(root, covermap.Taken{Tree: tree, Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{{Package: ".", Test: "test_fee", Ran: line2}, {Package: ".", Test: "test_fee_cap", Ran: line2}}}}); err != nil {
		t.Fatal(err)
	}

	RemovalEndedRun(feeRepo(t, root), toy.Toy{}, runner.LoadConfig(), root, "fee_test.toy", feeEnd, judge.Allowed("refactor", judge.State{Result: lang.Green}), moved, map[string]string{"fee.toy": feeRemoved})

	r, _ := Load(root)
	sum := sha256.Sum256([]byte(feeRemoved))
	if h := hex.EncodeToString(sum[:]); r.Files["fee.toy"] != h {
		t.Errorf("record's fee.toy %s, want %s", r.Files["fee.toy"], h)
	}
	saved, now := feeEnded(t, root)
	var tests []string
	for _, u := range saved.Map.Units {
		tests = append(tests, u.Test)
		if !slices.Contains(u.Ran, lang.Block{File: "fee.toy", From: 5, To: 5}) {
			t.Errorf("%s ran %v, want base's line 5", u.Test, u.Ran)
		}
	}
	slices.Sort(tests)
	if !slices.Equal(tests, []string{"test_fee", "test_fee_cap"}) {
		t.Errorf("units %v, want test_fee's and test_fee_cap's", tests)
	}
	if !reflect.DeepEqual(saved.Tree.Tests["fee_test.toy"].Tests, now.Tests["fee_test.toy"].Tests) {
		t.Errorf("map's tests %v, want the tree's %v", saved.Tree.Tests["fee_test.toy"].Tests, now.Tests["fee_test.toy"].Tests)
	}
	if stale, all := staleness.StaleThrough(saved, now, root, noStanding); all || len(stale) > 0 {
		t.Errorf("stale %v (all %v), want none", stale, all)
	}
}

// A re-run that fails, or cannot run, leaves the end a test edit
// (#1384): the record and the map stay. So does a red or denied step,
// which runs nothing: no latest map is saved.
func TestRemovalEndedRunFallsBack(t *testing.T) {
	green := judge.Allowed("refactor", judge.State{Result: lang.Green})
	for _, tc := range []struct {
		name    string
		v       judge.Verdict
		content string
		ran     bool
	}{
		{"a re-run unit fails", green, ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n", true},
		{"a run with a problem", green, ". ./fee.toy\ntest_fee() {\n\tif true\n}\n", false},
		{"a red step", judge.Allowed("red", judge.State{Result: lang.Red}), feeEnd, false},
		{"a denied step", judge.Denied("weakened", "a mutant survives"), feeEnd, false},
		{"a denied green step", deniedGreen(), feeEnd, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, last, moved := feeStarted(t)
			was, _ := Load(root)

			got := RemovalEndedRun(feeRepo(t, root), toy.Toy{}, runner.LoadConfig(), root, "fee_test.toy", tc.content, tc.v, moved, map[string]string{"fee.toy": feeRemoved})

			r, _ := Load(root)
			saved, _ := cachedir.Read[covermap.Taken](root, mapFile)
			_, latest := cached.Load(root)
			if got != tc.v || !reflect.DeepEqual(r, was) || !reflect.DeepEqual(saved, last) || latest != tc.ran {
				t.Errorf("got %v, record %v, map %v, latest map %v; want %v, both kept, latest map %v", got, r, saved, latest, tc.v, tc.ran)
			}
		})
	}
}
