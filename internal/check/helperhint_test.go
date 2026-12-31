package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A test-passes deny of an edit of a testing helper names a way out that
// needs no commit of the files (Q135, #1684): the red test taken back, the
// helper changed while green, the test added again. A test file's edit and
// a helper's edit with another cause do not name it.
func TestTestPassesOfAHelperEditNamesTheWayOut(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	calcTest := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	stub := "fake_sum() {\n\techo 0\n}\n"
	sum := "fake_sum() {\n\techo $(($1 + $2))\n}\n"
	moved := "# add sums its two arguments.\n" + calc // production is not the last green's
	files := map[string]string{
		"calc.toy":       calc,
		"calc_test.toy":  calcTest,
		"fake/other.toy": "#toy:testing\nfake_name() {\n\techo fake\n}\n",
		"fake/fake.toy":  stub,
	}
	for _, tc := range []struct {
		name          string
		disk          map[string]string // changed since the last green
		file, content string
		cause         string
		hint          bool
	}{
		{"a helper's edit makes its red test pass", map[string]string{
			"calc.toy":           moved,
			"fake/fake_test.toy": ". ./fake/fake.toy\ntest_fake_sum() {\n\t[ \"$(fake_sum 2 3)\" = 5 ]\n}\n",
		}, "fake/fake.toy", sum, "test-passes", true},
		{"a test file's edit", map[string]string{
			"calc.toy":      moved,
			"calc_test.toy": strings.Replace(calcTest, "= 5", "= 9", 1),
		}, "calc_test.toy", calcTest + "test_add_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n", "test-passes", false},
		{"a helper's edit while green", nil, "fake/fake.toy", sum, "refactor", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			root := fixture.Committed(t, files)
			r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
			if err := base.Save(root, r); err != nil {
				t.Fatal(err)
			}
			for name, content := range tc.disk {
				fixture.WriteFile(t, filepath.Join(root, filepath.FromSlash(name)), content)
			}
			markSeen(t, git.Adapter{}, toy.Toy{}, root)
			conf := runner.LoadConfig()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, tc.file, tc.content)

			hint := ". A testing helper is test code (Q104), so no red test earns its change: take the red test back, and any production code no test runs with it, change the helper while the tests are green, then add the test again (#1684)"
			if tc.hint && !strings.HasPrefix(got.Reason, "test passes without new code") {
				t.Errorf("reason %q lost what the check found", got.Reason)
			}
			if got.Cause != tc.cause || strings.Contains(got.Reason, hint) != tc.hint {
				t.Errorf("got %s %q (reason %q), want cause %q, the way out named: %v", got.Verdict, got.Cause, got.Reason, tc.cause, tc.hint)
			}
		})
	}
}
