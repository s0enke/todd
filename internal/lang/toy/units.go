package toy

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// trace sets up the coverage map's run: tracing, in a test's subshell,
// writes bash's trace of it to its own file; traced, after it, turns that
// file into a "ran <file> <line>" record per line of a .toy file it ran,
// and prints a "took <microseconds>" record of the test's run.
const trace = `PS4='+${BASH_SOURCE}:${LINENO} '
toy_trace=.todd-toy-trace
mkdir -p "$toy_trace"
tracing() { exec 3>"$toy_trace/$t"; BASH_XTRACEFD=3; set -x; }
traced() { sed -n 's|^++*\(\./\)\{0,1\}\([^: ]*\.toy\):\([0-9]*\) .*|ran \2 \3|p' "$toy_trace/$t" | sort -u; echo "took $((${EPOCHREALTIME/./} - ${s/./}))"; }`

// Units is the coverage map's run: the test runner, traced, for every
// test, or only for the tests of only (all of them for a unit of the
// whole package).
func (Toy) Units(limit time.Duration, only []lang.Unit) *lang.Analysis {
	tests, _ := testsOf(only)
	return &lang.Analysis{Argv: append([]string{"bash", "-c", trace + "\n" + run, "bash"}, tests...)}
}

// ParseUnits reads the coverage map's run: a test ran the lines of the ran
// records before its pass, fail or panic record (a panic is a failed unit,
// #815), for the time of its took record.
// A test is of the package of the last package record before it, "." (the
// root) before any; each package record lists its dir as a package (#769).
// A build-failed record is an error: the run built no map.
func (Toy) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m := lang.CoverageMap{Packages: map[string]string{".": "."}}
	pkg := "."
	var blocks []lang.Block
	var took time.Duration
	for line := range strings.Lines(string(stdout)) {
		kind, rest, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		switch kind {
		case "build-failed":
			return lang.CoverageMap{}, errors.New("toy file does not build: " + rest)
		case "package":
			pkg = rest
			m.Packages[rest] = rest
		case "ran":
			file, n, _ := strings.Cut(rest, " ")
			l, _ := strconv.Atoi(n)
			blocks = append(blocks, lang.Block{File: file, From: l, To: l})
		case "took":
			us, _ := strconv.Atoi(rest)
			took = time.Duration(us) * time.Microsecond
		case "pass", "fail", "panic":
			m.Units = append(m.Units, lang.Unit{Package: pkg, Test: rest, Ran: blocks, Failed: kind != "pass", Elapsed: took})
			blocks = nil
		}
	}
	return m, nil
}
