package main

import (
	"encoding/json"
	"io"
	"os"
	"slices"
	"testing"
)

// A test that opens a file its package embeds, and one that sorts after it,
// names both once, in order (#1528).
func TestRunTellsEmbedsAndReadsOnce(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.24\n",
		"in/b.txt":      "b\n",
		"in/z.txt":      "z\n",
		"in/in_test.go": "package in\n\nimport (\n\t_ \"embed\"\n\t\"os\"\n\t\"testing\"\n)\n\n//go:embed b.txt\nvar b string\n\nfunc TestIn(t *testing.T) {\n\tfor _, f := range []string{\"b.txt\", \"z.txt\"} {\n\t\tif _, err := os.ReadFile(f); err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t}\n}\n",
	})
	t.Chdir(dir)
	stdin(t, "null")
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	out := make(chan []byte)
	go func() { b, _ := io.ReadAll(r); out <- b }()

	err = run("1m")

	os.Stdout = stdout
	_ = w.Close()
	var got struct {
		Units []struct{ Read struct{ Files []string } }
	}
	if b := <-out; err != nil || json.Unmarshal(b, &got) != nil || len(got.Units) != 1 {
		t.Fatalf("run: %v, output %q; want one unit", err, b)
	}
	if files, want := got.Units[0].Read.Files, []string{"in/b.txt", "in/z.txt"}; !slices.Equal(files, want) {
		t.Errorf("the test read %v, want %v", files, want)
	}
}
