package check

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

// A removal's allowed green end moves the last green to the tree as it is
// (#1384), its production change included, and the map beside it.
func TestRemovalEndMovesTheLastGreen(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const fee = "fee() {\n\tlocal f=$(($1 / 10))\n\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n\techo $f\n}\n"
	files := map[string]string{
		"fee.toy":      fee,
		"fee_test.toy": ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\ntest_fee_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n",
	}
	root := fixture.Committed(t, files)
	last, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, last); err != nil {
		t.Fatal(err)
	}
	c := runner.LoadConfig()
	removed := "fee() {\n\tlocal f=$(($1 / 10))\n\techo $f\n}\n"
	if v := Check(git.Adapter{}, toy.Toy{}, c, root, "fee.toy", removed); v.Verdict != "allow" || v.Cause != "removal" {
		t.Fatalf("deletion: got %+v, want allow removal", v)
	}
	if err := os.WriteFile(filepath.Join(root, "fee.toy"), []byte(removed), 0o644); err != nil {
		t.Fatal(err)
	}

	v := checkTest(result.Kept, mutation.Kept, refactor.Kept, Kept, base.Kept, git.Adapter{}, toy.Toy{}, c, root, "fee_test.toy", ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\n")

	r, _ := base.Load(root)
	m, _ := base.Map(Kept, root)
	sum := sha256.Sum256([]byte(removed))
	h := hex.EncodeToString(sum[:])
	if v.Verdict != "allow" || r.Files["fee.toy"] != h || m.Tree.Files["fee.toy"] != h {
		t.Errorf("got %+v, record's fee.toy %s, map's %s; want an allow, both %s", v, r.Files["fee.toy"], m.Tree.Files["fee.toy"], h)
	}
}
