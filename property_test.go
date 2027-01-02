package todd_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/property"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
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

// Every seed's story keeps the invariants (a), (b) and (c). The stories
// together compare something for each: a stored map of the tree as it is, a
// map with its record, and an answer reused under the key of what a test
// reaches (#1391).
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
	var played, ofTree, ofRecord, reused atomic.Int64
	t.Cleanup(func() { // after the parallel seeds
		t.Logf("%d stories compared %d maps of the tree, %d maps with their record, %d answers under the reach's key", played.Load(), ofTree.Load(), ofRecord.Load(), reused.Load())
		// -run may choose some of the seeds, which need not compare each
		if played.Load() >= int64(len(propertySeeds)) && (ofTree.Load() == 0 || ofRecord.Load() == 0 || reused.Load() == 0) {
			t.Error("the stories compared nothing for one of these")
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
			report := func(found []string) { // at once: a later step may end the test
				for _, f := range found {
					t.Errorf("seed %d: %s", seed, f)
				}
			}
			report(s.broken(t))
			for range propertySteps {
				report(s.play(t, property.Pick(r, s.root, pool)))
				report(s.broken(t))
			}
			played.Add(1)
			hits := reachReused(&s.heard)
			ofTree.Add(s.ofTree)
			ofRecord.Add(s.ofRecord)
			reused.Add(int64(hits))
			t.Logf("seed %d: %s: %d answers reused under the reach's key, %s", seed, s.told(), hits, time.Since(began).Round(time.Millisecond))
		})
	}
}

// The comparison finds a map that under-lists a test's lines (a): the stored
// unit of test_add loses the lines of calc.toy that it runs.
func TestPropertyFindsAnUnderListedMap(t *testing.T) {
	t.Parallel()

	found := brokenBy(t, func(m covermap.Taken) {
		for i, u := range m.Map.Units {
			m.Map.Units[i].Ran = slices.DeleteFunc(u.Ran, func(b lang.Block) bool { return b.File == "calc.toy" })
		}
	})

	if !slices.ContainsFunc(found, func(f string) bool {
		return strings.HasPrefix(f, "(a) calc / name the sum: . test_add runs calc.toy:")
	}) {
		t.Errorf("got %q, want (a) to find the lines of calc.toy that test_add's unit lost", found)
	}
}

// The comparison finds a map of another version than the record (b): the
// stored map has another hash of calc.toy, which test_add runs.
func TestPropertyFindsAMapOffItsRecord(t *testing.T) {
	t.Parallel()

	found := brokenBy(t, func(m covermap.Taken) { m.Tree.Files["calc.toy"] = "another version" })

	if want := "(b) calc / name the sum: the map holds another version of calc.toy than the record"; !slices.Contains(found, want) {
		t.Errorf("got %q, want %q", found, want)
	}
}

// brokenBy are the invariants that change breaks in the stored map of a
// story of one allowed edit, which breaks none before.
func brokenBy(t *testing.T, change func(m covermap.Taken)) []string {
	t.Helper()
	s := newStory(t, "calc", corpus.Fixture{Base: "calc"})
	if found := append(s.play(t, calcEdit("name the sum", "\techo $(($1 + $2))\n", "\tlocal sum=$(($1 + $2))\n\techo $sum\n")), s.broken(t)...); len(found) > 0 {
		t.Fatalf("got %q before the map changed, want nothing", found)
	}
	m, ok := cachedir.Read[covermap.Taken](s.root, "last-green-map.json")
	if !ok {
		t.Fatal("no map of the last green after an allowed edit")
	}
	change(m)
	if err := cachedir.Write(s.root, "last-green-map.json", m); err != nil {
		t.Fatal(err)
	}
	return s.broken(t)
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

// The baseline of #2309, to delete with its fix: knownRepeat, its case in
// broken, story.repeats and TestPropertyBaseline.

// knownRepeat says whether kept, the undetected mutants by the kept answers,
// differs from recomputed only as #2309 makes it: it repeats some of them.
// Both are sorted.
func knownRepeat(kept, recomputed []string) bool {
	return !slices.Equal(kept, recomputed) && slices.Equal(slices.Compact(slices.Clone(kept)), recomputed)
}

// The baseline accepts a repeat and no other difference, and the bug is
// still there: calc.toy and sub.toy both declare sub, and the second
// comparison reads the answers that the first one stored.
func TestPropertyBaseline(t *testing.T) {
	t.Parallel()
	recomputed := []string{"a:1", "b:2"}
	for _, c := range []struct {
		kept []string
		want bool
	}{
		{[]string{"a:1", "a:1", "b:2"}, true},
		{[]string{"a:1", "b:2"}, false},
		{[]string{"a:1", "a:1"}, false},
		{[]string{"a:1", "a:1", "b:2", "c:3"}, false},
		{nil, false},
	} {
		if got := knownRepeat(c.kept, recomputed); got != c.want {
			t.Errorf("kept %v, recomputed %v: got %v, want %v", c.kept, recomputed, got, c.want)
		}
	}

	const sub = "sub() {\n\techo 0\n}\n"
	s := newStory(t, "calc and sub.toy", corpus.Fixture{Base: "calc", Files: map[string]string{"sub.toy": sub}})
	s.play(t, property.Move{PoolStep: corpus.PoolStep{Name: "a second sub", Change: corpus.Change{File: "calc.toy", Append: sub}}, Outside: true})
	if found := append(s.broken(t), s.broken(t)...); len(found) > 0 {
		t.Errorf("got %q, want nothing beside the repeat", found)
	}
	if s.repeats == 0 {
		t.Error("the kept answers repeat no mutant any more: delete the baseline of #2309")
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
	l        lang.Language
	root     string
	cache    string // the outcome store's dir
	heard    domaineventtest.Memory
	did      []string // the start and each move
	ofTree   int64    // the stored maps of the tree as it was, which (a) compared
	ofRecord int64    // the stored maps that (b) compared with their record
	repeats  int      // the differences that knownRepeat accepted (#2309)
}

// newStory commits the files of fx, named start, as a new project, with the
// record of a session if they are green.
func newStory(t *testing.T, start string, fx corpus.Fixture) *story {
	t.Helper()
	files, err := corpus.Files(corpusDir, "toy", fx)
	if err != nil {
		t.Fatal(err)
	}
	s := &story{l: storedToy{}, root: gitRepo(t, files), cache: t.TempDir(), did: []string{start}}
	t.Logf("start: %s", start)
	t.Cleanup(func() { cachedir.Drop(s.root) })
	recordGreenBase(t, s.l, "toy", s.root, fx)
	return s
}

func (s *story) told() string { return strings.Join(s.did, " / ") }

// config is that of a check at root with its outcome store in cache.
func (s *story) config(root, cache string) runner.Config {
	c := runner.WithProject(gitAdapter, runner.LoadConfig(), root)
	c.Cache, c.Events, c.T0 = cache, &s.heard, true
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
	t.Cleanup(func() { cachedir.Drop(clone) })
	for _, name := range propertyState {
		if raw, ok := cachedir.Read[json.RawMessage](s.root, name); ok {
			if err := cachedir.Write(clone, name, raw); err != nil {
				t.Fatal(err)
			}
		}
	}
	c := s.config(clone, t.TempDir())
	c.Events = nil // the story's hits only
	return clone, c
}

// play makes the move m. An edit lands if the check allows it, and its
// verdict must be that of a from-scratch run (c); a move outside lands with
// no check.
func (s *story) play(t *testing.T, m property.Move) (found []string) {
	t.Helper()
	s.did = append(s.did, m.String())
	t.Logf("move: %s", m)
	if m.Outside {
		land(t, s.root, m.Change)
		return nil
	}
	content := applyChange(t, s.root, m.Change)
	clone, c := s.fromScratch(t)
	want := check.Check(runwire.Broker, runwire.Kept, gitAdapter, s.l, c, clone, m.Change.File, content)
	kept := s.config(s.root, s.cache)
	kept.Events = nil // the hits that broken compares only
	got := check.Check(runwire.Broker, runwire.Kept, gitAdapter, s.l, kept, s.root, m.Change.File, content)
	t.Logf("verdict: %s", verdictWord(got))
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
		m := base.MapAgainst(runwire.Kept, s.l, kept, s.root, rec)
		if m.Held() {
			s.ofRecord++
		}
		if f := m.Stale(gitAdapter); f != "" {
			found = append(found, "(b) "+s.told()+": the map holds another version of "+f+" than the record")
		}
	}
	clone, c := s.fromScratch(t)
	if _, unread := staleness.Scan(gitAdapter, clone, s.l); unread != nil {
		return found
	}
	a, now := runwire.MapOf(runwire.Kept, gitAdapter, s.l, c, testrun.MapQ{Root: clone})
	if a.Cause == "compile-error" {
		return found
	}
	if a.Problem != "" {
		t.Fatalf("%s: %s", s.told(), a.Problem)
	}
	if stored, ok := base.Map(runwire.Kept, s.l, kept, s.root); ok {
		if maps.Equal(stored.Tree.Files, now.Files) {
			s.ofTree++
		}
		for _, f := range property.UnderListed(s.l, stored, now, a.Map) {
			found = append(found, "(a) "+s.told()+": "+f)
		}
	}
	empty := s.config(s.root, t.TempDir())
	empty.Events = nil
	want := undetected(t, s.l, empty, empty, s.root, a.Map)
	got := undetected(t, s.l, empty, kept, s.root, a.Map)
	switch {
	case knownRepeat(got, want):
		s.repeats++
		t.Logf("(c) %s: accepted, the known bug #2309: undetected with the kept answers %v, recomputed %v", s.told(), got, want)
	case !slices.Equal(got, want):
		found = append(found, fmt.Sprintf("(c) %s: undetected with the kept answers %v, recomputed %v", s.told(), got, want))
	}
	return found
}
