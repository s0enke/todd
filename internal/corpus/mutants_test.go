package corpus

import (
	"strings"
	"testing"
)

// A step may state its mutation fact about the lines it changed (#922):
// survived or detected (GLOSSARY.md's word). Any other value is an error,
// so a typo never passes as a check that checks nothing; without the field
// there is none.
func TestCatalogueMutants(t *testing.T) {
	step := "  steps:\n    - {kind: edit, expect: deny, cause: untested-change, after: green%s}\n"
	for _, c := range []struct {
		name, field, want, err string
	}{
		{"survived", ", mutants: survived", "survived", ""},
		{"detected", ", mutants: detected", "detected", ""},
		{"none", "", "", ""},
		{"a typo", ", mutants: survive", "", `"survive"`},
		{"the tool's word", ", mutants: killed", "", `"killed"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			put(t, dir, map[string]string{"catalogue.yaml": "a:\n  intent: one\n" + strings.Replace(step, "%s", c.field, 1)})

			catalogue, _, err := Catalogue(dir)

			if c.err != "" {
				if err == nil || !strings.Contains(err.Error(), c.err) {
					t.Errorf("err %v, want one naming %s", err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("err %v, want mutants %q", err, c.want)
			}
			if got := string(catalogue["a"].Steps[0].Mutants); got != c.want {
				t.Errorf("mutants %q, want %q", got, c.want)
			}
		})
	}
}
