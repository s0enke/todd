package golang

import (
	"fmt"
	"maps"
	"testing"
)

// PackagesOf names the package of each file that the project's tests can run
// (#2201). A package that compiles a file names it, also one that go list has
// only as its build for a test; else a package that embeds it does. A file
// that no listed package has is absent.
func TestPackagesOf(t *testing.T) {
	stdout := []byte(`{"ImportPath": "std", "Dir": "/go/src/std", "Standard": true, "GoFiles": ["std.go"]}
{"ImportPath": "m", "Dir": "/m", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["m.go"], "CgoFiles": ["c.go"], "TestGoFiles": ["m_test.go"], "XTestGoFiles": ["x_test.go"], "InvalidGoFiles": ["broken.go"], "IgnoredGoFiles": ["ignored.go"]}
{"ImportPath": "m/emb", "Dir": "/m/emb", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["emb.go"], "IgnoredGoFiles": ["a.go", "b.go", "c.go"], "EmbedFiles": ["a.go", "prog/main.go"], "TestEmbedFiles": ["b.go"], "XTestEmbedFiles": ["c.go"]}
{"ImportPath": "m/emb/prog", "Dir": "/m/emb/prog", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["main.go"]}
{"ImportPath": "m/only", "Dir": "/m/only", "Module": {"Dir": "/m"}, "Match": ["./..."], "TestGoFiles": ["only_test.go"]}
{"ImportPath": "m/only [m/only.test]", "ForTest": "m/only", "Dir": "/m/only", "Module": {"Dir": "/m"}, "GoFiles": ["only_test.go"]}
{"ImportPath": "m_test [m.test]", "ForTest": "m", "Dir": "/m", "Module": {"Dir": "/m"}, "GoFiles": ["x_test.go"]}
{"ImportPath": "m/testdata/h [m.test]", "ForTest": "m", "Dir": "/m/testdata/h", "Module": {"Dir": "/m"}, "GoFiles": ["h.go"]}
{"ImportPath": "m.test", "Dir": "/m", "Module": {"Dir": "/m"}, "GoFiles": ["/cache/_testmain.go"]}
{"ImportPath": "v.org/v", "Dir": "/m/vendor/v.org/v", "Module": {"Path": "v.org/v"}, "GoFiles": ["v.go"]}
{"ImportPath": "m/two", "Dir": "/m/two", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["two.go"], "EmbedFiles": ["sub/shared.go"]}
{"ImportPath": "m/two/sub", "Dir": "/m/two/sub", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["sub.go"], "IgnoredGoFiles": ["shared.go"], "EmbedFiles": ["shared.go"]}
`)
	want := map[string]string{
		"m.go":                "m",
		"c.go":                "m",
		"m_test.go":           "m",
		"x_test.go":           "m",
		"broken.go":           "m",
		"emb/emb.go":          "m/emb",
		"emb/a.go":            "m/emb",
		"emb/b.go":            "m/emb",
		"emb/c.go":            "m/emb",
		"emb/prog/main.go":    "m/emb/prog",
		"only/only_test.go":   "m/only",
		"testdata/h/h.go":     "m/testdata/h",
		"vendor/v.org/v/v.go": "v.org/v",
		"two/sub/shared.go":   "m/two", // the first that embeds it
	}
	files := []string{"ignored.go", "std.go", "nested/n.go", "testdata/other.go"}
	for f := range want {
		files = append(files, f)
	}

	got, err := Go{}.PackagesOf(stdout, files)

	if err != nil || !maps.Equal(got, want) {
		t.Errorf("PackagesOf = %v, %v; want %v", got, err, want)
	}
}

// Only the asked files are in the answer, and a project whose files are all
// excluded has none.
func TestPackagesOfOnlyTheAskedFiles(t *testing.T) {
	stdout := []byte(`{"ImportPath": "m", "Dir": "/m", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["a.go", "b.go"]}
`)

	if got, err := (Go{}).PackagesOf(stdout, []string{"a.go"}); err != nil || !maps.Equal(got, map[string]string{"a.go": "m"}) {
		t.Errorf("PackagesOf(a.go) = %v, %v; want only a.go of m", got, err)
	}
	if got, err := (Go{}).PackagesOf(nil, []string{"a.go"}); err != nil || len(got) != 0 {
		t.Errorf("PackagesOf of an empty listing = %v, %v; want none", got, err)
	}
}

// The project's tests can run the code of a package that ./... does not
// match, here one of a nested module, but not its tests: its test files and
// what they embed are absent.
func TestPackagesOfAnUnmatchedPackage(t *testing.T) {
	stdout := []byte(`{"ImportPath": "a", "Dir": "/m/nested", "Module": {"Dir": "/m/nested"}, "GoFiles": ["n.go"], "CgoFiles": ["c.go"], "InvalidGoFiles": ["broken.go"], "TestGoFiles": ["n_test.go"], "XTestGoFiles": ["x_test.go"], "EmbedFiles": ["emb.go"], "TestEmbedFiles": ["t.go"], "XTestEmbedFiles": ["x.go"]}
{"ImportPath": "m", "Dir": "/m", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["m.go"]}
`)
	want := map[string]string{"m.go": "m", "nested/n.go": "a", "nested/c.go": "a", "nested/broken.go": "a", "nested/emb.go": "a"}

	got, err := Go{}.PackagesOf(stdout, []string{"m.go", "nested/n.go", "nested/c.go", "nested/broken.go", "nested/n_test.go", "nested/x_test.go", "nested/emb.go", "nested/t.go", "nested/x.go"})

	if err != nil || !maps.Equal(got, want) {
		t.Errorf("PackagesOf = %v, %v; want %v", got, err, want)
	}
}

// A matched package without a module, as one in a folder with a space in its
// name, does not hide the files of the others. The test has many of them, as
// the order of a map is random.
func TestPackagesOfBesidePackagesWithoutAModule(t *testing.T) {
	stdout := []byte(`{"ImportPath": "m", "Dir": "/m", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["m.go"]}
`)
	for i := range 100 {
		stdout = fmt.Appendf(stdout, `{"ImportPath": "m/a b%d", "Match": ["./..."], "Error": {}}
`, i)
	}

	got, err := Go{}.PackagesOf(stdout, []string{"m.go"})

	if err != nil || !maps.Equal(got, map[string]string{"m.go": "m"}) {
		t.Errorf("PackagesOf = %v, %v; want m.go of m", got, err)
	}
}

// A stream that is no JSON is an error, as for ParseDeps.
func TestPackagesOfUnparsable(t *testing.T) {
	if got, err := (Go{}).PackagesOf([]byte("{"), []string{"a.go"}); err == nil {
		t.Errorf("PackagesOf = %v, want an error", got)
	}
}
