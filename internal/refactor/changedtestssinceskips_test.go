package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A production edit with only production and new test files changed since
// the last green has no test of it to judge (#1579): it judges nothing, so
// a map of another version of the production does not stop it.
func TestChangedTestsSinceSkipsProductionAndNewTestFiles(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := sinceRoot(t)
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	older := strings.Replace(sinceCalc, "$(($1 - $2))", "0", 1)
	record := base.Record{
		Files:    map[string]string{"calc.toy": hash(older), "calc_test.toy": hash(sinceTests)},
		Contents: map[string]string{hash(older): older, hash(sinceTests): sinceTests},
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "more_test.toy"), sinceAdd)

	got := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc.toy", sinceCalc))

	if got.Verdict != "allow" {
		t.Errorf("got %+v, want allow", got)
	}
}
