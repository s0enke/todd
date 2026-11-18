package todd_test

import (
	"os"
	"strings"
	"testing"
)

// Plumbing tests run `todd check` in-process (#174, Q65) on a temp git repo
// with a Go fixture project and the real tools: runs, processes, timeouts,
// TODD_EXEC, test selection, mutation passes. Which verdict a change gets is
// the corpus's job (corpus_test.go); the helpers are in e2e_test.go.

// timeouts takes every "timeout" out of v (decoded JSON) and returns them,
// in seconds.
func timeouts(v any) (s []float64) {
	switch v := v.(type) {
	case map[string]any:
		if t, ok := v["timeout"].(float64); ok {
			s = append(s, t)
			delete(v, "timeout")
		}
		for _, w := range v {
			s = append(s, timeouts(w)...)
		}
	case []any:
		for _, w := range v {
			s = append(s, timeouts(w)...)
		}
	}
	return s
}

// marks counts the lines in the file at path; none if it is missing.
func marks(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return strings.Count(string(b), "\n")
}
