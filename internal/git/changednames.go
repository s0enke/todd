package git

import "strings"

// changedNames is listNames with false for an error.
func changedNames(root, rev string, diffOpts ...string) (names []string, ok bool) {
	names, err := listNames(root, rev, diffOpts...)
	return names, err == nil
}

// listNames are the files git's diff against rev names (with diffOpts),
// and the untracked ones it does not ignore, slash-separated and relative to
// root. The error is of the first git command that failed, with git's
// message; the names of a failed command are left out.
func listNames(root, rev string, diffOpts ...string) (names []string, first error) {
	var out []byte
	for _, args := range [][]string{
		append(append([]string{"diff", "--name-only", "-z"}, diffOpts...), rev),
		{"ls-files", "--others", "--exclude-standard", "-z"},
	} {
		b, err := run(command(root, args...))
		out = append(out, b...) // none of a failed command
		if first == nil {
			first = err
		}
	}
	return strings.FieldsFunc(string(out), func(c rune) bool { return c == 0 }), first
}
