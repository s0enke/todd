package check

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A removal goes on over several edits (#1003): on a tree that isn't
// green, the facts of an edit are those of every production file changed
// since the last green, this edit included. The tests it broke add up;
// an edit that changes a token leaves the removal.
func TestRemovalSoFar(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const a = "a() {\n\techo 1\n\techo 2\n}\n"
	const b = "b() {\n\techo 3\n\techo 4\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	root := fixture.Committed(t, map[string]string{"a.toy": a, "b.toy": b})
	if err := base.Save(root, base.Record{
		Files:    map[string]string{"a.toy": hash(a), "b.toy": hash(b)},
		Contents: map[string]string{hash(a): a, hash(b): b},
	}); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"a.toy": hash(a), "b.toy": hash(b)}},
		Map: lang.CoverageMap{Units: []lang.Unit{
			{Package: ".", Test: "test_a", Ran: []lang.Block{{File: "a.toy", From: 3, To: 3}}},
			{Package: ".", Test: "test_b", Ran: []lang.Block{{File: "b.toy", From: 3, To: 3}}},
			{Package: ".", Test: "test_c", Ran: []lang.Block{{File: "b.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.toy"), []byte("a() {\n\techo 1\n}\n"), 0o644); err != nil { // the first edit
		t.Fatal(err)
	}
	c := runner.Config{Base: "HEAD"}

	for name, tc := range map[string]struct {
		content  string
		deletion bool
		ran      map[lang.UnitID]bool
	}{
		"a second deletion": {"b() {\n\techo 3\n}\n", true, map[lang.UnitID]bool{{".", "test_a"}: true, {".", "test_b"}: true}},
		"a changed token":   {"b() {\n\techo 5\n\techo 4\n}\n", false, nil},
	} {
		t.Run(name, func(t *testing.T) {
			got := removalSoFar(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "b.toy", tc.content, judge.State{Result: lang.Red})

			if got.Result != lang.Red || got.Deletion != tc.deletion || !maps.Equal(got.RanDeleted, tc.ran) {
				t.Errorf("got %+v, want deletion %v, ran %v", got, tc.deletion, tc.ran)
			}
		})
	}
}
