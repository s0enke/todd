package refactor

import (
	"errors"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs"
)

// filesThen is a base whose changed files are its keys: a nil source is a
// file new since, noContent one whose content the base does not hold.
type filesThen map[string][]byte

var noContent = []byte("no content")

func (b filesThen) File(root, file string) ([]byte, error) { return b.FileBy(nil, root, file) }

func (b filesThen) FileBy(_ vcs.VCS, _, file string) ([]byte, error) {
	switch src := b[file]; {
	case src == nil:
		return nil, fs.ErrNotExist
	case string(src) == string(noContent):
		return nil, base.NoContentError{Hash: "x"}
	default:
		return src, nil
	}
}

func (b filesThen) ChangedBy(vcs.VCS, string) []string { return slices.Sorted(maps.Keys(b)) }

// The test files of a dir at the last green: an unchanged one as on disk, a
// changed or deleted one as it was, none new since, of another dir or of
// production code (#1864).
func TestTestFilesAt(t *testing.T) {
	root := t.TempDir()
	for f, src := range map[string]string{
		"e2e/same_test.toy": "same", "e2e/changed_test.toy": "now", "e2e/new_test.toy": "new", "e2e/calc.toy": "now",
	} {
		fixture.WriteFile(t, filepath.Join(root, filepath.FromSlash(f)), src)
	}
	since := filesThen{
		"e2e/changed_test.toy": []byte("then"), "e2e/deleted_test.toy": []byte("gone"), "e2e/new_test.toy": nil,
		"e2e/calc.toy": []byte("then"), "other_test.toy": []byte("then"),
	}

	got, err := testFilesAt(git.Adapter{}, toy.Toy{}, root, since)("e2e")

	want := map[string]string{"e2e/same_test.toy": "same", "e2e/changed_test.toy": "then", "e2e/deleted_test.toy": "gone"}
	is := map[string]string{}
	for f, src := range got {
		is[filepath.ToSlash(f)] = string(src)
	}
	if err != nil || !maps.Equal(is, want) {
		t.Errorf("got %q, %v; want %q", is, err, want)
	}
}

// Without the last green's content of a changed test file of the dir, what
// it named is unknown: an error (#1864). One of another dir is not asked.
func TestTestFilesAtWithoutContent(t *testing.T) {
	since := filesThen{"e2e/check_test.toy": noContent}
	files := testFilesAt(git.Adapter{}, toy.Toy{}, t.TempDir(), since)

	if _, err := files("e2e"); !errors.Is(err, base.ErrNoContent) {
		t.Errorf("got %v, want ErrNoContent", err)
	}
	if _, err := files("."); err != nil {
		t.Errorf("got %v for another dir, want none", err)
	}
}
