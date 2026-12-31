package toy

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// Units is the coverage map's run: the test runner, traced, for every
// test if only is nil, or only for the tests of only (all of them for a unit
// of the whole package); none if it is empty, but the packages still build.
func (Toy) Units(limit time.Duration, only []lang.Unit) *lang.Analysis {
	tests, _ := testsOf(only)
	if only != nil && len(only) == 0 {
		tests = []string{""} // a name no test has
	}
	return &lang.Analysis{Argv: append([]string{"bash", "-c", "toy_trace=1\n" + trace + "\n" + run, "bash"}, tests...)}
}

// ParseUnits reads the coverage map's run: a test ran the lines of the ran
// records before its pass, fail or panic record (a panic is a failed unit,
// #815), for the time of its took record. It read the files of its read
// records and listed the dirs of its listed ones; with an untold record,
// what it read is unknown (#1391).
// A test is of the package of the last package record before it, "." (the
// root) before any; each package record lists its dir as a package (#769).
// A build-failed record is an error: the run built no map.
func (Toy) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m := lang.CoverageMap{Packages: map[string]string{".": "."}}
	pkg := "."
	var blocks []lang.Block
	var took time.Duration
	read := &lang.Reads{}
	untold := false
	for line := range strings.Lines(string(stdout)) {
		kind, rest, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		switch kind {
		case "build-failed":
			return lang.CoverageMap{}, fmt.Errorf("toy %w: %s", lang.ErrNoBuild, rest)
		case "package":
			pkg = rest
			m.Packages[rest] = rest
		case "ran":
			file, n, _ := strings.Cut(rest, " ")
			l, _ := strconv.Atoi(n)
			blocks = append(blocks, lang.Block{File: file, From: l, To: l})
		case "read":
			read.Files = append(read.Files, rest)
		case "listed":
			read.Dirs = append(read.Dirs, rest)
		case "untold":
			untold = true
		case "took":
			us, _ := strconv.Atoi(rest)
			took = time.Duration(us) * time.Microsecond
		case "pass", "fail", "panic":
			if untold {
				read = nil
			}
			broke := ""
			if kind == "panic" { // no check failed (#2096)
				broke = kind
			}
			m.Units = append(m.Units, lang.Unit{Package: pkg, Test: rest, Ran: blocks, Failed: kind != "pass", Elapsed: took, Read: read, Broke: broke})
			blocks, read, untold = nil, &lang.Reads{}, false
		}
	}
	return m, nil
}
