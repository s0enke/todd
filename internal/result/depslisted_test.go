package result

import (
	"errors"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// noTestPackages is an adapter that is no lang.TestPackager.
type noTestPackages struct{ lang.Language }

// partLinks is an adapter that reads only a part of the links.
type partLinks struct{ toy.Toy }

func (partLinks) ParseDeps([]byte) (map[string][]string, error) {
	return map[string][]string{".": {"."}}, errors.New("cut off")
}

// One listing gives the package links and, if the adapter tells them, the
// test packages (#629); one that failed or does not parse gives neither.
func TestDepsListed(t *testing.T) {
	links := map[string][]string{".": {"."}}
	for _, c := range []struct {
		name  string
		l     lang.Language
		err   error
		deps  map[string][]string
		tests []string
	}{
		{"with test packages", toy.Toy{}, nil, links, []string{"fixture"}},
		{"an adapter without them", noTestPackages{toy.Toy{}}, nil, links, nil},
		{"a failed listing", toy.Toy{}, errors.New("no sh"), nil, nil},
		{"a listing that does not parse", partLinks{}, nil, nil, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			deps, tests := depsListed(c.l, func() ([]byte, int, bool, error) {
				return []byte("built\tcalc.toy\nbuilt\tfixture/seed.toy\ntesting\tfixture/seed.toy\n"), 0, false, c.err
			})

			if !reflect.DeepEqual(deps, c.deps) || !reflect.DeepEqual(tests, c.tests) {
				t.Errorf("got %v and %q, want %v and %q", deps, tests, c.deps, c.tests)
			}
		})
	}
}
