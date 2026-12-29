package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// unitsHelper puts the source of the units helper into root, where todd ships
// it for pass one (#2068).
func unitsHelper(t *testing.T, root string) {
	t.Helper()
	src, err := os.ReadFile("../units/main.go")
	if err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, ".todd-passone", "units", "main.go"), string(src))
}

// recorded is a root with the units helper whose one build is the shell
// script body, with the data files a.txt, b.txt and d/x beside it. The copy of
// the tree has the same binary and the same files.
func recorded(t *testing.T, body string) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	unitsHelper(t, root)
	script := "#!/bin/sh\n" + body + "\n"
	for name, content := range map[string]string{
		"go.mod":                          "module example.com/calc\n\ngo 1.24\n",
		"calc/a.txt":                      "x\n",
		"calc/b.txt":                      "x\n",
		"calc/d/x":                        "x\n",
		".todd-passone/bin/onebuild":      script,
		".todd-passone/tree.test":         script,
		".todd-passone/tree/calc/a.txt":   "x\n",
		".todd-passone/tree/calc/b.txt":   "x\n",
		".todd-passone/tree/calc/d/x":     "x\n",
		".todd-passone/tree/other/o.txt":  "x\n",
		".todd-passone/overlays/none.txt": "x\n",
	} {
		fixture.WriteFile(t, filepath.Join(root, name), content)
	}
	for _, bin := range []string{"bin/onebuild", "tree.test"} {
		if err := os.Chmod(filepath.Join(root, ".todd-passone", bin), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// printed is a shell line that prints out, a test binary's output.
func printed(out string) string {
	return "printf '" + strings.NewReplacer("\x16", `\026`, "\n", `\n`).Replace(out) + "'\n"
}

// A mutant run that ends by its tests has a record of what it read (#2068): a
// file, a listed folder, a file asked for by stat. A started program is an
// open line, as os.StartProcess writes it. A run that a panic, a limit, an
// exit or a signal ended has none, also with a log; nor has a run without a
// log, or with a line that was lost.
func TestReadsOfAMutantRun(t *testing.T) {
	const log = `printf 'open %s/a.txt\nopen %s/d\nstat %s/b.txt\n' "$PWD" "$PWD" "$PWD" >"$TODD_READS.1"` + "\n"
	all := &reads{Files: []string{"calc/a.txt"}, Dirs: []string{"calc/d"}, Stats: []string{"calc/b.txt"}}
	for _, tc := range []struct {
		name, body, verdict string
		want                *reads
	}{
		{"the tests pass", log, "escaped", all},
		{"a test fails", log + printed(runA+failA) + "exit 1", "killed", all},
		{"a program outside the project", `echo "open /bin/sh" >"$TODD_READS.1"`, "escaped", &reads{Programs: []string{"/bin/sh"}}},
		{"its own binary", `echo "open $0" >"$TODD_READS.1"`, "escaped", &reads{}},
		{"nothing read", `: >"$TODD_READS.1"`, "escaped", &reads{}},
		{"a panic", log + printed(runA+failA) + "exit 2", "killed", nil},
		{"an exit in a test", log + printed(runA) + "exit 1", "killed", nil},
		{"a time limit", log + "sleep 60", "timedout", nil},
		{"a signal", log + "kill -KILL $$", "errored", nil},
		{"no log", "exit 0", "escaped", nil},
		{"a lost line", log + `mkdir "$TODD_READS.1.lost"`, "escaped", nil},
		{"a loss without a sign", log + "exit 87", "errored", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rr := realRunner(recorded(t, tc.body))
			limit := int64(60000)
			if tc.verdict == "timedout" {
				limit = 2000
			}

			one := rr.switched(mutant{N: 1, ID: "one", LimitMs: limit}, "calc")
			child := rr.child(mutant{N: 2, ID: "child", LimitMs: limit, ChildRuns: []string{"^(TestA)$"}}, "calc")

			if one != tc.verdict || child != tc.verdict {
				t.Errorf("%s in the one build, %s in the copy of the tree; want %s", one, child, tc.verdict)
			}
			got := rr.reads()
			for _, id := range []string{"one", "child"} {
				if !reflect.DeepEqual(got[id], tc.want) {
					t.Errorf("%s read %+v, want %+v", id, got[id], tc.want)
				}
			}
		})
	}
}

// A run in the copy of the tree can read the copy and the shadow itself
// (#2068): both count by the name in the project. What lies in todd's own
// folder is no file of the project.
func TestReadsInTheCopyOfTheTree(t *testing.T) {
	root := recorded(t, `printf 'open ../other/o.txt\nopen %s/../../../calc/a.txt\nopen %s/../../overlays/none.txt\nstat %s/../..\n' "$PWD" "$PWD" "$PWD" >"$TODD_READS.1"`)
	rr := realRunner(root)

	rr.child(mutant{N: 1, ID: "a", LimitMs: 60000, ChildRuns: []string{"^(TestA)$"}}, "calc")

	want := &reads{Files: []string{"calc/a.txt", "other/o.txt"}}
	if got := rr.reads()["a"]; !reflect.DeepEqual(got, want) {
		t.Errorf("read %+v, want %+v", got, want)
	}
}

// A run whose log folder cannot be made logs nothing (#2068): it leaves no
// file in the folder of its package, and its mutant has no record.
func TestReadsWithoutALogFolder(t *testing.T) {
	t.Setenv("TODD_READS", "")
	root := recorded(t, `[ -z "$TODD_READS" ] || : >"$TODD_READS.1"
rm -rf ../.todd-passone/log`)
	rr := realRunner(root)

	rr.switched(mutant{N: 1, ID: "before", LimitMs: 60000}, "calc")
	rr.switched(mutant{N: 2, ID: "after", LimitMs: 60000}, "calc")

	got := rr.reads()
	if got["before"] != nil || got["after"] != nil {
		t.Errorf("read %+v and %+v, want no record", got["before"], got["after"])
	}
	if left, _ := filepath.Glob(filepath.Join(root, "calc", "r.*")); left != nil {
		t.Errorf("logs in the package: %q", left)
	}
}

// The record of a mutant joins its runs (#2068): one per -run pattern, and
// those in the copy of the tree. One run without a record leaves the mutant
// without one, whether it came first or last.
func TestReadsJoinTheRuns(t *testing.T) {
	const byPattern = `case "$1" in
*A*) printf 'open %s/b.txt\nopen %s/d/x\n' "$PWD" "$PWD" >"$TODD_READS.1";;
*B*) printf 'open %s/a.txt\nopen %s/b.txt\n' "$PWD" "$PWD" >"$TODD_READS.1";;
esac`
	both := &reads{Files: []string{"calc/a.txt", "calc/b.txt", "calc/d/x"}}
	for _, tc := range []struct {
		name        string
		runs, child []string
		want        *reads
	}{
		{"two records", []string{"A", "B"}, nil, both},
		{"none first", []string{"C", "A"}, nil, nil},
		{"none last", []string{"A", "C"}, nil, nil},
		{"a child run too", []string{"A"}, []string{"B"}, both},
		{"a child run without one", []string{"A"}, []string{"C"}, nil},
		{"a child run after none", []string{"C"}, []string{"A"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rr := realRunner(recorded(t, byPattern))

			m := mutant{N: 1, ID: "a", LimitMs: 60000, Runs: tc.runs, ChildRuns: tc.child}
			rr.switched(m, "calc")
			if tc.child != nil {
				rr.child(m, "calc")
			}

			if got := rr.reads()["a"]; !reflect.DeepEqual(got, tc.want) {
				t.Errorf("read %+v, want %+v", got, tc.want)
			}
		})
	}
}

// The log folder of a run is gone after it (#2068): a package can have more
// than a thousand runs.
func TestReadsLeaveNoFolder(t *testing.T) {
	root := recorded(t, `: >"$TODD_READS.1"; dirname "$TODD_READS" >>"$PWD/folders"; [ -n "$FAIL" ] && exit 2; exit 0`)
	rr := realRunner(root)

	rr.switched(mutant{N: 1, ID: "a", LimitMs: 60000}, "calc")
	t.Setenv("FAIL", "1") // a run without a record
	rr.switched(mutant{N: 1, ID: "a", LimitMs: 60000}, "calc")

	b, err := os.ReadFile(filepath.Join(root, "calc", "folders"))
	if err != nil {
		t.Fatal(err)
	}
	folders := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(folders) != 2 || folders[0] == folders[1] {
		t.Errorf("folders %q, want one of its own for each run", folders)
	}
	for _, dir := range folders {
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Errorf("%s is still there (%v)", dir, err)
		}
	}
}

// Without the units helper, or with one that does not answer, the mutants
// build and run as before and have no record (#2068).
func TestReadsWithoutTheHelper(t *testing.T) {
	for name, src := range map[string]string{
		"no source":          "",
		"a broken source":    "package main\n\nfunc main() {",
		"an error":           "package main\n\nimport \"os\"\n\nfunc main() { os.Exit(1) }\n",
		"an answer not JSON": "package main\n\nimport \"os\"\n\nfunc main() { _, _ = os.Stdout.WriteString(\"x\") }\n",
		"no swap":            "package main\n\nimport \"os\"\n\nfunc main() { _, _ = os.Stdout.WriteString(`{\"Command\":\"go\",\"LostExit\":\"87\"}`) }\n",
	} {
		t.Run(name, func(t *testing.T) {
			root := ownBuilds(t)
			if src != "" {
				fixture.WriteFile(t, filepath.Join(root, ".todd-passone", "units", "main.go"), src)
			}
			rr := realRunner(root)

			v := rr.mutant(mutant{N: 1, ID: "a", LimitMs: 60000}, nil, "calc")

			if r, ok := rr.reads()["a"]; v != "killed" || r != nil {
				t.Errorf("%s, a record %v: %+v; want killed without one", v, ok, r)
			}
		})
	}
}

// A helper that gives the swap and then can't say what a log holds leaves the
// mutant without a record (#2068), which is not a record of nothing.
func TestReadsTheHelperCannotTell(t *testing.T) {
	for name, answer := range map[string]string{
		"an error":        "os.Exit(1)",
		"no output":       "",
		"not JSON":        `_, _ = os.Stdout.WriteString("x")`,
		"null":            `_, _ = os.Stdout.WriteString("null")`,
		"may be any file": `_, _ = os.Stdout.WriteString("{\"All\":true}")`,
	} {
		t.Run(name, func(t *testing.T) {
			root := recorded(t, `: >"$TODD_READS.1"`)
			src := "package main\n\nimport \"os\"\n\nfunc main() {\n\tif os.Args[1] == \"log\" {\n\t\t_, _ = os.Stdout.WriteString(`{\"Command\":\"go\",\"Overlay\":{\"a\":\"b\"},\"LostExit\":\"87\"}`)\n\t\treturn\n\t}\n\t" + answer + "\n}\n"
			fixture.WriteFile(t, filepath.Join(root, ".todd-passone", "units", "main.go"), src)
			rr := realRunner(root)

			v := rr.switched(mutant{N: 1, ID: "a", LimitMs: 60000}, "calc")

			if r := rr.reads()["a"]; v != "escaped" || r != nil {
				t.Errorf("%s with the record %+v; want escaped without one", v, r)
			}
		})
	}
}

// One process of the helper answers for every run (#2068): a package can have
// more than a thousand, and a start for each would cost some milliseconds.
func TestReadsAskOneHelper(t *testing.T) {
	root := recorded(t, `: >"$TODD_READS.1"`)
	fixture.WriteFile(t, filepath.Join(root, ".todd-passone", "units", "main.go"), `package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if os.Args[1] == "log" {
		fmt.Print("{\"Command\":\"go\",\"Overlay\":{\"a\":\"b\"},\"LostExit\":\"87\"}")
		return
	}
	in := json.NewDecoder(os.Stdin)
	var asked struct{ Logs, Dir, Root string }
	for n := 1; in.Decode(&asked) == nil; n++ {
		logs, _ := os.ReadDir(asked.Logs)
		dir, _ := filepath.Rel(asked.Root, asked.Dir)
		fmt.Printf("{\"Files\":[\"%d logs in %s, answer %d\"]}\n", len(logs), dir, n)
	}
}
`)
	rr := realRunner(root)

	for i, id := range []string{"a", "b", "c"} {
		rr.switched(mutant{N: i + 1, ID: id, LimitMs: 60000}, "calc")
	}

	got := rr.reads()
	for id, want := range map[string]string{"a": "1 logs in calc, answer 1", "b": "1 logs in calc, answer 2", "c": "1 logs in calc, answer 3"} {
		if !reflect.DeepEqual(got[id], &reads{Files: []string{want}}) {
			t.Errorf("%s read %+v, want %q", id, got[id], want)
		}
	}
}

// ownBuilds is a root with two mutants that have an overlay of their own, and
// the working folder. The first makes the package read a data file in init
// and fails a test, the second survives and lists a folder.
func ownBuilds(t *testing.T) string {
	t.Helper()
	const src = "package calc\n\nimport \"os\"\n\nvar name = \"none\"\n\nfunc init() { _, _ = os.ReadFile(name) }\n\nfunc Add(a, b int) int { return a + b }\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":                  src,
		"calc/calc_test.go":             "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Error(\"want 3\")\n\t}\n}\n",
		"other/data.txt":                "x\n",
		".todd-passone/overlays/1.go":   strings.NewReplacer(`"none"`, `"../other/data.txt"`, "a + b", "a - b").Replace(src),
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   strings.Replace(src, `"none"`, `"../other"`, 1),
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
		".todd-passone/overlays/3.json": `no overlay`,
	})
	t.Chdir(root)
	return root
}

// With Go's real tools, the binary of a mutant has both changes in it (#2068):
// the mutant's own overlay, which fails the test, and the swapped log, which
// shows what the mutant reads before the tests start. An overlay that does not
// read stays a build that fails, and is no build without the mutant.
func TestReadsOfOwnBuilds(t *testing.T) {
	helper, err := filepath.Abs("../units/main.go")
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(helper)
	if err != nil {
		t.Fatal(err)
	}
	root := ownBuilds(t)
	fixture.WriteFile(t, filepath.Join(root, ".todd-passone", "units", "main.go"), string(src))
	rr := realRunner(root)

	killed := rr.mutant(mutant{N: 1, ID: "killed", LimitMs: 60000}, nil, "calc")
	escaped := rr.mutant(mutant{N: 2, ID: "escaped", LimitMs: 60000}, nil, "calc")
	broken := rr.mutant(mutant{N: 3, ID: "broken", LimitMs: 60000}, nil, "calc")

	if killed != "killed" || escaped != "escaped" || broken != "skipped" {
		t.Errorf("%s, %s, %s; want killed, escaped, skipped", killed, escaped, broken)
	}
	want := map[string]*reads{
		"killed":  {Files: []string{"other/data.txt"}},
		"escaped": {Files: nil, Dirs: []string{"other"}},
	}
	if got := rr.reads(); !reflect.DeepEqual(got, want) {
		t.Errorf("read %+v and %+v in %d records, want %+v and %+v in 2", got["killed"], got["escaped"], len(got), want["killed"], want["escaped"])
	}
}

// The one build and the build in the copy of the tree log too (#2068).
func TestReadsOfTheSharedBuilds(t *testing.T) {
	src, err := os.ReadFile("../units/main.go")
	if err != nil {
		t.Fatal(err)
	}
	const orig = "package calc\n\nimport \"os\"\n\nfunc Read(a int) bool {\n\tif a < 1 {\n\t\t_, _ = os.ReadFile(\"data.txt\")\n\t}\n\treturn true\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":                  orig,
		"calc/data.txt":                 "x\n",
		"calc/calc_test.go":             "package calc\n\nimport \"testing\"\n\nfunc TestRead(t *testing.T) {\n\tif !Read(1) {\n\t\tt.Error(\"want true\")\n\t}\n}\n",
		".todd-passone/overlays/1.go":   strings.Replace(orig, "a < 1", "a <= 1", 1),
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/units/main.go":   string(src),
	})
	t.Chdir(root)
	rr := realRunner(root)
	m := mutant{N: 1, ID: "one", LimitMs: 60000}
	child := mutant{N: 1, ID: "child", LimitMs: 60000, ChildRuns: []string{"^(TestRead)$"}}

	if fell, out := rr.oneBuildOutput([]mutant{m}, "calc"); len(fell) != 0 || out != "" {
		t.Fatalf("fell back %v, output %q", fell, out)
	}
	if problem := rr.tree([]mutant{child}, "calc"); problem != "" {
		t.Fatal(problem)
	}
	one, inTree := rr.switched(m, "calc"), rr.child(child, "calc")

	want := &reads{Files: []string{"calc/data.txt"}}
	if got := rr.reads(); one != "escaped" || inTree != "escaped" || !reflect.DeepEqual(got["one"], want) || !reflect.DeepEqual(got["child"], want) {
		t.Errorf("%s read %+v in the one build, %s read %+v in the copy; want escaped, %+v", one, got["one"], inTree, got["child"], want)
	}
}

// The report has the record of each mutant whose verdict its runs gave
// (#2068). A mutant that todd reruns, errored or timed out, has none: its
// record would leave out that rerun.
func TestRunReportsReads(t *testing.T) {
	r := &reads{Files: []string{"a.txt"}}
	verdicts := map[string]string{"k": "killed", "s": "escaped", "none": "escaped", "e": "errored", "t": "timedout", "c": "cpulimit"}
	taken := map[string]*reads{"k": r, "s": {}, "none": nil, "e": r, "t": r, "c": r}
	var plan []mutant
	var listing []entry
	for id := range verdicts {
		plan = append(plan, mutant{N: len(plan) + 1, ID: id})
		listing = append(listing, raw(`{"ID":"`+id+`"}`))
	}

	rep, problem := run(plan, listing, "calc", 1, runner{
		mutant: func(m mutant, _ entry, _ string) string { return verdicts[m.ID] },
		reads:  func() map[string]*reads { return taken },
		reruns: "defer",
	})

	b, err := json.Marshal(rep)
	var keys map[string]json.RawMessage
	if err != nil || json.Unmarshal(b, &keys) != nil {
		t.Fatalf("report %s (%v)", b, err)
	}
	if want := `{"k":{"Files":["a.txt"]},"s":{}}`; problem != "" || string(keys["reads"]) != want {
		t.Errorf("reads %s, problem %q; want %s", keys["reads"], problem, want)
	}
	if b, _ := json.Marshal(report{}); strings.Contains(string(b), "reads") {
		t.Errorf("a report without records has the field: %s", b)
	}
}
