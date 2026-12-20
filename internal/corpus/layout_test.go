package corpus

import (
	"strings"
	"testing"
)

// A step may state its layout fact (#1648): moved or kept. Any other value
// is an error, so a typo never passes as a check that checks nothing;
// without the field there is none.
func TestCatalogueLayout(t *testing.T) {
	step := "  steps:\n    - {kind: edit, expect: allow, cause: code-unchanged, after: green%s}\n"
	for _, c := range []struct {
		name, field, want, err string
	}{
		{"moved", ", layout: moved", "moved", ""},
		{"kept", ", layout: kept", "kept", ""},
		{"none", "", "", ""},
		{"a typo", ", layout: move", "", `"move"`},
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
				t.Fatalf("err %v, want layout %q", err, c.want)
			}
			if got := string(catalogue["a"].Steps[0].Layout); got != c.want {
				t.Errorf("layout %q, want %q", got, c.want)
			}
		})
	}
}
