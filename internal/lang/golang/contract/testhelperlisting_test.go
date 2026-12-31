package contract

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
)

// From a real listing the adapter reads that a package whose code imports
// testing is a testing helper (#629), also if it has tests of its own. Once
// a production file imports it, it is production code.
func TestTestingHelperOnARealListing(t *testing.T) {
	t.Parallel()
	const add = "func Add(a, b int) int { return a + b }\n"
	for _, c := range []struct {
		name, calc string
		want       []string
	}{
		{"only tests import it", "package calc\n\n" + add, []string{"fixture"}},
		{"a production file imports it", "package calc\n\nimport \"example.com/calc/fixture\"\n\nvar Two = fixture.Two\n\n" + add, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			fixture.WriteFiles(t, dir, map[string]string{
				"go.mod":                  "module example.com/calc\n\ngo 1.24\n",
				"calc.go":                 c.calc,
				"calc_test.go":            "package calc\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc/fixture\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif Add(fixture.Two(t), 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
				"fixture/fixture.go":      "package fixture\n\nimport \"testing\"\n\nfunc Two(testing.TB) int { return 2 }\n",
				"fixture/fixture_test.go": "package fixture\n\nimport \"testing\"\n\nfunc TestTwo(t *testing.T) {\n\tif Two(t) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n",
			})
			listing := unseenRun(t, dir, golang.Go{}.DepsCommand())
			// A listing without the helper would give no testing helper either.
			if in, err := (golang.Go{}).PackagesOf(listing, []string{"fixture/fixture.go"}); err != nil || len(in) != 1 {
				t.Fatalf("packages %v, %v; want the package of the helper\n%s", in, err, listing)
			}

			got, err := golang.Go{}.ParseTestPackages(listing)

			if err != nil || !slices.Equal(got, c.want) {
				t.Errorf("testing helpers %q, %v; want %q", got, err, c.want)
			}
		})
	}
}
