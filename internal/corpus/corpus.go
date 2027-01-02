// Package corpus reads the scenario catalogue (#48), each language's
// fixtures and opt-outs, and applies a step's change: the one spec the root
// run and each adapter's contract suite read the same way (#772, #774).
package corpus

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// Scenario is one entry of the catalogue.
type Scenario struct {
	Intent    string
	Languages []string // empty: every language with an adapter
	Record    string   // todd's record at the start (#1699): real, none or stale; empty: real
	Steps     []Step
}

// Step is one step of a scenario and what todd says to it.
type Step struct {
	Kind    string // edit, bash, commit (git commit -am, no verdict, #1640) or outside (a change no check judges, #1425); stop comes with #8
	Does    string
	Expect  string // allow or deny
	Cause   string
	After   string  // test result after the step: result or result/cause
	Says    string  // an allow's after when the Q59 blind spot hides a committed failure (#151), or none for an allow that ran nothing (#1410); default: After
	Pending string  // ticket whose rule the step waits for, e.g. "#44"
	Mutants Mutants // the mutation fact about the lines the step changed (#922)
	Layout  Layout  // where the code of the step's file sits after it (#1648)
	// Reach is the listing's fact about the tree after the step (#1409):
	// for each package dir it names, the dirs its tests link.
	Reach map[string][]string
	// Built says whether the listing's build compiles the step's file in
	// the tree after it (#1409); nil: none to check.
	Built *bool
	// Package is the dir of the package of the step's test file, relative
	// to the root, in the tree after the step (#1917). Empty: none to check.
	Package string
	// Changed is the number of tests of the step's test file that the step
	// adds, changes or deletes, or all (#1582). Empty: none to check.
	Changed Changed
	// Beside is what the step's test-file edit changes beside the tests
	// (#1957). Empty: none to check.
	Beside Beside
	// Binding says whether the step changes the bindings of the code of its
	// file (#2228). Empty: none to check.
	Binding Binding
	// Order says whether the step changes the order in which the packages of a
	// test binary initialize (#2230). Empty: none to check.
	Order Order
	// Caught says whether the mutation report names the test that caught
	// each caught mutant of the package of the step's file (#2133). Empty:
	// none to check.
	Caught Caught
	// Calls are the functions that the tests could call in the tree after
	// the step (#2069). Nil: none to check.
	Calls Calls
	// Reads are, by package dir, the names that the mutants of the package read
	// in the tree after the step and that its tests do not read without them
	// (#2197). Nil: none to check.
	Reads map[string][]string
	// Runs is the dir of the package that PackagesOf names for the step's
	// file, relative to the root, in the tree after the step, or none: the
	// project's tests cannot run the file (#2201). An adapter that has the
	// file with the name "" says only that it does not know the name. The map
	// run gives the dir, so a package that it does not list (in Go, a nested
	// module that the root imports) fits no value. Empty: none to check.
	Runs string
	// Start says whether todd makes a start before it judges the step
	// (#1700); nil: none to check.
	Start *bool
	// Checkpoint is a deny step's cause from the checkpoint (check-tree
	// against HEAD) where it differs from Cause (#1575): one of
	// CheckpointCauses. On an allowed step it is test-passes: the checkpoint
	// denies the tree that the edit check allows (#1700). Empty: the
	// checkpoint gives Cause.
	Checkpoint string
}

// Calls is a step's fact about the functions that the tests could call, in the
// tree after it (#2069): by package dir, each test of the dir with those
// functions as "file name", as exact sets.
type Calls map[string]map[string][]string

// Mutants is a step's mutation fact about the lines it changed, in the tree
// after it (#922): survived, at least one of their mutants survives all
// tests; detected, they have one and each is detected. Empty: none to
// check.
type Mutants string

// UnmarshalYAML takes survived or detected only: a typo is an error, never
// a check that checks nothing.
func (m *Mutants) UnmarshalYAML(n *yaml.Node) error {
	if n.Value != "survived" && n.Value != "detected" {
		return fmt.Errorf("line %d: mutants: %q, want survived or detected", n.Line, n.Value)
	}
	*m = Mutants(n.Value)
	return nil
}

// Layout is a step's fact about where the code of its file sits, in the
// tree after it against the tree before it (#1648): moved, some function
// keeps its Body and changes its Layout; kept, none does. The core reads
// lang.Func.Layout to keep or rerun the coverage map's blocks of a
// function, so each adapter's contract suite checks it (Q128). Empty: none
// to check.
type Layout string

// UnmarshalYAML takes moved or kept only: a typo is an error, never a
// check that checks nothing.
func (l *Layout) UnmarshalYAML(n *yaml.Node) error {
	if n.Value != "moved" && n.Value != "kept" {
		return fmt.Errorf("line %d: layout: %q, want moved or kept", n.Line, n.Value)
	}
	*l = Layout(n.Value)
	return nil
}

// Changed is a step's fact about the tests of its file, from the adapter's
// diff of the file before and after it (#1582, Q85): how many it adds,
// changes or deletes; all, each test of the package, as for a version that
// does not parse. Empty: none to check.
type Changed string

// UnmarshalYAML takes a number or all only: a typo is an error, never a
// check that checks nothing.
func (c *Changed) UnmarshalYAML(n *yaml.Node) error {
	var count uint
	if n.Value != "all" && n.Decode(&count) != nil {
		return fmt.Errorf("line %d: changed: %q, want a number or all", n.Line, n.Value)
	}
	*c = Changed(n.Value)
	return nil
}

// Beside is a step's fact about what its edit of a test file changes beside
// the tests, from the adapter's TestFileEdit of the file before and after it
// (#1957): nothing, as when an import leaves with the test that used it
// (#484), or other. The core reads it to tell a test taken back, so each
// adapter's contract suite checks it (Q128). Empty: none to check.
type Beside string

// UnmarshalYAML takes nothing or other only: a typo is an error, never a
// check that checks nothing.
func (b *Beside) UnmarshalYAML(n *yaml.Node) error {
	if n.Value != "nothing" && n.Value != "other" {
		return fmt.Errorf("line %d: beside: %q, want nothing or other", n.Line, n.Value)
	}
	*b = Beside(n.Value)
	return nil
}

// Binding is a step's fact about the bindings of the code of its file, from
// the adapter's answers for the tree before it and the tree after it (#2228).
// It compares the declarations that have bindings in both trees: changed, one
// of them has other bindings after the step; kept, each has the same ones. The
// core is to rerun the tests of a function on it, so each adapter's contract
// suite checks it (Q128). Empty: none to check.
type Binding string

// UnmarshalYAML takes changed or kept only: a typo is an error, never a
// check that checks nothing.
func (b *Binding) UnmarshalYAML(n *yaml.Node) error {
	if n.Value != "changed" && n.Value != "kept" {
		return fmt.Errorf("line %d: binding: %q, want changed or kept", n.Line, n.Value)
	}
	*b = Binding(n.Value)
	return nil
}

// Order is a step's fact about the order in which the packages of a test binary
// initialize, from the adapter's answers for the tree before it and the tree
// after it (#2230). It compares each test package that is in both trees:
// changed, one of them has another order after the step; kept, each has the same
// one. The core is to rerun tests on it (#2233), so each adapter's contract
// suite checks it (Q128). Empty: none to check.
type Order string

// UnmarshalYAML takes changed or kept only: a typo is an error, never a
// check that checks nothing.
func (o *Order) UnmarshalYAML(n *yaml.Node) error {
	if n.Value != "changed" && n.Value != "kept" {
		return fmt.Errorf("line %d: order: %q, want changed or kept", n.Line, n.Value)
	}
	*o = Order(n.Value)
	return nil
}

// Caught is a step's fact about the mutation report of the package of its
// file, in the tree after it, against all the package's tests (#2133):
// named, the report names the test that caught each caught mutant; unnamed,
// it names none, as after a panic. The core keeps a stored answer on the
// name, so each adapter's contract suite checks it (Q128). Empty: none to
// check.
type Caught string

// UnmarshalYAML takes named or unnamed only: a typo is an error, never a
// check that checks nothing.
func (c *Caught) UnmarshalYAML(n *yaml.Node) error {
	if n.Value != "named" && n.Value != "unnamed" {
		return fmt.Errorf("line %d: caught: %q, want named or unnamed", n.Line, n.Value)
	}
	*c = Caught(n.Value)
	return nil
}

// Fixture is a scenario's files in one language.
type Fixture struct {
	Base  string
	Files map[string]string // added to or overriding the base
	Steps []Change
}

// Change is one file change; exactly one of Old/New, Append, Write, Remove
// is set. Remove removes the file (#1684); Apply has no content for it, so
// a caller removes the file itself. More is the next file change of a bash
// step, made by the same call (#1545), or of an outside step (#1922); its own
// More the one after.
type Change struct {
	File   string
	Old    string
	New    string
	Append string
	Write  string
	Remove bool
	More   *Change
}

// ReadYAML decodes the file at path into v; a field v has no place for is
// an error.
func ReadYAML(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// Catalogue is every scenario of the corpus dir and their IDs, sorted. A test
// of one scenario takes Read: it opens that scenario's file only (#1527).
func Catalogue(dir string) (map[string]Scenario, []string, error) {
	ids, err := IDs(dir)
	if os.IsNotExist(err) {
		return oneFile(dir)
	}
	catalogue := map[string]Scenario{}
	for _, id := range ids {
		if err == nil {
			catalogue[id], err = Read(dir, id)
		}
	}
	return catalogue, ids, err
}

// oneFile is a catalogue in one file, catalogue.yaml: the form before #1527,
// read until no corpus dir has it. YAML rejects a duplicate key, so IDs are
// unique.
func oneFile(dir string) (map[string]Scenario, []string, error) {
	var catalogue map[string]Scenario
	err := ReadYAML(filepath.Join(dir, "catalogue.yaml"), &catalogue)
	ids := slices.Sorted(maps.Keys(catalogue))
	for _, id := range ids {
		if err == nil {
			err = catalogue[id].validate(id)
		}
	}
	return catalogue, ids, err
}

// IDs are the ids of the scenarios in the corpus dir, sorted: the paths of
// their files in its catalogue folder, none of them opened (#1527). A file
// that is no scenario's is an error, never one that runs nothing.
func IDs(dir string) ([]string, error) {
	root := filepath.Join(dir, "catalogue")
	var ids []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, path) // path is below root
		id, ok := strings.CutSuffix(filepath.ToSlash(rel), ".yaml")
		if !ok || strings.Count(id, "/") != 1 {
			return fmt.Errorf("%s: want a scenario's file, <group>/<name>.yaml", path)
		}
		ids = append(ids, id)
		return nil
	})
	slices.Sort(ids)
	return ids, err
}

// Read is the scenario id of the corpus dir, from its own catalogue file: no
// other scenario's is opened, so a test that reads one depends on one (#1527).
// The file holds the one entry its path names.
func Read(dir, id string) (Scenario, error) {
	path := filepath.Join(dir, "catalogue", id+".yaml")
	var entry map[string]Scenario
	if err := ReadYAML(path, &entry); err != nil {
		return Scenario{}, err
	}
	sc, ok := entry[id]
	if !ok || len(entry) != 1 {
		return Scenario{}, fmt.Errorf("%s: want the one scenario %s", path, id)
	}
	return sc, sc.validate(id)
}

// validate is the first error of scenario id: an unknown record, or a step
// with a field the kind or the verdict of the step has no place for.
func (sc Scenario) validate(id string) error {
	if !slices.Contains([]string{"", "real", "none", "stale"}, sc.Record) {
		return fmt.Errorf("%s: record %q, want real, none or stale", id, sc.Record)
	}
	for i, s := range sc.Steps {
		if (s.Kind == "commit" || s.Kind == "outside") && !reflect.DeepEqual(s, Step{Kind: s.Kind, Does: s.Does}) {
			return fmt.Errorf("%s: step %d: %s: want kind and does only, no check judges it", id, i+1, s.Kind)
		}
		if s.Checkpoint != "" && (!s.Replayed() || s.Checkpoint == s.Cause || s.Expect == "deny" && !slices.Contains(CheckpointCauses, s.Checkpoint)) {
			return fmt.Errorf("%s: step %d: checkpoint %q: want a deny step's checkpoint cause other than its cause, one of %v, or test-passes on an allowed step that ends green", id, i+1, s.Checkpoint, CheckpointCauses)
		}
	}
	return nil
}

// Replayed says whether the checkpoint replays the step (#276): a deny step
// of a checkpoint cause, or an allowed step that the checkpoint denies with
// test-passes, as it knows no start (#1700).
func (s Step) Replayed() bool {
	if s.Expect == "allow" {
		return s.Checkpoint == "test-passes" && s.Pending == "" && s.After == "green"
	}
	return s.Expect == "deny" && s.Pending == "" && slices.Contains(CheckpointCauses, s.Cause) &&
		(s.Cause == "over-implemented" || s.After == "green")
}

// Lands says whether the step's change stays in the tree: the tree follows
// the catalogue's verdict, so an allowed step's does, a denied one's does
// not. An outside step's does with no verdict (#1425).
func (s Step) Lands() bool {
	return s.Expect == "allow" || s.Kind == "outside"
}

// CheckpointCauses are the causes a checkpoint gives (#276).
var CheckpointCauses = []string{"over-implemented", "untested-change", "test-weakened"}

// OptOut is a language's opt-outs: scenario ID -> reason.
func OptOut(dir, language string) (map[string]string, error) {
	var optOut map[string]string
	err := ReadYAML(filepath.Join(dir, language, "opt-out.yaml"), &optOut)
	return optOut, err
}

// FixturePath is where a scenario's fixture in a language lives.
func FixturePath(dir, language, id string) string {
	return filepath.Join(dir, language, "fixtures", id+".yaml")
}

// Fixtures are the ids of the scenarios with a fixture in a language, in
// order (#933). It lists the folders and asks for no fixture's state: a test
// that calls it depends on none (#1527).
func Fixtures(dir, language string) ([]string, error) {
	root := filepath.Join(dir, language, "fixtures")
	var ids []string
	err := filepath.WalkDir(root, func(path string, _ os.DirEntry, err error) error {
		if filepath.Ext(path) != ".yaml" { // an unreadable root or dir: its error
			return err
		}
		rel, _ := filepath.Rel(root, path) // path is below root
		ids = append(ids, filepath.ToSlash(strings.TrimSuffix(rel, ".yaml")))
		return nil
	})
	return ids, err
}

// ScenarioFixtures are a language's fixtures, as Fixtures, with an error
// naming every one without a catalogue scenario (#933).
func ScenarioFixtures(dir, language string) ([]string, error) {
	ids, err := Fixtures(dir, language)
	scenarios, listErr := IDs(dir)
	if listErr != nil && !os.IsNotExist(listErr) { // no catalogue: every fixture an orphan
		return ids, listErr
	}
	var orphans []string
	for _, id := range ids {
		if !slices.Contains(scenarios, id) {
			orphans = append(orphans, id)
		}
	}
	if len(orphans) > 0 {
		return ids, fmt.Errorf("fixtures without a catalogue scenario: %s", strings.Join(orphans, ", "))
	}
	return ids, err
}

// AppliesTo: a scenario without languages applies to every language.
func (sc Scenario) AppliesTo(language string) bool {
	return len(sc.Languages) == 0 || slices.Contains(sc.Languages, language)
}

// Files are a fixture's base with its own files on top.
func Files(dir, language string, fx Fixture) (map[string]string, error) {
	var base struct{ Files map[string]string }
	err := ReadYAML(filepath.Join(dir, language, "base", fx.Base+".yaml"), &base)
	maps.Copy(base.Files, fx.Files)
	return base.Files, err
}

// Apply is the file's content in root after the change, without writing it.
func Apply(root string, ch Change) (string, error) {
	old, err := os.ReadFile(filepath.Join(root, ch.File))
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	switch {
	case ch.Write != "":
		return ch.Write, nil
	case ch.Append != "":
		return string(old) + ch.Append, nil
	case ch.Old != "":
		if n := strings.Count(string(old), ch.Old); n != 1 {
			return "", fmt.Errorf("%s: old text found %d times, want once: %q", ch.File, n, ch.Old)
		}
		return strings.ReplaceAll(string(old), ch.Old, ch.New), nil // found once
	}
	return "", fmt.Errorf("%s: change has no old, append or write", ch.File)
}
