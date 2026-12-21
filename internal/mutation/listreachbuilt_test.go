package mutation

import (
	"errors"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// builtReachLister is reachLister whose listing also says which files a
// build compiles: each "# builds <file>" line of it.
type builtReachLister struct{ reachLister }

func (builtReachLister) BuiltFiles(stdout []byte) (map[string]bool, error) {
	built := map[string]bool{}
	for _, line := range strings.Split(string(stdout), "\n") {
		if f, ok := strings.CutPrefix(line, "# builds "); ok {
			built[f] = true
		}
	}
	return built, nil
}

// unbuiltReachLister is a reach lister with no BuiltFiles, even once the
// adapter it wraps has one (toy, #1409).
type unbuiltReachLister struct{ reachListing }

// reachListing is an adapter with a reach listing.
type reachListing interface {
	lang.Language
	lang.TestDepDirser
}

// unparsedBuiltReachLister is builtReachLister whose built files do not
// parse.
type unparsedBuiltReachLister struct{ reachLister }

func (unparsedBuiltReachLister) BuiltFiles([]byte) (map[string]bool, error) {
	return map[string]bool{"calc.toy": true}, errors.New("unparsable listing")
}

// The files a build compiles come from the same listing as the reach, on
// the tree with the edit (#1389). Without them, or if they don't parse,
// they are unknown: none.
func TestListReachBuiltListsTheBuiltFiles(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc_test.toy": ". ./calc.toy\n"})
	c := runner.Config{TestTimeout: time.Minute}
	edit := "# uses lib\n# builds calc.toy\n# builds lib/lib.toy\n"

	reach, built := ListReachBuiltBy(git.Adapter{}, builtReachLister{}, c, root, "calc_test.toy", edit, []string{"."})

	if want := map[string]bool{".": true, "lib": true}; !maps.Equal(reach["."], want) {
		t.Errorf("reach %v, want . reaching %v", reach, want)
	}
	if want := map[string]bool{"calc.toy": true, "lib/lib.toy": true}; !maps.Equal(built, want) {
		t.Errorf("built %v, want %v", built, want)
	}
	if _, built := ListReachBuiltBy(git.Adapter{}, unbuiltReachLister{reachLister{}}, c, root, "calc_test.toy", edit, []string{"."}); built != nil {
		t.Errorf("built %v without BuiltFiles, want none", built)
	}
	if _, built := ListReachBuiltBy(git.Adapter{}, unparsedBuiltReachLister{}, c, root, "calc_test.toy", edit, []string{"."}); built != nil {
		t.Errorf("built %v of an unparsed listing, want none", built)
	}
}
