package git

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// File gives name as it is at rev, read from root, a subdir of the repo
// here; not as it is on disk (#1669).
func TestFileReadsTheFileAtRevFromRoot(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"sub/a.txt": "a\n"})
	fixture.WriteFile(t, filepath.Join(root, "sub", "a.txt"), "a2\n")

	got, err := Adapter{}.File(filepath.Join(root, "sub"), "HEAD", "a.txt")

	if err != nil || string(got) != "a\n" {
		t.Errorf("got %q, %v; want %q, no error", got, err, "a\n")
	}
}

// File gives the blob's bytes: no filter of .gitattributes runs, so an ident
// line is as it was committed, unlike in a checkout (roborev 1774).
func TestFileRunsNoFilter(t *testing.T) {
	const committed = "package a\n\nconst id = \"$Id$\"\n"
	root := fixture.Committed(t, map[string]string{".gitattributes": "a.go ident\n", "a.go": committed})

	got, err := Adapter{}.File(root, "HEAD", "a.go")

	if err != nil || string(got) != committed {
		t.Errorf("got %q, %v; want %q, no error", got, err, committed)
	}
}

// Without git there is no answer: an error, and not a missing file (#1575).
func TestFileWithoutGitFails(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.go": "package a\n"})
	t.Setenv("PATH", "")

	got, err := Adapter{}.File(root, "HEAD", "a.go")

	if err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got %q, %v; want an error that is not fs.ErrNotExist", got, err)
	}
}

// A path that rev has but git cannot show, here a submodule whose commit
// the repo lacks, is not missing (#1669).
func TestFileOfAPathGitCannotShowIsNotMissing(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	fixture.Git(t, root, "update-index", "--add", "--cacheinfo", "160000,1111111111111111111111111111111111111111,sub")
	fixture.Git(t, root, "commit", "-q", "-m", "sub")

	got, err := Adapter{}.File(root, "HEAD", "sub")

	if err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got %q, %v; want an error that is not fs.ErrNotExist", got, err)
	}
}

// A file that rev lacks is fs.ErrNotExist; a rev git does not know and a
// dir outside a repo are other errors, as git could not look (#1669).
func TestFileTellsAMissingFileFromAFailure(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	for _, c := range []struct {
		name, root, rev, file string
		missing               bool
	}{
		{"a file rev lacks", root, "HEAD", "b.txt", true},
		{"an unknown rev", root, "nope", "a.txt", false},
		{"outside a repo", t.TempDir(), "HEAD", "a.txt", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Adapter{}.File(c.root, c.rev, c.file)

			if err == nil || errors.Is(err, fs.ErrNotExist) != c.missing {
				t.Errorf("got %q, %v; want an error, fs.ErrNotExist: %v", got, err, c.missing)
			}
		})
	}
}
