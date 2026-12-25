package refactor

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// A test file new since the last green is an edit from an empty one
// (#1417): a TestMain or an init in it runs for each test of its package, so
// all of them count as edited (nil), as roborev 303's TestMain that exits 0
// and runs none. One with only plain tests names its own and no old test.
// One whose content the last green's record lacks is not new (#1894).
func TestOtherEditsSinceReadsANewTestFile(t *testing.T) {
	const head = "package calc\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\n"
	cov := lang.CoverageMap{Packages: map[string]string{"calc": "."}, Units: []lang.Unit{
		{Package: "calc", Test: "TestDouble", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}}},
	}}
	for name, c := range map[string]struct {
		then []byte
		now  string
		want []editedTests
	}{
		"TestMain that exits 0": {nil, head + "func TestMain(m *testing.M) {\n\tos.Exit(0)\n}\n", []editedTests{{pkg: "calc"}}},
		"init":                  {nil, head + "func init() {\n\tos.Clearenv()\n}\n", []editedTests{{pkg: "calc"}}},
		"plain tests":           {nil, head + "func TestNew(t *testing.T) {\n\tt.Log(os.Args)\n}\n", []editedTests{{pkg: "calc", tests: []string{"TestNew"}}}},
		"no content":            {noContent, head + "func TestMain(m *testing.M) {\n\tos.Exit(0)\n}\n", nil},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			fixture.WriteFile(t, filepath.Join(root, "new_test.go"), c.now)

			got := otherEditsSince(git.Adapter{}, golang.Go{}, root, "calc_test.go", filesThen{"new_test.go": c.then}, cov)

			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %#v, want %#v", got, c.want)
			}
		})
	}
}
