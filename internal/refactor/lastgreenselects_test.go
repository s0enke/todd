package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// lastGreenSelected is toy that keeps the tests of each mutation run of
// only some tests and counts the runs of all tests.
type lastGreenSelected struct {
	toy.Toy
	mu    *sync.Mutex
	tests *[][]string
	plain *int
}

func (s lastGreenSelected) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	*s.tests = append(*s.tests, tests)
	return s.Toy.TestsMutation(dir, funcs, tests, limit)
}

func (s lastGreenSelected) Mutation(pkg string, funcs []string) ([]string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	*s.plain++
	return s.Toy.Mutation(pkg, funcs)
}

// A test edit from a red tree to green, judged against the last green
// (#1104), mutates with only the units that pass after it (#1328), as a
// removal step does: a run of all tests runs every test of the package on
// each mutant.
func TestLastGreenCheckSelectsTests(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	content := strings.Replace(toyTests, "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n", "", 1)
	broken := strings.Replace(toyTests, "[ \"$(sub 3 2)\" = 1 ]", "[ \"$(sub 3 2)\" = 9 ]", 1)
	files := map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: record.Files},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}, Elapsed: time.Second},
			{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 6, To: 6}}, Elapsed: time.Second},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), broken) // a red tree before the edit
	var runs [][]string
	l := lastGreenSelected{mu: &sync.Mutex{}, tests: &runs, plain: new(int)}
	after := judge.State{Result: lang.Green, ProdAtLastGreen: true, Units: map[lang.UnitID]bool{{".", "test_add"}: true}}

	got := judge.OfLost(LostSinceLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, l, headConfig(), root, "calc_test.toy", content, after))

	if len(runs) == 0 || *l.plain != 0 {
		t.Errorf("got %+v, selected runs %v, runs of all tests %d; want only selected runs", got, runs, *l.plain)
	}
}
