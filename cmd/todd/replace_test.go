package main

import "testing"

// replace is one Claude edit: old must be there, once unless replaceAll.
func TestReplace(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, content, old string
		all                bool
		want               string
		fails              bool
	}{
		{"once", "a+b", "+", false, "a-b", false},
		{"twice", "a+b+c", "+", false, "", true},
		{"twice, all", "a+b+c", "+", true, "a-b-c", false},
		{"missing", "a*b", "+", false, "", true},
		{"empty old", "a+b", "", true, "", true},
	} {
		got, err := replace(c.content, "calc.go", c.old, "-", c.all)

		if got != c.want || (err != nil) != c.fails {
			t.Errorf("%s: got %q, error %v; want %q, failing %v", c.name, got, err, c.want, c.fails)
		}
	}
}
