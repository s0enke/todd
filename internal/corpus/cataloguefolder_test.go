package corpus

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Catalogue puts the scenarios' files together: every scenario under its id,
// the ids sorted (#1527). A file Read rejects is its error.
func TestCatalogueOfTheFolder(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{
		"catalogue/red/b.yaml":   "red/b:\n  intent: two\n",
		"catalogue/amber/c.yaml": "amber/c:\n  intent: three\n",
	})

	catalogue, ids, err := Catalogue(dir)

	want := map[string]Scenario{"red/b": {Intent: "two"}, "amber/c": {Intent: "three"}}
	if err != nil || !reflect.DeepEqual(catalogue, want) || !slices.Equal(ids, []string{"amber/c", "red/b"}) {
		t.Errorf("got %+v, %v, %v; want %+v", catalogue, ids, err, want)
	}

	put(t, dir, map[string]string{"catalogue/amber/c.yaml": "amber/c:\n  intnet: three\n"})
	if _, _, err := Catalogue(dir); err == nil || !strings.Contains(err.Error(), "intnet") {
		t.Errorf("%v, want the error of amber/c", err)
	}
}
