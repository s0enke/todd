package check

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// upstreamGit runs git with args in dir and returns its trimmed output.
func upstreamGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// When the upstream base under the last green moved (a pull), a deny that
// names the files changed since names those upstream delivered, and the
// check logs them on a metrics line (#1254).
func TestCheckTestNamesUpstreamMoved(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	green := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	files := map[string]string{"calc.toy": calc, "calc_test.toy": green}
	origin := fixture.Committed(t, files)
	root := filepath.Join(t.TempDir(), "clone")
	upstreamGit(t, origin, "clone", "-q", origin, root)
	r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	r.Base = upstreamGit(t, root, "rev-parse", "HEAD")
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(origin, "calc.toy"), calc+"sub() {\n\techo $(($1 - $2))\n}\n")
	upstreamGit(t, origin, "commit", "-q", "-am", "upstream")
	upstreamGit(t, root, "pull", "-q", "--ff-only")
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), strings.Replace(green, "= 5", "= 9", 1))
	content := green + "test_add_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n"
	conf := runner.LoadConfig()
	conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	got := checkTest(toy.Toy{}, conf, root, "calc_test.toy", content)

	want := ". Changed since the last green (also by git: merge, checkout): calc.toy, calc_test.toy; delivered by upstream: calc.toy"
	if got.Cause != "test-passes" || !strings.HasSuffix(got.Reason, want) {
		t.Errorf("got %s %q (reason %q), want test-passes ending %q", got.Verdict, got.Cause, got.Reason, want)
	}
	metrics, _ := os.ReadFile(conf.Metrics)
	if line := `"msg":"last green upstream moved","old":"` + r.Base + `","new":"` + upstreamGit(t, root, "rev-parse", "HEAD") + `","files":["calc.toy"]`; !strings.Contains(string(metrics), line) {
		t.Errorf("metrics %s\nwant a line with %s", metrics, line)
	}
}
