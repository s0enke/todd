package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// TestTimingOfTheParts is a measurement for #2068 and goes again: which part
// of the records costs the time of a run with a filled GOCACHE. Each kind has
// one root for all its runs, as the shadow has.
func TestTimingOfTheParts(t *testing.T) {
	helper, err := os.ReadFile("../units/main.go")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOCACHE", filepath.Join(t.TempDir(), "cache"))
	const rounds = 9
	report := func(what string, took []time.Duration) {
		slices.Sort(took)
		t.Logf("TIMING %s: median %v, %v to %v", what, took[len(took)/2], took[0], took[len(took)-1])
	}

	edit := 0
	measure := func(root string, count int, records bool) time.Duration {
		edit++ // each run has a changed source, as after an edit
		var src, tests strings.Builder
		fmt.Fprintf(&src, "package calc\n\nimport \"net/http\"\n\nconst Edit = %d\n\nvar Client = http.DefaultClient\n", edit)
		tests.WriteString("package calc\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n")
		for i := range count {
			fmt.Fprintf(&src, "\nfunc F%d(a, b int) int { return a + b + %d }\n", i, i)
			fmt.Fprintf(&tests, "\nfunc TestF%d(t *testing.T) {\n\tif _, err := os.ReadFile(\"calc.go\"); err != nil || F%d(1, 2) != %d {\n\t\tt.Error(\"wrong\")\n\t}\n}\n", i, i, i+3)
		}
		fixture.WriteFile(t, filepath.Join(root, "calc/calc.go"), src.String())
		fixture.WriteFile(t, filepath.Join(root, "calc/calc_test.go"), tests.String())
		var plan []mutant
		var listing []entry
		for i := range count {
			at := fmt.Sprintf(".todd-passone/overlays/%d", i+1)
			fixture.WriteFile(t, filepath.Join(root, at+".go"), strings.Replace(src.String(), fmt.Sprintf("a + b + %d }", i), fmt.Sprintf("a - b + %d }", i), 1))
			fixture.WriteFile(t, filepath.Join(root, at+".json"), fmt.Sprintf(`{"Replace":{"calc/calc.go":"%s.go"}}`, at))
			id := fmt.Sprintf("m%d", i)
			plan = append(plan, mutant{N: i + 1, ID: id, LimitMs: 60000})
			listing = append(listing, raw(`{"ID":"`+id+`"}`))
		}
		t.Chdir(root)
		start := time.Now()
		rep, problem := run(plan, listing, "calc", runtime.GOMAXPROCS(0), realRunner(root))
		took := time.Since(start)
		if want := map[bool]int{true: count}[records]; problem != "" || len(rep.Killed) != count || len(rep.Reads) != want || rep.OwnBuilds != 0 {
			t.Fatalf("records %v: problem %q, %d killed, %d records, %d own builds", records, problem, len(rep.Killed), len(rep.Reads), rep.OwnBuilds)
		}
		return took
	}

	t.Logf("TIMING CPUs %d", runtime.GOMAXPROCS(0))
	roots := map[bool]string{}
	for _, records := range []bool{false, true} {
		files := map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n", "calc/calc.go": "package calc\n"}
		if records {
			files[".todd-passone/units/main.go"] = string(helper)
		}
		roots[records] = fixture.Committed(t, files)
		measure(roots[records], 10, records) // fills the cache
	}
	for _, count := range []int{40, 200} {
		took := map[bool][]time.Duration{}
		for range rounds {
			for _, records := range []bool{false, true} {
				took[records] = append(took[records], measure(roots[records], count, records))
			}
		}
		for _, records := range []bool{false, true} {
			report(fmt.Sprintf("%d mutants, records %v", count, records), took[records])
		}
	}

	root := roots[true]
	at := filepath.Join(root, ".todd-passone")
	bin := filepath.Join(at, "bin", "units")
	timed := func(what string, before func(), command ...string) {
		var took []time.Duration
		for range rounds {
			before()
			cmd := exec.Command(command[0], command[1:]...)
			cmd.Dir = root
			start := time.Now()
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s: %v\n%s", what, err, out)
			}
			took = append(took, time.Since(start))
		}
		report(what, took)
	}
	nothing := func() {}
	build := []string{"go", "build", "-o", bin, filepath.Join(at, "units", "main.go")}
	timed("build of the helper, binary there", nothing, build...)
	timed("build of the helper, binary gone", func() { _ = os.Remove(bin) }, build...)
	timed("go env alone", nothing, "go", "env", "GOROOT", "GOCACHE")
	timed("the helper's answer for the swap", nothing, bin, "log", filepath.Join(at, "log"))
	logs := t.TempDir()
	fixture.WriteFile(t, filepath.Join(logs, "r.1"), strings.Repeat("open "+root+"/calc/calc.go\n", 80))
	var took []time.Duration
	for range rounds {
		start := time.Now()
		ask := asking(bin)
		for range 1000 {
			if ask(logs, filepath.Join(root, "calc"), root) == nil {
				t.Fatal("no answer")
			}
		}
		took = append(took, time.Since(start))
	}
	report("the reads of 1000 runs", took)
}
