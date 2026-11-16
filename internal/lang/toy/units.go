package toy

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// ran prints a "ran <file> <lines>" record for each production .toy file.
const ran = `for f in *.toy; do
	case "$f" in *_test.toy) continue ;; esac
	[ -e "$f" ] && echo "ran $f $(grep -c '' "$f")"
done`

// Units is the coverage map's run: the ran records, then the test runner
// for every test, or only for the tests of only.
func (Toy) Units(limit time.Duration, only []lang.Unit) *lang.Analysis {
	argv := []string{"sh", "-c", ran + "\n" + run, "sh"}
	for _, u := range only {
		argv = append(argv, u.Test)
	}
	return &lang.Analysis{Argv: argv}
}

// ParseUnits reads the coverage map's run. Coverage is coarse on purpose: a
// toy test sources the production files, so each test counts as running
// every line of each of them. All tests are of package ".". A build-failed
// record is an error: the run built no map.
func (Toy) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m := lang.CoverageMap{Packages: map[string]string{".": "."}}
	var blocks []lang.Block
	for line := range strings.Lines(string(stdout)) {
		kind, rest, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		switch kind {
		case "build-failed":
			return lang.CoverageMap{}, errors.New("toy file does not build: " + rest)
		case "ran":
			file, lines, _ := strings.Cut(rest, " ")
			to, _ := strconv.Atoi(lines)
			blocks = append(blocks, lang.Block{File: file, From: 1, To: to})
		case "pass", "fail":
			m.Units = append(m.Units, lang.Unit{Package: ".", Test: rest, Ran: blocks, Failed: kind == "fail"})
		}
	}
	return m, nil
}
