package contract

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// The facts of a tree with an embedded copy (#1913): the embedding
// package's tests don't link the program's dir, and the embedded files are
// no built ones, the one the edit embeds too; the program's other file is.
// Every line of an embedded file has an answer, the units covering it: those
// that ran a line using its variable.
func TestEmbeddedCopyFacts(t *testing.T) {
	t.Parallel()
	const main, page = "package main\n\n// main negates.\nfunc main() {\n\tneg()\n}\n", "<p>\n\n</p>\n"
	dir := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"calc/neg/main.go":  main,
		"calc/neg/neg.go":   "package main\n\nfunc neg() {}\n",
		"calc/page.html":    page,
	})
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS="})
	embeds := "package calc\n\nimport _ \"embed\"\n\n//go:embed neg/main.go\nvar src string\n\n//go:embed page.html\nvar page string\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Src() string { return src }\n"

	reach, built := mutation.ListReachBuiltBy(git.Adapter{}, golang.Go{}, c, dir, "calc/calc.go", embeds, []string{"calc"})

	if want := map[string]bool{"calc": true}; !maps.Equal(reach["calc"], want) {
		t.Errorf("reach %v, want calc reaching %v", reach, want)
	}
	if want := map[string]bool{"calc/calc.go": true, "calc/neg/neg.go": true}; !maps.Equal(built, want) {
		t.Errorf("built %v, want %v", built, want)
	}

	cov := lang.CoverageMap{Unseen: []string{"calc/neg/main.go", "calc/page.html"}, Units: []lang.Unit{
		{Package: "example.com/calc/calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc/calc.go", From: 11, To: 11}}},
		{Package: "example.com/calc/calc", Test: "TestSrc", Ran: []lang.Block{{File: "calc/calc.go", From: 13, To: 13}}},
	}}
	content := map[string]string{"calc/neg/main.go": main, "calc/page.html": page}

	units, err := covcache.EmbeddedUnits(cov, content, runner.Standing(git.Adapter{}, golang.Go{}, c, dir, map[string]string{"calc/calc.go": embeds}))

	src, srcOK := units["calc/neg/main.go"]
	unused, unusedOK := units["calc/page.html"]
	if err != nil || !srcOK || !unusedOK || len(src) != 1 || src[0].Package != "example.com/calc/calc" || src[0].Test != "TestSrc" || len(unused) != 0 {
		t.Errorf("units %v (%v), want example.com/calc/calc's TestSrc for calc/neg/main.go and none for calc/page.html", units, err)
	}
}
