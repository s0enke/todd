package corpus

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// An order fact is changed or kept. Any other value is an error, so a typo
// never passes as a check that checks nothing (#2230).
func TestOrderValues(t *testing.T) {
	for _, want := range []Order{"changed", "kept"} {
		var got Order
		if err := yaml.Unmarshal([]byte(want), &got); err != nil || got != want {
			t.Errorf("got %q (%v), want %q", got, err, want)
		}
	}
	var got Order
	err := yaml.Unmarshal([]byte("keptt"), &got)
	if want := `line 1: order: "keptt", want changed or kept`; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %q (%v), want an error with %s", got, err, want)
	}
}

// The field order of a step in the catalogue reaches the step; a step without
// it has no fact to check (#2230).
func TestCatalogueOrder(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{"catalogue.yaml": "a:\n  steps:\n    - {kind: edit, order: kept}\n    - {kind: edit}\n"})

	catalogue, _, err := Catalogue(dir)

	if err != nil || len(catalogue["a"].Steps) != 2 {
		t.Fatalf("got %+v (%v), want two steps", catalogue, err)
	}
	if steps := catalogue["a"].Steps; steps[0].Order != "kept" || steps[1].Order != "" {
		t.Errorf("got %q and %q, want kept and none", steps[0].Order, steps[1].Order)
	}
}
