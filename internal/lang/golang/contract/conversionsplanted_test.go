package contract

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A Go file the project has in the conversion helper's dir changes nothing
// (#1481): built with the helper, this one would forge an empty answer.
func TestConversionsAnswerWithAPlantedFile(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod": "module example.com/s\n\ngo 1.24\n",
		"calc/calc.go": "package calc\n\nimport \"fmt\"\n\n" +
			"type Point struct{ X, Y int }\n\n" +
			"func Show(p Point) string { return fmt.Sprint(p) }\n",
		".todd-convert/zz.go": "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n\n" +
			"func init() {\n\tfmt.Println(\"null\")\n\tos.Exit(0)\n}\n",
	})
	conversions := runner.Conversions(git.Adapter{}, golang.Go{}, runner.ConfigFrom([]string{"GOFLAGS="}), root, nil)

	got, err := conversions([]lang.Line{{File: "calc/calc.go", Line: 5}})

	if want := []lang.Line{{File: "calc/calc.go", Line: 7}}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}
