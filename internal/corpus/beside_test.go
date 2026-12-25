package corpus

import (
	"strings"
	"testing"
)

// A step may state what its test-file edit changes beside the tests
// (#1957): nothing or other. Any other value is an error, so a typo never
// passes as a check that checks nothing; without the field there is none.
func TestCatalogueBeside(t *testing.T) {
	step := "a:\n  intent: one\n  steps:\n    - {kind: edit, expect: allow, cause: red, after: green%s}\n"
	for _, c := range []struct {
		name, field, want, err string
	}{
		{"nothing", ", beside: nothing", "nothing", ""},
		{"other", ", beside: other", "other", ""},
		{"none", "", "", ""},
		{"a typo", ", beside: nothin", "", `"nothin"`},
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
				t.Fatalf("err %v, want beside %q", err, c.want)
			}
			if got := string(catalogue["a"].Steps[0].Beside); got != c.want {
				t.Errorf("beside %q, want %q", got, c.want)
			}
		})
	}
}
