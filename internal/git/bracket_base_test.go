package git

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A call's trees, read by the repo's own git (#1469): while f runs, the
// tree before is base, a commit of it, and git in the repo reads base and
// the tree after; then the env is as it was, and the repo's index and
// objects stay unchanged.
func TestWithBaseShowsTheCallsTreesToTheRepo(t *testing.T) {
	dir := fixture.Committed(t, map[string]string{"a.go": "package a\n"})
	index := func() string { return read(t, dir, ".git/index") }
	objects := func() []string {
		var all []string
		_ = filepath.WalkDir(filepath.Join(dir, ".git", "objects"), func(p string, d os.DirEntry, err error) error {
			all = append(all, p)
			return err
		})
		slices.Sort(all)
		return all
	}
	wasIndex, wasObjects := index(), objects()
	wasEnv, wasSet := os.LookupEnv("GIT_ALTERNATE_OBJECT_DIRECTORIES")
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFiles(t, dir, map[string]string{"a.go": "package a\n// by bash\n"})
	c, err := s.Compare("call-1", fixture.IsGo)
	if err != nil {
		t.Fatal(err)
	}
	var baseTree, inBase string
	var after []byte

	err = s.WithBase(c.Before, func(base string) {
		inBase = base
		baseTree = output(dir, "rev-parse", base+"^{tree}")
		after, _ = show(c.After, "a.go", dir)
	})

	if err != nil {
		t.Fatal(err)
	}
	if baseTree != c.Before {
		t.Errorf("base's tree %s, want the tree before %s", baseTree, c.Before)
	}
	if string(after) != "package a\n// by bash\n" {
		t.Errorf("a.go in the tree after: %q", after)
	}
	if got := output(dir, "rev-parse", "--verify", "-q", inBase+"^{commit}"); got != "" {
		t.Errorf("git in the repo reads base %s after f, want it not to", got)
	}
	if env, set := os.LookupEnv("GIT_ALTERNATE_OBJECT_DIRECTORIES"); env != wasEnv || set != wasSet {
		t.Errorf("GIT_ALTERNATE_OBJECT_DIRECTORIES %q (set %v) after, want %q (set %v)", env, set, wasEnv, wasSet)
	}
	if index() != wasIndex {
		t.Error("the agent's index changed")
	}
	if got := objects(); !slices.Equal(got, wasObjects) {
		t.Errorf("the agent's objects changed: %v, want %v", got, wasObjects)
	}
}

// Alternates set before WithBase are set again after it.
func TestWithBaseRestoresAlternatesSetBefore(t *testing.T) {
	dir := fixture.Committed(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	c, err := s.Compare("call-1", fixture.IsGo)
	if err != nil {
		t.Fatal(err)
	}
	set := t.TempDir()
	t.Setenv("GIT_ALTERNATE_OBJECT_DIRECTORIES", set)

	if err := s.WithBase(c.Before, func(string) {}); err != nil {
		t.Fatal(err)
	}

	if got := os.Getenv("GIT_ALTERNATE_OBJECT_DIRECTORIES"); got != set {
		t.Errorf("GIT_ALTERNATE_OBJECT_DIRECTORIES %q after, want the one set before", got)
	}
}

// A tree the store doesn't hold makes no base, and f doesn't run.
func TestWithBaseOfABadTreeFails(t *testing.T) {
	s := store(t, fixture.Committed(t, map[string]string{"a.go": "package a\n"}))
	ran := false

	err := s.WithBase(strings.Repeat("0", 40), func(string) { ran = true })

	if err == nil || ran {
		t.Errorf("WithBase = %v, f ran %v; want an error and no run", err, ran)
	}
}
