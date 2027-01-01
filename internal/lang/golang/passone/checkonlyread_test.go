package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// A run that only checks its mutants (#2130), from the files that the adapter
// writes to the report that it reads: the mutant that leaves ok unused is
// removed, the other one survives. Each side has structs of its own for the
// config, the plan and the report, and this test joins them.
func TestTheAdapterReadsACheckOnlyRunOfItsFiles(t *testing.T) {
	const src = "package a\n\nfunc Add(x, y int) int {\n\tok := false\n\tif x > 0 {\n\t\tok = true\n\t}\n\tif ok || y > 0 {\n\t\treturn x + y\n\t}\n\treturn 0\n}\n"
	helper := golang.Go{}.PassOneFor(lang.PassOneRun{
		Listing: []byte(`{"killed": [
			{"id": "unused", "mutator": {"mutatorName": "expression/remove", "originalFilePath": "a/a.go", "originalStartLine": 8}},
			{"id": "compiles", "mutator": {"mutatorName": "arithmetic/base", "originalFilePath": "a/a.go", "originalStartLine": 9}}
		]}`),
		Mutated: map[string]string{
			"unused":   strings.Replace(src, "ok || y > 0", "false || y > 0", 1),
			"compiles": strings.Replace(src, "x + y", "x - y", 1),
		},
		CheckOnly: true,
	})
	files := map[string]string{"go.mod": "module example.com/calc\n\ngo 1.25\n", "a/a.go": src}
	for path, b := range helper.(interface {
		MutationFiles(pkg string, funcs []string) map[string][]byte
	}).MutationFiles("a", nil) {
		files[path] = string(b)
	}
	root := fixture.Committed(t, files)
	t.Chdir(root)
	stdin(t, string(helper.(interface {
		MutationStdin(pkg string, funcs []string) []byte
	}).MutationStdin("a", nil)))

	cfg, plan, listing, problem := inputs()
	if problem != "" {
		t.Fatal(problem)
	}
	rep, problem := run(plan, listing, cfg.Pkg, cfg.Workers, runnerFor(root, cfg))
	if problem != "" {
		t.Fatal(problem)
	}
	b, err := json.Marshal(rep)
	if err != nil {
		t.Fatal(err)
	}

	stats := golang.Go{}.PassOneStats(b)
	if want := []lang.PassOneRemoved{{File: "a/a.go", Line: 8, Mutator: "expression/remove", ID: "unused"}}; stats.TypeCheckProblem != "" || !slices.Equal(stats.TypeCheckRemovedMutants, want) {
		t.Errorf("removed %v, problem %q; want %v", stats.TypeCheckRemovedMutants, stats.TypeCheckProblem, want)
	}
	left, err := golang.Go{}.ParseSurvivors(b)
	if want := []lang.Mutant{{File: "a/a.go", Line: 9, Mutator: "arithmetic/base", ID: "compiles"}}; err != nil || !slices.Equal(left, want) {
		t.Errorf("survivors %v (%v), want %v", left, err, want)
	}
}
