package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// TestTimingOfTheRecords is a measurement for #2068 and goes again: a run of
// 40 mutants with the units helper beside it (records) and without it (none),
// each with an empty GOCACHE and with a filled one.
func TestTimingOfTheRecords(t *testing.T) {
	helper, err := os.ReadFile("../units/main.go")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	measure := func(records bool) time.Duration {
		n++ // each run has a changed source, as after an edit
		const count = 40
		var src, tests strings.Builder
		fmt.Fprintf(&src, "package calc\n\nimport \"net/http\"\n\nconst Edit = %d\n\nvar Client = http.DefaultClient\n", n)
		tests.WriteString("package calc\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n")
		for i := range count {
			fmt.Fprintf(&src, "\nfunc F%d(a, b int) int { return a + b + %d }\n", i, i)
			fmt.Fprintf(&tests, "\nfunc TestF%d(t *testing.T) {\n\tif _, err := os.ReadFile(\"calc.go\"); err != nil || F%d(1, 2) != %d {\n\t\tt.Error(\"wrong\")\n\t}\n}\n", i, i, i+3)
		}
		files := map[string]string{
			"go.mod":            "module example.com/calc\n\ngo 1.24\n",
			"calc/calc.go":      src.String(),
			"calc/calc_test.go": tests.String(),
		}
		if records {
			files[".todd-passone/units/main.go"] = string(helper)
		}
		var plan []mutant
		var listing []entry
		for i := range count {
			at := fmt.Sprintf(".todd-passone/overlays/%d", i+1)
			files[at+".go"] = strings.Replace(src.String(), fmt.Sprintf("a + b + %d }", i), fmt.Sprintf("a - b + %d }", i), 1)
			files[at+".json"] = fmt.Sprintf(`{"Replace":{"calc/calc.go":"%s.go"}}`, at)
			id := fmt.Sprintf("m%d", i)
			plan = append(plan, mutant{N: i + 1, ID: id, LimitMs: 60000})
			listing = append(listing, raw(`{"ID":"`+id+`"}`))
		}
		root := fixture.Committed(t, files)
		t.Chdir(root)
		start := time.Now()
		rep, problem := run(plan, listing, "calc", runtime.GOMAXPROCS(0), realRunner(root))
		took := time.Since(start)
		if want := map[bool]int{true: count}[records]; problem != "" || len(rep.Killed) != count || len(rep.Reads) != want || rep.OwnBuilds != 0 {
			t.Fatalf("records %v: problem %q, %d killed, %d records, %d own builds", records, problem, len(rep.Killed), len(rep.Reads), rep.OwnBuilds)
		}
		return took
	}

	for _, records := range []bool{false, true} {
		t.Setenv("GOCACHE", filepath.Join(t.TempDir(), "cache"))
		t.Logf("TIMING empty GOCACHE, records %v: %v", records, measure(records))
	}
	// The second cache has the library of both kinds after these two.
	t.Logf("TIMING first run without records after one with them: %v", measure(false))
	took := map[bool][]time.Duration{}
	for range 9 {
		for _, records := range []bool{false, true} {
			took[records] = append(took[records], measure(records))
		}
	}
	for _, records := range []bool{false, true} {
		slices.Sort(took[records])
		t.Logf("TIMING filled GOCACHE, records %v: median %v of %v", records, took[records][4], took[records])
	}
}
