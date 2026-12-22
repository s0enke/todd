// Package weakenedchild holds the contract of the weakening check on a Go
// test that builds and runs the program under test (#1740). It is its own
// package so its first-test-file edit takes todd's fast path (#139, Q56), as
// weakenedpassone's does.
package weakenedchild

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/weakened"
)

// Dropping the only assertion of a test that runs the program it built loses
// the program's mutants (#1740), whether the test builds in place or in a
// folder it copied the sources to: pass one detects them before the edit,
// with no fallback to a run of their own.
func TestWeakenedChildProcess(t *testing.T) {
	for _, c := range []struct{ name, dir string }{
		{"builds in place", `"."`},
		{"copies the sources", "copied(t)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
			test := func(assertion string) string {
				return `package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func copied(t *testing.T) string {
	dir := filepath.Join(t.TempDir(), "cmd")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"../go.mod", "main.go"} {
		b, _ := os.ReadFile(name)
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func exit(t *testing.T, dir string) int {
	bin := filepath.Join(t.TempDir(), "prog")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	run := exec.Command(bin)
	_ = run.Run()
	return run.ProcessState.ExitCode()
}

func TestProgram(t *testing.T) {
	got := exit(t, ` + c.dir + `)
	` + assertion + `
}
`
			}
			root := fixture.Committed(t, map[string]string{
				"go.mod":           "module example.com/prog\n\ngo 1.24\n",
				"cmd/main.go":      "package main\n\nimport \"os\"\n\nfunc add(a, b int) int {\n\treturn a + b\n}\n\nfunc main() {\n\tos.Exit(add(2, 3))\n}\n",
				"cmd/main_test.go": test("if got != 5 {\n\t\tt.Fatal(got)\n\t}"),
			})
			metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
			conf := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_PASS_ONE=helper", "TODD_METRICS=" + metrics, "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})
			conf.Base = "HEAD"
			after := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{"example.com/prog/cmd", "TestProgram"}: true}}

			_, _, lost, problem := weakened.OfLost(git.Adapter{}, golang.Go{}, conf, root, "cmd/main_test.go", test("_ = got"), after)

			if problem != "" || len(lost) == 0 {
				t.Errorf("lost %v, problem %q; want the program's mutants lost", lost, problem)
			}
			b, err := os.ReadFile(metrics)
			if err != nil {
				t.Fatal(err)
			}
			killed := 0.0
			for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
				var m map[string]any
				if err := d.Decode(&m); err != nil {
					t.Fatal(err)
				}
				if m["msg"] != "pass 1 caught" {
					continue
				}
				if m["fallback"] != 0.0 || m["problem"] != "" {
					t.Errorf("pass 1 caught %v; want no fallback, no problem", m)
				}
				killed += m["killed"].(float64)
			}
			if killed == 0 {
				t.Errorf("pass one killed no mutant of the program:\n%s", b)
			}
		})
	}
}
