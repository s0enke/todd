package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// A param or result type counts as used at the line where its function's
// body starts (#1345): a test that runs the body ran that line, also when
// only an external test package, which gets no coverage, names the type.
// A type nothing uses is still ignored.
func TestStandingOfSignatureTypes(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":       "module example.com/s\n\ngo 1.24\n",
		"port/port.go": "package port\n\ntype Facts struct{}\n\ntype Action int\n\ntype Unused int\n", // 3, 5, 7
		"decide/decide.go": "package decide\n\nimport \"example.com/s/port\"\n\n" +
			"func Decide(f port.Facts) port.Action {\n" + // 5
			"\treturn 0\n}\n",
		"decide/x_test.go": "package decide_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/s/decide\"\n\t\"example.com/s/port\"\n)\n\n" +
			"func TestDecide(t *testing.T) { decide.Decide(port.Facts{}) }\n", // 10
	} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)

	got := standing([]line{{"port/port.go", 3}, {"port/port.go", 5}, {"port/port.go", 7}})

	want := []answer{
		{"port/port.go", 3, []line{{"decide/decide.go", 5}, {"decide/x_test.go", 10}}},
		{"port/port.go", 5, []line{{"decide/decide.go", 5}}},
		{"port/port.go", 7, []line{}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}
