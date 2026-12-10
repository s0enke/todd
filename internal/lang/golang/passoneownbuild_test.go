package golang

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// PassOneStats reads each own-build mutant the helper reported (#1165): its
// listing entry, named through the listing-entry mapping like a type-check
// removal, and the kind of fallback that sent it to a build of its own.
func TestPassOneStatsOwnBuildMutants(t *testing.T) {
	got := (Go{}).PassOneStats([]byte(`{"ownBuildMutants":[` +
		`{"entry":{"Mutator":{"MutatorName":"arithmetic/base","OriginalFilePath":"calc/calc.go","OriginalStartLine":3},"ID":"a","Diff":"d"},"kind":"constant context"},` +
		`{"entry":{"Mutator":{"MutatorName":"conditionals/negation","OriginalFilePath":"calc/sign.go","OriginalStartLine":7},"ID":"b","Diff":"d"},"kind":"no overlay replace"}` +
		`],"killed":[]}`))
	want := []lang.PassOneOwnBuild{
		{File: "calc/calc.go", Line: 3, Mutator: "arithmetic/base", ID: "a", Kind: "constant context"},
		{File: "calc/sign.go", Line: 7, Mutator: "conditionals/negation", ID: "b", Kind: "no overlay replace"},
	}
	if !reflect.DeepEqual(got.OwnBuildMutants, want) {
		t.Errorf("OwnBuildMutants = %+v, want %+v", got.OwnBuildMutants, want)
	}
}
