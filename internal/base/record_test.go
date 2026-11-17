package base

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
)

// A saved record loads again. A missing or broken one is none, a first run.
func TestLoad(t *testing.T) {
	saved := Record{Files: map[string]string{"calc.toy": "c1"}, Contents: map[string]string{"c1": "add() {\n}\n"}}
	for _, tc := range []struct {
		name  string
		write func(root string) error
		want  Record
		ok    bool
	}{
		{"saved", func(root string) error { return Save(root, saved) }, saved, true},
		{"missing", func(string) error { return nil }, Record{}, false},
		{"broken", func(root string) error { return covcache.Write(root, "last-green.json", "not a record") }, Record{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := t.TempDir()
			if err := tc.write(root); err != nil {
				t.Fatal(err)
			}

			got, ok := Load(root)

			if ok != tc.ok || !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, %v; want %v, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}
