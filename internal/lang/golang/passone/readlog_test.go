package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// helped is a root whose units helper has the source src; empty: the one that
// todd ships there for pass one (#2068).
func helped(t *testing.T, src string) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if src == "" {
		b, err := os.ReadFile("../units/main.go")
		if err != nil {
			t.Fatal(err)
		}
		src = string(b)
	}
	for name, content := range map[string]string{
		"go.mod":                          "module example.com/calc\n\ngo 1.24\n",
		"calc/a.txt":                      "x\n",
		"calc/b.txt":                      "x\n",
		"calc/d/x":                        "x\n",
		".todd-passone/tree/other/o.txt":  "x\n",
		".todd-passone/tree/calc/a.txt":   "x\n",
		".todd-passone/overlays/none.txt": "x\n",
		".todd-passone/units/main.go":     src,
	} {
		fixture.WriteFile(t, filepath.Join(root, name), content)
	}
	return root
}

// left is a folder with the log of one process, whose lines are lines.
func left(t *testing.T, lines ...string) string {
	t.Helper()
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "r.1"), strings.Join(append(lines, ""), "\n"))
	return dir
}

// What the logs of a run say that it read (#2068): files, listed folders,
// files asked for by stat, and programs outside the project. No log is no
// record, which is not a record of nothing. A run in the copy of the tree can
// read the copy and the shadow: both count by the name in the project. What
// lies in todd's own folder is no file of the project, also a test binary
// that starts itself again.
func TestReadLogTaken(t *testing.T) {
	root := helped(t, "")
	calc, tree := filepath.Join(root, "calc"), filepath.Join(root, ".todd-passone", "tree")
	if err := os.Chmod(filepath.Join(calc, "b.txt"), 0o755); err != nil { // a program of the project, which is outside the copy
		t.Fatal(err)
	}
	l := readLogOf(root)
	if l.ask == nil {
		t.Fatal("the helper gave no swap")
	}
	shell, err := filepath.EvalSymlinks("/bin/sh")
	if err != nil {
		t.Fatal(err)
	}
	own := root + "/.todd-passone/bin/units" // a program where the test binaries of pass one lie
	for _, tc := range []struct {
		name, logs, dir string
		want            *reads
	}{
		{"each kind", left(t, "open "+calc+"/a.txt", "open "+calc+"/d", "stat "+calc+"/b.txt", "open /bin/sh"), calc,
			&reads{Files: []string{"calc/a.txt"}, Dirs: []string{"calc/d"}, Stats: []string{"calc/b.txt"}, Programs: []string{shell}}},
		{"its own test binary", left(t, "open "+own), calc, &reads{}},
		{"its own test binary in the copy", left(t, "open "+own), filepath.Join(tree, "calc"), &reads{}},
		{"nothing read", left(t), calc, &reads{}},
		{"no log", t.TempDir(), calc, nil},
		{"in the copy", left(t, "open "+tree+"/other/o.txt", "open "+calc+"/b.txt", "open "+root+"/.todd-passone/overlays/none.txt", "stat "+root+"/.todd-passone", "open /bin/sh"), filepath.Join(tree, "calc"),
			&reads{Files: []string{"calc/b.txt", "other/o.txt"}, Programs: []string{shell}}},
		{"a folder and a stat in the copy", left(t, "open "+tree+"/calc", "stat "+tree+"/calc/a.txt", "open "+root+"/.todd-passone/overlays"), filepath.Join(tree, "calc"),
			&reads{Dirs: []string{"calc"}, Stats: []string{"calc/a.txt"}}},
		{"beside todd's folder", left(t, "open "+root+"/.todd-passone.txt"), calc, &reads{Files: []string{".todd-passone.txt"}}},
		{"no log in the copy", t.TempDir(), filepath.Join(tree, "calc"), nil},
	} {
		if got := l.taken(passed, "", tc.logs, tc.dir, root); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: read %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// Only a run in the copy of the tree asks for the names of the copy (#2068):
// most packages have no copy, and what can't tell there would leave no record
// of a run elsewhere.
func TestReadLogTakenOutsideTheCopy(t *testing.T) {
	root := filepath.Join(t.TempDir(), "p")
	l := readLog{ask: func(_, _, at string) *reads {
		if at != root {
			return nil
		}
		return &reads{Files: []string{"calc/a.txt"}}
	}}
	if got := l.taken(passed, "", "logs", filepath.Join(root, "calc"), root); got == nil || !reflect.DeepEqual(got.Files, []string{"calc/a.txt"}) {
		t.Errorf("outside the copy: read %+v, want calc/a.txt", got)
	}
	if got := l.taken(passed, "", "logs", filepath.Join(treeOf(root), "calc"), root); got != nil {
		t.Errorf("in the copy: read %+v, want no record", got)
	}
}

// passed is how a run ends whose tests pass.
var passed = outcome{exited: true}

// Only a run that its tests ended has a record (#2068): they passed, or one of
// them failed. The log of any other can be cut, so it does not say what the
// run read.
func TestReadLogTakenByTheEnd(t *testing.T) {
	l := readLog{ask: func(_, _, _ string) *reads { return &reads{} }}
	for _, tc := range []struct {
		name   string
		o      outcome
		failed string
		want   bool
	}{
		{"the tests pass", passed, "", true},
		{"a test fails", outcome{exited: true, code: 1}, "TestA", true},
		{"an exit before a test failed", outcome{exited: true, code: 1}, "", false},
		{"a panic", outcome{exited: true, code: 2}, "", false},
		{"a lost line", outcome{exited: true, code: 87}, "", false},
		{"a signal", outcome{signaled: true}, "", false},
		{"no start", outcome{}, "", false},
		{"the time limit", outcome{signaled: true, timedOut: true}, "", false},
		{"the time limit at its end", outcome{exited: true, timedOut: true}, "", false},
		{"the CPU limit", outcome{signaled: true, cpuLimited: true}, "", false},
		{"the idle cut", outcome{signaled: true, idleCut: true}, "", false},
		{"the idle cut at its end", outcome{exited: true, idleCut: true}, "", false},
	} {
		if got := l.taken(tc.o, tc.failed, "logs", "/p/calc", "/p"); (got != nil) != tc.want {
			t.Errorf("%s: read %+v, want a record: %v", tc.name, got, tc.want)
		}
	}
}

// Two records join, sorted and each name once (#2068). One that is missing
// leaves none, whether it is the first or the last.
func TestReadsJoined(t *testing.T) {
	a := &reads{Files: []string{"b", "c"}, Dirs: []string{"d"}, Stats: []string{"s"}, Programs: []string{"/q"}}
	b := &reads{Files: []string{"a", "b"}, Dirs: []string{"e"}, Stats: []string{"r"}, Programs: []string{"/p"}}
	want := &reads{Files: []string{"a", "b", "c"}, Dirs: []string{"d", "e"}, Stats: []string{"r", "s"}, Programs: []string{"/p", "/q"}}
	if got := joined(a, b); !reflect.DeepEqual(got, want) {
		t.Errorf("joined %+v, want %+v", got, want)
	}
	if first, last := joined(nil, b), joined(a, nil); first != nil || last != nil {
		t.Errorf("joined with no record: %+v and %+v, want none", first, last)
	}
}

// Without the units helper, or with one that gives no swap, the binaries
// build as go does and log nothing (#2068).
func TestReadLogOfNoHelper(t *testing.T) {
	for name, src := range map[string]string{
		"a broken source":    "package main\n\nfunc main() {",
		"an error":           "package main\n\nimport \"os\"\n\nfunc main() { os.Exit(1) }\n",
		"an answer not JSON": "package main\n\nimport \"os\"\n\nfunc main() { _, _ = os.Stdout.WriteString(\"x\") }\n",
		"no swap":            "package main\n\nimport \"os\"\n\nfunc main() { _, _ = os.Stdout.WriteString(`{\"Command\":\"go\",\"LostExit\":\"87\"}`) }\n",
	} {
		if l := readLogOf(helped(t, src)); !reflect.DeepEqual(l, readLog{}) {
			t.Errorf("%s: %+v, want the zero readLog", name, l)
		}
	}
}

// The helper is asked for the swap in the root (#2068), as it is built there:
// the project's module says which Go it is for.
func TestReadLogOfAsksInTheRoot(t *testing.T) {
	root := helped(t, "package main\n\nimport (\n\t\"encoding/json\"\n\t\"os\"\n)\n\nfunc main() {\n\tdir, _ := os.Getwd()\n\t_ = json.NewEncoder(os.Stdout).Encode(map[string]any{\"Command\": dir, \"Overlay\": map[string]string{\"a\": \"b\"}})\n}\n")
	if l := readLogOf(root); l.Command != root {
		t.Errorf("asked in %q, want %q", l.Command, root)
	}
}

// A log folder that cannot be made gives the zero readLog too (#2068), though
// the helper has a swap: the binaries would have no place for their logs.
func TestReadLogOfNoFolder(t *testing.T) {
	root := helped(t, answering(""))
	fixture.WriteFile(t, filepath.Join(root, ".todd-passone", "log"), "a file\n")
	if l := readLogOf(root); !reflect.DeepEqual(l, readLog{}) {
		t.Errorf("%+v, want the zero readLog", l)
	}
}

// The helper builds without coverage (#2068), also where GOFLAGS asks for it
// (#118): its own counters are none of the project's.
func TestReadLogOfUncovered(t *testing.T) {
	counters := t.TempDir()
	t.Setenv("GOFLAGS", "-cover")
	t.Setenv("GOCOVERDIR", counters)
	if l := readLogOf(helped(t, answering(""))); l.ask == nil {
		t.Fatal("the helper gave no swap")
	}
	if left, err := os.ReadDir(counters); err != nil || len(left) != 0 {
		t.Errorf("the helper left %v (%v), want no counters", left, err)
	}
}

// answering is a units helper that gives a swap, and then runs body for the
// questions.
func answering(body string) string {
	return "package main\n\nimport (\n\t\"encoding/json\"\n\t\"fmt\"\n\t\"os\"\n)\n\nfunc main() {\n\tif os.Args[1] == \"log\" {\n\t\tfmt.Print(`{\"Command\":\"go\",\"Overlay\":{\"a\":\"b\"},\"LostExit\":\"87\"}`)\n\t\treturn\n\t}\n\tin := json.NewDecoder(os.Stdin)\n\tvar asked struct{ Logs, Dir, Root string }\n\t_ = in.Decode(&asked)\n\t" + body + "\n}\n"
}

// A helper that gives the swap and then can't say what a log holds leaves no
// record (#2068), for this run and for the next.
func TestReadLogCannotTell(t *testing.T) {
	for name, body := range map[string]string{
		"an error":        "os.Exit(1)",
		"no output":       "",
		"not JSON":        "fmt.Print(`x`)",
		"a cut answer":    "fmt.Print(`{\"Files\":[\"a\"]`)",
		"null":            "fmt.Print(`null`)",
		"may be any file": "fmt.Print(`{\"All\":true}`)",
	} {
		root := helped(t, answering(body))
		l := readLogOf(root)
		if l.Command != "go" || l.LostExit != "87" || l.Overlay["a"] != "b" {
			t.Fatalf("%s: the swap is %+v", name, l)
		}
		for range 2 {
			if got := l.taken(passed, "", left(t), filepath.Join(root, "calc"), root); got != nil {
				t.Errorf("%s: read %+v, want no record", name, got)
			}
		}
	}
}

// A helper that ends with fewer answers than questions leaves no record for
// the rest (#2068): a missing answer does not say that nothing was read.
func TestReadLogEndsEarly(t *testing.T) {
	l := readLogOf(helped(t, answering("fmt.Println(`{}`)")))

	first, second, third := l.ask("l1", "d1", "r1"), l.ask("l2", "d2", "r2"), l.ask("l3", "d3", "r3")

	if first == nil || !reflect.DeepEqual(*first, reads{}) {
		t.Errorf("first %+v, want a record of nothing", first)
	}
	if second != nil || third != nil {
		t.Errorf("then %+v and %+v, want no record", second, third)
	}
}

// One process of the helper answers for every run (#2068): a package can have
// more than a thousand, and a start for each would cost some milliseconds.
func TestReadLogAsksOneHelper(t *testing.T) {
	root := helped(t, answering("for n := 1; ; n++ {\n\t\tfmt.Printf(\"{\\\"Files\\\":[\\\"%s %s %s %d\\\"]}\\n\", asked.Logs, asked.Dir, asked.Root, n)\n\t\tif in.Decode(&asked) != nil {\n\t\t\treturn\n\t\t}\n\t}"))
	l := readLogOf(root)

	first, second := l.ask("l1", "d1", "r1"), l.ask("l2", "d2", "r2")

	if want := []string{"l1 d1 r1 1"}; first == nil || !reflect.DeepEqual(first.Files, want) {
		t.Errorf("first %+v, want %q", first, want)
	}
	if want := []string{"l2 d2 r2 2"}; second == nil || !reflect.DeepEqual(second.Files, want) {
		t.Errorf("second %+v, want %q", second, want)
	}
}

// With Go's real tools, a test binary has both changes in it (#2068): the
// overlay of its mutant and the swapped log, which shows what it reads before
// the tests start. The zero readLog builds it without a log.
func TestReadLogBuild(t *testing.T) {
	const src = "package calc\n\nimport \"os\"\n\nvar name = \"a.txt\"\n\nfunc init() { _, _ = os.ReadFile(name) }\n"
	root := helped(t, "")
	overlay := filepath.Join(root, ".todd-passone", "overlays", "1.json")
	for name, content := range map[string]string{
		"calc/calc.go":                         src,
		"calc/calc_test.go":                    "package calc\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) {}\n",
		".todd-passone/overlays/1.go":          strings.Replace(src, "a.txt", "b.txt", 1),
		".todd-passone/overlays/1.json":        `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/tree/go.mod":            "module example.com/calc\n\ngo 1.24\n",
		".todd-passone/tree/calc/calc.go":      strings.Replace(src, "a.txt", "c.txt", 1),
		".todd-passone/tree/calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) {}\n",
	} {
		fixture.WriteFile(t, filepath.Join(root, name), content)
	}
	t.Chdir(root)
	l := readLogOf(root)
	for _, tc := range []struct {
		name, dir, overlay string
		log                readLog
		want               *reads
	}{
		{"the mutant", "", overlay, l, &reads{Files: []string{"calc/b.txt"}}},
		{"no mutant", "", "", l, &reads{Files: []string{"calc/a.txt"}}},
		{"the copy of the tree", treeOf(root), "", l, &reads{Files: []string{"calc/c.txt"}}},
		{"no swap", "", overlay, readLog{}, nil},
	} {
		bin, logs := filepath.Join(t.TempDir(), "calc.test"), t.TempDir()
		if problem, own := tc.log.build(tc.dir, "calc", tc.overlay, bin); problem != "" || own {
			t.Fatalf("%s: %q, todd's own: %v", tc.name, problem, own)
		}
		cmd := exec.Command(bin)
		cmd.Dir = filepath.Join(root, "calc")
		cmd.Env = append(os.Environ(), "TODD_READS="+filepath.Join(logs, "r"))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v: %s", tc.name, err, out)
		}
		if got := tc.log.taken(passed, "", logs, cmd.Dir, root); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: read %+v, want %+v", tc.name, got, tc.want)
		}
	}
	if problem, own := l.build("", "none", "", filepath.Join(t.TempDir(), "none.test")); !strings.Contains(problem, "none") || own {
		t.Errorf("the build of a package that is not there says %q, todd's own: %v; want its name, and false", problem, own)
	}
}

// A build that todd itself could not do is no build of a mutant that does not
// compile (#2068), and never one that compiled: without a binary there is
// nothing to run.
func TestReadLogBuildFailsOnItsOwn(t *testing.T) {
	at := t.TempDir()
	broken := filepath.Join(at, "2.json")
	fixture.WriteFile(t, broken, "no overlay")
	command := func(name, body string) string {
		path := filepath.Join(at, name)
		fixture.WriteFile(t, path, "#!/bin/sh\n"+body+"\n")
		if err := os.Chmod(path, 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	swap := map[string]string{"a": "b"}
	builds := command("builds", "exit 0")
	t.Setenv("PATH", at) // no go
	for _, tc := range []struct {
		name, overlay, says string
		log                 readLog
	}{
		{"the go command is gone", "", "go", readLog{}},
		{"the command of the swap is gone", "", "gone", readLog{dir: at, Command: filepath.Join(at, "gone"), Overlay: swap}},
		{"it fails without a word", "", "mute", readLog{dir: at, Command: command("mute", "exit 1"), Overlay: swap}},
		{"a signal ends it", "", "half", readLog{dir: at, Command: command("killed", "echo half; kill -KILL $$"), Overlay: swap}},
		{"the overlay does not read", broken, "2.json", readLog{dir: at, Command: builds, Overlay: swap}},
		{"the overlay cannot be written", "", "calc.test.json", readLog{dir: filepath.Join(at, "none"), Command: builds, Overlay: swap}},
	} {
		if problem, own := tc.log.build("", "calc", tc.overlay, filepath.Join(at, "calc.test")); !strings.Contains(problem, tc.says) || !own {
			t.Errorf("%s: %q, todd's own: %v; want one with %q, and true", tc.name, problem, own, tc.says)
		}
	}
}
