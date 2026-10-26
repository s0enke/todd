package golang

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A package's tests build with its deps and their test imports' deps; only
// the module's own packages (Match) count (#194).
func TestParseDeps(t *testing.T) {
	stdout := `{"ImportPath": "strings", "Standard": true}
{"ImportPath": "example.com/calc", "Match": ["./..."], "Deps": ["strings"], "TestImports": ["testing"]}
{"ImportPath": "example.com/calc/num", "Match": ["./..."], "Deps": ["example.com/calc", "strings"]}
{"ImportPath": "example.com/calc/other", "Match": ["./..."], "XTestImports": ["example.com/calc/num", "testing"]}
`
	got, err := Go{}.ParseDeps([]byte(stdout))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"example.com/calc":       {"example.com/calc", "strings", "testing"},
		"example.com/calc/num":   {"example.com/calc", "example.com/calc/num", "strings"},
		"example.com/calc/other": {"example.com/calc", "example.com/calc/num", "example.com/calc/other", "strings", "testing"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for p, deps := range want {
		if g := slices.Sorted(slices.Values(got[p])); !slices.Equal(slices.Compact(g), deps) {
			t.Errorf("%s: got %v, want %v", p, g, deps)
		}
	}
}

// With -test, a package's test binary (p.test) lists everything it links,
// also what testing needs (Q66); test variants (p [q.test]) fold back to p
// by ForTest and are no package of their own.
func TestParseDepsTestBinaries(t *testing.T) {
	stdout := `{"ImportPath": "strings", "Standard": true}
{"ImportPath": "testing", "Standard": true, "Deps": ["strings"]}
{"ImportPath": "example.com/calc", "Match": ["./..."]}
{"ImportPath": "example.com/calc [example.com/calc.test]", "Match": ["./..."], "ForTest": "example.com/calc", "Deps": ["testing"]}
{"ImportPath": "example.com/calc.test", "Name": "main", "Deps": ["example.com/calc [example.com/calc.test]", "strings", "testing"]}
`
	got, err := Go{}.ParseDeps([]byte(stdout))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"example.com/calc", "strings", "testing"}
	if len(got) != 1 {
		t.Fatalf("got %v, want only example.com/calc", got)
	}
	if g := slices.Compact(slices.Sorted(slices.Values(got["example.com/calc"]))); !slices.Equal(g, want) {
		t.Errorf("got %v, want %v", g, want)
	}
}

// Go matches -run level by level, so one pattern for units of different
// depths runs more than they are (#183): top-level units share one go test,
// each test with data sets gets its own, at its own depth.
func TestUnitsCommandRun(t *testing.T) {
	for _, c := range []struct {
		name  string
		tests []string
		want  []string
	}{
		{"top-level", []string{"TestB", "TestA"}, []string{"^(TestA|TestB)$"}},
		{"data sets", []string{"TestCorpus/go/b", "TestCorpus/go/a"}, []string{"^(TestCorpus)$/^(go)$/^(a|b)$"}},
		{"top-level and data sets", []string{"TestA", "TestCorpus/go/a"}, []string{"^(TestA)$", "^(TestCorpus)$/^(go)$/^(a)$"}},
		{"data sets of two tests", []string{"TestX/a", "TestCorpus/go/a"}, []string{"^(TestCorpus)$/^(go)$/^(a)$", "^(TestX)$/^(a)$"}},
		{"data sets of two depths in one test", []string{"TestP/a", "TestP/b/c"}, []string{"^(TestP)$/^(a|b)$"}},
		{"quoted", []string{"TestX/a.b"}, []string{`^(TestX)$/^(a\.b)$`}},
		{"whole package", []string{"", "TestA"}, []string{"", "^(TestA)$"}}, // Test "": every test (#194)
		{"whole package twice", []string{"", ""}, []string{""}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var units []lang.Unit
			for _, name := range c.tests {
				units = append(units, lang.Unit{Package: "p", Test: name})
			}
			argv := Go{}.UnitsCommand("1m", units)
			// sh -c <script> sh <pattern>...: one go test per pattern.
			if len(argv) < 4 || argv[0] != "sh" || argv[1] != "-c" || argv[3] != "sh" || !slices.Equal(argv[4:], c.want) {
				t.Errorf("argv %q, want sh -c <script> sh %q", argv, c.want)
			}
		})
	}
}
