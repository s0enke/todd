package mutation

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// ided is toy with a fingerprint and test ids for the detection map
// (testIDer), as Go has: a test's id is its body and the bodies of the
// package's test helpers, so a changed helper changes every id and a
// comment none.
type ided struct{ fingerprinted }

func (ided) TestIDs(pkg, _ []lang.Shape) map[string]string {
	helpers := ""
	for _, s := range pkg {
		for _, name := range slices.Sorted(maps.Keys(s.Funcs)) {
			if !strings.HasPrefix(name, "test_") {
				helpers += s.Funcs[name].Body
			}
		}
	}
	ids := map[string]string{}
	for _, s := range pkg {
		for name, f := range s.Funcs {
			if strings.HasPrefix(name, "test_") {
				ids[name] = f.Body + helpers
			}
		}
	}
	return ids
}

// removed is the mutant toy's mutator reports for removing line of file,
// text.
func removed(file string, line int, text string) lang.Mutant {
	n := strconv.Itoa(line)
	return lang.Mutant{File: file, Line: line, Mutator: "statement/remove", ID: file + ":" + n, Diff: "@@ -" + n + " +" + n + " @@\n-" + text + "\n+:\n"}
}

// mapped is toy with test ids whose mutation run logs its functions to log
// and reports the canned mutants of those functions (all if none is
// named): killed and survived by function, plus stray and strayKilled,
// survived and killed in every report. With fails it fails.
type mapped struct {
	ided
	killed, escaped map[string][]lang.Mutant
	stray           []lang.Mutant
	strayKilled     []lang.Mutant
	fails           bool
	log             string
}

func (k mapped) Mutation(_ string, funcs []string) ([]string, string) {
	report := ""
	add := func(kind string, ms ...lang.Mutant) {
		for _, m := range ms {
			text := strings.TrimPrefix(strings.Split(m.Diff, "\n")[1], "-")
			report += kind + " " + m.File + " " + strconv.Itoa(m.Line) + " " + text + "\n"
		}
	}
	named := funcs
	if named == nil {
		named = slices.Sorted(maps.Keys(k.killed))
	}
	for _, f := range named {
		add("killed", k.killed[f]...)
		add("survived", k.escaped[f]...)
	}
	add("survived", k.stray...)
	add("killed", k.strayKilled...)
	exit := "0"
	if k.fails {
		exit = "1"
	}
	return []string{"sh", "-c", `echo "mutation+$2" >> "$1"; printf %s "$3" > report; exit $4`, "sh", k.log, strings.Join(funcs, "+"), report, exit}, "report"
}

// MutantReads says that the runs of each mutant read nothing (#2068).
func (k mapped) MutantReads(report []byte) map[string]*lang.Reads { return nothingRead(k, report) }

// nothingRead are the reads of the mutants of report, as l parses it, if no
// run of them read anything (#2068).
func nothingRead(l lang.Language, report []byte) map[string]*lang.Reads {
	killed, _ := l.ParseMutation(report)
	survived, _ := l.ParseSurvivors(report)
	reads := map[string]*lang.Reads{}
	for _, m := range slices.Concat(killed, survived) {
		reads[m.ID] = &lang.Reads{}
	}
	return reads
}
