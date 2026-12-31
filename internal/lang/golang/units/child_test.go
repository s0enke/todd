package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// A block says whether a child process of the test ran it (#1740): the
// binary a test builds and runs, and no block of a test that calls the code
// itself.
func TestRunTellsChildBlocks(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":  "module example.com/calc\n\ngo 1.24\n",
		"calc.go": "package main\n\nfunc add(a, b int) int {\n\treturn a + b\n}\n",
		"main.go": "package main\n\nfunc main() {\n\tprintln(add(1, 2))\n}\n",
		"calc_test.go": `package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBinary(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "calc")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if err := exec.Command(bin).Run(); err != nil {
		t.Fatal(err)
	}
}

func TestInProcess(t *testing.T) {
	add(1, 2)
}
`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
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
		Units []struct {
			Test string
			Ran  []struct {
				File  string
				Child bool
			}
		}
	}
	if err != nil || json.Unmarshal(<-out, &got) != nil {
		t.Fatalf("run: %v", err)
	}
	children := map[string][]bool{}
	for _, u := range got.Units {
		for _, b := range u.Ran {
			if b.File == "calc.go" {
				children[u.Test] = append(children[u.Test], b.Child)
			}
		}
	}
	if c := children["TestBinary"]; len(c) != 1 || !c[0] {
		t.Errorf("TestBinary's blocks of calc.go: child %v, want one, run by a child", c)
	}
	if c := children["TestInProcess"]; len(c) != 1 || c[0] {
		t.Errorf("TestInProcess's blocks of calc.go: child %v, want one, run by the test itself", c)
	}
}
