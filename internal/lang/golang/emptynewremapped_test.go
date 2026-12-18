package golang

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A test file whose positions a line directive remaps is other, whatever
// form the directive takes or wherever it stands: the helpers' lines then
// can't be read (tech lead on roborev 1597, #1538). Fail closed.
func TestTestFileEditLineDirectiveRemaps(t *testing.T) {
	for name, src := range map[string]string{
		"block form at top level": "package calc\n/*line generated.go:100*/\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {}\n",
		"inside a helper":         "package calc\n\nimport \"testing\"\n\nfunc sum(a, b int) int {\n//line generated.go:1\n\treturn a + b\n}\n\nfunc TestSub(t *testing.T) {}\n",
		"before a helper's brace": "package calc\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {}\n\nfunc sum(a, b int) int {\n\treturn a + b /*line generated.go:1*/ }\n", // only its end moves (roborev 1600)
		"a pair around func":      "package calc\n\nimport \"testing\"\n\n/*line :99:1*/func /*line :5:34*/sum() int { return 1 }\n\nfunc TestSub(t *testing.T) {}\n",            // only its start moves (roborev 1603)
	} {
		for side, e := range map[string]func() (lang.TestFileEdit, error){
			"deleted": func() (lang.TestFileEdit, error) { return Go{}.TestFileEdit([]byte(src), nil) },
			"new":     func() (lang.TestFileEdit, error) { return Go{}.TestFileEdit(nil, []byte(src)) },
		} {
			if e, err := e(); err != nil || !e.Other {
				t.Errorf("%s, %s: got other %v (%v), want other", name, side, e.Other, err)
			}
		}
	}
}
