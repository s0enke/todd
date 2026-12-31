package cycle

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// An edit that puts an import back to the last green can change what a test
// does that it leaves alone (#2232). That test is not back if its code is
// not that of the last green. The bindings say which tests changed; a file
// that they do not know counts as changed, and an adapter without bindings
// says nothing. They are asked only if the answer needs them.
func TestReboundBeside(t *testing.T) {
	const (
		good  = ". ./good.toy\n"
		bad   = ". ./bad.toy\n"
		a     = "test_a() {\nassert 1\n}\n"
		aMore = "test_a() {\nassert 1\nassert 2\n}\n"
		b     = "test_b() {\nassert 3\n}\n"
		file  = "calc_test.toy"
	)
	of := func(path string) lang.Bindings {
		return lang.Bindings{file: {"test_a": {{Name: "x.F", Path: path}}}}
	}
	failed := errors.New("no package list")
	for _, tc := range []struct {
		name     string
		last     []byte
		old, new string
		was, is  lang.Bindings
		err      error
		want     bool
		asked    bool
	}{
		{"a changed test uses another package", []byte(good + a), bad + aMore, good + aMore, of("bad"), of("good"), nil, true, true},
		{"a new test uses another package", nil, bad + a, good + a, of("bad"), of("good"), nil, true, true},
		{"a changed test uses the same package", []byte(good + a), bad + aMore, good + aMore, of("good"), of("good"), nil, false, true},
		{"another test uses another package", []byte(good + a + b), bad + a + "test_b() {\n}\n", good + a + "test_b() {\n}\n", of("bad"), of("good"), nil, false, true},
		{"the file is not known before", []byte(good + a), bad + aMore, good + aMore, lang.Bindings{}, of("good"), nil, true, true},
		{"the file is not known after", []byte(good + a), bad + aMore, good + aMore, of("good"), lang.Bindings{}, nil, true, true},
		{"the adapter has no bindings", []byte(good + a), bad + aMore, good + aMore, nil, nil, nil, false, true},
		{"no answer", []byte(good + a), bad + aMore, good + aMore, nil, nil, failed, false, true},
		{"the test is that of the last green", []byte(good + a), bad + a, good + a, of("bad"), of("good"), nil, false, false},
		{"the edit touches the test", []byte(good + a), bad + aMore, good + a, of("bad"), of("good"), nil, false, false},
		{"the edit adds the test", []byte(good + b), bad + b, good + b + a, nil, of("good"), nil, false, false},
		{"the imports stay", []byte(good + a), bad + aMore + b, bad + aMore, of("bad"), of("good"), nil, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			asked := false
			got, err := ReboundBeside(importing{}, file, tc.last, []byte(tc.old), []byte(tc.new), func() (lang.Bindings, lang.Bindings, error) {
				asked = true
				return tc.was, tc.is, tc.err
			})
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Errorf("got %v and the error %v, want %v and %v", got, err, tc.want, tc.err)
			}
			if asked != tc.asked {
				t.Errorf("asked for the bindings: %v, want %v", asked, tc.asked)
			}
		})
	}
}
