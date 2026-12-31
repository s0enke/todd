package contract

import (
	"maps"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// A real run gives no unit for a test whose file a build constraint excludes,
// for a skipped test, and for a test whose package's TestMain exits non-zero
// (#1917). A test of the same name in another package has its unit. So the
// core cannot take the package of such a test from the run, and asks go list
// (#1921).
func TestRunGivesNoUnitForATestThatDoesNotRun(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	fixture.WriteFiles(t, dir, map[string]string{
		"go.mod":                    "module example.com/m\n\ngo 1.24\n",
		"excluded/doc_test.go":      "package excluded\n",
		"excluded/excluded_test.go": "//go:build never\n\npackage excluded\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n",
		"skipped/skipped_test.go":   "package skipped\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tt.Skip(\"later\")\n}\n",
		"exits/exits_test.go":       "package exits\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestMain(*testing.M) {\n\tos.Exit(1)\n}\n\nfunc TestAdd(t *testing.T) {}\n",
		"sub/sub_test.go":           "package sub\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tt.Fatal(\"broken\")\n}\n",
	})

	got := golang.Go{}.UnitResults(unseenRun(t, dir, golang.Go{}.TestCommand(time.Minute)))

	if want := map[lang.UnitID]bool{{"example.com/m/sub", "TestAdd"}: false}; !maps.Equal(got, want) {
		t.Errorf("units %v, want %v", got, want)
	}
}
