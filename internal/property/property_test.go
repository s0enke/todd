package property

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// kinds classifies by name: x_test is a test file, x.txt no code.
type kinds struct{}

func (kinds) Classify(path string) lang.Kind {
	switch {
	case strings.HasSuffix(path, "_test"):
		return lang.Test
	case strings.HasSuffix(path, ".txt"):
		return lang.Other
	}
	return lang.Production
}

// tree is a tree of the production file calc, the data file data.txt and
// the test files of two packages that each have a test_a.
func tree() covermap.Tree {
	return covermap.Tree{
		Files: map[string]string{"calc": "1", "data.txt": "1", "a_test": "1", "p/a_test": "1"},
		Tests: map[string]covermap.TestFile{
			"a_test":   {NonTests: "source", Tests: map[string]string{"test_a": "a", "test_b": "b"}},
			"p/a_test": {NonTests: "source", Tests: map[string]string{"test_a": "pa"}},
		},
	}
}

func unit(pkg, test string, ran ...lang.Block) lang.Unit {
	return lang.Unit{Package: pkg, Test: test, Ran: ran}
}

func calc(from, to int) lang.Block { return lang.Block{File: "calc", From: from, To: to} }

func covMap(units ...lang.Unit) lang.CoverageMap {
	return lang.CoverageMap{Packages: map[string]string{".": ".", "p": "p"}, Units: units}
}

// Invariant (a): a stored map of the tree lists every production line that
// each unchanged test runs now.
func TestUnderListed(t *testing.T) {
	failed := unit(".", "test_a")
	failed.Failed = true
	for _, c := range []struct {
		name          string
		change        func(now *covermap.Tree)
		stored, fresh []lang.Unit
		want          []string
	}{
		{"every line listed", nil,
			[]lang.Unit{unit(".", "test_a", calc(1, 3))}, []lang.Unit{unit(".", "test_a", calc(1, 2), calc(3, 3))}, nil},
		{"more listed than run", nil,
			[]lang.Unit{unit(".", "test_a", calc(1, 9))}, []lang.Unit{unit(".", "test_a", calc(2, 2))}, nil},
		{"the last line of a block lost", nil,
			[]lang.Unit{unit(".", "test_a", calc(1, 2))}, []lang.Unit{unit(".", "test_a", calc(1, 3))},
			[]string{". test_a runs calc:3, its stored unit misses it"}},
		{"the first line of a block lost, for a subtest", nil,
			[]lang.Unit{unit(".", "test_a/x", calc(2, 3))}, []lang.Unit{unit(".", "test_a/x", calc(1, 3))},
			[]string{". test_a/x runs calc:1, its stored unit misses it"}},
		{"no stored unit, one of the same name in another package", nil,
			[]lang.Unit{unit("p", "test_a", calc(1, 1))}, []lang.Unit{unit(".", "test_a", calc(1, 1))},
			[]string{". test_a has no stored unit"}},
		{"no stored unit, one of another test", nil,
			[]lang.Unit{unit(".", "test_b", calc(1, 1))}, []lang.Unit{unit(".", "test_a", calc(1, 1))},
			[]string{". test_a has no stored unit"}},
		{"every finding after one", nil,
			[]lang.Unit{unit(".", "test_b")}, []lang.Unit{unit(".", "test_a"), unit(".", "test_b", calc(1, 2))},
			[]string{". test_a has no stored unit", ". test_b runs calc:1, its stored unit misses it", ". test_b runs calc:2, its stored unit misses it"}},
		{"a stored unit that failed runs everything, the next is compared", nil,
			[]lang.Unit{failed, unit(".", "test_b")}, []lang.Unit{unit(".", "test_a", calc(1, 1)), unit(".", "test_b", calc(1, 1))},
			[]string{". test_b runs calc:1, its stored unit misses it"}},
		{"a line of a test file", nil,
			[]lang.Unit{unit(".", "test_a")}, []lang.Unit{unit(".", "test_a", lang.Block{File: "a_test", From: 1, To: 1})}, nil},
		{"another version of a production file", func(now *covermap.Tree) { now.Files["calc"] = "2" },
			nil, []lang.Unit{unit(".", "test_a")}, nil},
		{"another version of a data file", func(now *covermap.Tree) { now.Files["data.txt"] = "2" },
			nil, []lang.Unit{unit(".", "test_a")}, nil},
		{"a new file", func(now *covermap.Tree) { now.Files["new"] = "1" },
			nil, []lang.Unit{unit(".", "test_a")}, nil},
		{"a file gone", func(now *covermap.Tree) { delete(now.Files, "calc") },
			nil, []lang.Unit{unit(".", "test_a")}, nil},
		{"other code beside the tests", func(now *covermap.Tree) {
			now.Tests["p/a_test"] = covermap.TestFile{NonTests: "other", Tests: now.Tests["p/a_test"].Tests}
		}, nil, []lang.Unit{unit(".", "test_a")}, nil},
		{"a changed test, the next is compared", func(now *covermap.Tree) {
			now.Files["a_test"] = "2"
			now.Tests["a_test"].Tests["test_a"] = "a2"
		}, nil, []lang.Unit{unit(".", "test_a"), unit(".", "test_b")}, []string{". test_b has no stored unit"}},
		{"a changed test of the same name in another package", func(now *covermap.Tree) { now.Tests["p/a_test"].Tests["test_a"] = "pa2" },
			nil, []lang.Unit{unit(".", "test_a"), unit("p", "test_a")}, []string{". test_a has no stored unit"}},
		{"a new test file", func(now *covermap.Tree) {
			now.Files["n_test"] = "1"
			now.Tests["n_test"] = covermap.TestFile{NonTests: "new", Tests: map[string]string{"test_n": "n"}}
		}, nil, []lang.Unit{unit(".", "test_n"), unit(".", "test_a")}, []string{". test_a has no stored unit"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			now := tree()
			if c.change != nil {
				c.change(&now)
			}
			got := UnderListed(kinds{}, covermap.Taken{Tree: tree(), Map: covMap(c.stored...)}, now, covMap(c.fresh...))
			if !slices.Equal(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// Invariant (b): the stored map is of the record's version of each
// production file that its units ran.
func TestOffRecord(t *testing.T) {
	stored := covermap.Taken{Tree: tree(), Map: covMap(
		unit(".", "test_a", lang.Block{File: "a_test", From: 1, To: 1}, calc(1, 1)),
		unit(".", "test_b", calc(2, 2)),
	)}
	for _, c := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"the same version", map[string]string{"calc": "1", "a_test": "1"}, nil},
		{"another version of a test file", map[string]string{"calc": "1", "a_test": "2"}, nil},
		{"another version of a file no unit ran", map[string]string{"calc": "1", "data.txt": "2"}, nil},
		{"another version", map[string]string{"calc": "2"}, []string{"the map holds another version of calc than the record"}},
		{"not in the record", nil, []string{"the map holds another version of calc than the record"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := OffRecord(kinds{}, stored, c.files); !slices.Equal(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// A pick is a step that applies to the tree. Each such step comes up both
// ways, a removal only outside: no check judges one here.
func TestPick(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "x"), []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	pool := []corpus.PoolStep{
		{Name: "gone", Change: corpus.Change{File: "x", Old: "two", New: "2"}},
		{Name: "there", Change: corpus.Change{File: "x", Old: "one", New: "1"}},
		{Name: "append", Change: corpus.Change{File: "x", Append: "a"}},
		{Name: "remove", Change: corpus.Change{File: "x", Remove: true}},
	}
	r := rand.New(rand.NewPCG(1, 0))
	got := map[Move]int{}
	for range 200 {
		m := Pick(r, root, pool)
		got[Move{PoolStep: corpus.PoolStep{Name: m.Name}, Outside: m.Outside}]++
	}
	for name, ways := range map[string][2]bool{"gone": {}, "there": {true, true}, "append": {true, true}, "remove": {false, true}} {
		for i, outside := range []bool{false, true} {
			if n := got[Move{PoolStep: corpus.PoolStep{Name: name}, Outside: outside}]; (n > 0) != ways[i] {
				t.Errorf("%s, outside %v: picked %d times, want any: %v", name, outside, n, ways[i])
			}
		}
	}
}

// A move says in a story how it was played.
func TestMoveString(t *testing.T) {
	step := corpus.PoolStep{Name: "red/x step 1"}
	if got := (Move{PoolStep: step}).String(); got != "red/x step 1" {
		t.Errorf("got %q", got)
	}
	if got := (Move{PoolStep: step, Outside: true}).String(); got != "red/x step 1 (outside)" {
		t.Errorf("got %q", got)
	}
}

// The seeds are the fixed ones, or 1 to n if a number is given; another
// text is an error, so a typo plays no short run unseen.
func TestSeeds(t *testing.T) {
	fixed := []uint64{4, 7}
	for _, c := range []struct {
		n    string
		want []uint64
		ok   bool
	}{
		{"", fixed, true},
		{"3", []uint64{1, 2, 3}, true},
		{"0", nil, false},
		{"-1", nil, false},
		{"many", nil, false},
	} {
		got, err := Seeds(c.n, fixed)
		if !slices.Equal(got, c.want) || (err == nil) != c.ok {
			t.Errorf("%q: got %v, %v; want %v, ok %v", c.n, got, err, c.want, c.ok)
		}
	}
}
