package judge

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// Verdict is todd's decision on one proposed file change.
type Verdict struct {
	Verdict string `json:"verdict"` // allow or deny
	Cause   string `json:"cause"`
	Reason  string `json:"reason,omitempty"`
	After   string `json:"after,omitempty"` // an allow's test result after the edit: result or result/cause (#173)
	Start   string `json:"start,omitempty"` // the result of the start that the check made, as After; "" if it made none (#1700)
}

func Allow(cause string) Verdict { return Verdict{Verdict: "allow", Cause: cause} }

// Allowed is an allow whose tests ended in after.
func Allowed(cause string, after State) Verdict {
	v := Allow(cause)
	v.After = after.Word()
	return v
}

// Word is the test result of s as the verdict says it: result or result/cause.
func (s State) Word() string {
	if s.Cause != "" {
		return s.Result.String() + "/" + s.Cause
	}
	return s.Result.String()
}

// WithStart is v as the verdict of a check that made a start with the result
// start ("": it made none).
func (v Verdict) WithStart(start string) Verdict {
	v.Start = start
	if start != "" && v.Verdict == "deny" { // the hint of an allow says it with StartLine
		v.Reason += "\n" + StartLine(start)
	}
	return v
}

// StartLine tells the agent that todd made a start, with its result, and that
// the failures of a red start count (#1703).
func StartLine(start string) string {
	line := "todd made a start: it had not seen the code on disk, so it ran the tests before it judged this edit. Result of the start: " + start + "."
	if start == lang.Red.String() {
		line += " The failures of this tree count: the tree is red until each test passes."
	}
	return line
}

func Denied(cause, reason string) Verdict {
	return Verdict{Verdict: "deny", Cause: cause, Reason: reason}
}

// Problem is the todd-error deny for problem, or no verdict without one.
func Problem(problem string) Verdict {
	if problem == "" {
		return Verdict{}
	}
	return Denied("todd-error", problem)
}

// MaxListed is how many surviving mutants a deny names.
const MaxListed = 10

func OverImplemented(left []lang.Mutant) Verdict {
	if len(left) == 0 {
		return Allowed("red", State{Result: lang.Green})
	}
	return Denied("over-implemented", "this edit does more than the tests demand: no test detects "+listed(left)+": delete that code or first write a test that needs it")
}

// Refactor judges a production edit on a green tree that keeps the tests
// green (#72): left are the mutants no test detects on changed lines.
func Refactor(left []lang.Mutant) Verdict {
	if len(left) == 0 {
		return Allowed("refactor", State{Result: lang.Green})
	}
	return Denied("untested-change", "no test detects "+listed(left)+": first write a test that tells the change apart")
}

// Unrun judges a production edit whose changed statements at lines
// (file:line) no test runs (#260), on a tree that was green before or not.
func Unrun(green bool, lines []string) Verdict {
	list := strings.Join(lines, ", ")
	if green {
		return Denied("untested-change", "no test runs "+list+": first write a test that runs the change")
	}
	return Denied("over-implemented", "this edit does more than the tests demand: no test runs "+list+": delete that code or first write a test that needs it")
}

// RefactorTests judges a green -> green test edit (#12, Q56): missed are
// the mutants the tests after it do not detect, was says which the tests
// before it detected; a mutant in both is lost.
func RefactorTests(missed, was map[lang.Mutant]bool) Verdict {
	var lost []string
	for m := range missed {
		if was[m] {
			lost = append(lost, fmt.Sprintf("%s:%d %s", m.File, m.Line, m.Mutator))
		}
	}
	if len(lost) > 0 {
		slices.Sort(lost)
		return Denied("test-weakened", "after this test edit the tests no longer detect "+strings.Join(lost, ", ")+": keep the checks that detected these mutants")
	}
	return Allowed("refactor", State{Result: lang.Green})
}

// RefactorLost judges the lost mutants of a green -> green test edit,
// confirmed one at a time (#549, Q89): candidates are those the tests after
// the edit miss and detected before, confirmed the first that stood a run
// alone. None confirmed is a refactor step.
func RefactorLost(candidates, confirmed []lang.Mutant) Verdict {
	if len(confirmed) == 0 {
		return Allowed("refactor", State{Result: lang.Green})
	}
	return Denied("test-weakened", "after this test edit the tests no longer detect "+confirmedList(candidates, confirmed)+": keep the checks that detected these mutants")
}

// WeakenedLost denies a test edit that ends red after which no passing test
// catches the confirmed lost mutant, which tests caught before it (Q71), and
// names the candidates it stands for (#549).
func WeakenedLost(tests []string, candidates, confirmed []lang.Mutant) Verdict {
	return Denied("test-weakened", "after this test edit no passing test catches "+confirmedList(candidates, confirmed)+", which "+strings.Join(tests, ", ")+" caught before: keep the check, or change the test once the tree is green")
}

// confirmedList names the one confirmed lost mutant, then the other
// candidates it stands for, which FirstConfirmed did not run (#549): a fix of
// the named one is checked against all of them.
func confirmedList(candidates, confirmed []lang.Mutant) string {
	one := confirmed[0]
	list := fmt.Sprintf("%s:%d %s (confirmed alone)", one.File, one.Line, one.Mutator)
	var others []lang.Mutant
	for _, m := range candidates {
		if m != one {
			others = append(others, m)
		}
	}
	if len(others) > 0 {
		list += ", likely also " + listed(others)
	}
	return list
}

// AddedTests judges an edit that only adds tests, which pass at once (Q58,
// #97): kills are the mutants the new tests detect that no test detected
// before.
func AddedTests(kills []lang.Mutant) Verdict {
	if len(kills) == 0 {
		return Allowed("test-redundant", State{Result: lang.Green})
	}
	v := Allowed("test-added", State{Result: lang.Green})
	v.Reason = "the new tests detect " + listed(kills) + ", which no test detected before"
	return v
}

// Unmutated is v, the verdict on a test edit that no mutant judged
// (TODD_MUTANTS=off, #2261): the reason of an allow with green tests says what
// todd did not check. adds: the edit only adds tests.
func (v Verdict) Unmutated(adds bool) Verdict {
	switch {
	case v.After != lang.Green.String():
	case adds:
		v.Reason = "mutants off: not checked if the new test detects anything new"
	default:
		v.Reason = "mutants off: not checked if this edit weakens a test"
	}
	return v
}

// listed names the first MaxListed of left, in line order.
func listed(left []lang.Mutant) string {
	slices.SortFunc(left, func(a, b lang.Mutant) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Mutator, b.Mutator))
	})
	var named []string
	for _, m := range left[:min(len(left), MaxListed)] {
		named = append(named, fmt.Sprintf("%s:%d %s", m.File, m.Line, m.Mutator))
	}
	list := strings.Join(named, ", ")
	if len(left) > MaxListed {
		list += fmt.Sprintf(" and %d more", len(left)-MaxListed)
	}
	return list
}

// ApplyDiff applies a unified diff (a mutant's diff) to src. Context and
// removed lines must match src.
func ApplyDiff(src, diff string) (string, error) {
	lines := strings.SplitAfter(src, "\n")
	var out []string
	next, inHunk := 0, false // next: first line of src not yet used
	for _, d := range strings.SplitAfter(diff, "\n") {
		switch {
		case strings.HasPrefix(d, "@@ "):
			// Hunk header: @@ -old[,n] +new[,n] @@
			var from int
			if _, err := fmt.Sscanf(strings.Fields(d)[1], "-%d", &from); err != nil {
				return "", fmt.Errorf("hunk header %q", d)
			}
			start := max(from-1, 0)
			if start < next || start > len(lines) {
				return "", fmt.Errorf("hunk out of place: %q", d)
			}
			out = append(out, lines[next:start]...)
			next, inHunk = start, true
		case !inHunk || d == "":
		case d[0] == '+':
			out = append(out, d[1:])
		case d[0] == ' ' || d[0] == '-':
			if next >= len(lines) || lines[next] != d[1:] {
				return "", fmt.Errorf("line %d does not match the diff", next+1)
			}
			if d[0] == ' ' {
				out = append(out, lines[next])
			}
			next++
		default:
			return "", fmt.Errorf("unsupported diff line %q", d)
		}
	}
	return strings.Join(append(out, lines[next:]...), ""), nil
}
