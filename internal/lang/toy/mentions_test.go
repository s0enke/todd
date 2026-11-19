package toy

import (
	"maps"
	"slices"
	"testing"
)

// Mentions finds the tests and helper lines of toy test files that name a
// variable as a word, also through the variables set from it, in any order
// (#784). A line outside functions that names one runs before every test.
func TestMentions(t *testing.T) {
	const calc = ". ./calc.toy\nwider=$((wide + 1))\nslack=0\nwide=$((slack + 1))\nnear() {\n\t[ $(($1 - $2)) -le \"$slack\" ]\n}\nloose() {\n\t[ \"$slack\" -ge 0 ]\n}\ntest_near() {\n\tnear 1 1\n}\ntest_wide() {\n\t[ \"$wide\" = 1 ]\n}\ntest_wider() {\n\t[ \"$wider\" = 2 ]\n}\ntest_local() {\n\tlocal slack=1\n}\ntest_slacker() {\n\t[ -z \"$slacker\" ]\n}\n"
	const other = "test_other() {\n\t[ \"$slack\" = 0 ]\n}\n"
	for _, c := range []struct {
		name, extra string
		names       []string
		tests       []string
		helpers     map[string][]int
		whole       bool
	}{
		{"a variable", "", []string{"slack"}, []string{"test_local", "test_other", "test_wide", "test_wider"}, map[string][]int{"calc_test.toy": {5, 6, 7, 8, 9, 10}}, false},
		{"nothing names it", "", []string{"gone"}, nil, map[string][]int{}, false},
		{"a command names it", "echo \"$slack\"\n", []string{"slack"}, nil, nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := map[string][]byte{"calc_test.toy": []byte(calc), "other_test.toy": []byte(other + c.extra)}

			tests, helpers, whole, err := Toy{}.Mentions(files, c.names)

			lines := map[string][]int{}
			for f, ls := range helpers {
				lines[f] = slices.Sorted(maps.Keys(ls))
			}
			if err != nil || whole != c.whole || !slices.Equal(tests, c.tests) || !c.whole && !maps.EqualFunc(lines, c.helpers, slices.Equal) {
				t.Errorf("Mentions = %v, %v, whole %v, %v; want %v, %v, whole %v", tests, lines, whole, err, c.tests, c.helpers, c.whole)
			}
		})
	}
}

// A file toy cannot parse is an error.
func TestMentionsUnparsed(t *testing.T) {
	if _, _, _, err := (Toy{}).Mentions(map[string][]byte{"calc_test.toy": []byte("eq() {\n")}, []string{"slack"}); err == nil {
		t.Error("want an error")
	}
}
