package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The files a unit read come from the test log of its process, by cmd/go's
// rules for the log (#1528); a log that can't be trusted reads everything.
func TestReadsOf(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"p/testdata", "data/sub"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"p/testdata/in.txt", "data/a.yaml"} {
		if err := os.WriteFile(filepath.Join(root, file), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for link, target := range map[string]string{"link.yaml": "../data/a.yaml", "linked": "../data", "dangling": "../data/later"} {
		if err := os.Symlink(target, filepath.Join(root, "p", link)); err != nil {
			t.Fatal(err)
		}
	}
	const header = "# test log\n"
	for _, c := range []struct {
		name, log string
		want      reads
	}{
		{"a chdir asks for the dir", header + "chdir " + root + "/data\n", reads{Stats: []string{"data"}}},
		{"a file that is not there, through a linked dir", header + "open linked/new/none.yaml\n", reads{Files: []string{"data/new/none.yaml", "p/linked/new/none.yaml"}}},
		{"a link to nothing on the way", header + "open dangling/in.txt\n", reads{All: true}},
		{"content", header + "open testdata/in.txt\n", reads{Files: []string{"p/testdata/in.txt"}}},
		{"an absolute name", header + "open " + root + "/data/a.yaml\n", reads{Files: []string{"data/a.yaml"}}},
		{"a file that is not there", header + "open testdata/none.txt\n", reads{Files: []string{"p/testdata/none.txt"}}},
		{"a listing", header + "open ../data\n", reads{Dirs: []string{"data"}}},
		{"the root's listing", header + "open ..\n", reads{Dirs: []string{"."}}},
		{"a stat", header + "stat ../data/a.yaml\n", reads{Stats: []string{"data/a.yaml"}}},
		{"chdir moves the base", header + "open testdata/in.txt\nchdir " + root + "/data\nopen a.yaml\n", reads{Files: []string{"data/a.yaml", "p/testdata/in.txt"}, Stats: []string{"data"}}},
		{"a link and its target", header + "open link.yaml\n", reads{Files: []string{"data/a.yaml", "p/link.yaml"}}},
		{"each once", header + "open testdata/in.txt\nopen testdata/in.txt\n", reads{Files: []string{"p/testdata/in.txt"}}},
		{"outside the module", header + "open /etc/hosts\nstat ../..\n", reads{}},
		{"an environment variable", header + "getenv HOME\n", reads{}},
		{"nothing read", header, reads{}},
		{"an empty log", "", reads{All: true}},
		{"no header", "open testdata/in.txt\n", reads{All: true}},
		{"an unknown op", header + "open testdata/in.txt\nmmap testdata/in.txt\n", reads{All: true}},
		{"a line without a name", header + "open\n", reads{All: true}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := readsOf([]byte(c.log), filepath.Join(root, "p"), root); !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}
