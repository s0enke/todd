package golang

import (
	"strings"
	"testing"
)

// An import added to a file that was there runs unnamed (#1957): its package
// runs its init, and a kept test can mean another package by the same name.
// The names the edit adds stay reported beside it.
func TestTestFileEditAnAddedImportRuns(t *testing.T) {
	const (
		one = "package calc\n\nfunc one() int { return 1 }\n"
		old = `package calc

import (
	"testing"
	"text/template"
)

func TestA(t *testing.T) { _ = template.HTMLEscapeString("a") }
`
	)
	for _, c := range []struct {
		name, old, new string
		added          int
	}{
		{"swapped for one of the same name", old, strings.Replace(old, "text/template", "html/template", 1), 0},
		{"added beside a helper", old, strings.Replace(old, "\t\"testing\"\n", "\t\"strings\"\n\t\"testing\"\n", 1) + "\nfunc up() string { return strings.ToUpper(\"a\") }\n", 1},
		{"added to a file of one function", one, strings.Replace(one, "\n\n", "\n\nimport \"strings\"\n\n", 1), 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, err := Go{}.TestFileEdit([]byte(c.old), []byte(c.new))
			if err != nil || e.Other || !e.Runs || len(e.Added) != c.added {
				t.Errorf("got %+v, %v; want Runs, no Other and %d added", e, err, c.added)
			}
		})
	}
}
