package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Every file go list embeds for a directive stands with its var (Q105):
// one all: names, a quoted one (double or back quotes, a space in its
// name), and one under a dir a glob names, * too.
func TestStandingEmbeddedPatterns(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":                "module example.com/s\n\ngo 1.24\n",
		"web/assets/.hidden":    "h\n",
		"web/my file.txt":       "q\n",
		"web/b.txt":             "b\n",
		"web/tpl/sub/page.html": "p\n",
		"web/web.go": "package web\n\nimport \"embed\"\n\n" +
			"//go:embed all:assets\n" +
			"var assets embed.FS\n\n" +
			"//go:embed \"my file.txt\" `b.txt` tpl/*\n" +
			"var quoted embed.FS\n\n" +
			"func A() embed.FS { return assets }\n" + // 11
			"func Q() embed.FS { return quoted }\n", // 12
		"all/data/x.txt": "x\n",
		"all/all.go": "package all\n\nimport \"embed\"\n\n" +
			"//go:embed *\n" +
			"var everything embed.FS\n\n" +
			"func E() embed.FS { return everything }\n", // 8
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

	got := standing([]line{{"web/assets/.hidden", 1}, {"web/my file.txt", 1}, {"web/b.txt", 1}, {"web/tpl/sub/page.html", 1}, {"all/data/x.txt", 1}})

	want := []answer{
		{"web/assets/.hidden", 1, []line{web(11)}},    // all:
		{"web/my file.txt", 1, []line{web(12)}},       // "quoted"
		{"web/b.txt", 1, []line{web(12)}},             // `quoted`
		{"web/tpl/sub/page.html", 1, []line{web(12)}}, // under a dir tpl/* names
		{"all/data/x.txt", 1, []line{{"all/all.go", 8}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
