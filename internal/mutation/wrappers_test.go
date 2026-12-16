package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// diffLister is a mutator that lists a diff (a listingMutator): its Listing
// returns a sentinel run, so a wrapper that drops the delegation shows. Its own
// fake.
type diffLister struct{ lang.Language }

func (diffLister) Listing() lang.Language {
	return rerunning{argv: []string{"diff-listing"}, report: "d"}
}

// pkgLister is a plain mutator whose MutantList lets listing{l} fall back to it.
type pkgLister struct{ lang.Language }

func (pkgLister) MutantList(dir string, _ []string) ([]string, string) {
	return []string{"mutant-list", dir}, "m"
}

// running lists through the mutator it wraps — the diff listing when that
// mutator lists one, else l's whole package (#1102).
func TestRunningSelectedRunAndListing(t *testing.T) {
	for _, tc := range []struct {
		name  string
		inner lang.Language
		want  []string
	}{
		{"wraps a diff lister", diffLister{}, []string{"diff-listing"}},
		{"wraps a plain mutator", pkgLister{}, []string{"mutant-list", "calc"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lm, ok := any(running{Language: tc.inner}).(interface {
				Listing() lang.Language
			})
			if !ok {
				t.Fatal("running does not list")
			}
			if argv, _ := lm.Listing().Mutation("calc", nil); !slices.Equal(argv, tc.want) {
				t.Errorf("Listing().Mutation = %v; want %v", argv, tc.want)
			}
		})
	}
}
