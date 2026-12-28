package contract

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// An embedded program with an embed pattern that matches no file, as one a
// test generates in its copy, does not list what it embeds: the reach of
// the package that embeds the program is unknown (#1913).
func TestListReachOfAnEmbeddedProgramWithABrokenEmbedIsUnknown(t *testing.T) {
	t.Parallel()
	const calc = "package calc\n\nimport _ \"embed\"\n\n//go:embed prog/main.go\nvar src string\n"
	dir := fixture.Committed(t, map[string]string{
		"go.mod":                "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":          calc,
		"calc/prog/main.go":     "package main\n\nimport \"embed\"\n\n//go:embed lib/main.go gen.txt\nvar files embed.FS\n\nfunc main() {}\n",
		"calc/prog/lib/main.go": "package main\n\nimport _ \"example.com/calc/util\"\n\nfunc main() {}\n",
		"util/util.go":          "package util\n",
	})
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS="})

	reach := mutation.ListReachBy(git.Adapter{}, golang.Go{}, c, dir, "calc/calc.go", calc, []string{"calc"})

	if reach["calc"] != nil {
		t.Errorf("reach %#v, want calc's unknown", reach)
	}
}
