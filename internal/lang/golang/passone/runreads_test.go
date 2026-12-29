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

// recorded is a root with the units helper src (as helped has it) whose one
// build is the shell script body, with data files beside it. The copy of the
// tree has the same binary and the same files.
func recorded(t *testing.T, src, body string) string {
	t.Helper()
	root := helped(t, src)
	for name, content := range map[string]string{
		"bin/onebuild":    "#!/bin/sh\n" + body + "\n",
		"tree.test":       "#!/bin/sh\n" + body + "\n",
		"tree/calc/b.txt": "x\n",
		"tree/calc/d/x":   "x\n",
	} {
		fixture.WriteFile(t, filepath.Join(root, ".todd-passone", name), content)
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

// A mutant run that ends by its tests has a record of what it read (#2068), in
// the one build and in the copy of the tree. A run that a panic, a limit, an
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
		{"nothing read", `: >"$TODD_READS.1"`, "escaped", &reads{}},
		{"a panic", log + printed(runA+failA) + "exit 2", "killed", nil},
		{"an exit in a test", log + printed(runA) + "exit 1", "killed", nil},
		{"a time limit", log + "sleep 60", "timedout", nil},
		{"a signal", log + "kill -KILL $$", "errored", nil},
		{"no log", "exit 0", "escaped", nil},
		{"a lost line", log + `mkdir "$TODD_READS.1.lost"`, "escaped", nil},
		{"a loss without a sign", log + "exit 87", "untold", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rr := realRunner(recorded(t, "", tc.body))
			limit := int64(60000)
			if tc.verdict == "timedout" {
				limit = 500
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

// A run whose log folder cannot be made logs nothing (#2068): it leaves no
// file in the folder of its package, and its mutant has no record.
func TestReadsWithoutALogFolder(t *testing.T) {
	t.Setenv("TODD_READS", "")
	root := recorded(t, "", `[ -z "$TODD_READS" ] || : >"$TODD_READS.1"`)
	rr := realRunner(root)

	rr.switched(mutant{N: 1, ID: "before", LimitMs: 60000}, "calc")
	t.Setenv("TMPDIR", filepath.Join(root, "none"))
	rr.switched(mutant{N: 2, ID: "after", LimitMs: 60000}, "calc")

	got := rr.reads()
	if got["before"] == nil || got["after"] != nil {
		t.Errorf("read %+v and %+v, want a record and none", got["before"], got["after"])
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
			rr := realRunner(recorded(t, "", byPattern))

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

// The log folder of a run lies outside the tree (#2068): the tests of other
// mutants run there at the same time, and one that walks the tree fails when a
// folder goes away meanwhile.
func TestReadsLogOutsideTheTree(t *testing.T) {
	root := recorded(t, "", `dirname "$TODD_READS" >folder`)

	realRunner(root).switched(mutant{N: 1, ID: "a", LimitMs: 60000}, "calc")

	b, err := os.ReadFile(filepath.Join(root, "calc", "folder"))
	if err != nil {
		t.Fatal(err)
	}
	if dir := strings.TrimSpace(string(b)); !filepath.IsAbs(dir) || within(root, dir) {
		t.Errorf("logs in %q, want a folder outside %s", dir, root)
	}
}

// The log folder of a run is gone after it (#2068): a package can have more
// than a thousand runs.
func TestReadsLeaveNoFolder(t *testing.T) {
	root := recorded(t, "", `: >"$TODD_READS.1"; dirname "$TODD_READS" >>"$PWD/folders"; [ -n "$FAIL" ] && exit 2; exit 0`)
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

// ownBuilds is a root with the units helper src (as helped has it) and two
// mutants that have an overlay of their own, and the working folder. The first
// makes the package read a data file in init and fails a test, the second
// survives and lists a folder.
func ownBuilds(t *testing.T, src string) string {
	t.Helper()
	const calc = "package calc\n\nimport \"os\"\n\nvar name = \"none\"\n\nfunc init() { _, _ = os.ReadFile(name) }\n\nfunc Add(a, b int) int { return a + b }\n"
	root := helped(t, src)
	for name, content := range map[string]string{
		"calc/calc.go":                  calc,
		"calc/calc_test.go":             "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Error(\"want 3\")\n\t}\n}\n",
		"other/data.txt":                "x\n",
		".todd-passone/overlays/1.go":   strings.NewReplacer(`"none"`, `"../other/data.txt"`, "a + b", "a - b").Replace(calc),
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   strings.Replace(calc, `"none"`, `"../other"`, 1),
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
	} {
		fixture.WriteFile(t, filepath.Join(root, name), content)
	}
	t.Chdir(root)
	return root
}

// With Go's real tools, a mutant that has a build of its own has a record
// (#2068), also of what it reads before the tests start.
func TestReadsOfOwnBuilds(t *testing.T) {
	rr := realRunner(ownBuilds(t, ""))

	killed := rr.mutant(mutant{N: 1, ID: "killed", LimitMs: 60000}, nil, "calc")
	escaped := rr.mutant(mutant{N: 2, ID: "escaped", LimitMs: 60000}, nil, "calc")

	if killed != "killed" || escaped != "escaped" {
		t.Errorf("%s, %s; want killed, escaped", killed, escaped)
	}
	want := map[string]*reads{"killed": {Files: []string{"other/data.txt"}}, "escaped": {Dirs: []string{"other"}}}
	if got := rr.reads(); !reflect.DeepEqual(got, want) {
		t.Errorf("read %+v and %+v in %d records, want %+v and %+v in 2", got["killed"], got["escaped"], len(got), want["killed"], want["escaped"])
	}
}

// A build of its own that todd could not do tells nothing of the mutant
// (#2068): untold. A mutant that does not compile is skipped. Both hold with
// the swapped log and, if the units helper does not build, without it.
func TestOwnBuildThatToddCouldNotDo(t *testing.T) {
	for name, src := range map[string]string{"with the log": "", "without the helper": "package main\n\nfunc main() {"} {
		t.Run(name, func(t *testing.T) {
			root := ownBuilds(t, src)
			fixture.WriteFile(t, filepath.Join(root, ".todd-passone", "overlays", "1.json"), "{")
			fixture.WriteFile(t, filepath.Join(root, ".todd-passone", "overlays", "2.go"), "package calc\n\nfunc Add(a, b int) int { return nothing }\n")
			rr := realRunner(root)

			torn := rr.mutant(mutant{N: 1, ID: "torn", LimitMs: 60000}, nil, "calc")
			broken := rr.mutant(mutant{N: 2, ID: "broken", LimitMs: 60000}, nil, "calc")

			if torn != "untold" || broken != "skipped" {
				t.Errorf("%s with a torn overlay, %s with a mutant that does not compile; want untold, skipped", torn, broken)
			}
		})
	}
}

// Without the units helper the mutants build and run as before, and have no
// record (#2068).
func TestReadsWithoutTheHelper(t *testing.T) {
	rr := realRunner(ownBuilds(t, "package main\n\nfunc main() {"))

	v := rr.mutant(mutant{N: 1, ID: "a", LimitMs: 60000}, nil, "calc")

	if got := rr.reads(); v != "killed" || len(got) != 0 {
		t.Errorf("%s with the records %+v; want killed without one", v, got)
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
