package functionkey

import (
	"maps"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// listed is toy whose shape has imports: a line "import x".
type listed struct{ toy.Toy }

func (listed) Shape(src []byte) (lang.Shape, error) {
	s, err := toy.Toy{}.Shape(src)
	for line := range strings.Lines(string(src)) {
		if strings.HasPrefix(line, "import ") {
			s.Imports += line
			s.Skeleton = strings.ReplaceAll(s.Skeleton, line, "")
		}
	}
	return s, err
}

const (
	// add is on lines 7 to 10, sub on lines 15 to 17.
	calcSrc = "import x\nrate=1\n# four above\n# three above\n\n\nadd() {\n\t# sum\n\techo $(($1 + $2))\n}\n\n\n# three below\n# four below\nsub() {\n\techo $(($1 - $2))\n}\n"
	libSrc  = "used() {\n\techo 1\n}\nunused() {\n\techo 2\n}\n"
)

func srcs() map[string]string {
	return map[string]string{"calc/calc.toy": calcSrc, "lib/lib.toy": libSrc}
}

var (
	add    = lang.Function{File: "calc/calc.toy", Name: "add"}
	sub    = lang.Function{File: "calc/calc.toy", Name: "sub"}
	used   = lang.Function{File: "lib/lib.toy", Name: "used"}
	unused = lang.Function{File: "lib/lib.toy", Name: "unused"}
	helper = lang.Function{File: "calc/calc_test.toy", Name: "helper"}
)

func calls() map[string]map[lang.Function]bool {
	return map[string]map[lang.Function]bool{
		"test_add": {add: true, used: true, helper: true},
		"test_sub": {sub: true},
	}
}

func units() []lang.Unit {
	return []lang.Unit{
		{Package: "calc", Test: "test_add", Ran: []lang.Block{{File: "calc/calc.toy", From: 9, To: 9}, {File: "lib/lib.toy", From: 2, To: 2}, {File: "calc/calc_test.toy", From: 1, To: 9}}},
		{Package: "calc", Test: "test_sub", Ran: []lang.Block{{File: "calc/calc.toy", From: 2, To: 2}, {File: "calc/calc.toy", From: 16, To: 16}}},
	}
}

func held(path string) bool { return path == "calc/calc_test.toy" }

func of(t *testing.T, srcs map[string]string, calls map[string]map[lang.Function]bool) Package {
	t.Helper()
	p, why := Of(listed{}, "calc", srcs, calls)
	if why != "" {
		t.Fatal(why)
	}
	return p
}

// changed is srcs with old replaced by now in file.
func changed(t *testing.T, file, old, now string) map[string]string {
	t.Helper()
	out := srcs()
	if strings.Count(out[file], old) != 1 {
		t.Fatalf("%q is not once in %s", old, file)
	}
	out[file] = strings.Replace(out[file], old, now, 1)
	return out
}

func TestKey(t *testing.T) {
	was, why := of(t, srcs(), calls()).Key("add")
	if was == "" || why != "" {
		t.Fatalf("Key = %q, %q", was, why)
	}
	more := srcs()
	more["lib/more.toy"] = "more() {\n\techo 3\n}\n"
	for _, c := range []struct {
		name string
		srcs map[string]string
		same bool
	}{
		{"nothing", srcs(), true},
		{"the body of a linked function", changed(t, "lib/lib.toy", "echo 1", "echo 9"), true},
		{"a line four above", changed(t, "calc/calc.toy", "# four above", "# other"), true},
		{"a line three above", changed(t, "calc/calc.toy", "# three above", "# other"), false},
		{"a line three below", changed(t, "calc/calc.toy", "# three below", "# other"), false},
		{"a line four below", changed(t, "calc/calc.toy", "# four below", "# other"), true},
		{"a comment in the mutated function", changed(t, "calc/calc.toy", "# sum", "# other"), false},
		{"a line added above", changed(t, "calc/calc.toy", "# four above", "#\n# four above"), false},
		{"code outside functions", changed(t, "calc/calc.toy", "rate=1", "rate=2"), false},
		{"an import", changed(t, "calc/calc.toy", "import x", "import y"), false},
		{"a linked function renamed", changed(t, "lib/lib.toy", "unused()", "other()"), false},
		{"a linked function added", changed(t, "lib/lib.toy", "unused()", "new() {\n}\nunused()"), false},
		{"a linked file added", more, false},
	} {
		now, why := of(t, c.srcs, calls()).Key("add")
		if why != "" || (now == was) != c.same {
			t.Errorf("%s: same key %v, want %v (%s)", c.name, now == was, c.same, why)
		}
	}
}

// The function is the whole file: no line is above or below it.
func TestKeyOfFunctionAtTheEnds(t *testing.T) {
	p := of(t, map[string]string{"calc/one.toy": "one() {\n\techo 1\n}\n"}, nil)
	if key, why := p.Key("one"); key == "" || why != "" {
		t.Errorf("Key = %q, %q", key, why)
	}
}

// The first line of the file is in the key if it is next to the function.
func TestKeyHoldsTheFirstLine(t *testing.T) {
	key := func(first string) string {
		k, _ := of(t, map[string]string{"calc/one.toy": first + "\none() {\n\techo 1\n}\n"}, nil).Key("one")
		return k
	}
	if key("# a") == key("# b") {
		t.Error("the key does not hold the first line")
	}
}

// A function of the same name in another folder is not the mutated one.
func TestKeyOfFunctionInOtherFolder(t *testing.T) {
	if key, why := of(t, srcs(), calls()).Key("used"); key != "" || why != "function used is in no file" {
		t.Errorf("Key = %q, %q", key, why)
	}
}

func TestOfFileThatDoesNotParse(t *testing.T) {
	if _, why := Of(listed{}, "calc", changed(t, "lib/lib.toy", "echo 2\n}\n", "echo 2\n"), calls()); why != "file lib/lib.toy does not parse" {
		t.Errorf("why = %q", why)
	}
}

func TestDigests(t *testing.T) {
	both := []string{"test_add", "test_sub"}
	was, why := of(t, srcs(), calls()).Digests(both, units(), held)
	if len(was) != 2 || was["test_add"] == was["test_sub"] || why != "" {
		t.Fatalf("Digests = %v, %q", was, why)
	}
	// A pure test add: the new test is chosen too, and it alone calls unused.
	withNew := calls()
	withNew["test_new"] = map[lang.Function]bool{add: true, unused: true}
	ran := append(units(), lang.Unit{Package: "calc", Test: "test_new", Ran: []lang.Block{{File: "lib/lib.toy", From: 5, To: 5}}})
	for _, c := range []struct {
		name             string
		srcs             map[string]string
		calls            map[string]map[lang.Function]bool
		tests            []string
		sameAdd, sameSub bool
	}{
		{"nothing", srcs(), calls(), both, true, true},
		{"a function that no test could call", changed(t, "lib/lib.toy", "echo 2", "echo 9"), calls(), both, true, true},
		{"a function that one test could call", changed(t, "lib/lib.toy", "echo 1", "echo 9"), calls(), both, false, true},
		{"a new test that is not chosen", srcs(), withNew, both, true, true},
		{"a new test that is chosen", srcs(), withNew, append(both, "test_new"), true, true},
	} {
		now, why := of(t, c.srcs, c.calls).Digests(c.tests, ran, held)
		if why != "" || (now["test_add"] == was["test_add"]) != c.sameAdd || (now["test_sub"] == was["test_sub"]) != c.sameSub {
			t.Errorf("%s: Digests = %v, %q, was %v", c.name, now, why, was)
		}
		if len(now) != len(c.tests) {
			t.Errorf("%s: %d digests, want %d", c.name, len(now), len(c.tests))
		}
	}
}

// A subtest has the digest of its test.
func TestDigestsOfSubtest(t *testing.T) {
	got, why := of(t, srcs(), calls()).Digests([]string{"test_add", "test_add/one"}, units(), held)
	if why != "" || got["test_add/one"] == "" || got["test_add/one"] != got["test_add"] {
		t.Errorf("Digests = %v, %q", got, why)
	}
}

func TestDigestsUnknown(t *testing.T) {
	with := func(f lang.Function) map[string]map[lang.Function]bool {
		out := calls()
		out["test_add"] = maps.Clone(out["test_add"])
		out["test_add"][f] = true
		return out
	}
	ran := func(b lang.Block) []lang.Unit {
		return append(units(), lang.Unit{Package: "calc", Test: "test_add/one", Ran: []lang.Block{b}})
	}
	for _, c := range []struct {
		test  string
		calls map[string]map[lang.Function]bool
		units []lang.Unit
		why   string
	}{
		{"test_gone", calls(), units(), "test test_gone is not listed"},
		{"test_add", calls(), units()[1:], "test test_add has no unit in the coverage map"},
		{"test_add", calls(), ran(lang.Block{File: "lib/lib.toy", From: 6, To: 7}), "test test_add ran function unused of lib/lib.toy, which it could not call"},
		{"test_add", calls(), ran(lang.Block{File: "lib/lib.toy", From: 3, To: 4}), "test test_add ran function unused of lib/lib.toy, which it could not call"},
		{"test_add", calls(), ran(lang.Block{File: "far/far.toy", From: 1, To: 1}), "test test_add ran file far/far.toy, which is not linked"},
		{"test_add", with(lang.Function{File: "far/far.toy", Name: "far"}), units(), "test test_add could call function far of far/far.toy, which no linked file has"},
		{"test_add", with(lang.Function{File: "lib/lib.toy", Name: "gone"}), units(), "test test_add could call function gone of lib/lib.toy, which no linked file has"},
	} {
		if got, why := of(t, srcs(), c.calls).Digests([]string{c.test}, c.units, held); got != nil || why != c.why {
			t.Errorf("Digests = %v, %q, want %q", got, why, c.why)
		}
	}
}

func TestCould(t *testing.T) {
	p := of(t, srcs(), calls())
	for _, c := range []struct {
		test, name string
		want       bool
	}{
		{"test_add", "add", true},
		{"test_add/one", "add", true},
		{"test_sub", "add", false},
		{"test_add", "used", false}, // of another folder
		{"test_gone", "add", false},
	} {
		if got := p.Could(c.test, c.name); got != c.want {
			t.Errorf("Could(%s, %s) = %v", c.test, c.name, got)
		}
	}
}
