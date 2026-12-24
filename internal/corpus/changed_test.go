package corpus

import (
	"strings"
	"testing"
)

// A step may state how many tests of its file it changes (#1582): a number,
// or all. Any other value is an error, so a typo never passes as a check
// that checks nothing; without the field there is none.
func TestCatalogueChanged(t *testing.T) {
	step := "a:\n  intent: one\n  steps:\n    - {kind: edit, expect: allow, cause: refactor, after: green%s}\n"
	for _, c := range []struct {
		name, field, want, err string
	}{
		{"a number", ", changed: 1", "1", ""},
		{"no test", ", changed: 0", "0", ""},
		{"all", ", changed: all", "all", ""},
		{"none", "", "", ""},
		{"a typo", ", changed: al", "", `"al"`},
		{"a negative number", ", changed: -1", "", `"-1"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			put(t, dir, map[string]string{"catalogue.yaml": strings.Replace(step, "%s", c.field, 1)})

			catalogue, _, err := Catalogue(dir)

			if c.err != "" {
				if err == nil || !strings.Contains(err.Error(), c.err) {
					t.Errorf("err %v, want one naming %s", err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("err %v, want changed %q", err, c.want)
			}
			if got := string(catalogue["a"].Steps[0].Changed); got != c.want {
				t.Errorf("changed %q, want %q", got, c.want)
			}
		})
	}
}
