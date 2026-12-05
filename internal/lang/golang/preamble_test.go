package golang

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// leading puts mode after argv's --todd-run= argument, mutagoRun's
// leading arguments.
func leading(argv []string, mode string) []string {
	i := slices.IndexFunc(argv, func(a string) bool { return strings.HasPrefix(a, "--todd-run=") })
	return slices.Insert(slices.Clone(argv), i+1, mode)
}

// readPreamble reads .todd-preamble.json in root.
func readPreamble(t *testing.T, root string) (testns, ns int64) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, ".todd-preamble.json"))
	if err != nil {
		t.Fatal(err)
	}
	var p struct {
		TestNs int64 `json:"test_ns"`
		Ns     int64
	}
	if err := json.Unmarshal(b, &p); err != nil {
		t.Fatalf("%s: %v", b, err)
	}
	return p.TestNs, p.Ns
}

// fakeClock is a fake date first on PATH: each call prints the next line
// of the file $FAKE_CLOCK. clock writes such a file and gives its env.
func fakeClock(t *testing.T) (clock func(ns ...string) string) {
	t.Helper()
	bin := t.TempDir()
	fake := `#!/bin/sh
n=$(cat "$FAKE_CLOCK.n" 2>/dev/null || echo 0)
echo $((n + 1)) > "$FAKE_CLOCK.n"
sed -n "$((n + 1))p" "$FAKE_CLOCK"
`
	if err := os.WriteFile(filepath.Join(bin, "date"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func(ns ...string) string {
		path := filepath.Join(t.TempDir(), "clock")
		if err := os.WriteFile(path, []byte(strings.Join(ns, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return "FAKE_CLOCK=" + path
	}
}

// mutagoRun's preamble runs once per package (#974): with --todd-prepare
// it times the unmutated tests under a timed limit, runs the self-check
// and writes the tests' time and its own time to .todd-preamble.json,
// without mutago; Go turns the tests' time into the limit (Q84's rule,
// #754). Under todd's own limit it times nothing and writes no tests'
// time. With --todd-checked a shard skips the self-check: the preamble ran
// it. The clock is scripted: start, the timing's start and end, the end.
func TestPreambleModes(t *testing.T) {
	root, ran := wrapperGo(t)
	clock := fakeClock(t)
	timed, _ := Go{}.Mutation("calc", nil)
	limited, _ := Go{}.TestsMutation("calc", nil, []string{"TestAdd"}, 30*time.Second)

	code, out := runWrapped(t, root, leading(timed, "--todd-prepare"), "FAKE_TESTS=true", clock("10000000000", "11000000000", "13000000000", "15000000000"))

	testns, ns := readPreamble(t, root)
	if _, err := os.Stat(ran); code != 0 || err == nil || testns != 2e9 || ns != 5e9 {
		t.Errorf("timed: exit %d, mutago ran %v, tests %d ns, %d ns; want 0, no, tests of 2 s, 5 s\n%s", code, err == nil, testns, ns, out)
	}

	code, out = runWrapped(t, root, leading(limited, "--todd-prepare"), "FAKE_TESTS=true", clock("10000000000", "11000000000"))

	testns, ns = readPreamble(t, root)
	if code != 0 || testns != 0 || ns != 1e9 {
		t.Errorf("todd's limit: exit %d, tests %d ns, %d ns; want 0, no timing, 1 s\n%s", code, testns, ns, out)
	}

	code, out = runWrapped(t, root, leading(limited, "--todd-checked"), "FAKE_TESTS=exit 1", clock("10000000000"))

	b, _ := os.ReadFile(ran)
	if want := "--exec=sh .todd-exec.sh 30 ./calc ^(TestAdd)$"; code != 0 || !slices.Contains(strings.Split(string(b), "\n"), want) {
		t.Errorf("checked: exit %d, go run %q; want mutago with %q, no self-check\n%s", code, b, want, out)
	}
}
