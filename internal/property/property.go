// Package property is what the property test plays and checks (Q129): its
// moves, taken from the corpus, and the invariants of todd's stored state.
package property

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// Classifier tells a file's kind, as a language adapter does.
type Classifier interface {
	Classify(path string) lang.Kind
}

// Move is one step of a story.
type Move struct {
	corpus.PoolStep
	Outside bool // it lands with no check
}

// String names the move in a story.
func (m Move) String() string {
	if m.Outside {
		return m.Name + " (outside)"
	}
	return m.Name
}

// Seeds are the seeds to play: 1 to n, or the fixed ones if n is empty.
func Seeds(n string, fixed []uint64) ([]uint64, error) {
	if n == "" {
		return fixed, nil
	}
	last, err := strconv.ParseUint(n, 10, 64)
	if err != nil || last == 0 {
		return nil, fmt.Errorf("the number of seeds is %q, want 1 or more", n)
	}
	var seeds []uint64
	for seed := range last {
		seeds = append(seeds, seed+1)
	}
	return seeds, nil
}

// Pick is a random step of pool among those that apply to the tree at root,
// of which there must be one. It is an edit or outside, each as often; a
// removal is always outside, as only a Bash call removes a file.
func Pick(r *rand.Rand, root string, pool []corpus.PoolStep) Move {
	var apply []corpus.PoolStep
	for _, s := range pool {
		if corpus.Applies(root, s.Change) {
			apply = append(apply, s)
		}
	}
	s := apply[r.IntN(len(apply))]
	return Move{PoolStep: s, Outside: r.IntN(2) == 0 || s.Change.Remove}
}

// UnderListed checks invariant (a): if stored is a map of now, it lists each
// production line that a test runs in fresh, the map of a new run of now. A
// test that changed since stored is not compared, nor is a unit that failed
// in it, which counts as running everything.
func UnderListed(l Classifier, stored covermap.Taken, now covermap.Tree, fresh lang.CoverageMap) []string {
	if !sameCode(l, stored.Tree, now) {
		return nil
	}
	var found []string
	for _, u := range fresh.Units {
		if !sameTest(stored.Tree, now, fresh.Packages, u) {
			continue
		}
		name := u.Package + " " + u.Test
		i := slices.IndexFunc(stored.Map.Units, func(s lang.Unit) bool { return s.Package == u.Package && s.Test == u.Test })
		if i < 0 {
			found = append(found, name+" has no stored unit")
			continue
		}
		if stored.Map.Units[i].Failed {
			continue
		}
		listed := lines(l, stored.Map.Units[i])
		for _, line := range slices.Sorted(maps.Keys(lines(l, u))) {
			if !listed[line] {
				found = append(found, name+" runs "+line+", its stored unit misses it")
			}
		}
	}
	return found
}

// OffRecord checks invariant (b): stored, the map of the last green, is of
// the version in files (path -> hash, the record's) of each production file
// that its units ran.
func OffRecord(l Classifier, stored covermap.Taken, files map[string]string) []string {
	ran := map[string]bool{}
	for _, u := range stored.Map.Units {
		for _, b := range u.Ran {
			if l.Classify(b.File) == lang.Production {
				ran[b.File] = true
			}
		}
	}
	var found []string
	for _, f := range slices.Sorted(maps.Keys(ran)) {
		if stored.Tree.Files[f] != files[f] {
			found = append(found, "the map holds another version of "+f+" than the record")
		}
	}
	return found
}

// sameCode says whether was and now hold the same files but for the test
// files, and the same code beside the tests in each test file of both.
func sameCode(l Classifier, was, now covermap.Tree) bool {
	code := func(t covermap.Tree) map[string]string {
		files := maps.Clone(t.Files)
		maps.DeleteFunc(files, func(f, _ string) bool { return l.Classify(f) == lang.Test })
		return files
	}
	for f, is := range now.Tests {
		if old, ok := was.Tests[f]; ok && old.NonTests != is.NonTests {
			return false
		}
	}
	return maps.Equal(code(was), code(now))
}

// sameTest says whether a test file of the package of unit u (pkgs: package
// -> dir) has u's test in now, with the same source as in was.
func sameTest(was, now covermap.Tree, pkgs map[string]string, u lang.Unit) bool {
	test := lang.TopTest(u.Test)
	return slices.ContainsFunc(slices.Collect(maps.Keys(now.Tests)), func(f string) bool {
		src, ok := now.Tests[f].Tests[test]
		pkg, _ := covermap.PackageOf(pkgs, f)
		return ok && pkg == u.Package && was.Tests[f].Tests[test] == src
	})
}

// lines are the production lines that u ran, as file:line.
func lines(l Classifier, u lang.Unit) map[string]bool {
	ran := map[string]bool{}
	for _, b := range u.Ran {
		if l.Classify(b.File) != lang.Production {
			continue
		}
		for n := b.From; n <= b.To; n++ {
			ran[fmt.Sprintf("%s:%d", b.File, n)] = true
		}
	}
	return ran
}
