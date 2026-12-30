package corpus

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// A binding fact is changed or kept (#2228).
func TestBindingValues(t *testing.T) {
	for _, want := range []Binding{"changed", "kept"} {
		var got Binding
		if err := yaml.Unmarshal([]byte(want), &got); err != nil || got != want {
			t.Errorf("got %q (%v), want %q", got, err, want)
		}
	}
}

// Any other value is an error, so a typo never passes as a check that checks
// nothing (#2228).
func TestBindingTypo(t *testing.T) {
	var got Binding

	err := yaml.Unmarshal([]byte("keptt"), &got)

	if want := `line 1: binding: "keptt", want changed or kept`; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %q (%v), want an error with %s", got, err, want)
	}
}

// The field binding of a step in the catalogue reaches the step; a step
// without it has no fact to check (#2228).
func TestCatalogueBinding(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{"catalogue.yaml": "a:\n  steps:\n    - {kind: edit, binding: kept}\n    - {kind: edit}\n"})

	catalogue, _, err := Catalogue(dir)

	if err != nil || len(catalogue["a"].Steps) != 2 {
		t.Fatalf("got %+v (%v), want two steps", catalogue, err)
	}
	if steps := catalogue["a"].Steps; steps[0].Binding != "kept" || steps[1].Binding != "" {
		t.Errorf("got %q and %q, want kept and none", steps[0].Binding, steps[1].Binding)
	}
}
