package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The Git adapter gives each contract row real git's answer (#1666).
func TestContract(t *testing.T) {
	for _, r := range vcstest.Rows {
		t.Run(r.Name, func(t *testing.T) {
			if err := r.Check(Adapter{}, repoOf(t, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// The Git adapter gives each Head row real git's answer (#1668).
func TestHeadContract(t *testing.T) {
	for _, r := range vcstest.HeadRows {
		t.Run(r.Name, func(t *testing.T) {
			dir := repoOf(t, r.State)
			if err := r.Check(Adapter{}, dir, revsOf(t, dir, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// The Git adapter gives each UpstreamBase row real git's answer (#1668).
func TestUpstreamBaseContract(t *testing.T) {
	for _, r := range vcstest.UpstreamBaseRows {
		t.Run(r.Name, func(t *testing.T) {
			dir := repoOf(t, r.State)
			if err := r.Check(Adapter{}, dir, revsOf(t, dir, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// The Git adapter gives each Files row real git's answer (#1668).
func TestFilesContract(t *testing.T) {
	for _, r := range vcstest.FilesRows {
		t.Run(r.Name, func(t *testing.T) {
			if err := r.Check(Adapter{}, repoOf(t, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// The Git adapter gives each Delivered row real git's answer (#1668).
func TestDeliveredContract(t *testing.T) {
	for _, r := range vcstest.DeliveredRows {
		t.Run(r.Name, func(t *testing.T) {
			dir := repoOf(t, r.State)
			if err := r.Check(Adapter{}, dir, revsOf(t, dir, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// The Git adapter gives each Blobs row real git's answer (#1668).
func TestBlobsContract(t *testing.T) {
	for _, r := range vcstest.BlobsRows {
		t.Run(r.Name, func(t *testing.T) {
			dir := repoOf(t, r.State)
			if err := r.Check(Adapter{}, dir, revsOf(t, dir, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// The Git adapter gives each File row real git's answer (#1669).
func TestFileContract(t *testing.T) {
	for _, r := range vcstest.FileRows {
		t.Run(r.Name, func(t *testing.T) {
			dir := repoOf(t, r.State)
			if err := r.Check(Adapter{}, dir, revsOf(t, dir, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// The Git adapter gives each Changed row real git's answers (#1669).
func TestChangedContract(t *testing.T) {
	for _, r := range vcstest.ChangedRows {
		t.Run(r.Name, func(t *testing.T) {
			dir := repoOf(t, r.State)
			if err := r.Check(Adapter{}, dir, revsOf(t, dir, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// repoOf makes s in a temp dir and gives the dir: its Earlier files
// committed first, then its Tracked files, its TrackedLinks and its Submodules committed as
// HEAD (staged only with NoCommit), its upstream branch set, its Ignored ones in the exclude
// file, with its IgnoredDirs, and on disk, its Gone files deleted, its
// Untracked ones on disk, then its Disk content, its Links and its Repos;
// with NoRepo no repo at all.
func repoOf(t *testing.T, s vcstest.State) string {
	t.Helper()
	dir := t.TempDir()
	content := func(f string) string {
		if c, ok := s.Content[f]; ok {
			return c
		}
		return f + "\n"
	}
	if !s.NoRepo {
		fixture.Git(t, dir, "init", "-q")
		if s.Earlier != nil {
			fixture.WriteFiles(t, dir, s.Earlier)
			fixture.Git(t, dir, "add", "-A")
			fixture.Git(t, dir, "commit", "-q", "--allow-empty", "-m", "earlier")
			for f := range s.Earlier {
				_ = os.Remove(filepath.Join(dir, f))
			}
		}
		for _, f := range s.Tracked {
			fixture.WriteFile(t, filepath.Join(dir, f), content(f))
		}
		for _, l := range s.TrackedLinks {
			if err := os.Symlink(t.TempDir(), filepath.Join(dir, l)); err != nil {
				t.Fatal(err)
			}
		}
		fixture.Git(t, dir, "add", "-A")
		for _, sub := range s.Submodules {
			fixture.Git(t, dir, "update-index", "--add", "--cacheinfo", "160000,"+strings.Repeat("1", 40)+","+sub)
		}
		if !s.NoCommit {
			fixture.Git(t, dir, "commit", "-q", "--allow-empty", "-m", "head")
		}
		if up := map[vcstest.Rev]string{vcstest.HeadRev: "HEAD", vcstest.EarlierRev: "HEAD~1"}[s.Upstream]; up != "" {
			fixture.Git(t, dir, "branch", "-q", "up", up)
			fixture.Git(t, dir, "branch", "-q", "--set-upstream-to=up")
		}
		if len(s.Ignored) > 0 {
			fixture.WriteFile(t, filepath.Join(dir, ".git", "info", "exclude"), strings.Join(append(s.IgnoredDirs, s.Ignored...), "\n")+"\n")
		}
		for _, f := range s.Ignored {
			fixture.WriteFile(t, filepath.Join(dir, f), content(f))
		}
	}
	for _, f := range s.Gone {
		_ = os.Remove(filepath.Join(dir, f))
	}
	for _, f := range s.Untracked {
		fixture.WriteFile(t, filepath.Join(dir, f), content(f))
	}
	for f, c := range s.Disk {
		fixture.WriteFile(t, filepath.Join(dir, f), c)
	}
	for _, l := range s.Links {
		if err := os.RemoveAll(filepath.Join(dir, l)); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(t.TempDir(), filepath.Join(dir, l)); err != nil {
			t.Fatal(err)
		}
	}
	for _, r := range s.Repos {
		fixture.WriteFile(t, filepath.Join(dir, r, "f"), "f\n")
		fixture.Git(t, filepath.Join(dir, r), "init", "-q")
	}
	return dir
}

// revsOf are the ids of the commits of s, which repoOf made in dir.
func revsOf(t *testing.T, dir string, s vcstest.State) vcstest.Revs {
	t.Helper()
	var v vcstest.Revs
	if !s.NoRepo && !s.NoCommit {
		v.Head = fixture.Git(t, dir, "rev-parse", "HEAD")
		if s.Earlier != nil {
			v.Earlier = fixture.Git(t, dir, "rev-parse", "HEAD~1")
		}
	}
	return v
}

// The adapter writes the patterns to a temp file for git; if it cannot
// make one it gives none, and it removes the one it wrote (#1085).
func TestAdapterIgnoredByTempFile(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.go": "p\n"})

	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "does-not-exist"))
	if got := (Adapter{}).IgnoredBy(root, "calc.go\n"); len(got) != 0 {
		t.Errorf("with no temp dir: got %v, want none", got)
	}

	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	if got := (Adapter{}).IgnoredBy(root, "calc.go\n"); !got["calc.go"] {
		t.Errorf("got %v, want calc.go", got)
	}
	if entries, _ := os.ReadDir(tmp); len(entries) != 0 {
		t.Errorf("IgnoredBy left %d temp entries behind", len(entries))
	}
}
