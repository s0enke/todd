package base

import (
	"errors"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/runport/cached"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// testPackagesOf is depsOf whose one test package is its dependency
// list's output; "broken" does not parse.
type testPackagesOf struct{ depsOf }

func (testPackagesOf) ParseTestPackages(stdout []byte) ([]string, error) {
	if string(stdout) == "broken" {
		return nil, errors.New("broken")
	}
	return []string{string(stdout)}, nil
}

func (k testPackagesOf) WithTestPackages([]string) lang.Language { return k }

// The map beside the record holds the test packages of its tree too
// (#629), from the listing that gives its deps; none if they cannot be
// listed.
func TestRecordedTestPackages(t *testing.T) {
	for _, tc := range []struct {
		name string
		argv []string
		edit string
		want []string
	}{
		{"listed", []string{"cat", "calc.toy"}, add + mul, []string{add + mul}},
		{"a listing that fails", []string{"sh", "-c", "exit 1"}, add + mul, nil},
		{"a listing that does not parse", []string{"cat", "calc.toy"}, "broken", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
			if err := cached.Save(root, covermap.Cache{Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add"}}}}); err != nil {
				t.Fatal(err)
			}

			Recorded(git.Adapter{}, testPackagesOf{depsOf{argv: tc.argv}}, runner.LoadConfig(), root, "calc.toy", tc.edit, judge.Allowed("red", judge.State{Result: lang.Green}))

			m, _ := cachedir.Read[covermap.Cache](root, "last-green-map.json")
			if !slices.Equal(m.TestPackages, tc.want) {
				t.Errorf("got test packages %q, want %q", m.TestPackages, tc.want)
			}
		})
	}
}
