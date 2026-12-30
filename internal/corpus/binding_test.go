package corpus

import (
	"strings"
	"testing"
)

// A step may state whether it changes the bindings of the code of its file
// (#2228): changed or kept. Any other value is an error, so a typo never
// passes as a check that checks nothing; without the field there is none.
func TestCatalogueBinding(t *testing.T) {
	step := "a:\n  intent: one\n  steps:\n    - {kind: edit, expect: allow, cause: red, after: green%s}\n"
	for _, c := range []struct {
		name, field, want, err string
	}{
		{"changed", ", binding: changed", "changed", ""},
		{"kept", ", binding: kept", "kept", ""},
		{"none", "", "", ""},
		{"a typo", ", binding: keptt", "", `line 4: binding: "keptt", want changed or kept`},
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
				t.Fatalf("err %v, want binding %q", err, c.want)
			}
			if got := string(catalogue["a"].Steps[0].Binding); got != c.want {
				t.Errorf("binding %q, want %q", got, c.want)
			}
		})
	}
}
