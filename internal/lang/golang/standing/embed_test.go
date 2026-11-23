package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// An embedded file and its directive stand with the var they are embedded
// into (Q105): each line of the file, by a file or a dir pattern, and the
// //go:embed line stand for the var's uses. A file two vars embed stands
// for both. A doc comment that is no directive: left out.
func TestStandingEmbedded(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":               "module example.com/s\n\ngo 1.24\n",
		"web/hello.txt":        "hello\n",
		"web/static/page.html": "<p>\n</p>\n",
		"web/web.go": "package web\n\nimport \"embed\"\n\n" +
			"// greeting greets.\n" + // 5
			"//go:embed hello.txt\n" + // 6
			"var greeting string\n\n" +
			"//go:embed hello.txt static\n" + // 9
			"var files embed.FS\n\n" +
			"func Greeting() string { return greeting }\n" + // 12
			"func Page() ([]byte, error) { return files.ReadFile(\"static/page.html\") }\n", // 13
	} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	web := func(n int) line { return line{File: "web/web.go", Line: n} }

	got := standing([]line{{"web/hello.txt", 1}, {"web/static/page.html", 2}, web(5), web(6), web(9)})

	want := []answer{
		{"web/hello.txt", 1, []line{web(12), web(13)}}, // both vars
		{"web/static/page.html", 2, []line{web(13)}},   // by its dir
		{"web/web.go", 6, []line{web(12)}},             // a directive
		{"web/web.go", 9, []line{web(13)}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
