package todd_test

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/property"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/staleness"
	"github.com/s0enke/todd/internal/testrun"
)

// The property test (Q129): seeded stories of the calc fixtures' steps,
// each played as an edit or outside, with todd's stored state compared with
// a from-scratch run after every step. A story that it finds becomes a
// corpus scenario. TODD_PROPERTY_SEEDS=<n> plays the seeds 1 to n.

// propertySeeds are the stories that CI plays.
var propertySeeds = []uint64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}

// propertySteps is the length of each story.
const propertySteps = 5

// propertyState are the files of todd's state (ADR 0011), which a
// from-scratch run keeps. Every other file is a cache.
var propertyState = []string{"last-green.json", "last-green-map.json", "t0.json", "skipbase.json", "seen-tree.json"}

// Every seed's story keeps the invariants (a), (b) and (c), and the stories
// together reuse an answer under the key of what a test reaches (#1391).
func TestProperty(t *testing.T) {
	seeds, err := property.Seeds(os.Getenv("TODD_PROPERTY_SEEDS"), propertySeeds)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := corpus.Pool(corpusDir, "toy", "calc")
	if err != nil {
		t.Fatal(err)
	}
	starts := calcFixtures(t)
	t.Logf("%d steps in the pool, %d fixtures to start from", len(pool), len(starts))
	var reused atomic.Int64
	t.Cleanup(func() { // after the parallel seeds
		if len(seeds) >= len(propertySeeds) && reused.Load() == 0 {
			t.Error("no story reused an answer under the reach's key, so none was compared")
		}
	})
	for _, seed := range seeds {
		t.Run(fmt.Sprint("seed", seed), func(t *testing.T) {
			t.Parallel()
			began := time.Now()
			r := rand.New(rand.NewPCG(seed, 0))
			start := starts[r.IntN(len(starts))]
			var fx corpus.Fixture
			readYAML(t, corpus.FixturePath(corpusDir, "toy", start), &fx)
			s := newStory(t, start, fx)
			found := s.broken(t)
			for range propertySteps {
				found = append(found, s.play(t, property.Pick(r, s.root, pool))...)
				found = append(found, s.broken(t)...)
			}
			for _, f := range found {
				t.Errorf("seed %d: %s", seed, f)
			}
			hits := reachHits(t, s.metrics)
			reused.Add(int64(hits))
			t.Logf("seed %d: %s: %d answers reused under the reach's key, %s", seed, s.told(), hits, time.Since(began).Round(time.Millisecond))
		})
	}
}

// The comparison finds a map that under-lists a test's lines (a): the stored
// unit of test_add loses the lines of calc.toy that it runs.
func TestPropertyFindsAnUnderListedMap(t *testing.T) {
	t.Parallel()
	s := newStory(t, "calc", corpus.Fixture{Base: "calc"})
	if found := append(s.play(t, calcEdit("name the sum", "\techo $(($1 + $2))\n", "\tlocal sum=$(($1 + $2))\n\techo $sum\n")), s.broken(t)...); len(found) > 0 {
		t.Fatalf("got %q before the map lost a line, want nothing", found)
	}
	m, ok := covcache.Read[covermap.Taken](s.root, "last-green-map.json")
	if !ok {
		t.Fatal("no map of the last green after an allowed edit")
	}
	for i, u := range m.Map.Units {
		m.Map.Units[i].Ran = slices.DeleteFunc(u.Ran, func(b lang.Block) bool { return b.File == "calc.toy" })
	}
	if err := covcache.Write(s.root, "last-green-map.json", m); err != nil {
		t.Fatal(err)
	}

	found := s.broken(t)

	if !slices.ContainsFunc(found, func(f string) bool {
		return strings.HasPrefix(f, "(a) calc / name the sum: . test_add runs calc.toy:")
	}) {
		t.Errorf("got %q, want (a) to find the lines of calc.toy that test_add's unit lost", found)
	}
}

// allPass is storedToy that reads each test's result as a pass.
type allPass struct{ storedToy }

func (allPass) Parse([]byte) (lang.Result, string) { return lang.Green, "" }

func (a allPass) UnitResults(stdout []byte) map[lang.UnitID]bool {
	results := a.storedToy.UnitResults(stdout)
	for u := range results {
		results[u] = true
	}
	return results
}

// The comparison finds a wrong outcome in the store (c): test_add has a
// stored pass for the tree of an edit that breaks it.
func TestPropertyFindsAWrongStoredOutcome(t *testing.T) {
	t.Parallel()
	s := newStory(t, "calc", corpus.Fixture{Base: "calc"})
	m := calcEdit("subtract", "$1 + $2", "$1 - $2")
	q := testrun.UnitsQ{Root: s.root, Files: map[string]string{m.Change.File: applyChange(t, s.root, m.Change)}, Units: []lang.Unit{{Package: ".", Test: "test_add"}}}
	if a := runner.Results(gitAdapter, allPass{}, s.config(s.root, s.cache)).Units(q); !a.Results[lang.UnitID{".", "test_add"}] {
		t.Fatalf("got %+v, want a pass of test_add to store", a)
	}

	found := s.play(t, m)

	want := []string{`(c) calc / subtract: got allow "refactor" after green, from scratch deny "refactor-breaks-tests"`}
	if !slices.Equal(found, want) {
		t.Errorf("got %q, want %q", found, want)
	}
}

// calcEdit is an edit of calc.toy, old to replacement.
func calcEdit(name, old, replacement string) property.Move {
	return property.Move{PoolStep: corpus.PoolStep{Name: name, Change: corpus.Change{File: "calc.toy", Old: old, New: replacement}}}
}

// calcFixtures are the toy fixtures on the calc base. A story starts on the
// tree of one, as many steps need a file that only their fixture has.
func calcFixtures(t *testing.T) []string {
	t.Helper()
	ids, err := corpus.Fixtures(corpusDir, "toy")
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(ids, func(id string) bool {
		var fx corpus.Fixture
		readYAML(t, corpus.FixturePath(corpusDir, "toy", id), &fx)
		return fx.Base != "calc"
	})
}

// story is a project that moves are played on, with one outcome store for
// all of its checks.
type story struct {
	l       lang.Language
	root    string
	cache   string // the outcome store's dir
	metrics string
	did     []string // the start and each move
}

// newStory commits the files of fx, named start, as a new project, with the
// record of a session if they are green.
func newStory(t *testing.T, start string, fx corpus.Fixture) *story {
	t.Helper()
	files, err := corpus.Files(corpusDir, "toy", fx)
	if err != nil {
		t.Fatal(err)
	}
	s := &story{l: storedToy{}, root: gitRepo(t, files), cache: t.TempDir(), metrics: filepath.Join(t.TempDir(), "metrics.jsonl"), did: []string{start}}
	t.Cleanup(func() { covcache.Drop(s.root) })
	recordGreenBase(t, s.l, "toy", s.root, fx)
	return s
}

func (s *story) told() string { return strings.Join(s.did, " / ") }

// config is that of a check at root with its outcome store in cache.
func (s *story) config(root, cache string) runner.Config {
	c := runner.WithProject(gitAdapter, runner.LoadConfig(), root)
	c.Cache, c.Metrics, c.T0 = cache, s.metrics, true
	c.Outcomes = &runner.OutcomeCache{Lang: s.l, Root: root}
	return c
}

// fromScratch is a copy of the project at a new path with todd's state and
// none of its caches, and the config of a check there.
func (s *story) fromScratch(t *testing.T) (string, runner.Config) {
	t.Helper()
	clone := t.TempDir()
	if err := os.CopyFS(clone, os.DirFS(s.root)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { covcache.Drop(clone) })
	for _, name := range propertyState {
		if raw, ok := covcache.Read[json.RawMessage](s.root, name); ok {
			if err := covcache.Write(clone, name, raw); err != nil {
				t.Fatal(err)
			}
		}
	}
	c := s.config(clone, t.TempDir())
	c.Metrics = "" // the story's hits only
	return clone, c
}

// play makes the move m. An edit lands if the check allows it, and its
// verdict must be that of a from-scratch run (c); a move outside lands with
// no check.
func (s *story) play(t *testing.T, m property.Move) (found []string) {
	t.Helper()
	s.did = append(s.did, m.String())
	if m.Outside {
		land(t, s.root, m.Change)
		return nil
	}
	content := applyChange(t, s.root, m.Change)
	clone, c := s.fromScratch(t)
	want := check.Check(gitAdapter, s.l, c, clone, m.Change.File, content)
	got := check.Check(gitAdapter, s.l, s.config(s.root, s.cache), s.root, m.Change.File, content)
	t.Logf("%s: %s", m, verdictWord(got))
	if verdictWord(got) != verdictWord(want) {
		found = append(found, fmt.Sprintf("(c) %s: got %s, from scratch %s", s.told(), verdictWord(got), verdictWord(want)))
	}
	if got.Verdict == "allow" {
		write(t, filepath.Join(s.root, m.Change.File), content)
	}
	return found
}

// verdictWord is v without its reason, which may name a path.
func verdictWord(v judge.Verdict) string {
	word := fmt.Sprintf("%s %q", v.Verdict, v.Cause)
	if v.After != "" {
		word += " after " + v.After
	}
	if v.Start != "" {
		word += " start " + v.Start
	}
	return word
}

// broken are the invariants that todd's stored state breaks on the tree as
// it is: (a) and (b), and the detection map's answers (#1391), which must
// equal those of an empty store. A tree that todd cannot read, or whose
// tests do not build, has no map to compare: it has only (b).
func (s *story) broken(t *testing.T) (found []string) {
	t.Helper()
	kept := s.config(s.root, s.cache)
	if rec, ok := base.Load(s.root); ok {
		if f := base.MapAgainst(s.l, kept, s.root, rec).Stale(gitAdapter); f != "" {
			found = append(found, "(b) "+s.told()+": the map holds another version of "+f+" than the record")
		}
	}
	clone, c := s.fromScratch(t)
	if _, unread := staleness.Scan(gitAdapter, clone, s.l); unread != nil {
		return found
	}
	a, now := runner.MapOf(gitAdapter, s.l, c, testrun.MapQ{Root: clone})
	if a.Cause != "" {
		return found
	}
	if a.Problem != "" {
		t.Fatalf("%s: %s", s.told(), a.Problem)
	}
	if stored, ok := base.Map(s.l, kept, s.root); ok {
		for _, f := range property.UnderListed(s.l, stored, now, a.Map) {
			found = append(found, "(a) "+s.told()+": "+f)
		}
	}
	empty := s.config(s.root, t.TempDir())
	empty.Metrics = ""
	want := undetected(t, s.l, empty, empty, s.root, a.Map)
	if got := undetected(t, s.l, empty, kept, s.root, a.Map); !slices.Equal(got, want) {
		found = append(found, fmt.Sprintf("(c) %s: undetected with the kept answers %v, recomputed %v", s.told(), got, want))
	}
	return found
}
