package todd_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// recordStart makes the record a scenario starts with (#1699): none, stale
// (recordStale), or by default the green base's own (recordGreenBase).
func recordStart(t *testing.T, l lang.Language, language, dir string, fx corpus.Fixture, record string) {
	t.Helper()
	switch record {
	case "none":
		covcache.Drop(dir)
	case "stale":
		recordStale(t, l, language, dir, fx)
	default:
		recordGreenBase(t, l, language, dir, fx)
	}
}

// recordStale saves the record of a tree that is a scenario's base but for
// its first production file, by name: there it has one more empty line, as
// a record left by another branch has another version of a file.
func recordStale(t *testing.T, l lang.Language, language, dir string, fx corpus.Fixture) {
	t.Helper()
	files, err := corpus.Files(corpusDir, language, fx)
	if err != nil {
		t.Fatal(err)
	}
	names := slices.Sorted(maps.Keys(files))
	i := slices.IndexFunc(names, func(f string) bool { return l.Classify(f) == lang.Production })
	if i < 0 {
		t.Fatal("record stale: the base has no production file to differ in")
	}
	files[names[i]] += "\n"
	rec, _ := base.Next(l, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(dir, rec); err != nil {
		t.Fatal(err)
	}
}

// Each record a scenario can start with, as todd itself loads it: whether
// there is one, and the files of the base that differ from it.
func TestRecordStart(t *testing.T) {
	for _, c := range []struct {
		record  string
		loads   bool
		changed []string
	}{
		{"", true, nil},
		{"real", true, nil},
		{"none", false, nil},
		{"stale", true, []string{"calc.toy"}},
	} {
		t.Run("record "+c.record, func(t *testing.T) {
			fx := corpus.Fixture{Base: "calc"}
			files, err := corpus.Files(corpusDir, "toy", fx)
			if err != nil {
				t.Fatal(err)
			}
			dir := gitRepo(t, files)

			recordStart(t, toy.Toy{}, "toy", dir, fx, c.record)

			rec, loads := base.Load(dir)
			if loads != c.loads {
				t.Fatalf("a record loads: %v, want %v", loads, c.loads)
			}
			if !loads {
				return
			}
			if got := rec.ChangedBy(gitAdapter, dir); !slices.Equal(got, c.changed) {
				t.Errorf("files that differ from the record: %v, want %v", got, c.changed)
			}
		})
	}
}
