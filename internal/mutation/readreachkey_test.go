package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A unit whose record of what it read may be out of date keeps the whole
// tree's key (#1391), as only a changed data file re-runs its readers
// (#1528): one that read or asked for code, listed or asked for a dir, or
// named a file that is gone, which may have been a dir. So does one that may
// have read every file, or can't tell what it read. The root and a manifest
// that is missing do not count, nor does another package's unit.
func TestPassOneMappedByKeepsAFileATestReadInTheKey(t *testing.T) {
	const calc, other = "example/calc", "example/other"
	for _, tc := range []struct {
		name string
		pkg  string
		read *lang.Reads
		hits int
	}{
		{"it read the file", calc, &lang.Reads{Files: []string{"other/other.toy"}}, 0},
		{"it asked for the file", calc, &lang.Reads{Stats: []string{"other/other.toy"}}, 0},
		{"it listed the file's dir", calc, &lang.Reads{Dirs: []string{"other"}}, 0},
		{"it listed the root", calc, &lang.Reads{Dirs: []string{"."}}, 0},
		{"it went to the root", calc, &lang.Reads{Stats: []string{"."}}, 1}, // always there
		{"it may have read every file", calc, &lang.Reads{All: true}, 0},
		{"it read code of the reach as text", calc, &lang.Reads{Files: []string{"calc/calc.toy"}}, 0},
		{"it listed a dir without the file", calc, &lang.Reads{Dirs: []string{"calc"}}, 0},
		{"it asked for a dir", calc, &lang.Reads{Stats: []string{"calc"}}, 0},
		{"it asked for a name that is gone", calc, &lang.Reads{Stats: []string{"lost"}}, 0},
		{"it asked for a missing manifest", calc, &lang.Reads{Stats: []string{"calc/toy.mod"}}, 1},
		{"it can't tell", calc, nil, 0},
		{"another package's unit read the file", other, &lang.Reads{Files: []string{"other/other.toy"}}, 1},
		{"another package's unit may have read every file", other, &lang.Reads{All: true}, 1},
		{"another package's unit can't tell", other, nil, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cov := lang.CoverageMap{Units: []lang.Unit{{Package: calc, Test: "test_add", Read: &lang.Reads{}}, {Package: tc.pkg, Test: "test_more", Read: tc.read}}}
			if hits := childReachKeyHits(t, cov); len(hits) != tc.hits {
				t.Errorf("store hits %v, want %d", hits, tc.hits)
			}
		})
	}
	// No unit of the package in the map: what its tests read is unknown.
	if hits := childReachKeyHits(t, lang.CoverageMap{Units: []lang.Unit{{Package: other, Test: "test_one", Read: &lang.Reads{}}}}); len(hits) != 0 {
		t.Errorf("store hits %v without a unit of the package, want none", hits)
	}
}
