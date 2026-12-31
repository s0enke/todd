package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// printed is what run of every test writes to stdout in dir, and its error.
func printed(t *testing.T, dir string) (string, error) {
	t.Helper()
	return printedOf(t, dir, "null")
}

// printedOf is printed for the list on stdin.
func printedOf(t *testing.T, dir, list string) (string, error) {
	t.Helper()
	t.Chdir(dir)
	stdin(t, list)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	out := make(chan string)
	go func() { b, _ := io.ReadAll(r); out <- string(b) }()

	err = run("1m")

	os.Stdout = stdout
	_ = w.Close()
	return <-out, err
}

// In a tree that todd has not run, run also builds the packages that no asked
// test needs: one that does not build is the whole answer. If all build, the
// answer is the usual one (#2059).
func TestRunOfAnUnseenTree(t *testing.T) {
	for name, c := range map[string]struct{ tool, noBuild string }{
		"a package without tests does not build": {"package main\n\nfunc main() { undefinedName() }\n", "example.com/m/tool"},
		"every package builds":                   {"package main\n\nfunc main() {}\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{
				"go.mod":             "module example.com/m\n\ngo 1.24\n",
				"a/a_test.go":        "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
				"tool/main.go":       c.tool,
				".todd-units/unseen": "",
			})

			out, err := printed(t, dir)

			var got struct {
				NoBuild string
				Units   []struct{ Test string }
			}
			if err != nil || json.Unmarshal([]byte(out), &got) != nil {
				t.Fatalf("run: %v, output %q", err, out)
			}
			if got.NoBuild != c.noBuild || (len(got.Units) == 1 && got.Units[0].Test == "TestA") != (c.noBuild == "") {
				t.Errorf("got %+v, want no build of %q, else the unit TestA", got, c.noBuild)
			}
		})
	}
}

// The extra build runs no test binary: a TestMain that leaves a file and
// fails neither runs nor makes the tree one that does not build.
func TestRunOfAnUnseenTreeOnlyBuilds(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":             "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go":        "package a\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestMain(*testing.M) {\n\t_ = os.WriteFile(\"ran\", nil, 0o644)\n\tos.Exit(1)\n}\n",
		".todd-units/unseen": "",
	})

	out, err := printedOf(t, dir, "[]")

	if err != nil || strings.Contains(out, "NoBuild") {
		t.Errorf("run: %v, output %q; want the usual answer", err, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "a", "ran")); !os.IsNotExist(err) {
		t.Errorf("TestMain's file: %v, want none", err)
	}
}

// fakeGo puts a go command first in PATH that notes its arguments in the file
// it returns, for go list -e names a package, and for go test runs the shell
// lines test.
func fakeGo(t *testing.T, test string) string {
	t.Helper()
	bin := t.TempDir()
	log := filepath.Join(bin, "log")
	script := "#!/bin/sh\necho \"$*\" >> '" + log + "'\n[ \"$1 $2\" != 'list -e' ] || echo example.com/m/a\n[ \"$1\" = test ] || exit 0\n" + test + "\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

// A go test that fails and names no build that failed did not tell whether the
// tree builds: an error with what it printed, and no answer (#2059). Go leaves
// the field out under GODEBUG=gotestjsonbuildtext=1.
func TestRunOfAnUnseenTreeWithoutAnAnswer(t *testing.T) {
	for name, stdout := range map[string]string{
		"no event":     "",
		"no field":     `{"Action":"fail","Package":"example.com/m/a"}`,
		"not an event": "go: no",
	} {
		t.Run(name, func(t *testing.T) {
			fakeGo(t, "echo '"+stdout+"'; echo the reason >&2; exit 1")
			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{".todd-units/unseen": ""})

			out, err := printed(t, dir)

			if out != "" || err == nil || !strings.Contains(err.Error(), "exit status 1") || !strings.Contains(err.Error(), "the reason") {
				t.Errorf("run: %v, output %q; want go test's error with its reason and no output", err, out)
			}
		})
	}
}

// Output that is no event tells nothing, also of a go test that succeeds.
func TestRunOfAnUnseenTreeWithUnreadableOutput(t *testing.T) {
	fakeGo(t, "echo 'go: no'")
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{".todd-units/unseen": ""})

	out, err := printed(t, dir)

	if out != "" || err == nil {
		t.Errorf("run: %v, output %q; want an error and no output", err, out)
	}
}

// A go test that fails and names no build is no error if the module has no
// package, as go list tells; if it has one, the error stays.
func TestRunOfAnUnseenTreeWithoutAPackage(t *testing.T) {
	for name, c := range map[string]struct {
		list string
		ok   bool
	}{
		"no package":     {"", true},
		"a package":      {"echo example.com/m/a", false},
		"go list failed": {"exit 1", false},
	} {
		t.Run(name, func(t *testing.T) {
			bin, dir := t.TempDir(), t.TempDir()
			script := "#!/bin/sh\ncase \"$1 $2\" in\n'list -e')\n:\n" + c.list + "\n;;\n'test '*) exit 1 ;;\nesac\n"
			if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			writeFiles(t, dir, map[string]string{".todd-units/unseen": ""})

			out, err := printed(t, dir)

			if (err == nil) != c.ok || (out != "") != c.ok || strings.Contains(out, "NoBuild") {
				t.Errorf("run: %v, output %q; want the usual answer %v, else an error alone", err, out, c.ok)
			}
		})
	}
}

// Without the marker of an unseen tree no go test runs: a normal check does
// not make the extra build (#2059).
func TestRunOfASeenTreeMakesNoExtraBuild(t *testing.T) {
	log := fakeGo(t, "exit 1")

	_, err := printed(t, t.TempDir())

	calls, rerr := os.ReadFile(log)
	if err != nil || rerr != nil || !strings.HasPrefix(string(calls), "list ") || strings.Contains(string(calls), "test ") {
		t.Errorf("run: %v, go calls %q (%v); want go list and no go test", err, calls, rerr)
	}
}
