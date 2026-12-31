package check

import (
	"encoding/json"
	"os"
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

const (
	offAdd     = "add() {\n\techo $(($1 + $2))\n}\n"
	offAddMore = "add() {\n\tx=$1\n\techo $(($1 + $2))\n}\n" // no test detects that x=$1 is gone
	offTestAdd = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	offTestSub = "test_sub() {\n\t[ \"$(sub 5 3)\" = 2 ]\n}\n"
)

// mutantsConfig is a config with TODD_MUTANTS=mutants and a metrics file.
func mutantsConfig(t *testing.T, mutants string) runner.Config {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	return runner.ConfigFrom([]string{
		"TODD_TEST_TIMEOUT=60s",
		"TODD_METRICS=" + filepath.Join(t.TempDir(), "metrics.jsonl"),
		"TODD_MUTANTS=" + mutants,
	})
}

// mutantRuns says whether the metrics of c have a run of pass one or a
// mutant run of pass two.
func mutantRuns(t *testing.T, c runner.Config) bool {
	t.Helper()
	b, err := os.ReadFile(c.Metrics)
	if err != nil {
		t.Fatal(err)
	}
	ran := false
	for line := range strings.Lines(string(b)) {
		var rec struct{ Msg string }
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatal(err)
		}
		ran = ran || rec.Msg == "pass 1 run" || rec.Msg == "pass 2 mutant"
	}
	return ran
}

// With TODD_MUTANTS=off a production edit runs no mutant (#2260): the tests
// and the coverage judge it, and an allowed green edit moves the last green.
// With on, the mutants judge it too.
func TestProductionEditWithMutantsOnAndOff(t *testing.T) {
	for _, tc := range []struct {
		name, calc, tests, edit string
		on, off                 string // the verdict and the cause
		runsOn                  bool   // the edit runs mutants with on
	}{
		{"red to green, more than the tests need", offAdd + "sub() {\n\techo 0\n}\n", offTestAdd + offTestSub, offAdd + "sub() {\n\tx=$1\n\techo $(($1 - $2))\n}\n", "deny over-implemented", "allow red", true},
		{"a refactor, more than the tests need", offAdd, offTestAdd, offAddMore, "deny untested-change", "allow refactor", true},
		{"a new function that no test runs", offAdd, offTestAdd, offAdd + "big() {\n\techo big\n}\n", "deny untested-change", "deny untested-change", false},
		{"a passing test breaks", offAdd + "sub() {\n\techo 0\n}\n", offTestAdd + offTestSub, "add() {\n\techo 0\n}\nsub() {\n\techo 0\n}\n", "deny breaks-passing-test", "deny breaks-passing-test", false},
	} {
		for mutants, want := range map[string]string{"": tc.on, "on": tc.on, "off": tc.off} {
			t.Run(tc.name+"/"+mutants, func(t *testing.T) {
				c := mutantsConfig(t, mutants)
				root := fixture.Committed(t, map[string]string{"calc.toy": tc.calc, "calc_test.toy": tc.tests})

				v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", tc.edit)

				if got := v.Verdict + " " + v.Cause; got != want {
					t.Errorf("got %s (%s), want %s", got, v.Reason, want)
				}
				if ran := mutantRuns(t, c); ran != (tc.runsOn && mutants != "off") {
					t.Errorf("got mutant runs %v, want %v", ran, !ran)
				}
				r, _ := base.Load(root)
				if moved := r.Contents[r.Files["calc.toy"]] == tc.edit; moved != (v.Verdict == "allow") {
					t.Errorf("%s: the last green has the edit: %v", v.Verdict, moved)
				}
			})
		}
	}
}

// With mutants off, a production edit does not judge the test files changed
// since the last green (#1579) by mutants, and it still moves the last green.
func TestMutantsOffJudgesNoTestsChangedSinceTheLastGreen(t *testing.T) {
	c := mutantsConfig(t, "off")
	sub := "sub() {\n\techo $(($1 - $2))\n}\n"
	green := map[string]string{"calc.toy": offAdd + sub, "calc_test.toy": offTestAdd + offTestSub}
	root := fixture.Committed(t, green)
	r, _ := base.Next(toy.Toy{}, base.Record{}, green, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), offTestAdd) // no test of sub is left
	markSeen(t, git.Adapter{}, toy.Toy{}, root)
	edit := strings.Replace(offAdd, "$1 + $2", "$2 + $1", 1) + sub

	v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", edit)

	if v.Verdict != "allow" || v.Cause != "refactor" || mutantRuns(t, c) {
		t.Errorf("got %+v, mutant runs %v, want allow refactor without one", v, mutantRuns(t, c))
	}
	if now, _ := base.Load(root); now.Contents[now.Files["calc.toy"]] != edit || now.Contents[now.Files["calc_test.toy"]] != offTestAdd {
		t.Errorf("got the last green %+v, want the tree after the edit", now)
	}
}

// A checkpoint of a production change runs no mutant with mutants off.
func TestCheckpointWithMutantsOff(t *testing.T) {
	c := mutantsConfig(t, "off")
	root := fixture.Committed(t, map[string]string{"calc.toy": offAdd, "calc_test.toy": offTestAdd})
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), offAddMore)

	v := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "HEAD")

	if v.Verdict != "allow" || v.Cause != "refactor" || mutantRuns(t, c) {
		t.Errorf("got %+v, mutant runs %v, want allow refactor without one", v, mutantRuns(t, c))
	}
}

// The check line and the checkpoint line say whether mutants were off.
func TestMetricsSayMutantsOff(t *testing.T) {
	for mutants, want := range map[string]bool{"": false, "on": false, "off": true} {
		for msg, run := range map[string]func(runner.Config){
			"check": func(c runner.Config) {
				Check(runwire.Broker, runwire.Kept, git.Adapter{}, nil, c, t.TempDir(), "calc.toy", "")
			},
			"checkpoint": func(c runner.Config) {
				CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, nil, c, t.TempDir(), "HEAD")
			},
		} {
			c := mutantsConfig(t, mutants)
			run(c)

			data, _ := os.ReadFile(c.Metrics)
			var rec struct {
				Msg string
				Off *bool `json:"mutants_off"`
			}
			if err := json.Unmarshal(data, &rec); err != nil || rec.Msg != msg || rec.Off == nil || *rec.Off != want {
				t.Errorf("%s, %q: got %q (%v), want one line with mutants_off %v", msg, mutants, data, err, want)
			}
		}
	}
}

// Another value of TODD_MUTANTS denies each check and names the setting.
func TestBadMutantsDenied(t *testing.T) {
	c := mutantsConfig(t, "of")
	root := fixture.Committed(t, map[string]string{"calc.toy": offAdd, "calc_test.toy": offTestAdd})

	edit := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "notes.txt", "")
	checkpoint := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "HEAD")

	for _, v := range []struct{ verdict, cause, reason string }{
		{edit.Verdict, edit.Cause, edit.Reason},
		{checkpoint.Verdict, checkpoint.Cause, checkpoint.Reason},
	} {
		if v.verdict != "deny" || v.cause != "todd-error" || !strings.Contains(v.reason, "TODD_MUTANTS") {
			t.Errorf("got %+v, want deny todd-error naming TODD_MUTANTS", v)
		}
	}
}
