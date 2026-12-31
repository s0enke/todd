package result

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// toyTestPackaged is toyCanned whose package list names one test package,
// fixture (#629), unless it fails.
type toyTestPackaged struct{ toyCanned }

func (k toyTestPackaged) DepsCommand() []string {
	if k.depsFail {
		return k.toyCanned.DepsCommand()
	}
	return k.print("deps", "fixture")
}

func (toyTestPackaged) ParseTestPackages(stdout []byte) ([]string, error) {
	return strings.Fields(string(stdout)), nil
}

func (k toyTestPackaged) WithTestPackages([]string) lang.Language { return k }

// The map a clean tree saves as HEAD's holds HEAD's test packages too
// (#629), from the listing that gives its deps; none if it fails.
func TestBeforeHeadMapTestPackages(t *testing.T) {
	for _, tc := range []struct {
		name     string
		depsFail bool
		want     []string
	}{
		{"listed", false, []string{"fixture"}},
		{"a listing that fails", true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, log := toyProject(t)

			if _, problem := BeforeOf(runwire.Kept, git.Adapter{}, toyTestPackaged{toyCanned{dirty: toyGreen, cov: toyCovMap, depsFail: tc.depsFail, log: log}}, config(), root, nil); problem != "" {
				t.Fatal(problem)
			}

			head, _ := runwire.Kept.Head(root)
			if !slices.Equal(head.TestPackages, tc.want) {
				t.Errorf("got test packages %q, want %q", head.TestPackages, tc.want)
			}
		})
	}
}
