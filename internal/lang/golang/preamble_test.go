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
func readPreamble(t *testing.T, root string) (limit, alone int, ns int64) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, ".todd-preamble.json"))
	if err != nil {
		t.Fatal(err)
	}
	var p struct {
		Limit, Alone int
		Ns           int64
	}
	if err := json.Unmarshal(b, &p); err != nil {
		t.Fatalf("%s: %v", b, err)
	}
	return p.Limit, p.Alone, p.Ns
}

// mutagoRun's preamble runs once per package (#974): with --todd-prepare
// it times the unmutated tests under a timed limit, runs the self-check
// and writes the limits, a run's and a rerun's (1.5x; 2x + 10 s), and its
// own time to .todd-preamble.json, without mutago. Under todd's own limit
// it times nothing and the rerun keeps that limit. With --todd-checked a
// shard skips the self-check: the preamble ran it.
func TestPreambleModes(t *testing.T) {
	root, ran := wrapperGo(t)
	timed, _ := Go{}.Mutation("calc", nil)
	limited, _ := Go{}.TestsMutation("calc", nil, []string{"TestAdd"}, 30*time.Second)

	code, out := runWrapped(t, root, leading(timed, "--todd-prepare"), "FAKE_TESTS=sleep 2")

	limit, alone, ns := readPreamble(t, root)
	if _, err := os.Stat(ran); code != 0 || err == nil || limit != 4 || alone != 15 || ns < 4e9 {
		t.Errorf("timed: exit %d, mutago ran %v, limits %d/%d, %d ns; want 0, no, 4/15, >= 4 s (timing and self-check)\n%s", code, err == nil, limit, alone, ns, out)
	}

	code, out = runWrapped(t, root, leading(limited, "--todd-prepare"), "FAKE_TESTS=sleep 1")

	limit, alone, ns = readPreamble(t, root)
	if code != 0 || limit != 30 || alone != 30 || ns >= 19e8 {
		t.Errorf("todd's limit: exit %d, limits %d/%d, %d ns; want 0, 30/30, under 1.9 s (only the self-check)\n%s", code, limit, alone, ns, out)
	}

	code, out = runWrapped(t, root, leading(limited, "--todd-checked"), "FAKE_TESTS=exit 1")

	b, _ := os.ReadFile(ran)
	if want := "--exec=sh .todd-exec.sh 30 ./calc ^(TestAdd)$"; code != 0 || !slices.Contains(strings.Split(string(b), "\n"), want) {
		t.Errorf("checked: exit %d, go run %q; want mutago with %q, no self-check\n%s", code, b, want, out)
	}
}
