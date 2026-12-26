package refactor

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
)

// A production edit is no change of a test file: without a map of the
// check's environment it leaves nothing to judge at the last green (#1833).
func TestUnchangedSinceProductionEditWithAMapOfAnotherEnvironment(t *testing.T) {
	root := helperElsewhere(t)
	fixture.WriteFile(t, filepath.Join(root, "helper_test.toy"), helperFile)

	got := unchangedSince(git.Adapter{}, fingerprinted{}, headConfig(), root, "calc.toy", sinceCalc[len("add() {\n\techo $(($1 + $2))\n}\n"):])

	if got.Verdict != "allow" {
		t.Errorf("got %+v, want allow", got)
	}
}

// Before the first last green nothing is mapped first (#1868). With a map of
// another environment only, a test file of the base that changed by more
// than its tests and new functions cannot be judged: which tests its helpers
// reach is unknown (#1833). A test file new since then has nothing that was
// green.
func TestUnchangedSinceWithAMapOfAnotherEnvironment(t *testing.T) {
	const denied = "todd has no map of the last green to judge helper_test.toy against, changed since then (#1833): put helper_test.toy back to the last green's content (git checkout HEAD -- <file>, if that content is committed; delete a file that is new since then), then make a green edit that changes production code, more than its comments (it maps the tree again), then make the change again (#1689)"
	for name, tc := range map[string]struct{ file, disk, want string }{
		"a changed helper":       {"helper_test.toy", "check() {\n\t:\n}\n", denied},
		"a file toy cannot read": {"helper_test.toy", helperFile + "more() {\n", denied},
		"a new file":             {"new_test.toy", "LIMIT=1\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			root := helperElsewhere(t)
			if err := covcache.Write(root, "last-green.json", "none"); err != nil { // no record parses from it: the base is HEAD
				t.Fatal(err)
			}
			fixture.WriteFile(t, filepath.Join(root, "helper_test.toy"), helperFile)
			fixture.WriteFile(t, filepath.Join(root, tc.file), tc.disk)

			got := unchangedSince(git.Adapter{}, fingerprinted{}, headConfig(), root, "calc.toy", sinceCalc)

			if got.Reason != tc.want {
				t.Errorf("got %+v, want the reason %q", got, tc.want)
			}
		})
	}
}
