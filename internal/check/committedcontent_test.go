package check

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/start"
)

// An edit that gives a code file its content in HEAD is judged as any
// edit; where the check denies it, it is allowed anyway (#1575, ADR 0012),
// its reason names the check's deny, and the last green stays where it was,
// here past HEAD. The tree on disk is the seen tree, as todd judged the edit
// that wrote the broken test (#1700).
func TestCommittedContentIsAllowedWithoutACheck(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	for file, want := range map[string]string{"calc.toy": "amber", "calc_test.toy": "committed-content"} {
		t.Run(file, func(t *testing.T) {
			committed := map[string]string{"calc.toy": calc, "calc_test.toy": tests}
			root := fixture.Committed(t, committed)
			green := map[string]string{"calc.toy": calc + "sub() {\n\techo $(($1 - $2))\n}\n", "calc_test.toy": tests + "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"}
			r, _ := base.Next(toy.Toy{}, base.Record{}, green, base.Step{Allowed: true, Green: true, Judged: true})
			if err := base.Save(root, r); err != nil {
				t.Fatal(err)
			}
			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), green["calc.toy"])
			broken := green["calc_test.toy"] + "test_broken() {\n\tif true; then\n}\n"
			seen := runner.LoadConfig()
			seen.Read = base.DiskFiles(git.Adapter{}, toy.Toy{}, root)
			start.After(git.Adapter{}, toy.Toy{}, seen, root, "calc_test.toy", broken, true)
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), broken)
			conf := runner.LoadConfig()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, file, committed[file])

			if got.Verdict != "allow" || got.Cause != want {
				t.Errorf("got %s %q (reason %q), want allow %s", got.Verdict, got.Cause, got.Reason, want)
			}
			if want == "committed-content" && !strings.HasPrefix(got.Reason, "the check said ") {
				t.Errorf("reason %q, want it to name the check's deny", got.Reason)
			}
			if now, _ := base.Load(root); !reflect.DeepEqual(now, r) {
				t.Errorf("the last green moved: %+v, want %+v", now, r)
			}
		})
	}
}
