package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The last green's copy that the confirmation runs on keeps a changed file
// the record holds no content of, as on disk (#1589): test_keep needs
// data.txt, passes plainly on the copy and confirms its mutant.
func TestConfirmedAtLastGreenOfKeepsAChangedFileThatIsNoCode(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const keep = "keep() {\n\techo kept\n}\n"
	const test = ". ./keep.toy\ntest_keep() {\n\t[ \"$(keep)\" = kept ] && [ -f data.txt ]\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"keep.toy": keep, "keep_test.toy": test}
	root := fixture.Committed(t, map[string]string{"keep.toy": keep, "keep_test.toy": test, "data.txt": "1\n"})
	record := base.Record{Files: map[string]string{"data.txt": hash("1\n")}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := covcache.SaveHead(root, covcache.Cache{
		Tree: covcache.Tree{Files: map[string]string{"keep.toy": hash(keep), "keep_test.toy": hash(test)}},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_keep", Ran: []lang.Block{{File: "keep.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "data.txt"), "2\n")
	m := lang.Mutant{File: "keep.toy", Line: 2, Mutator: "statement/remove", ID: "keep.toy:2", Diff: "@@ -2 +2 @@\n-\techo kept\n+:\n"}
	same := func(mu lang.Mutant, _, _ []byte) (lang.Mutant, bool) { return mu, true }

	confirmed, problem := confirmedAtLastGreenOf(toy.Toy{}, headConfig(), root, files, []lang.Mutant{m}, same, func(lang.Unit) bool { return true })

	if problem != "" || len(confirmed) != 1 {
		t.Errorf("confirmed %v, problem %q; want the mutant: data.txt is in the copy", confirmed, problem)
	}
}
