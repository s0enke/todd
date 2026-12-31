package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The map of HEAD is of the files as a checkout of HEAD has them (#1963): a
// link of HEAD that leads elsewhere on disk is HEAD's link in it.
func TestHeadMapHasTheLinksOfHead(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cache dir on macOS: not the user's
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"cfg.a":         "a\n",
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	link := filepath.Join(root, "link")
	linkTo(t, link, "cfg.a")
	fixture.Git(t, root, "add", "link")
	fixture.Git(t, root, "commit", "-qm", "link")
	linkTo(t, link, "calc.toy") // the disk differs from HEAD
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"})
	c.Base = "HEAD"

	headMap(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root)

	head, ok := runwire.Kept.Head(root)
	if want := covermap.FileHash([]byte("symlink cfg.a")); !ok || head.Tree.Files["link"] != want {
		t.Errorf("map of HEAD has link %q (found %v), want the link to cfg.a, %q", head.Tree.Files["link"], ok, want)
	}
}
