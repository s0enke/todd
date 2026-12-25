package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A base copy is a checkout of the base (#1963): a link that is a regular
// file on disk now is the link, also where git ignores a link above a file, a
// file has the base's exec bit and line endings, also one absent on disk, a
// file that .toddignore lists is not there, nor is an empty folder, and the
// ignored files are.
func TestBaseCopyIsACheckoutOfTheBase(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		".gitattributes": "*.txt text eol=crlf\n",
		".gitignore":     "/env\n/d\n",
		".toddignore":    "listed.toy\n",
		"cfg.a":          "a\n",
		"listed.toy":     "l\n",
		"run.sh":         "r\n",
		"gone.sh":        "g\n",
		"plain.toy":      "p\n",
		"dos.txt":        "one\n",
	})
	at := func(name string) string { return filepath.Join(root, name) }
	linkTo(t, at("link"), "cfg.a")
	fixture.WriteFile(t, at("d/x.toy"), "x\n")
	for _, f := range []string{"run.sh", "gone.sh"} {
		if err := os.Chmod(at(f), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	fixture.Git(t, root, "add", "-A")
	fixture.Git(t, root, "add", "-f", "d/x.toy")
	fixture.Git(t, root, "commit", "-qm", "base")

	linkTo(t, at("d"), t.TempDir())
	for _, f := range []string{"link", "gone.sh", "dos.txt"} {
		if err := os.Remove(at(f)); err != nil {
			t.Fatal(err)
		}
	}
	fixture.WriteFile(t, at("link"), "now\n")
	fixture.WriteFile(t, at("env"), "e\n")
	for f, mode := range map[string]os.FileMode{"run.sh": 0o644, "plain.toy": 0o755} {
		if err := os.Chmod(at(f), mode); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(at("empty"), 0o755); err != nil {
		t.Fatal(err)
	}

	dir, done, problem := baseByGit(git.Adapter{}, toy.Toy{}, root, "HEAD")

	if problem != "" {
		t.Fatalf("problem %q", problem)
	}
	defer done()
	if to, err := os.Readlink(filepath.Join(dir, "link")); to != "cfg.a" {
		t.Errorf("link: %q, %v; want a link to cfg.a", to, err)
	}
	for f, want := range map[string]string{"dos.txt": "one\r\n", "d/x.toy": "x\n", "env": "e\n"} {
		has(t, filepath.Join(dir, f), want)
	}
	for f, exec := range map[string]bool{"run.sh": true, "gone.sh": true, "plain.toy": false} {
		if fi, err := os.Stat(filepath.Join(dir, f)); err != nil || fi.Mode()&0o100 != 0 != exec {
			t.Errorf("%s: %v, %v; want exec %v", f, fi, err, exec)
		}
	}
	for _, name := range []string{"empty", "listed.toy"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("%s is in the copy (%v)", name, err)
		}
	}
}

// The base copy of a project below the repo top is its dir there, also when
// the base has no file of it, and done removes the whole of it and its cache
// (#1963).
func TestBaseCopyBelowTheRepoTop(t *testing.T) {
	project, _ := vcstest.State{Tracked: []string{"top.toy", "sub/a.toy"}}.Memory(t, "/repo")
	tmp := t.TempDir()
	t.Setenv("HOME", t.TempDir()) // the cache dir on macOS: not the user's
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TMPDIR", tmp)
	for root, want := range map[string]int{"/repo/sub": 1, "/repo/none": 0} {
		dir, done, problem := baseByGit(project, toy.Toy{}, root, "HEAD")
		if problem != "" {
			t.Fatalf("%s: problem %q", root, problem)
		}
		if got, err := os.ReadDir(dir); len(got) != want || err != nil {
			t.Errorf("%s: the copy holds %v, %v; want %d files", root, got, err, want)
		}
		if err := covcache.SaveKillers(dir, map[string]lang.UnitID{"m": {}}); err != nil {
			t.Fatal(err)
		}
		done()
		if left, _ := os.ReadDir(tmp); len(left) != 0 {
			t.Errorf("%s: done leaves %v", root, left)
		}
		if left := covcache.LoadKillers(dir); len(left) != 0 {
			t.Errorf("%s: done leaves the cache %v", root, left)
		}
	}
}

// A base that git cannot write is a problem, and leaves nothing (#1963); so
// is a copy with no temp dir.
func TestBaseCopyProblems(t *testing.T) {
	project, _ := vcstest.State{Tracked: []string{"a.toy"}}.Memory(t, "/repo")
	tmp := t.TempDir()
	for dir, want := range map[string]string{
		tmp:                        "git could not check out nope (",
		filepath.Join(tmp, "none"): "todd could not copy the project (",
	} {
		t.Setenv("TMPDIR", dir)
		if _, _, problem := baseByGit(project, toy.Toy{}, "/repo", "nope"); !strings.HasPrefix(problem, want) {
			t.Errorf("problem %q, want %q", problem, want)
		}
	}
	if left, err := os.ReadDir(tmp); len(left) != 0 || err != nil {
		t.Errorf("left %v, %v; want nothing", left, err)
	}
}
