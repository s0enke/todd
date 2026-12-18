package cycle

import (
	"errors"
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// OwnTouched: the tests the edit of a test file from old to new touches and
// keeps, sorted, when each test it touches is this cycle's, its version
// before the edit not the last green's (last: the file there, nil if
// none), and the edit leaves the rest of the file alone (#1403). False if
// the edit adds a test, touches a test of the last green, keeps none it
// touches, or a version does not parse.
func OwnTouched(l lang.Language, last, old, new []byte) ([]string, bool) {
	was, err1 := l.Tests(old)
	is, err2 := l.Tests(new)
	then := map[string]string{}
	var err3 error
	if last != nil {
		then, err3 = l.Tests(last)
	}
	restWas, err4 := l.NonTests(old)
	restIs, err5 := l.NonTests(new)
	if errors.Join(err1, err2, err3, err4, err5) != nil || restWas != restIs {
		return nil, false
	}
	var kept []string
	for _, name := range slices.Sorted(maps.Keys(was)) {
		if is[name] == was[name] {
			continue // untouched: a test's source is never empty
		}
		if lastBody, there := then[name]; there && lastBody == was[name] {
			return nil, false // the last green's test
		}
		if _, stays := is[name]; stays {
			kept = append(kept, name)
		}
	}
	for name := range is {
		if _, had := was[name]; !had {
			return nil, false // an added test has no red step before
		}
	}
	return kept, kept != nil
}
