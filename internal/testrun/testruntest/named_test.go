package testruntest

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// Results gives its answers to the questions about names in their order, the
// last one again to each further question, and keeps the questions.
func TestResultsAnswersTheQuestionsAboutNames(t *testing.T) {
	one := testrun.NamedA{Result: lang.Amber, Cause: "zero-tests", TimedOut: true}
	two := testrun.NamedA{Result: lang.Green, Units: map[lang.UnitID]bool{{"p", "TestAdd"}: true}, Builds: true}
	r := &Results{NamedA: []testrun.NamedA{one, two}}
	asked := []testrun.NamedQ{{Root: "/one"}, {Root: "/two", Names: []string{"TestAdd"}}, {Dir: "/copy"}}

	for i, want := range []testrun.NamedA{one, two, two} {
		if got := r.Named(asked[i]); !reflect.DeepEqual(got, want) {
			t.Errorf("answer to %+v = %+v, want %+v", asked[i], got, want)
		}
	}

	if !reflect.DeepEqual(r.AskedNames, asked) {
		t.Errorf("asked %+v, want %+v", r.AskedNames, asked)
	}
}
