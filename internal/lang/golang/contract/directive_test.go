package contract

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// refactor-prod/change-directive's Go half (#787, Q105): the //go:embed
// line is part of its var's declaration, so it stands for the var's use in
// Greeting, through Go's standing answer. No test runs Greeting, so a
// changed directive is untested (the core's verdict: toy's
// refactor-prod/legacy-threshold-change). GOFLAGS is cleared, as for the
// contract rows (#166).
func TestDirectiveStandsForItsVarsUses(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":      "module example.com/ledger\n\ngo 1.24\n",
		"hello.txt":   "hello",
		"bye.txt":     "bye",
		"greeting.go": "package ledger\n\nimport _ \"embed\"\n\n//go:embed hello.txt\nvar greeting string\n\nfunc Greeting() string { return greeting }\n",
	})
	edit := map[string]string{"greeting.go": "package ledger\n\nimport _ \"embed\"\n\n//go:embed bye.txt\nvar greeting string\n\nfunc Greeting() string { return greeting }\n"}
	directive := lang.Line{File: "greeting.go", Line: 5}

	got, err := runner.Standing(toddignore.VCS, golang.Go{}, runner.ConfigFrom([]string{"GOFLAGS="}), root, edit)([]lang.Line{directive})

	if want := map[lang.Line]lang.Stand{directive: {Lines: []lang.Line{{File: "greeting.go", Line: 8}}}}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}
