package main

import (
	"os"
	"strings"
	"testing"
)

// run lists a package's tests with its test binary, in the package's folder:
// this one starts only there. What stops the build or the list is run's error.
func TestRunListsTheTestsOfAPackage(t *testing.T) {
	for name, c := range map[string]struct{ src, want string }{
		"in its folder":      {"func init() {\n\tif _, err := os.Stat(\"only-here\"); err != nil {\n\t\tpanic(err)\n\t}\n}\n", ""},
		"list fails":         {"func TestMain(m *testing.M) { os.Exit(1) }\n", "example.com/m/a -test.list"},
		"build fails":        {"var _ = os.Args + undefinedName\n", "undefinedName"},
		"build fails, as go": {"var _ = os.Args + undefinedName\n", "go test -c example.com/m/a"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{
				"go.mod":      "module example.com/m\n\ngo 1.24\n",
				"a/only-here": "",
				"a/a_test.go": "package a\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestA(t *testing.T) {}\n\n" + c.src,
			})
			t.Chdir(dir)
			stdin(t, "null")
			null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
			if err != nil {
				t.Fatal(err)
			}
			stdout := os.Stdout
			os.Stdout = null // run prints the map

			err = run("1m")

			os.Stdout = stdout
			_ = null.Close()
			if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Errorf("run: %v, want %q in the error (none if empty)", err, c.want)
			}
		})
	}
}
