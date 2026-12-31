package contract

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
)

// The test of p links rules, and rules embeds a .go file of the package tool.
// On a real listing the reach of p holds the dir of tool, though p does not
// link it (#1391, #1913). It leaves out a package that has no part in this.
func TestReachHoldsWhatALinkedPackageEmbeds(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	fixture.WriteFiles(t, dir, map[string]string{
		"go.mod":             "module example.com/m\n\ngo 1.24\n",
		"p/p.go":             "package p\n",
		"p/p_test.go":        "package p\n\nimport _ \"example.com/m/rules\"\n",
		"rules/rules.go":     "package rules\n\nimport _ \"embed\"\n\n//go:embed tool/tool.go\nvar Src string\n",
		"rules/tool/tool.go": "package tool\n",
		"other/other.go":     "package other\n",
	})

	got, err := golang.Go{}.TestDepDirs(unseenRun(t, dir, golang.Go{}.DepsCommand()), "p")

	if want := map[string]bool{"p": true, "rules": true, "rules/tool": true}; err != nil || !maps.Equal(got, want) {
		t.Errorf("reach %v, %v; want %v", got, err, want)
	}
}
