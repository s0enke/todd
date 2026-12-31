package cycle

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A file that the bindings of one tree do not list counts as rebound, also if
// the other tree lists no name for the test. An error is no answer, whatever
// bindings come with it (#2232).
func TestReboundBesideOfAnUnknownFile(t *testing.T) {
	const (
		file = "calc_test.toy"
		a    = "test_a() {\nassert 1\n}\n"
	)
	known, unknown := lang.Bindings{file: {}}, lang.Bindings{}
	failed := errors.New("no package list")
	for name, tc := range map[string]struct {
		was, is lang.Bindings
		err     error
		want    bool
	}{
		"known in both trees":      {known, known, nil, false},
		"not known before":         {unknown, known, nil, true},
		"not known after":          {known, unknown, nil, true},
		"an error beside bindings": {unknown, known, failed, false},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := ReboundBeside(importing{}, file, nil, []byte(". ./bad.toy\n"+a), []byte(". ./good.toy\n"+a), func() (lang.Bindings, lang.Bindings, error) {
				return tc.was, tc.is, tc.err
			})

			if got != tc.want || !errors.Is(err, tc.err) {
				t.Errorf("got %v and the error %v, want %v and %v", got, err, tc.want, tc.err)
			}
		})
	}
}
