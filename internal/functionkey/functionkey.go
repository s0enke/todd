// Package functionkey says what an answer of the detection map depends on if
// it is known which functions each test could call (Q94, #2069): the key of a
// mutated function, and by test a digest of the functions that it could call,
// which the answer holds. Everything is of one tree.
package functionkey

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// around is how many lines next to the function the diff of a mutant shows.
const around = 3

// shaper is the part of an adapter that Of asks.
type shaper interface {
	Shape(src []byte) (lang.Shape, error)
}

// Package is a package folder with the production files that its tests link.
type Package struct {
	dir   string
	files map[string]file
	calls map[string]map[lang.Function]bool
}

type file struct {
	src   string
	shape lang.Shape
}

// Of is package folder dir, whose tests link the files srcs, by path, and
// could call calls, by test. why says what makes it unknown, "" for nothing.
func Of(l shaper, dir string, srcs map[string]string, calls map[string]map[lang.Function]bool) (p Package, why string) {
	p = Package{dir, map[string]file{}, calls}
	for _, path := range slices.Sorted(maps.Keys(srcs)) {
		shape, err := l.Shape([]byte(srcs[path]))
		if err != nil {
			return Package{}, "file " + path + " does not parse"
		}
		p.files[path] = file{srcs[path], shape}
	}
	return p, ""
}

// Key is what an answer of function name of the package depends on beside its
// tests: of each linked file the code outside its functions, the imports and
// the names of its functions, and the lines that the diff of a mutant can show.
// The signature of a function is in the digests only: one that no test could
// call is in neither (#2070 decides that for Go). why is as for Of.
func (p Package) Key(name string) (key, why string) {
	var b strings.Builder
	found := false
	for _, path := range slices.Sorted(maps.Keys(p.files)) {
		f := p.files[path]
		fmt.Fprintf(&b, "file %q %q %q %q\n", path, f.shape.Skeleton, f.shape.Imports, slices.Sorted(maps.Keys(f.shape.Funcs)))
		if fn, ok := f.shape.Funcs[name]; ok && filepath.Dir(path) == p.dir {
			found = true
			lines := strings.SplitAfter(f.src, "\n")
			shown := lines[max(fn.From-1-around, 0):min(fn.To+around, len(lines))]
			fmt.Fprintf(&b, "mutated %q %d %q\n", path, fn.From, shown)
		}
	}
	if !found {
		return "", "function " + name + " is in no file"
	}
	return b.String(), ""
}

// Digests are, for each of tests, a digest of the functions that it could
// call. units is what the tests of the package ran, none of which failed while
// mapped: the record of such a one is not whole. held says of a file
// that is not linked that the rest of the key, or the id of a test, holds it.
// why is as for Of: the tree has each of tests, so one that calls lack makes
// them unknown.
func (p Package) Digests(tests []string, units []lang.Unit, held func(path string) bool) (digests map[string]string, why string) {
	digests = map[string]string{}
	for _, test := range tests {
		top := lang.TopTest(test)
		could, known := p.calls[top]
		if !known {
			return nil, "test " + test + " is not listed"
		}
		if why := p.beyond(top, could, units, held); why != "" {
			return nil, "test " + test + " " + why
		}
		digest, why := p.digest(could, held)
		if why != "" {
			return nil, "test " + test + " " + why
		}
		digests[test] = digest
	}
	return digests, ""
}

// Could says whether test could call function name of the package.
func (p Package) Could(test, name string) bool {
	for f := range p.calls[lang.TopTest(test)] {
		if f.Name == name && filepath.Dir(f.File) == p.dir {
			return true
		}
	}
	return false
}

// beyond says what the test top ran by units that could lacks, "" for nothing.
func (p Package) beyond(top string, could map[lang.Function]bool, units []lang.Unit, held func(string) bool) string {
	mapped := false
	for _, u := range units {
		if lang.TopTest(u.Test) != top {
			continue
		}
		mapped = true
		for _, b := range u.Ran {
			if why := p.lacks(b, could, held); why != "" {
				return why
			}
		}
	}
	if !mapped {
		return "has no unit in the coverage map"
	}
	return ""
}

// lacks says what of the block b, which a test ran, could lacks.
func (p Package) lacks(b lang.Block, could map[lang.Function]bool, held func(string) bool) string {
	f, linked := p.files[b.File]
	if !linked && !held(b.File) {
		return "ran file " + b.File + ", which is not linked"
	}
	for _, name := range slices.Sorted(maps.Keys(f.shape.Funcs)) {
		fn := f.shape.Funcs[name]
		if b.From <= fn.To && fn.From <= b.To && !could[lang.Function{File: b.File, Name: name}] {
			return "ran function " + name + " of " + b.File + ", which it could not call"
		}
	}
	return ""
}

// digest is a hash of the functions could: path, name and body.
func (p Package) digest(could map[lang.Function]bool, held func(string) bool) (digest, why string) {
	bodies := map[string]string{}
	for f := range could {
		in, linked := p.files[f.File]
		if !linked && held(f.File) {
			continue
		}
		fn, ok := in.shape.Funcs[f.Name]
		if !ok {
			why = max(why, "could call function "+f.Name+" of "+f.File+", which no linked file has") // max: the map has no order
			continue
		}
		bodies[fmt.Sprintf("%q %q", f.File, f.Name)] = fn.Body
	}
	if why != "" {
		return "", why
	}
	return fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, "%q", bodies))), "" // fmt sorts a map by key
}
