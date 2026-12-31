package check

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A test edit that only adds test code no test names is allowed at once
// (#1052): unused-addition, with no tool run, and it does not move the last
// green (#554 story 17), so the edit that later uses the code is judged
// then.
func TestUnusedAdditionRunsNothing(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	files := map[string]string{"calc.toy": calc, "calc_test.toy": tests}
	root := fixture.Committed(t, files)
	r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	conf := runner.LoadConfig()
	conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	edit := tests + "near() {\n\t:\n}\n" // adds a helper no test names

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, "calc_test.toy", edit)

	if got.Verdict != "allow" || got.Cause != "unused-addition" {
		t.Errorf("got %s %q (reason %q), want allow unused-addition", got.Verdict, got.Cause, got.Reason)
	}
	if runs := toolRuns(t, conf.Metrics); runs != 0 {
		t.Errorf("%d tool runs, want none", runs)
	}
	rec, _ := base.Load(root)
	sum := sha256.Sum256([]byte(tests)) // unchanged: still the pre-edit content
	if rec.Files["calc_test.toy"] != hex.EncodeToString(sum[:]) {
		t.Errorf("last green of calc_test.toy is %s; want it unmoved at the pre-edit hash", rec.Files["calc_test.toy"])
	}
}
