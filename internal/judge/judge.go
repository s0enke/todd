package judge

import (
	"fmt"
	"sort"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// Verdict is todd's decision on one proposed file change.
type Verdict struct {
	Verdict string `json:"verdict"` // allow or deny
	Cause   string `json:"cause"`
	Reason  string `json:"reason,omitempty"`
}

func Allow(cause string) Verdict { return Verdict{"allow", cause, ""} }

func Denied(cause, reason string) Verdict { return Verdict{"deny", cause, reason} }

// MaxListed is how many surviving mutants a deny names.
const MaxListed = 10

func OverImplemented(left []lang.Mutant) Verdict {
	if len(left) == 0 {
		return Allow("red")
	}
	return Denied("over-implemented", "this edit does more than the tests demand: no test detects "+listed(left)+": delete that code or first write a test that needs it")
}

// Refactor judges a production edit on a green tree that keeps the tests
// green (#72): left are the mutants no test detects on changed lines.
func Refactor(left []lang.Mutant) Verdict {
	if len(left) == 0 {
		return Allow("refactor")
	}
	return Denied("untested-change", "no test detects "+listed(left)+": first write a test that tells the change apart")
}

// listed names the first MaxListed of left, in line order.
func listed(left []lang.Mutant) string {
	sort.Slice(left, func(i, j int) bool {
		if left[i].Line != left[j].Line {
			return left[i].Line < left[j].Line
		}
		return left[i].Mutator < left[j].Mutator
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
