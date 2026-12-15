package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// A test that names a declaration stands for it (#854): the answer holds
// the lines in test files that use it, in a test's body, a data set's
// closure, a test helper, or an external test package. A receiver is
// still no use.
func TestStandingInTests(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":       "module example.com/s\n\ngo 1.24\n",
		"calc/calc.go": "package calc\n\nconst Limit = 10\n\ntype Box struct{}\n", // 3, 5
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\n" +
			"func TestLimit(t *testing.T) {\n" + // 5
			"\tif Limit != 10 {\n" + // 6
			"\t\tt.Fatal(\"limit\")\n\t}\n" +
			"\tt.Run(\"set\", func(t *testing.T) { check(t, Limit) })\n" + // 9
			"}\n\n" +
			"func check(t *testing.T, n int) {\n" + // 12
			"\tif n != Limit {\n" + // 13
			"\t\tt.Fatal(n)\n\t}\n}\n\n" +
			"func (Box) box() {}\n", // 18: a receiver
		"calc/x_test.go": "package calc_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/s/calc\"\n)\n\n" +
			"func TestX(t *testing.T) { _ = calc.Limit }\n", // 9
	} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)

	got := standing([]line{{"calc/calc.go", 3}, {"calc/calc.go", 5}})

	in := func(file string, n int) line { return line{File: "calc/" + file, Line: n} }
	want := []answer{
		{"calc/calc.go", 3, []line{in("calc_test.go", 6), in("calc_test.go", 9), in("calc_test.go", 13), in("x_test.go", 9)}},
		{"calc/calc.go", 5, []line{}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}
