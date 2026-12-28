package contract

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// The reach of a tree with embedded programs (#1913): a package that embeds
// a program's file, in the edit or in a test file of either test package,
// reaches the program and the package it imports, linking neither. A file
// no build compiles leaves the embedder's reach unknown, and no other's.
func TestListReachHoldsAnEmbeddedProgramsPackages(t *testing.T) {
	t.Parallel()
	const program = "package main\n\nimport \"example.com/calc/util\"\n\nfunc main() { util.Do() }\n"
	dir := fixture.Committed(t, map[string]string{
		"go.mod":                "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":          "package calc\n",
		"calc/neg/main.go":      program,
		"util/util.go":          "package util\n\nfunc Do() {}\n",
		"in/in.go":              "package in\n",
		"in/in_test.go":         "package in\n\nimport _ \"embed\"\n\n//go:embed prog/main.go\nvar src string\n",
		"in/prog/main.go":       program,
		"ex/ex.go":              "package ex\n",
		"ex/ex_test.go":         "package ex_test\n\nimport _ \"embed\"\n\n//go:embed prog/main.go\nvar src string\n",
		"ex/prog/main.go":       program,
		"lost/lost.go":          "package lost\n\nimport _ \"embed\"\n\n//go:embed testdata/main.go\nvar src string\n",
		"lost/testdata/main.go": program,
	})
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS="})
	embeds := "package calc\n\nimport _ \"embed\"\n\n//go:embed neg/main.go\nvar src string\n"

	reach := mutation.ListReachBy(git.Adapter{}, golang.Go{}, c, dir, "calc/calc.go", embeds, []string{"calc", "in", "ex", "lost"})

	want := map[string]map[string]bool{
		"calc": {"calc": true, "calc/neg": true, "util": true},
		"in":   {"in": true, "in/prog": true, "util": true},
		"ex":   {"ex": true, "ex/prog": true, "util": true},
		"lost": nil,
	}
	if !reflect.DeepEqual(reach, want) { // apart from maps.Equal, it tells nil from empty
		t.Errorf("reach %#v, want %#v", reach, want)
	}
}
