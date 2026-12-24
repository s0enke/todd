package corpus

import (
	"strings"
	"testing"
)

// A scenario says which record todd has at its start (#1699): real, the
// default, none or stale. Any other value is an error that names the
// scenario, so a typo never runs as the default.
func TestCatalogueRecord(t *testing.T) {
	for _, c := range []struct {
		name, line, want, err string
	}{
		{"no option", "", "", ""},
		{"real", "  record: real\n", "real", ""},
		{"none", "  record: none\n", "none", ""},
		{"stale", "  record: stale\n", "stale", ""},
		{"unknown", "  record: old\n", "", "a: record \"old\""},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			put(t, dir, map[string]string{"catalogue.yaml": "a:\n  intent: one\n" + c.line +
				"  steps:\n    - {kind: edit, expect: allow, cause: refactor, after: green}\n"})

			catalogue, _, err := Catalogue(dir)

			if c.err != "" {
				if err == nil || !strings.HasPrefix(err.Error(), c.err) {
					t.Errorf("err %v, want one naming %q", err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("err %v, want record %q", err, c.want)
			}
			if got := catalogue["a"].Record; got != c.want {
				t.Errorf("record %q, want %q", got, c.want)
			}
		})
	}
}

// Of two scenarios with an unknown record the reader names the first.
func TestCatalogueRecordFirstError(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{"catalogue.yaml": "a:\n  intent: one\n  record: old\n" +
		"b:\n  intent: two\n  record: old\n"})

	_, _, err := Catalogue(dir)

	if err == nil || !strings.HasPrefix(err.Error(), "a: record") {
		t.Errorf("err %v, want one naming a: record", err)
	}
}
