package golang

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Each test and data set with a pass or fail event has a result (#229),
// keyed by package and name like the coverage map's units. A test the run
// never finished (cut short by the timeout) and the tests of a package whose
// build failed have none.
func TestUnitResults(t *testing.T) {
	stdout := `{"Action":"run","Package":"example.com/calc","Test":"TestAdd"}
{"Action":"pass","Package":"example.com/calc","Test":"TestAdd"}
{"Action":"run","Package":"example.com/calc","Test":"TestSub"}
{"Action":"run","Package":"example.com/calc","Test":"TestSub/neg"}
{"Action":"fail","Package":"example.com/calc","Test":"TestSub/neg"}
{"Action":"run","Package":"example.com/calc","Test":"TestSub/pos"}
{"Action":"pass","Package":"example.com/calc","Test":"TestSub/pos"}
{"Action":"fail","Package":"example.com/calc","Test":"TestSub"}
{"Action":"fail","Package":"example.com/calc"}
{"Action":"run","Package":"example.com/calc/slow","Test":"TestSlow"}
{"Action":"output","Package":"example.com/calc/slow","Test":"TestSlow","Output":"panic: test timed out after 1s\n"}
{"Action":"fail","Package":"example.com/calc/slow"}
{"ImportPath":"example.com/calc/broken [example.com/calc/broken.test]","Action":"build-output","Output":"x.go:3:2: undefined: y\n"}
{"Action":"start","Package":"example.com/calc/broken"}
{"Action":"fail","Package":"example.com/calc/broken","FailedBuild":"example.com/calc/broken [example.com/calc/broken.test]"}
`
	got := unitResults([]byte(stdout))

	want := map[[2]string]bool{
		{"example.com/calc", "TestAdd"}:     true,
		{"example.com/calc", "TestSub"}:     false,
		{"example.com/calc", "TestSub/neg"}: false,
		{"example.com/calc", "TestSub/pos"}: true,
		{"example.com/calc/broken", ""}:     false, // its tests do not build (#221)
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for u, passed := range want {
		if r, ok := got[u]; !ok || r != passed {
			t.Errorf("%v: got %v (has result: %v), want %v", u, r, ok, passed)
		}
	}
}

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
