package runwire

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
)

// typedEdit is typed whose conversion command fails, which is no answer,
// unless the asked file holds the edit's limit=2.
type typedEdit struct{ typed }

func (typedEdit) ConversionsCommand(lines []lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"grep", "-Fx", "limit=2", lines[0].File}}
}

// The coverage map asks for a changed type's conversions in the edit's
// content, not the tree's (#1484).
func TestCoverageMapConversionsOfTheEdit(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "limit=1\nadd() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	c := runner.LoadConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	for _, files := range []map[string]string{nil, {"calc.toy": "limit=2\nadd() {\n\techo $(($1 + $2))\n}\n"}} {
		_, _, _ = CoverageMap(git.Adapter{}, typedEdit{}, c, root, files)
	}

	got := toytest.Records(t, c.Metrics)
	if !slices.ContainsFunc(got, func(r map[string]any) bool { return r["by_conv"] == float64(1) }) {
		t.Errorf("metrics %v; want a coverage map line with by_conv 1", got)
	}
}
