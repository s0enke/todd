package mutation

import (
	"slices"
	"testing"
	"time"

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

// running carries the wrapper's tests and limit for the helper's plan, and
// lists through the mutator it wraps — the diff listing when that mutator lists
// one, else l's whole package (#1102).
func TestRunningSelectedRunAndListing(t *testing.T) {
	r := running{tests: []string{"TestA", "TestB"}, limit: 7 * time.Second}
	sr, ok := any(r).(interface {
		SelectedRun() ([]string, time.Duration)
	})
	if !ok {
		t.Fatalf("%T does not carry a selected run", r)
	}
	if got, lim := sr.SelectedRun(); !slices.Equal(got, []string{"TestA", "TestB"}) || lim != 7*time.Second {
		t.Errorf("SelectedRun = %v %v; want the carried tests and 7s", got, lim)
	}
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

// selecting resolves to the mutator pick returns for the package's funcs, which
// Set then asks for the helper's listing and selected run (#1102).
func TestSelectingResolves(t *testing.T) {
	picked := running{tests: []string{"TestA"}, limit: time.Second}
	var gotPkg string
	var gotFuncs []string
	s := selecting{pick: func(pkg string, funcs []string) lang.Language {
		gotPkg, gotFuncs = pkg, funcs
		return picked
	}}
	res, ok := any(s).(interface {
		resolve(string, []string) lang.Language
	})
	if !ok {
		t.Fatalf("%T does not resolve a run", s)
	}

	got := res.resolve("calc", []string{"F"})

	if gotPkg != "calc" || !slices.Equal(gotFuncs, []string{"F"}) {
		t.Errorf("pick called with %q %v; want calc [F]", gotPkg, gotFuncs)
	}
	if sr, ok := got.(interface {
		SelectedRun() ([]string, time.Duration)
	}); !ok {
		t.Errorf("resolved %T does not select a run", got)
	} else if tests, lim := sr.SelectedRun(); !slices.Equal(tests, []string{"TestA"}) || lim != time.Second {
		t.Errorf("resolved SelectedRun = %v %v; want pick's running tests and 1s", tests, lim)
	}
}
