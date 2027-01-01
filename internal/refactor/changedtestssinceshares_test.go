package refactor

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// Two test files changed since the last green whose tests ran one package
// give one pass one of it (#1799), after a production edit and after an
// edit of one of the two.
func TestChangedTestsSinceSharesPassOne(t *testing.T) {
	const strongSub = ". ./calc.toy\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ] && [ \"$(sub 9 2)\" = 7 ]\n}\n"
	for name, edit := range map[string]struct{ file, content string }{
		"production edit": {"calc.toy", sinceCalc},
		"test edit":       {"b_test.toy", strongSub + "# edited\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := twoFilesRoot(t)
			fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), twoAddTestStrong)
			fixture.WriteFile(t, filepath.Join(root, "b_test.toy"), strongSub)
			c := headConfig()
			c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			got := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, edit.file, edit.content))

			b, _ := os.ReadFile(c.Metrics)
			runs := 0
			for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
				var rec map[string]any
				if err := d.Decode(&rec); err != nil {
					t.Fatal(err)
				}
				if rec["msg"] == "pass 1 run" {
					runs++
				}
			}
			if got.Verdict != "allow" || runs != 1 {
				t.Errorf("got %s: %s after %d pass ones of the package, want allow after 1", got.Verdict, got.Reason, runs)
			}
		})
	}
}
