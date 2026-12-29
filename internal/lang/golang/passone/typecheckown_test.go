package main

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

const ownCalc = "package calc\n\nfunc F(x int) int {\n\tc := 0\n\tc++\n\tif x > 0 {\n\t}\n\treturn 1\n}\n"

// ownTree is a module with package calc and the overlay of one mutant of file
// for each of sources, numbered from 1; the test runs in it.
func ownTree(t *testing.T, file string, sources ...string) (root string, plan []mutant, listing []entry) {
	t.Helper()
	files := map[string]string{"go.mod": "module example.com/calc\n\ngo 1.25\n", "calc/calc.go": ownCalc}
	for i, src := range sources {
		n := string(rune('1' + i))
		files[".todd-passone/overlays/"+n+".go"] = src
		files[".todd-passone/overlays/"+n+".json"] = `{"Replace":{"` + file + `":".todd-passone/overlays/` + n + `.go"}}`
		plan = append(plan, mutant{N: i + 1, ID: n})
		listing = append(listing, entry(`{"id":"`+n+`"}`))
	}
	root = fixture.Committed(t, files)
	t.Chdir(root)
	return root, plan, listing
}

// A run that only checks (#2130) takes out the mutants that do not compile
// and the one that no test can detect (#1294). The others escape. It builds
// and runs none.
func TestCheckOnlyRun(t *testing.T) {
	root, plan, listing := ownTree(t, "calc/calc.go",
		strings.Replace(ownCalc, "c++", "nope()", 1),
		strings.Replace(ownCalc, "c++", "c--", 1),
		strings.Replace(ownCalc, "c := 0\n\tc++", "c := 0", 1), // c is unused
		strings.Replace(ownCalc, "x > 0", "x >= 0", 1),
		strings.Replace(ownCalc, "return 1", "return 0", 1),
	)
	rr := runnerFor(root, config{CheckOnly: true})

	rep, problem := run(plan, listing, "calc", 2, rr)

	ids := func(es []entry) string {
		var out []string
		for _, e := range es {
			var id struct{ ID string }
			_ = json.Unmarshal(e, &id)
			out = append(out, id.ID)
		}
		return strings.Join(out, " ")
	}
	if problem != "" || rep.TypeCheckProblem != "" || ids(rep.TypeCheckRemovedMutants) != "1 3 4" || ids(rep.Escaped) != "2 5" {
		t.Errorf("removed %q, escaped %q, problems %q, %q; want 1 3 4 and 2 5", ids(rep.TypeCheckRemovedMutants), ids(rep.Escaped), problem, rep.TypeCheckProblem)
	}
	if rr.oneBuildOutput != nil || rr.oneBuildKinds != nil || rr.switched != nil {
		t.Error("the runner has steps that build or run a mutant")
	}
}

// The check says that it cannot tell (#2130) where go/types does not see what
// the compiler sees: a package that go list rejects, and a mutant in a file
// that go list does not name (a cgo file, or one that a build constraint
// leaves out).
func TestTypeCheckOwnCannotTell(t *testing.T) {
	for name, c := range map[string]struct{ pkg, file string }{
		"no such package":          {"missing", "calc/calc.go"},
		"a file that is not in it": {"calc", "calc/other.go"},
	} {
		t.Run(name, func(t *testing.T) {
			root, plan, _ := ownTree(t, c.file, "package calc\n\nfunc G() { nope() }\n")

			removed, problem := typeCheckOwn(root, c.pkg, plan)

			if len(removed) != 0 || problem == "" {
				t.Errorf("removed %v, problem %q; want none and a problem", slices.Sorted(maps.Keys(removed)), problem)
			}
		})
	}
}

// Nor can it tell for a mutant that has no overlay (#2130).
func TestTypeCheckOwnNoOverlay(t *testing.T) {
	root, _, _ := ownTree(t, "calc/calc.go")

	removed, problem := typeCheckOwn(root, "calc", []mutant{{N: 9, ID: "nine"}})

	if len(removed) != 0 || !strings.Contains(problem, "mutant nine") {
		t.Errorf("removed %v, problem %q; want none and a problem that names the mutant", removed, problem)
	}
}

// Nor can it tell if go/types rejects the package without a mutant (#2130),
// as with cgo. pl is built directly: go list exports no package that the
// compiler rejects.
func TestBrokenInOwnFilesBaseline(t *testing.T) {
	root, plan, _ := ownTree(t, "calc/calc.go", ownCalc)
	fixture.WriteFile(t, root+"/calc/calc.go", ownCalc+"\nvar bad = undefined\n")
	pl := &pkgList{importPath: "calc", dir: root + "/calc", goFiles: []string{"calc.go"}, exports: map[string]string{}}

	removed, problem := brokenInOwnFiles(pl, "calc", plan)

	if len(removed) != 0 || problem == "" {
		t.Errorf("removed %v, problem %q; want none and a problem", removed, problem)
	}
}
