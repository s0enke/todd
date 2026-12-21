package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/result"
)

// A production file changed since the last green holds no tests the map
// could hold, even where the language names a function of it a test (Go:
// func TestServer in a helper package): it is the gate's, not a todd-error
// (#1192, roborev 318).
func TestOfGatedLeavesChangedProductionTestsToTheGate(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const util = "test_like() {\n\techo a\n}\n"
	const a = "test_noop() {\n\t:\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"util.toy": util, "a_test.toy": a}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := Kept.SaveHead(root, covermap.Cache{
		Tree: covermap.Tree{Files: map[string]string{"util.toy": hash(util), "a_test.toy": hash(a)}},
		Map:  lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{{Package: ".", Test: "test_noop"}}},
	}); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "util.toy"), strings.Replace(util, "echo a", "echo b", 1)) // production changed since the last green
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), "test_noop() {\n\tfalse\n}\n")              // a red tree before the edit
	gate := func() judge.Verdict { return judge.Denied("over-implemented", "the gate ran") }

	got := OfGated(result.Kept, mutation.Kept, Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "a_test.toy", a, judge.State{Result: lang.Green, TestsBackToLastGreen: true}, gate)

	if got.Cause != "over-implemented" {
		t.Errorf("got %+v, want the gate's over-implemented", got)
	}
}
