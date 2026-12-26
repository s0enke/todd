package base

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

const (
	add    = "add() {\n\techo $(($1 + $2))\n}\n"
	sub    = "sub() {\n\techo $(($1 - $2))\n}\n"
	mul    = "mul() {\n\techo $(($1 * $2))\n}\n"
	tested = ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"
)

// The record keeps the contents of its production and test files (#559),
// not of other files.
func TestRecordFile(t *testing.T) {
	r, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": add, "calc_test.toy": tested, "README": "calc"}, Step{Allowed: true, Green: true, Judged: true})
	repo := vcstest.Memory{T: t, NoRepo: true}

	got, err := r.File(repo, "", "calc.toy")
	test, testErr := r.File(repo, "", "calc_test.toy")
	_, otherErr := r.File(repo, "", "README")
	_, newErr := r.File(repo, "", "new.toy")

	if string(got) != add || err != nil || string(test) != tested || testErr != nil || otherErr == nil || newErr == nil {
		t.Errorf("got %q, %v; test file %q, %v; other %v, new file %v; want calc.toy's and calc_test.toy's contents, errors for the others", got, err, test, testErr, otherErr, newErr)
	}
}

// What changed since the record: files whose content differs, new ones git
// does not ignore, and the record's that are gone.
func TestRecordChanged(t *testing.T) {
	committed := map[string]string{".gitignore": "build/\n", "calc.toy": add, "calc_test.toy": tested}
	root, repo := vcstest.Committed(t, committed)
	r, _ := Next(toy.Toy{}, Record{}, committed, Step{Allowed: true, Green: true, Judged: true})
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add+sub)
	fixture.WriteFile(t, filepath.Join(root, "new.toy"), mul)
	repo.Paths = append(repo.Paths, "new.toy")
	fixture.WriteFile(t, filepath.Join(root, "build", "gen.toy"), mul) // ignored: Files does not name it
	if err := os.Remove(filepath.Join(root, "calc_test.toy")); err != nil {
		t.Fatal(err)
	}

	got := r.ChangedBy(repo, root)

	slices.Sort(got)
	if want := []string{"calc.toy", "calc_test.toy", "new.toy"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// The base of a check is the record, or base without one.
func TestSince(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir()
	none := Since(root, "HEAD")
	r, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": add}, Step{Allowed: true, Green: true, Judged: true})
	if err := Save(root, r); err != nil {
		t.Fatal(err)
	}

	recorded := Since(root, "HEAD")

	if none != cycle.Rev("HEAD") || !reflect.DeepEqual(recorded, r) {
		t.Errorf("got %#v without a record, %#v with one; want HEAD, then the record", none, recorded)
	}
}

// After two green cycles, the second one's gate mutates only the second
// cycle's lines: the first one's were judged when it went green (Q86).
func TestScopeSinceTheRecord(t *testing.T) {
	root, repo := vcstest.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
	first := map[string]string{"calc.toy": add + sub, "calc_test.toy": tested}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), first["calc.toy"])
	repo.OnDisk["calc.toy"] = first["calc.toy"]
	r, _ := Next(toy.Toy{}, Record{}, first, Step{Allowed: true, Green: true, Judged: true})

	got := cycle.ScopeOfFiles(repo, toy.Toy{}, root, r, cycle.ChangedProduction(repo, toy.Toy{}, root, r, "calc.toy", add+sub+mul))

	if want := map[string]map[int]bool{"calc.toy": {7: true, 8: true, 9: true}}; !reflect.DeepEqual(got.Lines, want) {
		t.Errorf("got %v; want only mul's lines %v", got.Lines, want)
	}
}
