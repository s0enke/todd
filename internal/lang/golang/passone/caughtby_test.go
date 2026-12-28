package main

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// failing is a root whose one build prints out, a test binary's output in the
// test2json mode, and then runs the shell lines end. The copy of the tree has
// the same binary.
func failing(t *testing.T, out, end string) string {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, ".todd-passone", "out")
	script := "#!/bin/sh\n/bin/cat '" + path + "'\n" + end + "\n"
	for name, content := range map[string]string{
		"calc/calc.go":               "package calc\n",
		".todd-passone/out":          out,
		".todd-passone/bin/onebuild": script,
		".todd-passone/tree.test":    script,
		".todd-passone/tree/calc/x":  "",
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

// failA has the last line of a test binary too: Go's test2json tool gives the
// event of a failed test only when the next marked line has come.
const (
	runA  = "\x16=== RUN   TestA\n"
	failA = "\x16--- FAIL: TestA (0.00s)\n\x16FAIL\n"
)

// The name of the test that caught a mutant is the last test with a fail event
// of Go's test2json tool, as its top-level test (#2134): a test that forwards
// the marked output of another run fails after that output. A run that a panic
// or a limit ended has none, nor one that an exit ended before any fail event.
func TestCaughtBy(t *testing.T) {
	for _, tc := range []struct {
		name, out, end, verdict, want string
	}{
		{"a failed test", runA + "    a_test.go:9: want 5\n" + failA, "exit 1", "killed", "TestA"},
		{"a failed subtest", runA + "\x16=== RUN   TestA/x\n\x16--- FAIL: TestA/x (0.00s)\n" + failA, "exit 1", "killed", "TestA"},
		{"an exit after a failed subtest", runA + "\x16=== RUN   TestA/x\n\x16--- FAIL: TestA/x (0.00s)\n\x16=== RUN   TestA/y\n", "exit 1", "killed", "TestA"},
		{"a failed test after one that passed", "\x16=== RUN   TestB\n\x16--- PASS: TestB (0.00s)\n" + runA + failA, "exit 1", "killed", "TestA"},
		{"two parallel tests that fail", runA + "\x16=== PAUSE TestA\n\x16=== RUN   TestB\n\x16=== PAUSE TestB\n\x16=== CONT  TestA\n\x16=== CONT  TestB\n\x16--- FAIL: TestB (0.00s)\n" + failA, "exit 1", "killed", "TestA"},
		{"a failed test that forwards a run in which another fails", runA + "\x16=== RUN   TestB\n\x16--- FAIL: TestB (0.00s)\n\x16FAIL\n" + failA, "exit 1", "killed", "TestA"},
		{"a printed line that looks like a failure", runA + "--- FAIL: TestNone (0.00s)\n" + failA, "exit 1", "killed", "TestA"},
		{"a panic", runA + failA, "exit 2", "killed", ""},
		{"an exit in a test", runA, "exit 1", "killed", ""},
		{"an exit before the first test", "", "exit 1", "killed", ""},
		{"a time limit", runA + failA, "sleep 60", "timedout", ""},
		{"no test failed", runA + "\x16--- PASS: TestA (0.00s)\nPASS\n", "exit 0", "escaped", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rr := realRunner(failing(t, tc.out, tc.end))
			want := map[string]string{}
			if tc.want != "" {
				want["one"], want["child"] = tc.want, tc.want
			}
			limit := int64(60000)
			if tc.verdict == "timedout" {
				limit = 2000
			}
			one := rr.switched(mutant{N: 1, ID: "one", LimitMs: limit, Runs: []string{"^(TestA)$"}}, "calc")
			child := rr.child(mutant{N: 2, ID: "child", LimitMs: limit, ChildRuns: []string{"^(TestA)$"}}, "calc")
			if got := rr.caughtBy(); one != tc.verdict || child != tc.verdict || !maps.Equal(got, want) {
				t.Errorf("%s in the one build, %s in the copy of the tree, caught by %v; want %s, %v", one, child, got, tc.verdict, want)
			}
		})
	}
}

// The last run of a mutant tells its name (#2134), and no output file stays.
func TestCaughtByLastRun(t *testing.T) {
	root := failing(t, runA+failA, `[ "$TODD_MUTANT" = 1 ] && [ ! -e again ] && : > again && exit 1; exit 0`)
	before, _ := filepath.Glob(filepath.Join(root, ".todd-passone", "*"))
	rr := realRunner(root)
	m := mutant{N: 1, ID: "a", LimitMs: 60000, Runs: []string{"^(TestA)$"}}

	first := rr.switched(m, "calc")
	named := maps.Clone(rr.caughtBy())
	second := rr.switched(m, "calc")

	if first != "killed" || second != "escaped" || !maps.Equal(named, map[string]string{"a": "TestA"}) || len(rr.caughtBy()) != 0 {
		t.Errorf("%s by %v, then %s by %v; want killed by TestA, then escaped by none", first, named, second, rr.caughtBy())
	}
	if after, _ := filepath.Glob(filepath.Join(root, ".todd-passone", "*")); len(after) != len(before)+1 {
		t.Errorf("files %v, want %v and the verdicts", after, before)
	}
}

// A tool that does not run, or that fails after its events, gives no name,
// and the verdict stays (#2134).
func TestCaughtByWithoutTheTool(t *testing.T) {
	for name, tool := range map[string]string{
		"no tool":               "",
		"a tool that fails":     "#!/bin/sh\necho '{\"Action\":\"fail\",\"Test\":\"TestA\"}'\nexit 1\n",
		"a tool without events": "#!/bin/sh\necho FAIL\n",
	} {
		t.Run(name, func(t *testing.T) {
			bin := t.TempDir()
			if tool != "" {
				fixture.WriteFile(t, filepath.Join(bin, "go"), tool)
				if err := os.Chmod(filepath.Join(bin, "go"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			rr := realRunner(failing(t, runA+failA, "exit 1"))
			t.Setenv("PATH", bin)
			v := rr.switched(mutant{N: 1, ID: "a", LimitMs: 60000, Runs: []string{"^(TestA)$"}}, "calc")
			if got := rr.caughtBy(); v != "killed" || len(got) != 0 {
				t.Errorf("%s by %v, want killed by none", v, got)
			}
		})
	}
}

// A child process that outlives the test and holds its output open does not
// hold the helper (#2134).
func TestCaughtByWithAChildAlive(t *testing.T) {
	root := failing(t, runA+failA, "sleep 300 &\necho $! > pid\nexit 1")
	rr := realRunner(root)
	v := rr.switched(mutant{N: 1, ID: "a", LimitMs: 60000, Runs: []string{"^(TestA)$"}}, "calc")
	b, err := os.ReadFile(filepath.Join(root, "calc", "pid"))
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	alive := syscall.Kill(pid, 0)
	_ = syscall.Kill(pid, syscall.SIGKILL)
	if got := rr.caughtBy(); v != "killed" || got["a"] != "TestA" || alive != nil {
		t.Errorf("%s by %v, child: %v; want killed by TestA while the child is alive", v, got, alive)
	}
}

// A run that prints more than the cap has its usual verdict and no name, also
// when a failed test comes after it (#2134).
func TestCaughtByWithTooMuchOutput(t *testing.T) {
	rr := realRunner(failing(t, runA, "head -c 17000000 /dev/zero\nsleep 1\necho\nprintf '\\026--- FAIL: TestA (0.00s)\\n\\026FAIL\\n'\nexit 1"))
	v := rr.switched(mutant{N: 1, ID: "a", LimitMs: 60000, Runs: []string{"^(TestA)$"}}, "calc")
	if got := rr.caughtBy(); v != "killed" || len(got) != 0 {
		t.Errorf("%s by %v, want killed by none", v, got)
	}
}

// A run that prints a little less than the cap of 16 MB has its name (#2134).
func TestCaughtByWithMuchOutput(t *testing.T) {
	rr := realRunner(failing(t, runA, "head -c 16000000 /dev/zero | tr '\\0' x\necho\nprintf '\\026--- FAIL: TestA (0.00s)\\n\\026FAIL\\n'\nexit 1"))
	v := rr.switched(mutant{N: 1, ID: "a", LimitMs: 60000, Runs: []string{"^(TestA)$"}}, "calc")
	if got := rr.caughtBy(); v != "killed" || got["a"] != "TestA" {
		t.Errorf("%s by %v, want killed by TestA", v, got)
	}
}

// While a run goes, its output file is emptied each time it is larger than the
// limit (#2134), so the output cannot fill the disk; at the limit it stays.
func TestBounded(t *testing.T) {
	out, err := os.OpenFile(filepath.Join(t.TempDir(), "out"), os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = out.Close() }()
	size := func() int64 {
		info, err := out.Stat()
		if err != nil {
			t.Fatal(err)
		}
		return info.Size()
	}
	write := func(s string) {
		if _, err := out.WriteString(s); err != nil {
			t.Fatal(err)
		}
	}

	stop := bounded(out, 10)
	write("0123456789")
	if over := stop(); over || size() != 10 {
		t.Errorf("at the limit: over %v, size %d; want it as it is", over, size())
	}

	stop = bounded(out, 10)
	write("0")
	for end := time.Now().Add(10 * time.Second); size() != 0 && time.Now().Before(end); {
		time.Sleep(10 * time.Millisecond)
	}
	if size() != 0 {
		t.Error("over the limit: the file is not emptied while the run goes")
	}
	write("012")
	if over := stop(); !over || size() != 3 {
		t.Errorf("after the cut: over %v, size %d; want true, 3", over, size())
	}

	stop = bounded(out, 2)
	if over := stop(); !over || size() != 0 {
		t.Errorf("over the limit at the end: over %v, size %d; want true, 0", over, size())
	}
}

// An output whose size cannot be read counts as over the limit (#2134): it gives
// no name, and the helper goes on.
func TestBoundedWithoutASize(t *testing.T) {
	out, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	if over := bounded(out, 10)(); !over {
		t.Error("a file that is closed is not over the limit")
	}
}

// A run that a limit ended has no name, also when the binary exited with 1 just
// at the limit (#2134).
func TestFailedInAtALimit(t *testing.T) {
	for name, want := range map[string]outcome{
		"the time limit": {exited: true, code: 1, timedOut: true},
		"the idle cut":   {exited: true, code: 1, idleCut: true},
	} {
		o, test := failedIn(filepath.Join(t.TempDir(), "out"), 1000, func(out *os.File) outcome {
			_, _ = out.WriteString(runA + failA)
			return want
		})
		if o != want || test != "" {
			t.Errorf("%s: %+v, test %q; want %+v and none", name, o, test, want)
		}
	}
}

// The output file of a run starts empty, is gone from its folder while the run
// goes, and is closed after it. Without a file the run still has its outcome,
// and no name (#2134).
func TestFailedIn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out")
	fixture.WriteFile(t, path, "\x16=== RUN   TestOld\n\x16--- FAIL: TestOld (0.00s)\n")
	var file *os.File
	o, test := failedIn(path, 1000, func(out *os.File) outcome {
		file = out
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the file is still there: %v", err)
		}
		_, _ = out.WriteString(runA + failA)
		return outcome{exited: true, code: 1}
	})
	if o.code != 1 || test != "TestA" {
		t.Errorf("code %d, test %q; want 1, TestA", o.code, test)
	}
	if err := file.Close(); !errors.Is(err, os.ErrClosed) {
		t.Errorf("close after the run: %v, want that it is closed", err)
	}

	o, test = failedIn(filepath.Join(path, "none", "out"), 1000, func(out *os.File) outcome {
		if out != nil {
			t.Error("a file in a folder that is not there")
		}
		o, _ := runBinTo(out, t.TempDir(), time.Minute, 0, 0, nil, nil, "sh", "-c", "echo; exit 1")
		return o
	})
	if o.code != 1 || test != "" {
		t.Errorf("without a file: code %d, test %q; want 1 and none", o.code, test)
	}
}

// Only the owner of the output file can read and write it (#2134).
func TestFailedInMode(t *testing.T) {
	failedIn(filepath.Join(t.TempDir(), "out"), 1000, func(out *os.File) outcome {
		info, err := out.Stat()
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != 0o600 {
			t.Errorf("mode %v, want 0600", got)
		}
		return outcome{exited: true}
	})
}

// The output is read from its first byte (#2134). Go's test2json tool takes a
// line without a marker as a report until it has seen a marker, so here the
// first byte decides whether there is a fail event.
func TestFailedInFromTheFirstByte(t *testing.T) {
	_, test := failedIn(filepath.Join(t.TempDir(), "out"), 1000, func(out *os.File) outcome {
		_, _ = out.WriteString("--- FAIL: TestA (0.00s)\nFAIL\n")
		return outcome{exited: true, code: 1}
	})
	if test != "TestA" {
		t.Errorf("test %q, want TestA", test)
	}
}

// A failed test after the output was cut gives no name (#2134): what is left is
// only a part of the output, and the helper does not guess.
func TestFailedInAfterTheCut(t *testing.T) {
	o, test := failedIn(filepath.Join(t.TempDir(), "out"), 100, func(out *os.File) outcome {
		_, _ = out.Write(make([]byte, 101))
		for end := time.Now().Add(time.Minute); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			if info, err := out.Stat(); err == nil && info.Size() == 0 {
				break
			}
		}
		_, _ = out.WriteString(runA + failA)
		return outcome{exited: true, code: 1}
	})
	if o.code != 1 || test != "" {
		t.Errorf("code %d, test %q; want 1 and none", o.code, test)
	}
}

// A mutant with its own build is named too, here with Go's real tools (#2134).
func TestCaughtByOwnBuild(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":                  "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc/calc_test.go":             "package calc\n\nimport \"testing\"\n\nfunc TestNone(t *testing.T) {}\n\nfunc TestAdd(t *testing.T) {\n\tt.Run(\"three\", func(t *testing.T) {\n\t\tif Add(1, 2) != 3 {\n\t\t\tt.Error(\"want 3\")\n\t\t}\n\t})\n}\n",
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Add(a, b int) int { return a - b }\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
	})
	t.Chdir(root)
	rr := realRunner(root)
	v := rr.mutant(mutant{N: 1, ID: "a", LimitMs: 60000, Runs: []string{"^(TestNone|TestAdd)$"}}, nil, "calc")
	if got := rr.caughtBy(); v != "killed" || !maps.Equal(got, map[string]string{"a": "TestAdd"}) {
		t.Errorf("%s by %v, want killed by TestAdd", v, got)
	}
}

// The line of a verdict has the name of the test that caught the mutant
// (#2134), so a run cut at the deadline keeps it.
func TestVerdictLineNamesTheTest(t *testing.T) {
	root := failing(t, runA+failA, "exit 1")
	rr := realRunner(root)
	v := rr.switched(mutant{N: 1, ID: "a", LimitMs: 60000, Runs: []string{"^(TestA)$"}}, "calc")
	rr.verdict(v, raw(`{"ID":"a"}`))
	rr.verdict(v, raw(`{"ID":"b"}`))
	b, _ := os.ReadFile(filepath.Join(root, ".todd-passone", "verdicts.jsonl"))
	want := `{"verdict":"killed","entry":{"ID":"a"},"test":"TestA"}` + "\n" + `{"verdict":"killed","entry":{"ID":"b"}}` + "\n"
	if string(b) != want {
		t.Errorf("verdicts %q, want %q", b, want)
	}
}

// The report has the names that the runner gives (#2134).
func TestRunReportsCaughtBy(t *testing.T) {
	names := map[string]string{"a": "TestA"}
	rep, problem := run([]mutant{{N: 1, ID: "a"}}, []entry{raw(`{"ID":"a"}`)}, "calc", 1, runner{
		mutant:   func(mutant, entry, string) string { return "killed" },
		caughtBy: func() map[string]string { return names },
	})
	if problem != "" || !maps.Equal(rep.CaughtBy, names) {
		t.Errorf("caught by %v, problem %q; want %v", rep.CaughtBy, problem, names)
	}
}
