package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// A ".." after a link leads to the parent of the link's target, as the kernel
// walks it (#1528). The link may lead elsewhere later, and the cleaned name
// does not name it: the unit may have read every file. The same holds after a
// name that is not there: no one can tell where it leads.
func TestReadsOfAParentAfterALink(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"p", "data/sub/in"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("../data/sub", filepath.Join(root, "p", "deep")); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, log string
		want      reads
	}{
		{"a relative name", "open deep/../none.txt\n", reads{All: true}},
		{"an absolute name", "open " + root + "/p/deep/../none.txt\n", reads{All: true}},
		{"after a chdir", "chdir " + root + "/p/deep\nopen ../none.txt\n", reads{All: true}},
		{"back over a folder below the link", "open deep/in/../../none.txt\n", reads{All: true}},
		{"back to the link", "open deep/in/../none.txt\n", reads{Files: []string{"data/sub/none.txt", "p/deep/none.txt"}}},
		{"no link on the way", "open ../data/none.txt\n", reads{Files: []string{"data/none.txt"}}},
		{"after a name that is not there", "open none/../in.txt\n", reads{All: true}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := readsOf([]byte("# test log\n"+c.log), filepath.Join(root, "p"), root); !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}
