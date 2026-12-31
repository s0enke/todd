package toy

import "strings"

// withoutReads is the mutation report without its records of what the mutant
// runs read (#2197): the tests of the verdicts compare the rest.
func withoutReads(report []byte) string {
	var out strings.Builder
	for line := range strings.Lines(string(report)) {
		switch kind, _, _ := strings.Cut(line, " "); kind {
		case "reads", "read", "listed":
		default:
			out.WriteString(line)
		}
	}
	return out.String()
}
