// Package covcache keeps the coverage map between checks and says which of
// its units must run again after the code changed (#145).
package covcache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/toddignore"
	"github.com/s0enke/todd/internal/vcs"
)

// Tree is what the map was built from, or the code of a check: every file's
// content hash and the shapes of the production source files, by path
// relative to the project root.
type Tree struct {
	Files  map[string]string
	Shapes map[string]lang.Shape
	Tests  map[string]TestFile
	Decls  map[string][]lang.Decl // a production file's declarations, if the adapter can split them (#720)
	// What the tree's tests run in, as outcomes.Run.Environment gives it:
	// the toolchain (#967), the exec prefix and the env (#1786); empty
	// without one, and on a map from before #1786.
	Environment string
	// Children: the tree's map says what child processes ran (lang.Block's
	// Child, #1740); false on a map from before it.
	Children bool
	// Bindings are the names that each declaration takes from other packages
	// (#2231); nil for an adapter that gives none, and on a map from before
	// #2231. A file without an entry is one whose bindings are not known.
	Bindings lang.Bindings
}

// Holds says whether t has file (slash-separated) with this content
// (#1331).
func (t Tree) Holds(file string, content []byte) bool {
	return t.Files[file] == FileHash(content)
}

// TestFile is a test file as its tests and the rest see it (#227).
type TestFile struct {
	NonTests string            // everything but the tests, as the adapter prints it
	Tests    map[string]string // each test's source by name
	Names    []string          // the classes it names, as lang.Shape's (#286)
	Decls    []lang.Decl       // NonTests split, if the adapter can (Q90)
}

// Cache is a coverage map and the tree it was built from.
type Cache struct {
	Tree Tree
	Map  lang.CoverageMap
	Deps map[string][]string // the adapter's ParseDeps of Tree (Q66); none on a kept map from before #2229
	// TestPackages: a lang.TestPackager's ParseTestPackages of Tree (#629).
	TestPackages []string
	// Missing are the data sets the run of a proven map had no result for
	// (#2060): a check that uses the map runs their whole tables.
	Missing []lang.UnitID `json:",omitempty"`
	// Edges is, for each package with tests, a hash of the imports between
	// the packages that its tests link in Tree (#2233); none on a map from
	// before it, or of a language without an order of initialization.
	Edges map[string]string `json:",omitempty"`
	// Orders is the order of initialization of the tests of a package, for
	// each package that todd asked for it (#2233, Reordered).
	Orders map[string][]string `json:",omitempty"`
}

// Shaper is the part of a language adapter Scan needs.
type Shaper interface {
	Classify(path string) lang.Kind
	Shape(src []byte) (lang.Shape, error)
	Tests(src []byte) (map[string]string, error)
	NonTests(src []byte) (string, error)
}

// declarer is an adapter that splits a test file's other code into
// declarations (Q90).
type declarer interface {
	Decls(src []byte) ([]lang.Decl, error)
}

// Scan reads the tree under root: every file, the shape of each
// production file, and the tests and the rest of each test file (#227).
// A lang.Vendored adapter's folder is left out: the exec prefix mounts it
// during a run (#286). So is what .toddignore lists (Q78).
func Scan(vcs vcs.VCS, root string, l Shaper) (Tree, error) {
	t := Tree{Files: map[string]string{}, Shapes: map[string]lang.Shape{}, Tests: map[string]TestFile{}, Decls: map[string][]lang.Decl{}, Children: true}
	var vendor string
	if v, ok := l.(lang.Vendored); ok {
		vendor, _ = v.Vendor()
	}
	listed := toddignore.Listed(vcs, root)
	tree := os.DirFS(root)
	err := fs.WalkDir(tree, ".", func(rel string, d fs.DirEntry, err error) error { // rel: slash-separated, under root
		if err != nil {
			return err
		}
		if rel == vendor && d.IsDir() {
			return fs.SkipDir
		}
		if rel == vendor || d.IsDir() || listed[rel] {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 { // by its target: it may be a directory
			target, err := fs.ReadLink(tree, rel)
			t.Files[rel] = FileHash([]byte("symlink " + target))
			return err
		}
		b, err := fs.ReadFile(tree, rel) // unreadable (never as root in Docker): returned below, so every unit reruns (#556)
		t.Files[rel] = FileHash(b)
		switch l.Classify(rel) {
		case lang.Production:
			t.Shapes[rel], err = l.Shape(b)
			if d, ok := l.(declarer); ok { // what a new file adds (#720)
				t.Decls[rel], _ = d.Decls(b)
			}
		case lang.Test:
			if tests, err := l.Tests(b); err == nil { // else no tests to compare: its package re-runs whole
				nonTests, _ := l.NonTests(b) // the same parse as Tests
				shape, _ := l.Shape(b)
				var decls []lang.Decl // none: the adapter can't tell (Q90)
				if d, ok := l.(declarer); ok {
					decls, _ = d.Decls(b)
				}
				t.Tests[rel] = TestFile{NonTests: nonTests, Tests: tests, Names: shape.Names, Decls: decls}
			}
		}
		return err
	})
	return t, err
}

// FileHash is a file's hash in Tree.Files, from its content (a symlink's:
// "symlink " and its target).
func FileHash(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// file is where the cache of the project at root lives: in the user's cache
// dir (like Go's build cache), never in the project.
func file(root, name string) (string, error) {
	dir, err := os.UserCacheDir()
	abs, err2 := filepath.Abs(root) // "." is the project of the working dir (#306)
	if err = errors.Join(err, err2); err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(abs))
	return filepath.Join(dir, "todd", hex.EncodeToString(sum[:]), name), nil
}

// Path is where the file name of the cache of the project at root lives.
func Path(root, name string) (string, error) {
	return file(root, name)
}

// Drop deletes the cache of the project at root.
func Drop(root string) {
	dir, _ := file(root, "") // no cache dir: "", which RemoveAll leaves alone
	_ = os.RemoveAll(dir)
}

// Remove deletes the file name of the cache of the project at root.
func Remove(root, name string) {
	path, _ := file(root, name) // no cache dir: "", which Remove leaves alone
	_ = os.Remove(path)
}

// LoadHead reads the map of git HEAD (#194), kept apart from the latest map
// so checks of a dirty tree compare with HEAD.
func LoadHead(root string) (c Cache, ok bool) {
	return Read[Cache](root, "head-map.json")
}

// SaveHead writes c as the map of git HEAD.
func SaveHead(root string, c Cache) error {
	return Write(root, "head-map.json", c)
}

// LoadKillers reads the unit (package, test) that last detected each
// mutant, by the mutant's ID (#230, #231, Q68); none if there is no store
// or it cannot be read.
func LoadKillers(root string) map[string]lang.UnitID {
	m, ok := Read[map[string]lang.UnitID](root, "killers.json")
	if !ok {
		return map[string]lang.UnitID{}
	}
	return m
}

// SaveKillers writes m as the units that last detected each mutant.
func SaveKillers(root string, m map[string]lang.UnitID) error {
	return Write(root, "killers.json", m)
}

func Read[T any](root, name string) (v T, ok bool) {
	path, err := file(root, name)
	if err != nil {
		return v, false
	}
	b, _ := os.ReadFile(path) // no file: no JSON
	if json.Unmarshal(b, &v) != nil {
		var zero T
		return zero, false
	}
	return v, true
}

// Write renames a complete temp file into place, so a check running at the
// same time never reads half a cache.
func Write(root, name string, c any) error {
	path, err := file(root, name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(c) // a Cache or the killers map: they always marshal (#556)
	tmp, err := os.CreateTemp(filepath.Dir(path), "coverage-map-*.json")
	if err != nil {
		return err
	}
	_, err = tmp.Write(b)
	if err := errors.Join(err, tmp.Close()); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// StaleThrough says which units of c must run again for the code in now,
// whose files are under root, or all: rebuild the whole map. A changed
// function body re-runs the units that ran
// it, and so does a function whose Layout changed (its lines moved inside
// it, #1648), and a removed or renamed function. A map from before Layout
// is rebuilt. New code (a function or a
// production file) re-runs nothing: no unit ran it, and its callers changed.
// A change outside function bodies (types, vars) or a removed
// production file re-runs every unit that ran code of that package; one
// that only changes or removes consts re-runs the units covering their
// lines, through the lines and tests standing for them, and with no
// standing answer every unit as before (Q115). A
// test file whose tests alone changed re-runs those tests by name, new
// ones too (#227); a gone one re-runs nothing (Q90). A production file
// in a new dir runs its new package whole (a unit with Test ""), and so
// does any other test or other file
// changed, added or removed: the package of its dir, or of the nearest dir
// above. Only a file in no package, or a new package whose path cannot be
// told, rebuilds the map (#192). Where the units say what they read, such an
// other file re-runs its readers in every package, and its own package only
// if readersTold says that is not enough (#1528). A changed file a copy may
// run unseen
// re-runs the units covering its lines, its own and those of the lines
// standing gives for them (#696, #920, Q105); with none, nothing. Without
// a standing answer the map is rebuilt, as it is when it was built in
// another environment (#967, #1786).
func StaleThrough(c Cache, now Tree, root string, standing func([]lang.Line) (map[lang.Line]lang.Stand, error)) (stale []lang.Unit, all bool) {
	stale, _, all = StaleWith(c, now, root, standing, nil)
	return stale, all
}

// StaleWith is StaleThrough with the count of the run's distinct entries by
// what made each stale first (#1015): a changed function it ran
// (by_func), a change to a package dir it ran (by_dir), its test changed
// (by_test), a changed data file it read (by_read, #1528), an unseen file
// through standing lines (by_unseen), a changed
// const through standing lines (by_decl, Q115), a data set of it c notes as
// missing (by_missing, #2060), its package run whole
// (whole_pkgs, one entry each). It also takes conversions, the lines where
// a value of a type containing one declared on the asked lines becomes an
// interface (#1443): a changed type makes stale the units covering its uses
// (by_decl) and those lines (by_conv). With no conversion answer its
// package re-runs as before (Q66). stale holds each unit once, in its
// first place (#1964).
func StaleWith(c Cache, now Tree, root string, standing func([]lang.Line) (map[lang.Line]lang.Stand, error), conversions func([]lang.Line) ([]lang.Line, error)) (stale []lang.Unit, by map[string]int, all bool) {
	return StaleLinked(c, now, root, standing, conversions, nil)
}

// StaleLinked is StaleWith with the units that Relinked gives for listed
// (#2229): a relinked package counts under whole_pkgs, and a unit of another
// package that ran its code under by_link. A nil listed is a language
// without a package graph: it relinks nothing. reordered are the packages
// that Reordered gives (#2233): each counts under whole_pkgs too.
func StaleLinked(c Cache, now Tree, root string, standing func([]lang.Line) (map[lang.Line]lang.Stand, error), conversions func([]lang.Line) ([]lang.Line, error), listed map[string][]string, reordered ...lang.Unit) (stale []lang.Unit, by map[string]int, all bool) {
	stale, by, _, all = staleAnd(c, now, root, standing, conversions, append(Relinked(c, listed), reordered...))
	return stale, by, all
}

// Relinked are the units of c that run again because of what their tests
// link: each package whose set of linked packages in listed (the adapter's
// ParseDeps of the tree now) differs from the set that c knows, its tests
// whole, and the units that ran its code (a program run as a child, #194).
// A package whose links c does not know counts as one with another set. The
// map refresh and the choice of the affected tests both ask it (Q66, #2229).
func Relinked(c Cache, listed map[string][]string) []lang.Unit {
	var units []lang.Unit
	for _, pkg := range slices.Sorted(maps.Keys(listed)) {
		if known, ok := c.Deps[pkg]; !ok || !slices.Equal(set(listed[pkg]), set(known)) {
			units = append(append(units, lang.Unit{Package: pkg}), ranCodeOf(c.Map, pkg)...)
		}
	}
	return outsideWhole(once(units))
}

// ranCodeOf are the units of m that ran code of pkg: a test may run it as a
// child, outside the import graph (#194).
func ranCodeOf(m lang.CoverageMap, pkg string) []lang.Unit {
	var units []lang.Unit
	for _, u := range m.Units {
		if slices.ContainsFunc(u.Ran, func(b lang.Block) bool { return path.Dir(b.File) == m.Packages[pkg] }) {
			units = append(units, u)
		}
	}
	return units
}

// missingTables are the top-level tests of the data sets c notes as missing
// (#2060), without those now no longer has (Q90).
func missingTables(c Cache, now Tree) []lang.Unit {
	var tables []lang.Unit
	for _, m := range c.Missing {
		tables = append(tables, lang.Unit{Package: m[0], Test: lang.TopTest(m[1])})
	}
	return Forget(lang.CoverageMap{Units: tables}, Gone(c, now)).Units
}

// staleAnd is StaleWith with the units relinked, which Relinked gives, and
// with the package dirs changed in a way the map cannot answer (ADR 0007,
// Q66): those changed outside function bodies, and those whose changed
// consts or types got no answer.
func staleAnd(c Cache, now Tree, root string, standing func([]lang.Line) (map[lang.Line]lang.Stand, error), conversions func([]lang.Line) ([]lang.Line, error), relinked []lang.Unit) (stale []lang.Unit, by map[string]int, dirs map[string]bool, all bool) {
	whole, dirs, changed, tests, consts, types, all := changes(c, now)
	if all || c.Tree.Environment != now.Environment || c.Tree.Children != now.Children {
		return nil, nil, nil, true
	}
	links := runWhole(relinked, whole)
	users := constUsers(c, now, consts, standing, dirs)
	typed, converts := typeUsers(c, now, types, standing, conversions, dirs)
	by = map[string]int{}
	seen := map[lang.UnitID]bool{}
	known, reads := map[lang.UnitID]bool{}, Rereads(c, now)
	tables := slices.DeleteFunc(missingTables(c, now), func(t lang.Unit) bool { return whole[t.Package] })
	add := func(u lang.Unit, cause string) {
		if u.Test != "" && links[u.Package] {
			return // its package runs whole (#473)
		}
		if test := (lang.UnitID{u.Package, lang.TopTest(u.Test)}); test[1] != u.Test && (tests[test] || reads[test]) {
			return // a data set: its test re-runs it, changed (#156) or for what it read (#1528)
		}
		if lang.TopTest(u.Test) != u.Test && slices.ContainsFunc(tables, func(t lang.Unit) bool { return Covers(t, u) }) {
			return // a data set: its table runs whole (#2060)
		}
		if k := (lang.UnitID{u.Package, u.Test}); !seen[k] {
			seen[k] = true
			by[cause]++
			stale = append(stale, u) // once: each reader compares it with the whole map (#1964)
		}
	}
	for _, u := range relinked {
		if !whole[u.Package] { // it ran the code of a relinked package, which itself is in whole
			add(u, "by_link")
		}
	}
	for _, u := range c.Map.Units {
		known[lang.UnitID{u.Package, u.Test}] = true
		switch {
		case whole[u.Package]: // its package runs whole
		case ranAny(u.Ran, changed):
			add(u, "by_func")
		case ranIn(u.Ran, dirs):
			add(u, "by_dir")
		case tests[lang.UnitID{u.Package, u.Test}]:
			add(u, "by_test")
		case reads[lang.UnitID{u.Package, u.Test}]:
			add(u, "by_read")
		}
	}
	addTestsAndReads(tests, known, add, reads, whole)
	lines := unseenLines(c, now, root)
	covering, _, err := CoveringTests(c.Map, lines, standing)
	if err != nil {
		return nil, nil, nil, true
	}
	for _, l := range lines {
		for _, u := range covering[l] {
			add(u, "by_unseen")
		}
	}
	for _, u := range append(users, typed...) {
		add(u, "by_decl")
	}
	for _, u := range converts {
		add(u, "by_conv")
	}
	for _, t := range tables {
		add(t, "by_missing")
	}
	addWhole(now, whole, c, add)
	return stale, by, dirs, false
}

// runWhole puts the packages that relinked runs whole into whole, and returns
// them.
func runWhole(relinked []lang.Unit, whole map[string]bool) map[string]bool {
	links := map[string]bool{} // the packages that relinked runs whole
	for _, u := range relinked {
		if u.Test == "" {
			links[u.Package], whole[u.Package] = true, true
		}
	}
	return links
}

// addTestsAndReads adds the changed tests that the map has no unit of, and
// the tests that read a changed file.
func addTestsAndReads(tests map[lang.UnitID]bool, known map[lang.UnitID]bool, add func(u lang.Unit, cause string), reads map[lang.UnitID]bool, whole map[string]bool) {
	for t := range tests { // a new test, or one with data sets: no unit of its name (#156)
		if !known[t] {
			add(lang.Unit{Package: t[0], Test: t[1]}, "by_test")
		}
	}
	for t := range reads { // one with data sets
		if !whole[t[0]] {
			add(lang.Unit{Package: t[0], Test: t[1]}, "by_read")
		}
	}
}

// addWhole adds each package of whole that the tree still has.
func addWhole(now Tree, whole map[string]bool, c Cache, add func(u lang.Unit, cause string)) {
	have := map[string]bool{} // each file now, and each dir with one: a package's place (a PHP class's is its file, #286)
	for p := range now.Files {
		have[p], have[path.Dir(p)] = true, true
	}
	for _, pkg := range slices.Sorted(maps.Keys(whole)) {
		if dir, ok := c.Map.Packages[pkg]; ok && !have[dir] {
			continue // gone: no run of it (#823)
		}
		add(lang.Unit{Package: pkg}, "whole_pkgs")
	}
}

// unseenLines are the lines StaleWith asks standing for of each changed
// file under root a copy may run unseen (#1303).
func unseenLines(c Cache, now Tree, root string) []lang.Line {
	var lines []lang.Line
	for _, p := range c.Map.Unseen {
		bound := len(rebound(c.Tree, now, p)) > 0 // every line then, also with the same content (#2231)
		if bound || now.Files[p] != c.Tree.Files[p] {
			src, _ := os.ReadFile(filepath.Join(root, p)) // Scan just read it; a gone file has no lines
			in := unseenChanged(c.Tree, now, p)
			n := 0
			for range strings.Lines(string(src)) {
				n++
				if bound || in(n) {
					lines = append(lines, lang.Line{File: p, Line: n})
				}
			}
		}
	}
	return lines
}

// constUsers are the units of c's map covering the lines of the changed
// consts, by dir (Q115); with no standing answer, none, and their dirs
// go to dirs: their packages re-run as before (Q66).
func constUsers(c Cache, now Tree, consts map[string][]lang.Line, standing func([]lang.Line) (map[lang.Line]lang.Stand, error), dirs map[string]bool) []lang.Unit {
	var lines []lang.Line
	for _, dir := range slices.Sorted(maps.Keys(consts)) {
		lines = append(lines, consts[dir]...)
	}
	users, err := usersOf(Moved(c.Map, c.Tree, now), lines, standing)
	if err != nil {
		for dir := range consts {
			dirs[dir] = true
		}
	}
	return users
}

// typeUsers are the units of c's map covering the lines that use the
// changed types, by dir (Q115), and those covering the lines where a value
// of a type containing one becomes an interface, through conversions
// (#1443); with no answer of either, none, and their dirs go to dirs: their
// packages re-run as before (Q66). Neither is asked when no type changed:
// a call runs a helper.
func typeUsers(c Cache, now Tree, types map[string][]lang.Line, standing func([]lang.Line) (map[lang.Line]lang.Stand, error), conversions func([]lang.Line) ([]lang.Line, error), dirs map[string]bool) (uses, converts []lang.Unit) {
	var lines []lang.Line
	for _, dir := range slices.Sorted(maps.Keys(types)) {
		lines = append(lines, types[dir]...)
	}
	if len(lines) == 0 {
		return nil, nil
	}
	m := Moved(c.Map, c.Tree, now)
	at, err := convertedAt(lines, conversions)
	if err == nil {
		uses, err = usersOf(m, lines, standing)
	}
	if err != nil {
		for dir := range types {
			dirs[dir] = true
		}
		return nil, nil
	}
	x := indexOf(m.Units)
	for _, l := range at {
		converts = append(converts, x.covering(l.File, l.Line)...)
	}
	return uses, converts
}

// convertedAt are the lines, in now, where a value of a type containing a
// type declared on lines becomes an interface; no conversion answer is an
// error.
func convertedAt(lines []lang.Line, conversions func([]lang.Line) ([]lang.Line, error)) ([]lang.Line, error) {
	if conversions == nil {
		return nil, errors.New("no conversion answer")
	}
	return conversions(lines)
}

// usersOf are the units of m covering lines through the lines and tests
// standing for them (Q102), each once (#1964); m's blocks are at the lines of the tree
// standing reads. It asks standing itself, not through CoveringTests:
// that leaves out a line a unit ran, and Moved leaves a removed
// function's blocks where they were, which may be a const's lines now.
// No standing answer is an error.
func usersOf(m lang.CoverageMap, lines []lang.Line, standing func([]lang.Line) (map[lang.Line]lang.Stand, error)) ([]lang.Unit, error) {
	if len(lines) == 0 {
		return nil, nil // a standing call runs the adapter
	}
	if standing == nil {
		return nil, errors.New("no standing answer")
	}
	stands, err := standing(lines)
	if err != nil {
		return nil, err
	}
	x := indexOf(m.Units)
	var units []lang.Unit
	seen := map[lang.UnitID]bool{}
	add := func(users []lang.Unit) { // not once at the end: the list with repeats can hold millions (#1964)
		for _, u := range users {
			if k := (lang.UnitID{u.Package, u.Test}); !seen[k] {
				seen[k] = true
				units = append(units, u)
			}
		}
	}
	for _, l := range lines {
		for _, s := range stands[l].Lines {
			add(x.covering(s.File, s.Line))
		}
		add(x.called(stands[l].Tests))
	}
	return units, nil
}

// unseenChanged says which lines, in now's, of the unseen file p StaleWith
// asks standing for (#1303): those of each function whose body or Layout
// changed or that is new; every line when p has no shape in either tree, or changed
// outside the bodies (its skeleton or imports), or lost a function.
func unseenChanged(was, now Tree, p string) func(line int) bool {
	ws, ok := was.Shapes[p]
	is, ok2 := now.Shapes[p]
	whole := !ok || !ok2 || ws.Skeleton != is.Skeleton || ws.Imports != is.Imports
	for k := range ws.Funcs {
		if _, kept := is.Funcs[k]; !kept {
			whole = true
		}
	}
	return func(line int) bool {
		for k, f := range is.Funcs {
			if f.From <= line && line <= f.To && (ws.Funcs[k].Body != f.Body || ws.Funcs[k].Layout != f.Layout) {
				return true
			}
		}
		return whole
	}
}

// changes compares the tree of c with now: the packages to re-run whole,
// the package dirs changed outside function bodies, the changed bodies
// (in the cached tree's lines), the changed tests by package and name,
// and by dir the lines (in now) of the consts and of the types changed in
// a dir whose other declarations did not (Q115), no dir without such lines
// (#1491); all: rebuild the map.
func changes(c Cache, now Tree) (whole, dirs map[string]bool, changed []lang.Block, tests map[lang.UnitID]bool, consts, types map[string][]lang.Line, all bool) {
	if preLayout(c.Tree, now) || preBindings(c.Tree, now) {
		return nil, nil, nil, nil, nil, nil, true
	}
	paths := map[string]bool{}
	for p := range now.Files {
		paths[p] = true
	}
	for p := range c.Tree.Files {
		paths[p] = true
	}
	whole, dirs, tests, consts, types = map[string]bool{}, map[string]bool{}, map[lang.UnitID]bool{}, map[string][]lang.Line{}, map[string][]lang.Line{}
	for _, p := range slices.Sorted(maps.Keys(paths)) {
		old, inOld := c.Tree.Files[p]
		h, inNow := now.Files[p]
		was, ok := c.Tree.Shapes[p]
		is, ok2 := now.Shapes[p]
		// asked of an unchanged file too: a name of a dot import may come from
		// another package now (#2231)
		if ok || ok2 {
			changed = bindingChanges(c, p, now, dirs, changed)
		} else {
			testBindingChanges(c, p, now, tests, whole)
		}
		// a file not in the old tree reads as "", and a Files value is
		// always a sha256 hex: the two never match
		if inNow && old == h {
			continue
		}
		switch {
		case inNow && slices.Contains(c.Map.Unseen, p): // StaleThrough re-runs the units covering its lines (#920)
		case !ok && !ok2:
			pkg, found := PackageOf(c.Map.Packages, p)
			if !found {
				return nil, nil, nil, nil, nil, nil, true
			}
			embedding := embeddingOf(c, now, p)
			for _, e := range embedding {
				if slices.ContainsFunc(c.Map.Units, func(u lang.Unit) bool { return u.Package == e }) { // else it has nothing to run again
					whole[e] = true
				}
			}
			if len(embedding) > 0 || !readersTold(c, now, p, pkg) { // else StaleThrough re-runs its readers (#1528)
				testFileChanges(c, p, now, inNow, pkg, inOld, tests, whole)
			}
		case !ok: // a new production file
			if dir := path.Dir(p); !slices.Contains(slices.Collect(maps.Values(c.Map.Packages)), dir) {
				pkg, found := newPackage(c.Map.Packages, dir)
				if !found {
					return nil, nil, nil, nil, nil, nil, true
				}
				whole[pkg] = true
			} else if now.Decls[p] != nil && !addedOnly(nil, now.Decls[p], true, importsOf(now.Decls[p])) {
				dirs[dir] = true // what runs with no call that names it may change old code (#720)
			}
		case !ok2: // a production file gone
			dirs[path.Dir(p)] = true
		default:
			changed = shapeChanges(c, p, now, was, is, dirs, whole, consts, types, changed)
		}
	}
	for _, p := range slices.Sorted(maps.Keys(paths)) { // after the loop: shapeChanges sets the lines of a dir
		reboundLines(c, now, p, consts, types)
	}
	return whole, dirs, changed, tests, consts, types, false
}

// reboundLines adds the lines, in now, of the consts and the types of the
// file p whose bindings changed (#2231): the units covering them re-run
// (Q115).
func reboundLines(c Cache, now Tree, p string, consts, types map[string][]lang.Line) {
	for _, d := range rebound(c.Tree, now, p) {
		for _, decl := range now.declsOf(d.now, d.key) {
			if lines, ok := map[string]map[string][]lang.Line{"const": consts, "type": types}[decl.Kind]; ok {
				dir := path.Dir(d.now)
				for n := decl.Lines[0]; n <= decl.Lines[1]; n++ {
					lines[dir] = append(lines[dir], lang.Line{File: d.now, Line: n})
				}
			}
		}
	}
}

// preLayout says whether a function of was has no Layout where the same
// function in now has one: a map from before Layout. Its lines may have
// moved inside an unchanged file (a comment edit is code-unchanged), so it
// is rebuilt whole, once (#1648).
func preLayout(was, now Tree) bool {
	for p, ws := range was.Shapes {
		for k, f := range ws.Funcs {
			if f.Layout == "" && now.Shapes[p].Funcs[k].Layout != "" {
				return true
			}
		}
	}
	return false
}

// testFileChanges adds to tests or whole what the change of the test file
// p of pkg changes. Its tests alone changed (#227), or it lost only
// removable other code (deleted, all of it): a gone test re-runs nothing,
// Moved forgets it (Q90); or it is new or gained only addable code (Q95)
// and kept its tests: no old test runs that. A dir the map has no package
// of may be a new one: its package runs whole
func testFileChanges(c Cache, p string, now Tree, inNow bool, pkg string, inOld bool, tests map[lang.UnitID]bool, whole map[string]bool) {
	wt, ok := c.Tree.Tests[p]
	nt, parsed := now.Tests[p]
	wd, nd := wt.Decls, nt.Decls
	if maps.Equal(linked(c.Tree, path.Dir(p)), linked(now, path.Dir(p))) { // its imports link nothing new (#731): they act through its bindings (#2231)
		wd, nd = withoutImports(wd), withoutImports(nd)
	}
	if ok && (wt.NonTests == nt.NonTests || (parsed || !inNow) && removedOnly(wd, nd)) || c.Map.Packages[pkg] == path.Dir(p) && kept(wt.Tests, nt.Tests) && addedOnly(wd, nd, !inOld, imported(c.Tree.Tests, p)) {
		for name, src := range nt.Tests {
			if wt.Tests[name] != src {
				tests[lang.UnitID{pkg, name}] = true
			}
		}
	} else {
		whole[pkg] = true
	}
}

// shapeChanges adds to dirs, whole, consts, types and changed what the
// change of the production file p from was to is changes.
func shapeChanges(c Cache, p string, now Tree, was lang.Shape, is lang.Shape, dirs map[string]bool, whole map[string]bool, consts, types map[string][]lang.Line, changed []lang.Block) []lang.Block {
	adds := grewOnly(c.Tree.Decls[p], now.Decls[p]) // it only gained addable code: no old test runs that (#764)
	if was.Skeleton != is.Skeleton && !adds {
		// a map or an adapter without declarations can't tell
		if cl, tl, ok := answeredChanged(c.Tree, now, path.Dir(p)); ok && c.Tree.Decls[p] != nil {
			// only the units covering them re-run (Q115)
			if len(cl) > 0 {
				consts[path.Dir(p)] = cl
			}
			if len(tl) > 0 {
				types[path.Dir(p)] = tl
			}
		} else {
			skeletonChanged(c, p, now, is, dirs, whole)
		}
	}
	for k, f := range was.Funcs {
		if g, ok := is.Funcs[k]; !ok || g.Body != f.Body || g.Layout != f.Layout { // its lines moved inside it: the map's lines of it no longer hold (#1648)
			changed = append(changed, lang.Block{File: p, From: f.From, To: f.To})
		}
	}
	for k, g := range is.Funcs {
		if _, ok := was.Funcs[k]; !ok && g.Implicit && !adds {
			dirs[path.Dir(p)] = true
		}
	}
	return changed
}

// skeletonChanged adds to dirs and whole what a change outside the
// function bodies of the production file p, now is, changes (Q66).
func skeletonChanged(c Cache, p string, now Tree, is lang.Shape, dirs map[string]bool, whole map[string]bool) {
	dirs[path.Dir(p)] = true
	for _, class := range is.Classes { // a test that only reads its constant ran no line (#286)
		for q, tf := range now.Tests {
			if pkg, found := PackageOf(c.Map.Packages, q); found && slices.Contains(tf.Names, class) {
				whole[pkg] = true
			}
		}
		for g, s := range now.Shapes { // its code may read the constant
			if slices.Contains(s.Names, class) {
				dirs[path.Dir(g)] = true // ponytail: g's dir, not g; narrow both with the file rule
			}
		}
	}
}

// linked are the paths the files of dir import in t, tests and production
// code alike: what dir's test binary imports directly (#731).
func linked(t Tree, dir string) map[string]bool {
	used := map[string]bool{}
	add := func(q string, ds []lang.Decl) {
		for _, d := range ds {
			if d.Import != "" && path.Dir(q) == dir {
				used[d.Import] = true
			}
		}
	}
	for q, ds := range t.Decls {
		add(q, ds)
	}
	for q, f := range t.Tests {
		add(q, f.Decls)
	}
	return used
}

// kept says whether is still has each test of was.
func kept(was, is map[string]string) bool {
	for name := range was {
		if _, ok := is[name]; !ok {
			return false
		}
	}
	return true
}

// imported are the paths the test files of p's dir import in files: what
// that dir's test binary links (Q95).
func imported(files map[string]TestFile, p string) map[string]bool {
	used := map[string]bool{}
	for q, f := range files {
		if path.Dir(q) == path.Dir(p) {
			for _, d := range f.Decls {
				used[d.Import] = true
			}
		}
	}
	return used
}

// Gone are the tests of c's tree that their package no longer has in now
// (Q90): a test moved to another file of its package is not gone.
// ponytail: a file in no package names package "": StaleThrough rebuilds the map.
func Gone(c Cache, now Tree) []lang.Unit {
	has := map[lang.UnitID]bool{}
	for p, f := range now.Tests {
		pkg, _ := PackageOf(c.Map.Packages, p)
		for name := range f.Tests {
			has[lang.UnitID{pkg, name}] = true
		}
	}
	var gone []lang.Unit
	for p, f := range c.Tree.Tests {
		pkg, _ := PackageOf(c.Map.Packages, p)
		for name := range f.Tests {
			if !has[lang.UnitID{pkg, name}] {
				gone = append(gone, lang.Unit{Package: pkg, Test: name})
			}
		}
	}
	return gone
}

// Fallback names the packages of now whose change the map of c cannot
// answer: outside functions, a new implicit function, a production file gone
// (ADR 0007, Q66), but not a file that only grew addable code (#764).
// Their importers' tests are affected. A changed const or type counts:
// without a standing answer nothing tells who uses it (Q115).
func Fallback(c Cache, now Tree) []string {
	_, dirs, _, _, consts, types, _ := changes(c, now)
	for _, changed := range []map[string][]lang.Line{consts, types} {
		for dir := range changed {
			dirs[dir] = true
		}
	}
	return packagesIn(c.Map.Packages, dirs)
}

// packagesIn are the packages of pkgs (package -> dir) in dirs, sorted.
func packagesIn(pkgs map[string]string, dirs map[string]bool) []string {
	var out []string
	for pkg, dir := range pkgs {
		if dirs[dir] {
			out = append(out, pkg)
		}
	}
	slices.Sort(out)
	return out
}

// ImportsChanged says whether a production file of both c and now has other
// imports, or a new one imports a path no old production file of its dir
// does (#720): whether that links new code is the dependency tree's
// question (Q66).
func ImportsChanged(c Cache, now Tree) bool {
	for p, is := range now.Shapes {
		was, ok := c.Tree.Shapes[p]
		if ok && was.Imports != is.Imports || !ok && importsNew(c.Tree.Decls, p, now.Decls[p]) {
			return true
		}
	}
	return false
}

// importsNew says whether decls, of the file p, import a path no file of
// p's dir in old does.
func importsNew(old map[string][]lang.Decl, p string, decls []lang.Decl) bool {
	used := map[string]bool{}
	for q, ds := range old {
		if path.Dir(q) == path.Dir(p) {
			for _, d := range ds {
				used[d.Import] = true
			}
		}
	}
	for _, d := range decls {
		if d.Import != "" && !used[d.Import] {
			return true
		}
	}
	return false
}

// AffectedWith are the units of c that the code in now, whose files are
// under root, may affect, with standing, the lines standing for a line
// (#920), and conversions, as StaleWith: the stale
// units, the failed ones (they count as running everything), and for each
// package whose tests build a package the map cannot answer for, or that
// links other packages than at HEAD, its tests whole, none of a package
// that runs whole (#473) (ADR 0007, Q66). The units that ran its code (a
// program run as a child, #194) run too when its own build links that
// package, not only its tests (#716), or when it is relinked: Cache.Deps
// holds test deps only. deps lists the test and build dependency trees of
// now, only when needed; empty for none, nil for all: no usable map or
// package list. A test gone from its package is none of them, with its data
// sets (Q90, #619): if it alone was affected, none is. A changed const the
// standing answer answers for is one the map can answer (Q115), and so is a
// changed type both answers answer for (#1443).
func AffectedWith(c Cache, now Tree, root string, standing func([]lang.Line) (map[lang.Line]lang.Stand, error), conversions func([]lang.Line) ([]lang.Line, error), deps func() (test, build map[string][]string)) []lang.Unit {
	if len(c.Map.Units) == 0 {
		return nil
	}
	c.Map = Forget(c.Map, Gone(c, now))
	stale, _, dirs, all := staleAnd(c, now, root, standing, conversions, nil) // Relinked's below, if the tree is listed at all
	if all {
		return nil
	}
	stale = append([]lang.Unit{}, stale...)      // none is not all
	c.Map = Forget(c.Map, missingTables(c, now)) // stale has these tables whole (#2060)
	for _, u := range c.Map.Units {
		if u.Failed {
			stale = append(stale, u)
		}
	}
	fallback := packagesIn(c.Map.Packages, dirs)
	if len(fallback) == 0 && !ImportsChanged(c, now) {
		return once(stale)
	}
	listed, build := deps()
	if listed == nil {
		return nil
	}
	links := func(deps []string) bool {
		return slices.ContainsFunc(deps, func(d string) bool { return slices.Contains(fallback, d) })
	}
	stale = append(stale, Relinked(c, listed)...)
	for _, pkg := range slices.Sorted(maps.Keys(listed)) {
		if !links(listed[pkg]) {
			continue
		}
		stale = append(stale, lang.Unit{Package: pkg})
		if links(build[pkg]) {
			stale = append(stale, ranCodeOf(c.Map, pkg)...)
		}
	}
	return outsideWhole(once(stale))
}

// once is units without the repeats of a unit, each in its first place
// (#1774): a units run looks each one up in the outcome store.
func once(units []lang.Unit) []lang.Unit {
	seen := map[lang.UnitID]bool{}
	return slices.DeleteFunc(units, func(u lang.Unit) bool {
		k := lang.UnitID{u.Package, u.Test}
		if seen[k] {
			return true
		}
		seen[k] = true
		return false
	})
}

// outsideWhole drops from units each one of a package that units also run
// whole: that run runs it already (#473).
func outsideWhole(units []lang.Unit) []lang.Unit {
	whole := map[string]bool{}
	for _, u := range units {
		if u.Test == "" {
			whole[u.Package] = true
		}
	}
	return slices.DeleteFunc(units, func(u lang.Unit) bool { return u.Test != "" && whole[u.Package] })
}

// set is s sorted, without repeats.
func set(s []string) []string {
	return slices.Compact(slices.Sorted(slices.Values(s)))
}

// PackageOf is the package that is file (a PHP test class, #286) or whose
// dir (in pkgs: package -> dir) holds file, or the nearest dir above it.
func PackageOf(pkgs map[string]string, file string) (string, bool) {
	byDir := map[string]string{}
	for pkg, dir := range pkgs {
		byDir[dir] = pkg
	}
	for dir := file; ; dir = path.Dir(dir) {
		if pkg, ok := byDir[dir]; ok {
			return pkg, true
		}
		if dir == "." {
			return "", false
		}
	}
}

// ranAny says whether a block of ran lies in one of funcs.
func ranAny(ran, funcs []lang.Block) bool {
	for _, b := range ran {
		for _, f := range funcs {
			if b.File == f.File && f.From <= b.From && b.To <= f.To {
				return true
			}
		}
	}
	return false
}

// ranIn says whether a block of ran lies in a file of one of dirs.
func ranIn(ran []lang.Block, dirs map[string]bool) bool {
	for _, b := range ran {
		if dirs[path.Dir(b.File)] {
			return true
		}
	}
	return false
}

// newPackage is the path of a package in dir that pkgs (package -> dir)
// does not list yet, told from a listed one: a package's path is the
// module's path joined with its dir.
func newPackage(pkgs map[string]string, dir string) (string, bool) {
	for _, pkg := range slices.Sorted(maps.Keys(pkgs)) {
		d := pkgs[pkg]
		if d == "." {
			return path.Join(pkg, dir), true
		}
		if module, ok := strings.CutSuffix(pkg, "/"+d); ok {
			return path.Join(module, dir), true
		}
	}
	return "", false
}

// NamesDir says whether pkg is the name that pkgs (package -> dir) has, or
// that todd builds from it, for the package in dir.
func NamesDir(pkgs map[string]string, pkg, dir string) bool {
	built, ok := newPackage(pkgs, dir)
	return pkgs[pkg] == dir || ok && built == pkg
}

// Moved is m with each unit's blocks on the lines of is: a block in a
// function of was moves as far as that function moved (#211). A block of
// a removed function stays; its units re-run anyway. A test gone from its
// package leaves, with its data sets (Q90).
func Moved(m lang.CoverageMap, was, is Tree) lang.CoverageMap {
	m = Forget(m, Gone(Cache{Tree: was, Map: m}, is))
	out := m
	out.Units = nil
	for _, u := range m.Units {
		u.Ran = slices.Clone(u.Ran)
		for i, b := range u.Ran {
			for k, f := range was.Shapes[b.File].Funcs {
				if g, ok := is.Shapes[b.File].Funcs[k]; ok && f.From <= b.From && b.To <= f.To {
					u.Ran[i].From += g.From - f.From
					u.Ran[i].To += g.From - f.From
				}
			}
		}
		out.Units = append(out.Units, u)
	}
	return out
}

// Merge is old with the units of rerun in place of those of the same name,
// and in place of all units of the packages re-run whole. The embedded
// files and the packages that embed are rerun's: a re-run lists those of
// every package (#863).
func Merge(old, rerun lang.CoverageMap, whole ...string) lang.CoverageMap {
	fresh := map[lang.UnitID]bool{}
	for _, u := range rerun.Units {
		fresh[lang.UnitID{u.Package, u.Test}] = true
	}
	m := lang.CoverageMap{Unseen: rerun.Unseen, Embedding: rerun.Embedding, Packages: map[string]string{}}
	for _, u := range old.Units {
		if !fresh[lang.UnitID{u.Package, u.Test}] && !slices.Contains(whole, u.Package) {
			m.Units = append(m.Units, u)
			m.Packages[u.Package] = old.Packages[u.Package] // a package with units stays (#821)
		}
	}
	maps.Copy(m.Packages, rerun.Packages)
	m.Units = append(m.Units, rerun.Units...)
	return m
}

// Forget is m without the units asked to re-run, each test's data sets
// with it (#156): the re-run returns those of now, so a data set renamed
// or a test turned into a table leaves no old unit behind (#227).
func Forget(m lang.CoverageMap, asked []lang.Unit) lang.CoverageMap {
	out := m
	out.Units = slices.DeleteFunc(slices.Clone(m.Units), func(u lang.Unit) bool {
		return slices.ContainsFunc(asked, func(a lang.Unit) bool {
			return a.Package == u.Package && (a.Test == u.Test || strings.HasPrefix(u.Test, a.Test+"/"))
		})
	})
	return out
}
