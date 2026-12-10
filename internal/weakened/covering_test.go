package weakened

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

const (
	toyAddLine = "\techo $(($1 + $2))"
	toySubLine = "\techo $(($1 - $2))"
	toyCalc    = "add() {\n" + toyAddLine + "\n}\nsub() {\n" + toySubLine + "\n}\n"
	// toyTest's test_sub runs the helper two, on line 9.
	toyTest = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 3 \"$(two)\")\" = 1 ]\n}\ntwo() {\n\techo 2\n}\n"
	// toyMark is in every edit: by it the canned runs see the tree after it.
	// It is code outside the tests, not a comment, so the tree's
	// non-test code changes too, as Go's comment does there.
	toyMark   = ": edited"
	toyEdited = toyMark + "\n"
	toyPkg    = "."
	toyGreen  = "pass test_add\n"
	toyBroken = "build-failed calc.toy\n"
)

var (
	toyAdd = toyRemoved(2, toyAddLine)
	toySub = toyRemoved(5, toySubLine)
	// toyBad does not apply: line 2 is not its line.
	toyBad = toyRemoved(2, "\techo $(($2 + $1))")
)

// toyRemoved is the mutant toy's mutator reports for removing line of
// calc.toy, text.
func toyRemoved(line int, text string) lang.Mutant {
	n := strconv.Itoa(line)
	return lang.Mutant{File: "calc.toy", Line: line, Mutator: "statement/remove", ID: "calc.toy:" + n, Diff: "@@ -" + n + " +" + n + " @@\n-" + text + "\n+:\n"}
}

// The edits of toyTest.
var (
	toyWeakAdd    = strings.Replace(toyTest, "= 5 ]", "!= 0 ]", 1) + toyEdited
	toyNoAdd      = strings.Replace(toyTest, "test_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n", "", 1) + toyEdited
	toyHelper     = strings.Replace(toyTest, "echo 2", "echo $((1 + 1))", 1) + toyEdited
	toyCommentary = toyTest + toyEdited
)

// toyUnit is a unit of calc that ran blocks.
func toyUnit(name string, failed bool, blocks ...lang.Block) lang.Unit {
	return lang.Unit{Package: toyPkg, Test: name, Failed: failed, Ran: blocks}
}

// toyLines is a block of calc.toy.
func toyLines(from, to int) lang.Block { return lang.Block{File: "calc.toy", From: from, To: to} }

// toyCoverage is the map of units, as toy's run prints it: a ran record per
// line of their blocks, then the test's pass or fail record, with the
// unit's package after the test if it is not calc's (see ParseUnits).
func toyCoverage(units ...lang.Unit) string {
	out := ""
	for _, u := range units {
		for _, b := range u.Ran {
			for l := b.From; l <= b.To; l++ {
				out += "ran " + b.File + " " + strconv.Itoa(l) + "\n"
			}
		}
		verdict := "pass"
		if u.Failed {
			verdict = "fail"
		}
		in := ""
		if u.Package != toyPkg {
			in = " " + u.Package
		}
		out += verdict + " " + u.Test + in + "\n"
	}
	return out
}

// toyListed is toy's mutation report listing mutants.
func toyListed(ms ...lang.Mutant) string {
	out := ""
	for _, m := range ms {
		out += "killed " + m.File + " " + strconv.Itoa(m.Line) + " " + strings.TrimPrefix(strings.Split(m.Diff, "\n")[1], "-") + "\n"
	}
	return out
}

// toyCanned is toy with a fingerprint whose runs print canned output instead
// of running the tests. A tree after the edit has edited in calc_test.toy.
// before and after are its coverage maps (mapFails: none), list the
// mutants the mutation run lists; a unit fails if calc.toy lacks one of
// the lines (newline-separated) that catch (before the edit) or catchAfter
// names for its test, so a mutant of that line is in; with once (a file)
// set, a catch before the edit happens only the first time, by chance.
// Each run appends its name to log: map, list, dirty, units+ its tests
// (units+test_add).
type toyCanned struct {
	toy.Toy
	before, after, list, dirty string
	catch, catchAfter          map[string]string
	mapFails, listFails        bool
	log, once                  string
}

func (toyCanned) Fingerprint() []string { return []string{"echo", "toy"} }

// ParseUnits is toy's, with a unit's package after its test in its pass
// or fail record ("pass test_add other"), as Go's map has packages.
func (k toyCanned) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := k.Toy.ParseUnits(stdout)
	for i, u := range m.Units {
		if name, in, ok := strings.Cut(u.Test, " "); ok {
			m.Units[i].Test, m.Units[i].Package = name, in
		}
	}
	return m, err
}

func (k toyCanned) Units(time.Duration, []lang.Unit) *lang.Analysis {
	if k.mapFails {
		return &lang.Analysis{Argv: []string{"sh", "-c", `echo map >> "$1"; exit 1`, "sh", k.log}}
	}
	return &lang.Analysis{Argv: []string{"sh", "-c", `echo map >> "$1"; if grep -qF -- "$2" calc_test.toy; then printf %s "$3"; else printf %s "$4"; fi`, "sh", k.log, toyMark, k.after, k.before}}
}

func (k toyCanned) MutantList(string, []string) ([]string, string) {
	if k.listFails {
		return []string{"sh", "-c", `echo list >> "$1"; exit 1`, "sh", k.log}, "report"
	}
	return []string{"sh", "-c", `echo list >> "$1"; printf %s "$2" > report`, "sh", k.log, k.list}, "report"
}

func (k toyCanned) NamedTestsCommand(time.Duration, []string) []string {
	return []string{"sh", "-c", `echo dirty >> "$1"; printf %s "$2"`, "sh", k.log, k.dirty}
}

const toyUnitsScript = `log=$1; after=; if grep -qF -- "$2" calc_test.toy; then after=1; fi; once=$3; shift 3; names=
while [ $# -gt 0 ]; do
  t=$1; code=$2; [ -n "$after" ] && code=$3; shift 3; names=$names+$t
  a=pass; if [ -n "$code" ] && printf '%s\n' "$code" | grep -qvxF -f calc.toy; then a=fail; fi
  if [ "$a" = fail ] && [ -z "$after" ] && [ -n "$once" ]; then if [ -e "$once" ]; then a=pass; else touch "$once"; fi; fi
  echo "$a $t"
done
echo "units$names" >> "$log"`

func (k toyCanned) runs(units []lang.Unit) []string {
	argv := []string{"sh", "-c", toyUnitsScript, "sh", k.log, toyMark, k.once}
	for _, u := range units {
		argv = append(argv, u.Test, k.catch[u.Test], k.catchAfter[u.Test])
	}
	return argv
}

func (k toyCanned) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.runs(units)
}

func (k toyCanned) FirstFailureCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.runs(units)
}

// toyProject is a committed calc project, with its own cache dir, and the log
// its runs append to.
func toyProject(t *testing.T) (root, log string) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root = fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTest})
	return root, filepath.Join(t.TempDir(), "runs")
}

// subFails is toyCanned whose runs that include test_sub fail to run.
type subFails struct{ toyCanned }

func (k subFails) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	if slices.ContainsFunc(units, func(u lang.Unit) bool { return u.Test == "test_sub" }) {
		return []string{"sh", "-c", "exit 3"}
	}
	return k.toyCanned.UnitsCommand(limit, units)
}

func (k subFails) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.UnitsCommand(limit, units)
}

// A run of the covering tests that fails is a problem, and loses no
// mutant: test_add, weakened, misses add after the edit, and test_sub's run,
// which would judge it, fails.
func TestOfCoveringRunFails(t *testing.T) {
	root, log := toyProject(t)
	both := toyCoverage(toyUnit("test_add", false, toyLines(1, 3)), toyUnit("test_sub", false, toyLines(1, 6)))
	k := subFails{toyCanned{before: both, after: both, list: toyListed(toyAdd, toySub), catch: map[string]string{"test_add": toyAddLine}, log: log}}

	_, lost, problem := Of(k, config(), root, "calc_test.toy", toyWeakAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_add"}: true}})

	if len(lost) != 0 || problem == "" {
		t.Errorf("lost %v, problem %q; want none lost and a problem", ids(lost), problem)
	}
}

// oneLineHelper is toyCanned whose helpers (functions that are not tests)
// are one line long, as Go's func two() int { return 2 } is: a toy
// function spans at least its head and its closing line.
type oneLineHelper struct{ toyCanned }

func (k oneLineHelper) Shape(src []byte) (lang.Shape, error) {
	s, err := k.Toy.Shape(src)
	for name, f := range s.Funcs {
		if !strings.HasPrefix(name, "test_") {
			f.To = f.From
			s.Funcs[name] = f
		}
	}
	return s, err
}

// A changed helper one line long changes the tests that ran that line
// (#224): test_sub ran two's one line, so its catch of sub is lost.
func TestOfChangedOneLineHelper(t *testing.T) {
	root, log := toyProject(t)
	ran := toyCoverage(toyUnit("test_add", false, toyLines(1, 3)), toyUnit("test_sub", false, toyLines(4, 6), lang.Block{File: "calc_test.toy", From: 8, To: 8}))
	k := oneLineHelper{toyCanned{before: ran, after: ran, list: toyListed(toyAdd, toySub), catch: map[string]string{"test_add": toyAddLine, "test_sub": toySubLine}, catchAfter: map[string]string{"test_add": toyAddLine}, log: log}}

	touched, lost, problem := Of(k, config(), root, "calc_test.toy", toyHelper, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_add"}: true, {toyPkg, "test_sub"}: true}})

	if !slices.Equal(touched, []string{"test_sub"}) || !slices.Equal(ids(lost), []string{toySub.ID}) || problem != "" {
		t.Errorf("got %v %v %q; want test_sub touched, sub lost", touched, ids(lost), problem)
	}
}
