package mutation

import "testing"

// A file that is neither production nor test code is no input of a
// package's answer if none of its tests read it and no build can take it in
// (#1391): one outside the reach's dirs and below none of them, not in the
// project's root, no manifest and not vendored.
func TestLeavesTellsTheFilesThatAreNoInputOfAReach(t *testing.T) {
	built := map[string]bool{"calc/calc.toy": true, "other/other.toy": true, "vendor/lib/lib.toy": true}
	calc := map[string]bool{"calc": true}
	for _, tc := range []struct {
		name  string
		built map[string]bool
		dirs  map[string]bool
		path  string
		want  bool
	}{
		{"code outside the reach", built, calc, "other/other.toy", true},
		{"code in the reach", built, calc, "calc/calc.toy", false},
		{"code below the reach, a package of its own", map[string]bool{"calc/sub/sub.toy": true}, calc, "calc/sub/sub.toy", true},
		{"code no build compiles", built, calc, "other/testdata/a.toy", false},
		{"vendored code", built, calc, "vendor/lib/lib.toy", false},
		{"a non-code file outside the reach", built, calc, "other/README", true},
		{"a non-code file in a dir of the reach", built, calc, "calc/README", false},
		{"a non-code file below a dir of the reach, as it can embed it", built, calc, "calc/data/deep/table", false},
		{"a non-code file beside the reach, its dir's name longer", built, calc, "calculus/README", true},
		{"a non-code file with the root in the reach", built, map[string]bool{".": true}, "other/README", false},
		{"a non-code file in the root", built, calc, "toy.sum", false},
		{"a manifest in a dir", built, calc, "other/toy.mod", false},
		{"a vendored non-code file", built, calc, "vendor/lib/README", false},
		{"a non-code file, no built files known", nil, calc, "other/README", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := leaves(vendoredMapped{}, tc.built, tc.dirs, tc.path); got != tc.want {
				t.Errorf("leaves is %v for %s, want %v", got, tc.path, tc.want)
			}
		})
	}
}

// A non-code file that leaves the key keeps the stored answer when it
// changes (#1391); one in a dir of the reach does not.
func TestPassOneMappedByKeysUnreadNonCodeFilesOutOfTheReach(t *testing.T) {
	if hits := editReachKeyHits(t, "other/README"); len(hits) != 1 {
		t.Errorf("store hits %v, want one: no test read the file", hits)
	}
	if hits := editReachKeyHits(t, "calc/README"); len(hits) != 0 {
		t.Errorf("store hits %v, want none: the file is in a dir of the reach", hits)
	}
}
