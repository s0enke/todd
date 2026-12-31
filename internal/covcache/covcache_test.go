package covcache

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// cached: calc.go holds Add (lines 3-5) and Sub (7-9); TestAdd ran Add,
// TestSub ran Sub, both in calc_test.go. Package calc/sub lives in sub.
func cached() covermap.Cache {
	return covermap.Cache{
		Tree: covermap.Tree{
			Files: map[string]string{"calc.go": "h1", "calc_test.go": "t1", "README": "r1", "sub/sub_test.go": "u1"},
			Shapes: map[string]lang.Shape{"calc.go": {Skeleton: "s1", Funcs: map[string]lang.Func{
				"Add": {Body: "add1", From: 3, To: 5},
				"Sub": {Body: "sub1", From: 7, To: 9},
			}}},
			Tests: map[string]covermap.TestFile{"calc_test.go": {NonTests: "n1", Tests: map[string]string{"TestAdd": "ta1", "TestSub": "ts1"}}},
		},
		Map: lang.CoverageMap{Units: []lang.Unit{
			{Package: "calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}}},
			{Package: "calc", Test: "TestSub", Ran: []lang.Block{{File: "calc.go", From: 8, To: 8}}},
		}, Packages: map[string]string{"calc": ".", "calc/sub": "sub"}},
	}
}

func TestStale(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*covermap.Tree)
		stale  []string
		all    bool
	}{
		{"nothing changed", func(*covermap.Tree) {}, nil, false},
		{"Sub's body", func(n *covermap.Tree) {
			n.Files["calc.go"] = "h2"
			n.Shapes["calc.go"].Funcs["Sub"] = lang.Func{Body: "sub2", From: 7, To: 10}
		}, []string{"calc:TestSub"}, false},
		// Outside function bodies (types, vars): every unit that
		// ran code of the package (#192).
		{"skeleton", func(n *covermap.Tree) {
			n.Files["calc.go"] = "h2"
			n.Shapes["calc.go"] = lang.Shape{Skeleton: "s2", Funcs: n.Shapes["calc.go"].Funcs}
		}, []string{"calc:TestAdd", "calc:TestSub"}, false},
		// A test file whose tests alone changed: the units of those tests
		// (#227).
		{"one test's body", func(n *covermap.Tree) {
			n.Files["calc_test.go"] = "t2"
			n.Tests["calc_test.go"].Tests["TestAdd"] = "ta2"
		}, []string{"calc:TestAdd"}, false},
		{"new test", func(n *covermap.Tree) {
			n.Files["calc_test.go"] = "t2"
			n.Tests["calc_test.go"].Tests["TestMul"] = "tm1"
		}, []string{"calc:TestMul"}, false},
		// A test gone re-runs nothing: Gone names it (Q90). The changed and
		// new tests beside it re-run by name; other code changed, the
		// package whole.
		{"test gone", func(n *covermap.Tree) {
			n.Files["calc_test.go"] = "t2"
			delete(n.Tests["calc_test.go"].Tests, "TestSub")
		}, nil, false},
		{"test gone, one changed, one new", func(n *covermap.Tree) {
			n.Files["calc_test.go"] = "t2"
			delete(n.Tests["calc_test.go"].Tests, "TestSub")
			n.Tests["calc_test.go"].Tests["TestAdd"] = "ta2"
			n.Tests["calc_test.go"].Tests["TestMul"] = "tm1"
		}, []string{"calc:TestAdd", "calc:TestMul"}, false},
		{"test gone and other code", func(n *covermap.Tree) {
			changeHelpers(n, "calc_test.go")
			delete(n.Tests["calc_test.go"].Tests, "TestSub")
		}, []string{"calc:"}, false},
		// Test files with other changes (helpers, imports) and other files:
		// the package of their dir (the longest match) re-runs whole (Test "").
		{"test file", func(n *covermap.Tree) { changeHelpers(n, "calc_test.go") }, []string{"calc:"}, false},
		{"other file", func(n *covermap.Tree) { n.Files["README"] = "r2" }, []string{"calc:"}, false},
		{"new file", func(n *covermap.Tree) { n.Files["data.txt"] = "d1" }, []string{"calc:"}, false},
		{"file gone", func(n *covermap.Tree) { delete(n.Files, "README") }, []string{"calc:"}, false},
		{"file of a package below", func(n *covermap.Tree) { n.Files["sub/sub_test.go"] = "u2" }, []string{"calc/sub:"}, false},
		{"file below a package", func(n *covermap.Tree) { n.Files["sub/testdata/in.txt"] = "i1" }, []string{"calc/sub:"}, false},
		{"files of two packages", func(n *covermap.Tree) {
			changeHelpers(n, "calc_test.go")
			n.Files["sub/sub_test.go"] = "u2"
		}, []string{"calc:", "calc/sub:"}, false},
		{"test file and body of one package", func(n *covermap.Tree) {
			changeHelpers(n, "calc_test.go")
			n.Files["calc.go"] = "h2"
			n.Shapes["calc.go"].Funcs["Sub"] = lang.Func{Body: "sub2", From: 7, To: 10}
		}, []string{"calc:"}, false},
		// New code no unit ran: nothing to re-run (its callers changed, #192).
		{"new production file", func(n *covermap.Tree) {
			n.Files["mul.go"] = "m1"
			n.Shapes["mul.go"] = lang.Shape{Funcs: map[string]lang.Func{"Mul": {Body: "mul1", From: 3, To: 5}}}
		}, nil, false},
		{"new func", func(n *covermap.Tree) {
			n.Files["calc.go"] = "h2"
			n.Shapes["calc.go"].Funcs["Mul"] = lang.Func{Body: "mul1", From: 11, To: 13}
		}, nil, false},
		// New code that may run with no changed caller (a method through an
		// interface, an init): like a skeleton change (#194).
		{"new implicit func", func(n *covermap.Tree) {
			n.Files["calc.go"] = "h2"
			n.Shapes["calc.go"].Funcs["C.String"] = lang.Func{Body: "str1", From: 11, To: 13, Implicit: true}
		}, []string{"calc:TestAdd", "calc:TestSub"}, false},
		// Gone code: the units that ran it; a whole file also takes its
		// types and vars, like a skeleton change.
		{"func gone", func(n *covermap.Tree) {
			n.Files["calc.go"] = "h2"
			delete(n.Shapes["calc.go"].Funcs, "Sub")
		}, []string{"calc:TestSub"}, false},
		{"func renamed", func(n *covermap.Tree) {
			n.Files["calc.go"] = "h2"
			delete(n.Shapes["calc.go"].Funcs, "Sub")
			n.Shapes["calc.go"].Funcs["Minus"] = lang.Func{Body: "sub1", From: 7, To: 9}
		}, []string{"calc:TestSub"}, false},
		{"production file gone", func(n *covermap.Tree) {
			delete(n.Files, "calc.go")
			delete(n.Shapes, "calc.go")
		}, []string{"calc:TestAdd", "calc:TestSub"}, false},
		// A production file in a dir no package has: a new package, run
		// whole; its path follows from a known package's (#192).
		{"new package", func(n *covermap.Tree) {
			n.Files["mul/mul.go"] = "m1"
			n.Shapes["mul/mul.go"] = lang.Shape{Funcs: map[string]lang.Func{"Mul": {Body: "mul1", From: 3, To: 5}}}
		}, []string{"calc/mul:"}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			old := cached()
			now := cached().Tree
			c.change(&now)
			stale, all := StaleThrough(old, now, "", nil)
			var got []string
			for _, u := range stale {
				got = append(got, u.Package+":"+u.Test)
			}
			if all != c.all || !slices.Equal(got, c.stale) {
				t.Errorf("got %v all=%v, want %v all=%v", got, all, c.stale, c.all)
			}
		})
	}
}

// A test moved to another test file of its package re-runs by name there
// (Q90): neither file re-runs the package.
func TestStaleTestMoved(t *testing.T) {
	old := cached()
	old.Tree.Files["more_test.go"] = "m1"
	old.Tree.Tests["more_test.go"] = covermap.TestFile{NonTests: "n2", Tests: map[string]string{}}
	now := cached().Tree
	now.Files["calc_test.go"] = "t2"
	delete(now.Tests["calc_test.go"].Tests, "TestSub")
	now.Files["more_test.go"] = "m2"
	now.Tests["more_test.go"] = covermap.TestFile{NonTests: "n2", Tests: map[string]string{"TestSub": "ts1"}}

	stale, all := StaleThrough(old, now, "", nil)

	var got []string
	for _, u := range stale {
		got = append(got, u.Package+":"+u.Test)
	}
	if all || !slices.Equal(got, []string{"calc:TestSub"}) {
		t.Errorf("got %v all=%v, want [calc:TestSub]", got, all)
	}
}

// A test gone from its package is gone (Q90); one moved to another file of
// the package is not.
func TestGone(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*covermap.Tree)
		gone   []string
	}{
		{"nothing changed", func(*covermap.Tree) {}, nil},
		{"test gone", func(n *covermap.Tree) {
			delete(n.Tests["calc_test.go"].Tests, "TestSub")
		}, []string{"calc:TestSub"}},
		{"test moved", func(n *covermap.Tree) {
			delete(n.Tests["calc_test.go"].Tests, "TestSub")
			n.Tests["more_test.go"] = covermap.TestFile{Tests: map[string]string{"TestSub": "ts1"}}
		}, nil},
		{"test moved to another package", func(n *covermap.Tree) {
			delete(n.Tests["calc_test.go"].Tests, "TestSub")
			n.Tests["sub/sub_test.go"] = covermap.TestFile{Tests: map[string]string{"TestSub": "ts1"}}
		}, []string{"calc:TestSub"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			now := cached().Tree
			c.change(&now)
			var got []string
			for _, u := range Gone(cached(), now) {
				got = append(got, u.Package+":"+u.Test)
			}
			if !slices.Equal(got, c.gone) {
				t.Errorf("got %v, want %v", got, c.gone)
			}
		})
	}
}

// A test gone with other code of its file re-runs nothing if each other
// declaration is kept or gone and removable, and none is new (Q90); else,
// and with a cache without declarations, its package re-runs whole. A
// file deleted is all gone; one that does not parse tells nothing.
func TestStaleDecls(t *testing.T) {
	rem := []lang.Decl{{Source: "package calc", Removable: true}, {Source: `"strings"`, Removable: true}, {Source: "func helper() {}", Removable: true}}
	v := lang.Decl{Source: "var v = 1"}
	build := lang.Decl{Source: "//go:build unix"}
	setup := lang.Decl{Source: "func init() { setup() }"}
	for _, c := range []struct {
		name     string
		old, now []lang.Decl
		file     string // "deleted", "unparsable" or kept ("")
		stale    []string
	}{
		{"removable ones gone", append(slices.Clone(rem), v), []lang.Decl{rem[0], v}, "", nil},
		{"var gone", append(slices.Clone(rem), v), rem, "", []string{"calc:"}},
		{"helper changed", rem, []lang.Decl{rem[0], rem[1], {Source: "func helper() { _ = 1 }", Removable: true}}, "", []string{"calc:"}},
		{"helper new", rem, append(slices.Clone(rem), lang.Decl{Source: "func more() {}", Removable: true}), "", []string{"calc:"}},
		{"directive gone", append(slices.Clone(rem), build), rem, "", []string{"calc:"}},
		{"directive new", rem, append(slices.Clone(rem), build), "", []string{"calc:"}},
		{"directive changed", append(slices.Clone(rem), build), append(slices.Clone(rem), lang.Decl{Source: "//go:build linux"}), "", []string{"calc:"}},
		{"a copy of an init gone", append(slices.Clone(rem), setup, setup), append(slices.Clone(rem), setup), "", []string{"calc:"}},
		{"a copy of an init new", append(slices.Clone(rem), setup), append(slices.Clone(rem), setup, setup), "", []string{"calc:"}},
		{"file deleted", rem, nil, "deleted", nil},
		{"file with a var deleted", append(slices.Clone(rem), v), nil, "deleted", []string{"calc:"}},
		{"file that does not parse", rem, nil, "unparsable", []string{"calc:"}},
		{"cache without declarations", nil, rem, "", []string{"calc:"}},
		{"file deleted, cache without declarations", nil, nil, "deleted", []string{"calc:"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			old := cached()
			f := old.Tree.Tests["calc_test.go"]
			f.Decls = c.old
			old.Tree.Tests["calc_test.go"] = f
			now := cached().Tree
			now.Files["calc_test.go"] = "t2"
			g := now.Tests["calc_test.go"]
			delete(g.Tests, "TestSub")
			g.NonTests += "'"
			g.Decls = c.now
			now.Tests["calc_test.go"] = g
			switch c.file {
			case "deleted":
				delete(now.Files, "calc_test.go")
				delete(now.Tests, "calc_test.go")
			case "unparsable":
				delete(now.Tests, "calc_test.go")
			}

			stale, all := StaleThrough(old, now, "", nil)

			var got []string
			for _, u := range stale {
				got = append(got, u.Package+":"+u.Test)
			}
			if all || !slices.Equal(got, c.stale) {
				t.Errorf("got %v all=%v, want %v", got, all, c.stale)
			}
		})
	}
}

// A test with data sets is only its data sets in the map (#156). Changed,
// it re-runs by its name, once: that runs each of its data sets of now
// (#227).
func TestStaleTestWithDataSets(t *testing.T) {
	old := cached()
	old.Map.Units[0].Test = "TestAdd/one"
	now := cached().Tree
	now.Files["calc_test.go"] = "t2"
	now.Tests["calc_test.go"].Tests["TestAdd"] = "ta2"

	stale, _ := StaleThrough(old, now, "", nil)

	var got []string
	for _, u := range stale {
		got = append(got, u.Test)
	}
	if want := []string{"TestAdd"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// A data set that ran changed code re-runs with its changed test, not
// beside it: the test's run already re-runs it (#227). With its test
// unchanged, it re-runs alone.
func TestStaleDataSetThatRanChangedCode(t *testing.T) {
	for _, c := range []struct {
		name        string
		testChanged bool
		want        []string
	}{
		{"test changed", true, []string{"TestSub", "TestAdd"}},
		{"test unchanged", false, []string{"TestAdd/one", "TestSub"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			old := cached()
			old.Map.Units[0].Test = "TestAdd/one" // ran Add
			now := cached().Tree
			now.Files["calc.go"] = "h2"
			now.Shapes["calc.go"].Funcs["Add"] = lang.Func{Body: "add2", From: 3, To: 5}
			now.Shapes["calc.go"].Funcs["Sub"] = lang.Func{Body: "sub2", From: 7, To: 9}
			if c.testChanged {
				now.Files["calc_test.go"] = "t2"
				now.Tests["calc_test.go"].Tests["TestAdd"] = "ta2"
			}

			stale, _ := StaleThrough(old, now, "", nil)

			var got []string
			for _, u := range stale {
				got = append(got, u.Test)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

// changeHelpers changes the test file at p outside its tests.
func changeHelpers(n *covermap.Tree, p string) {
	n.Files[p] += "'"
	f := n.Tests[p]
	f.NonTests += "'"
	n.Tests[p] = f
}

// A file in no package's dir (the root holds none) rebuilds the map.
// A change the map cannot answer names its package: its importers' tests
// run (Q66).
func TestFallback(t *testing.T) {
	now := cached().Tree
	now.Files["calc.go"] = "h2"
	now.Shapes["calc.go"] = lang.Shape{Skeleton: "s2", Funcs: now.Shapes["calc.go"].Funcs}
	if got := Fallback(cached(), now); !slices.Equal(got, []string{"calc"}) {
		t.Errorf("got %v, want [calc]", got)
	}
}

func TestStaleFileInNoPackage(t *testing.T) {
	old := cached()
	old.Map.Packages = map[string]string{"calc/sub": "sub"}
	now := cached().Tree
	now.Files["README"] = "r2"

	if _, all := StaleThrough(old, now, "", nil); !all {
		t.Error("not all stale")
	}
}

// A package may be a file, as a PHP test class is (#286): a change to that
// file re-runs that package whole.
func TestStalePackageOfFile(t *testing.T) {
	old := cached()
	old.Map.Packages = map[string]string{"CalcTest": "calc_test.go"}
	now := cached().Tree
	changeHelpers(&now, "calc_test.go")

	stale, all := StaleThrough(old, now, "", nil)

	if all || len(stale) != 1 || stale[0].Package != "CalcTest" || stale[0].Test != "" {
		t.Errorf("got %v all=%v, want [CalcTest:] all=false", stale, all)
	}
}

// A change outside a class's methods (a constant) re-runs each test file
// that names the class, whole: Xdebug records no line for a test that only
// reads the constant (#286).
func TestStaleTestFileThatNamesChangedClass(t *testing.T) {
	old := cached()
	old.Map.Packages = map[string]string{"calc": ".", "SubTest": "sub/sub_test.go"}
	now := cached().Tree
	now.Files["calc.go"] = "h2"
	now.Shapes["calc.go"] = lang.Shape{Skeleton: "s2", Classes: []string{`Kata\Calc`}, Funcs: now.Shapes["calc.go"].Funcs}
	now.Tests["sub/sub_test.go"] = covermap.TestFile{Names: []string{`Kata\Calc`}}

	stale, all := StaleThrough(old, now, "", nil)

	var got []string
	for _, u := range stale {
		got = append(got, u.Package+":"+u.Test)
	}
	if want := []string{"calc:TestAdd", "calc:TestSub", "SubTest:"}; all || !slices.Equal(got, want) {
		t.Errorf("got %v all=%v, want %v", got, all, want)
	}
}

// It also re-runs each unit that ran a file naming the class, in any dir: its
// code may read the constant (#286).
func TestStaleUnitThatRanFileThatNamesChangedClass(t *testing.T) {
	old := cached()
	old.Tree.Files["sub/use.go"] = "s1"
	old.Map.Units = append(old.Map.Units, lang.Unit{Package: "calc/sub", Test: "TestUse", Ran: []lang.Block{{File: "sub/use.go", From: 3, To: 3}}})
	now := cached().Tree
	now.Files["sub/use.go"] = "s1"
	now.Shapes["sub/use.go"] = lang.Shape{Names: []string{`Kata\Calc`}}
	now.Files["calc.go"] = "h2"
	now.Shapes["calc.go"] = lang.Shape{Skeleton: "s2", Classes: []string{`Kata\Calc`}, Funcs: now.Shapes["calc.go"].Funcs}

	stale, all := StaleThrough(old, now, "", nil)

	var got []string
	for _, u := range stale {
		got = append(got, u.Package+":"+u.Test)
	}
	if want := []string{"calc:TestAdd", "calc:TestSub", "calc/sub:TestUse"}; all || !slices.Equal(got, want) {
		t.Errorf("got %v all=%v, want %v", got, all, want)
	}
}

// A new package whose path no known package tells rebuilds the map.
func TestStaleNewPackageOfUnknownPath(t *testing.T) {
	old := cached()
	old.Map.Packages = map[string]string{"other": "sub"}
	now := cached().Tree
	now.Files["mul/mul.go"] = "m1"
	now.Shapes["mul/mul.go"] = lang.Shape{}

	if _, all := StaleThrough(old, now, "", nil); !all {
		t.Error("not all stale")
	}
}

// Affected are the units a check runs for the code in now (ADR 0007, Q66,
// #237): the stale ones, the failed ones, and for a package the map cannot
// answer for (fallback) or that links other packages than at HEAD, its
// importers' tests whole plus the units that ran their code (a program run
// as a child, #194), none of a package that runs whole (#473); nil for all.
// The dependency tree is listed only when a fallback or an import change
// needs it.
func TestAffected(t *testing.T) {
	// calc/app (dir app) imports calc and calc/sub; its TestCLI ran app's
	// code, and so did calc's TestRunsApp (app as a child, #194).
	base := func() covermap.Cache {
		c := cached()
		c.Map.Packages["calc/app"] = "app"
		c.Map.Units = append(c.Map.Units,
			lang.Unit{Package: "calc/app", Test: "TestCLI", Ran: []lang.Block{{File: "app/main.go", From: 5, To: 5}}},
			lang.Unit{Package: "calc", Test: "TestRunsApp", Ran: []lang.Block{{File: "app/main.go", From: 5, To: 5}}})
		c.Deps = map[string][]string{"calc": nil, "calc/app": {"calc", "calc/sub"}, "calc/sub": nil}
		return c
	}
	skeleton := func(n *covermap.Tree) {
		n.Files["calc.go"] = "h2"
		n.Shapes["calc.go"] = lang.Shape{Skeleton: "s2", Funcs: n.Shapes["calc.go"].Funcs}
	}
	imports := func(n *covermap.Tree) {
		n.Files["calc.go"] = "h2"
		n.Shapes["calc.go"] = lang.Shape{Skeleton: "s1", Imports: "i2", Funcs: n.Shapes["calc.go"].Funcs}
	}
	headDeps := base().Deps
	for _, c := range []struct {
		name   string
		cache  func(*covermap.Cache)
		change func(*covermap.Tree)
		deps   map[string][]string // the listed dependency tree; nil: cannot be listed
		want   []string            // nil: all
		listed bool                // the dependency tree was listed
	}{
		{"nothing changed", func(*covermap.Cache) {}, func(*covermap.Tree) {}, headDeps, []string{}, false},
		{"Sub's body", func(*covermap.Cache) {}, func(n *covermap.Tree) {
			n.Files["calc.go"] = "h2"
			n.Shapes["calc.go"].Funcs["Sub"] = lang.Func{Body: "sub2", From: 7, To: 10}
		}, headDeps, []string{"calc:TestSub"}, false},
		{"a failed unit runs again", func(c *covermap.Cache) { c.Map.Units[0].Failed = true }, func(*covermap.Tree) {}, headDeps, []string{"calc:TestAdd"}, false},
		{"no units in the map", func(c *covermap.Cache) { c.Map.Units = nil }, func(*covermap.Tree) {}, headDeps, nil, false},
		{"the map is rebuilt", func(c *covermap.Cache) { delete(c.Map.Packages, "calc") }, func(n *covermap.Tree) { n.Files["README"] = "r2" }, headDeps, nil, false},
		{"fallback: its importers whole and the other units that ran them", func(*covermap.Cache) {}, skeleton, headDeps,
			[]string{"calc:TestAdd", "calc:TestSub", "calc/app:", "calc:TestRunsApp"}, true},
		{"imports changed, same links", func(*covermap.Cache) {}, imports, headDeps, []string{}, true},
		{"imports changed, same links in another order", func(*covermap.Cache) {}, imports,
			map[string][]string{"calc": nil, "calc/app": {"calc/sub", "calc", "calc"}, "calc/sub": nil}, []string{}, true},
		{"relinked: its tests whole and the other units that ran it", func(*covermap.Cache) {}, imports,
			map[string][]string{"calc": nil, "calc/app": {"calc"}, "calc/sub": nil}, []string{"calc/app:", "calc:TestRunsApp"}, true},
		{"the dependency tree cannot be listed", func(*covermap.Cache) {}, imports, nil, nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			old := base()
			c.cache(&old)
			now := base().Tree
			c.change(&now)
			listed := false

			units := AffectedWith(old, now, "", nil, nil, func() (map[string][]string, map[string][]string) {
				listed = true
				return c.deps, c.deps
			})

			got := []string{}
			for _, u := range units {
				got = append(got, u.Package+":"+u.Test)
			}
			if (units == nil) != (c.want == nil) || c.want != nil && !slices.Equal(got, c.want) {
				t.Errorf("got %v (all: %v), want %v (all: %v)", got, units == nil, c.want, c.want == nil)
			}
			if listed != c.listed {
				t.Errorf("dependency tree listed: %v, want %v", listed, c.listed)
			}
		})
	}
}

func TestScan(t *testing.T) {
	root := t.TempDir()
	for path, src := range map[string]string{
		"calc.toy":        "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":   calcTest,
		"testdata/in.txt": "x",
		"sub/sub.toy":     "x=1\n",
	} {
		if err := os.MkdirAll(filepath.Join(root, filepath.Dir(path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := Scan(git.Adapter{}, root, toy.Toy{})

	if err != nil {
		t.Fatal(err)
	}
	if files := slices.Sorted(maps.Keys(got.Files)); !slices.Equal(files, []string{"calc.toy", "calc_test.toy", "sub/sub.toy", "testdata/in.txt"}) {
		t.Errorf("files %v", files)
	}
	if got.Files["calc.toy"] == got.Files["calc_test.toy"] || got.Files["calc.toy"] == "" {
		t.Errorf("content hashes %v", got.Files)
	}
	if shapes := slices.Sorted(maps.Keys(got.Shapes)); !slices.Equal(shapes, []string{"calc.toy", "sub/sub.toy"}) {
		t.Errorf("shapes of %v, want the production files", shapes)
	}
	if _, ok := got.Shapes["calc.toy"].Funcs["add"]; !ok {
		t.Errorf("calc.toy shape %+v has no add", got.Shapes["calc.toy"])
	}
	tests, _ := toy.Toy{}.Tests([]byte(calcTest))
	nonTests, _ := toy.Toy{}.NonTests([]byte(calcTest))
	if want := map[string]covermap.TestFile{"calc_test.toy": {NonTests: nonTests, Tests: tests}}; !maps.EqualFunc(got.Tests, want, func(a, b covermap.TestFile) bool {
		return a.NonTests == b.NonTests && maps.Equal(a.Tests, b.Tests)
	}) {
		t.Errorf("tests %+v, want the test files' %+v (#227)", got.Tests, want)
	}
}

const calcTest = "helper() {\n\t:\n}\ntest_add() {\n\t:\n}\n"

// A test file that does not parse has no tests to compare: a change to it
// re-runs its package whole, as before #227.
func TestScanTestFileThatDoesNotParse(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "calc_test.toy"), []byte("test_add() {\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Scan(git.Adapter{}, root, toy.Toy{})

	if err != nil {
		t.Fatal(err)
	}
	if f, ok := got.Tests["calc_test.toy"]; ok {
		t.Errorf("tests %+v of a file that does not parse", f)
	}
}

// toyDeclaring is toy that splits a file into declarations: here one, the
// whole file (golang pins Go's own split).
type toyDeclaring struct{ toy.Toy }

func (toyDeclaring) Decls(src []byte) ([]lang.Decl, error) {
	return []lang.Decl{{Source: string(src)}}, nil
}

// Scan keeps a test file's other code as declarations too, if the adapter
// splits it (Q90).
func TestScanDecls(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "calc_test.toy"), []byte(calcTest), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Scan(git.Adapter{}, root, toyDeclaring{})

	want := []lang.Decl{{Source: calcTest}}
	if decls := got.Tests["calc_test.toy"].Decls; err != nil || !slices.Equal(decls, want) {
		t.Errorf("declarations %+v (err %v), want %+v", decls, err, want)
	}
}

// A symlink is recorded by its target, not read: one to a directory (a
// Python venv's lib64 -> lib) cannot be read as a file.
func TestScanSymlink(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "lib", "x.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("lib", filepath.Join(root, "lib64")); err != nil {
		t.Fatal(err)
	}

	got, err := Scan(git.Adapter{}, root, toy.Toy{})

	if err != nil {
		t.Fatal(err)
	}
	if files := slices.Sorted(maps.Keys(got.Files)); !slices.Equal(files, []string{"lib/x.txt", "lib64"}) {
		t.Errorf("files %v", files)
	}
	if got.Files["lib64"] == got.Files["lib/x.txt"] || got.Files["lib64"] == "" {
		t.Errorf("hashes %v", got.Files)
	}
}

// naming is toy with each file naming the class Kata\Calc, as PHP's parse
// says (#286).
type naming struct{ toy.Toy }

func (naming) Shape([]byte) (lang.Shape, error) { return lang.Shape{Names: []string{`Kata\Calc`}}, nil }

// A test file keeps the classes it names (#286).
func TestScanTestFileNames(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "calc_test.toy"), []byte(calcTest), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Scan(git.Adapter{}, root, naming{})

	if err != nil {
		t.Fatal(err)
	}
	if names := got.Tests["calc_test.toy"].Names; !slices.Equal(names, []string{`Kata\Calc`}) {
		t.Errorf("names %v", names)
	}
}

// savedCalc is the map that the store's tests save: calc.go with Sub (lines
// 7-9), and TestSub, which ran it.
func savedCalc() covermap.Cache {
	return covermap.Cache{
		Tree: covermap.Tree{
			Files:  map[string]string{"calc.go": "h1", "README": "r1"},
			Shapes: map[string]lang.Shape{"calc.go": {Funcs: map[string]lang.Func{"Sub": {Body: "sub1", From: 7, To: 9}}}},
		},
		Map: lang.CoverageMap{Units: []lang.Unit{
			{Package: "calc", Test: "TestSub", Ran: []lang.Block{{File: "calc.go", From: 8, To: 8}}},
		}},
	}
}

// The cache lives in the user's cache dir, one per project root.
func TestSaveLoad(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	a, b := t.TempDir(), t.TempDir()
	if _, ok := Load(a); ok {
		t.Fatal("cache before any save")
	}
	if err := Save(a, savedCalc()); err != nil {
		t.Fatal(err)
	}
	got, ok := Load(a)
	if !ok || !slices.EqualFunc(got.Map.Units, savedCalc().Map.Units, func(x, y lang.Unit) bool { return x.Test == y.Test && slices.Equal(x.Ran, y.Ran) }) ||
		got.Tree.Shapes["calc.go"].Funcs["Sub"] != savedCalc().Tree.Shapes["calc.go"].Funcs["Sub"] || got.Tree.Files["README"] != "r1" {
		t.Errorf("loaded %+v (ok %v), want what was saved", got, ok)
	}
	if _, ok := Load(b); ok {
		t.Error("another project's root sees the cache")
	}
}

// A relative root is the project it names from the working dir: "." in two
// projects is two caches (#306).
func TestSaveLoadRelativeRoot(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	a, b := t.TempDir(), t.TempDir()
	t.Chdir(a)
	if err := Save(".", savedCalc()); err != nil {
		t.Fatal(err)
	}
	if _, ok := Load(a); !ok {
		t.Error(`the project's absolute root does not see the cache saved as "."`)
	}
	t.Chdir(b)
	if _, ok := Load("."); ok {
		t.Error(`another project's "." sees the cache`)
	}
}

// calcMap is the map that the merge tests start from: TestAdd ran a line of
// Add and TestSub one of Sub, both in calc.go. Package calc/sub lives in sub.
func calcMap() lang.CoverageMap {
	return lang.CoverageMap{Units: []lang.Unit{
		{Package: "calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}}},
		{Package: "calc", Test: "TestSub", Ran: []lang.Block{{File: "calc.go", From: 8, To: 8}}},
	}, Packages: map[string]string{"calc": ".", "calc/sub": "sub"}}
}

// Merge replaces the re-run units and keeps the others.
func TestMerge(t *testing.T) {
	old := calcMap()
	rerun := lang.CoverageMap{Units: []lang.Unit{{Package: "calc", Test: "TestSub", Ran: []lang.Block{{File: "calc.go", From: 9, To: 9}}}}}

	got := covermap.Merge(old, rerun)

	ran := map[string][]lang.Block{}
	for _, u := range got.Units {
		ran[u.Test] = u.Ran
	}
	want := map[string][]lang.Block{"TestAdd": {{File: "calc.go", From: 4, To: 4}}, "TestSub": {{File: "calc.go", From: 9, To: 9}}}
	if !maps.EqualFunc(ran, want, slices.Equal) || len(got.Units) != 2 {
		t.Errorf("got %v, want %v", got.Units, want)
	}
}

// Merge keeps the packages, and adds the ones the re-run found (#211):
// without them a changed test file rebuilds the whole map. A Go re-run
// lists every package via go list (#821).
func TestMergeKeepsPackages(t *testing.T) {
	old := calcMap()
	rerun := lang.CoverageMap{Packages: map[string]string{"calc/sub": "sub", "calc/two": "two"}}

	got := covermap.Merge(old, rerun)

	want := map[string]string{"calc": ".", "calc/sub": "sub", "calc/two": "two"}
	if !maps.Equal(got.Packages, want) {
		t.Errorf("got %v, want %v", got.Packages, want)
	}
}

// Moved puts each unit's blocks on the lines of the new tree (#211): Add
// grew a line, so Sub and what TestSub ran moved down one.
func TestMoved(t *testing.T) {
	c := cached()
	// All of Sub, from its first line to its last, and a line between the
	// functions, which no function holds.
	edges := []lang.Block{{File: "calc.go", From: 7, To: 9}, {File: "calc.go", From: 6, To: 6}}
	c.Map.Units = append(c.Map.Units, lang.Unit{Package: "calc", Test: "TestEdges", Ran: edges})
	// A line came above Add, so Add and Sub both moved down one.
	is := covermap.Tree{Shapes: map[string]lang.Shape{"calc.go": {Skeleton: "s2", Funcs: map[string]lang.Func{
		"Add": {Body: "add1", From: 4, To: 6},
		"Sub": {Body: "sub1", From: 8, To: 10},
	}}}, Tests: c.Tree.Tests}

	got := Moved(c.Map, c.Tree, is)

	ran := map[string][]lang.Block{}
	for _, u := range got.Units {
		ran[u.Test] = u.Ran
	}
	want := map[string][]lang.Block{
		"TestAdd":   {{File: "calc.go", From: 5, To: 5}},
		"TestSub":   {{File: "calc.go", From: 9, To: 9}},
		"TestEdges": {{File: "calc.go", From: 8, To: 10}, {File: "calc.go", From: 6, To: 6}},
	}
	if !maps.EqualFunc(ran, want, slices.Equal) || len(got.Units) != 3 || !maps.Equal(got.Packages, c.Map.Packages) {
		t.Errorf("got %v, want %v", got, want)
	}
	if c.Map.Units[1].Ran[0].From != 8 {
		t.Errorf("Moved changed its input: TestSub ran %v", c.Map.Units[1].Ran)
	}

	// A removed function's blocks stay: its units re-run anyway.
	delete(is.Shapes["calc.go"].Funcs, "Add")
	if got := Moved(c.Map, c.Tree, is); !slices.Equal(got.Units[0].Ran, c.Map.Units[0].Ran) {
		t.Errorf("Add removed: TestAdd ran %v, want %v", got.Units[0].Ran, c.Map.Units[0].Ran)
	}
}

// A test gone from its package leaves the map with its data sets (Q90).
func TestMovedForgetsGoneTests(t *testing.T) {
	c := cached()
	c.Map.Units = append(c.Map.Units, lang.Unit{Package: "calc", Test: "TestSub/one"})
	is := cached().Tree
	delete(is.Tests["calc_test.go"].Tests, "TestSub")

	got := Moved(c.Map, c.Tree, is)

	if len(got.Units) != 1 || got.Units[0].Test != "TestAdd" {
		t.Errorf("got %v, want TestAdd alone", got.Units)
	}
}

// Forget drops the units asked to re-run, each test's data sets with it
// (#156): the re-run returns those of now, so a data set renamed or a test
// turned into a table leaves no old unit behind (#227).
func TestForget(t *testing.T) {
	m := lang.CoverageMap{Units: []lang.Unit{
		{Package: "calc", Test: "TestAdd/neg"}, {Package: "calc", Test: "TestAdd/pos"}, {Package: "calc", Test: "TestAddX"},
		{Package: "calc", Test: "TestSub"}, {Package: "calc", Test: "TestMul"}, {Package: "calc/two", Test: "TestAdd/neg"},
	}}

	got := covermap.Forget(m, []lang.Unit{{Package: "calc", Test: "TestAdd"}, {Package: "calc", Test: "TestSub"}})

	var names []string
	for _, u := range got.Units {
		names = append(names, u.Package+":"+u.Test)
	}
	if want := []string{"calc:TestAddX", "calc:TestMul", "calc/two:TestAdd/neg"}; !slices.Equal(names, want) {
		t.Errorf("got %v, want %v", names, want)
	}
}

// A package re-run whole drops its old units: a test gone from it is gone
// from the map.
func TestMergeWholePackage(t *testing.T) {
	old := calcMap()
	rerun := lang.CoverageMap{Units: []lang.Unit{{Package: "calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}}}}}

	got := covermap.Merge(old, rerun, "calc")

	var tests []string
	for _, u := range got.Units {
		tests = append(tests, u.Test)
	}
	if !slices.Equal(tests, []string{"TestAdd"}) {
		t.Errorf("got %v, want [TestAdd]", tests)
	}
}

// A unit re-runs for a changed function only if a block it ran lies within
// it: from the function's first line to its last counts, a block after it
// or on its lines in another file does not.
func TestStaleRanWithin(t *testing.T) {
	for _, c := range []struct {
		name  string
		ran   lang.Block
		stale bool
	}{
		{"all of Sub", lang.Block{File: "calc.go", From: 7, To: 9}, true},
		{"after Sub", lang.Block{File: "calc.go", From: 10, To: 10}, false},
		{"Sub's lines in another file", lang.Block{File: "sub/sub.go", From: 8, To: 8}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			old := cached()
			old.Map.Units = []lang.Unit{{Package: "calc", Test: "TestX", Ran: []lang.Block{c.ran}}}
			now := cached().Tree
			now.Files["calc.go"] = "h2"
			now.Shapes["calc.go"].Funcs["Sub"] = lang.Func{Body: "sub2", From: 7, To: 9}

			stale, _ := StaleThrough(old, now, "", nil)

			if got := len(stale) == 1; got != c.stale {
				t.Errorf("got %v, want stale %v", stale, c.stale)
			}
		})
	}
}

// Fallback names its packages in order, however many there are.
func TestFallbackInOrder(t *testing.T) {
	old := covermap.Cache{Tree: covermap.Tree{Files: map[string]string{}, Shapes: map[string]lang.Shape{}}, Map: lang.CoverageMap{Packages: map[string]string{}}}
	now := covermap.Tree{Files: map[string]string{}, Shapes: map[string]lang.Shape{}}
	var want []string
	for i := range 20 {
		dir := string(rune('a' + i))
		old.Tree.Files[dir+"/x.go"], old.Tree.Shapes[dir+"/x.go"] = "h1", lang.Shape{Skeleton: "s1"}
		now.Files[dir+"/x.go"], now.Shapes[dir+"/x.go"] = "h2", lang.Shape{Skeleton: "s2"}
		old.Map.Packages["calc/"+dir] = dir
		want = append(want, "calc/"+dir)
	}

	if got := Fallback(old, now); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// A root that cannot be read is an error, not an empty tree.
func TestScanMissingRoot(t *testing.T) {
	if _, err := Scan(git.Adapter{}, filepath.Join(t.TempDir(), "missing"), toy.Toy{}); err == nil {
		t.Error("no error for a missing root")
	}
}

// The killers are kept per project root, like the cache (#230). Before any
// save there are none, in a map the check can add to.
func TestSaveLoadKillers(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	root := t.TempDir()
	if got := LoadKillers(root); got == nil || len(got) != 0 {
		t.Fatalf("before any save: got %v (nil: %v), want an empty map", got, got == nil)
	}
	want := map[string]lang.UnitID{"m1": {"calc", "TestAdd"}, "m2": {"calc/sub", "TestSub"}}
	if err := SaveKillers(root, want); err != nil {
		t.Fatal(err)
	}
	if got := LoadKillers(root); !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// Without a user cache dir there is nowhere to keep the cache: saving fails
// and writes nothing, never into the project.
func TestSaveWithoutCacheDir(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "")
	dir := t.TempDir()
	t.Chdir(dir)

	if err := Save(".", savedCalc()); err == nil {
		t.Error("saved without a cache dir")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("wrote %v into the project", entries)
	}
}

// The cache dir is made with mode 0755, before the umask: the user writes
// it, others may read it (#442).
func TestSaveCacheDirMode(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	root := t.TempDir()
	want := filepath.Join(t.TempDir(), "want")
	if err := os.Mkdir(want, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := SaveKillers(root, map[string]lang.UnitID{}); err != nil {
		t.Fatal(err)
	}

	path, err := file(root, "killers.json")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if w, _ := os.Stat(want); got.Mode() != w.Mode() {
		t.Errorf("cache dir mode %v, want %v", got.Mode(), w.Mode())
	}
}

// A killers store that does not read is no store: no killers, in a map the
// check can add to (#375).
func TestLoadKillersCorrupt(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	root := t.TempDir()
	if err := SaveKillers(root, map[string]lang.UnitID{"m1": {"calc", "TestAdd"}}); err != nil {
		t.Fatal(err)
	}
	path, err := file(root, "killers.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{corrupt"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := LoadKillers(root); got == nil || len(got) != 0 {
		t.Errorf("got %v (nil: %v), want an empty map", got, got == nil)
	}
}
