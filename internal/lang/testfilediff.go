package lang

// TestFileDiff is what differs between two versions of one test file, old
// and new, by the rule of Shape (Q85, #1582): formatting and comments the
// language does not act on are no difference. A caller asks its methods.
type TestFileDiff struct {
	Funcs []FuncChange // each function of either version, a helper that repeats a name once
	Decls []string     // the types, consts and variables through which it can change a test that names them, sorted
	Whole bool         // it can change each test, by more than Funcs and Decls name; then they may be empty
}

// FuncChange is one function of a test file in a TestFileDiff.
type FuncChange struct {
	Name     string // a method's with its receiver's type
	Test     bool   // a test, by the language's rule; else a helper
	Change   Change
	From, To int // its lines in the old version, 0 if Added
}

// Change is how a function of the old version of a file is in the new one.
type Change int

// The kinds of a Change.
const (
	Same Change = iota
	Added
	Changed
	Deleted
)

// TestFileDiffer is an adapter that gives the diff of two versions of a test
// file. It is an Additive: Mentions finds the tests that Decls reach.
type TestFileDiffer interface {
	Additive
	// TestFileDiff is the diff from old to new; an empty version is a file
	// that is not there. An error: a version does not parse, or declares two
	// tests of one name.
	TestFileDiff(old, new []byte) (TestFileDiff, error)
}

// DiffTestFile is l's diff of the test file old to new. If l gives none,
// each test changed (fails closed, Q128).
func DiffTestFile(l Language, old, new []byte) TestFileDiff {
	d, ok := l.(TestFileDiffer)
	if !ok {
		return TestFileDiff{Whole: true}
	}
	diff, err := d.TestFileDiff(old, new)
	if err != nil {
		return TestFileDiff{Whole: true}
	}
	return diff
}

// ChangedTests are the tests of the file that d adds, changes or deletes.
// all: each test of the package may be another one, and names is empty.
func (d TestFileDiff) ChangedTests() (names []string, all bool) {
	if d.Whole {
		return nil, true
	}
	for _, f := range d.Funcs {
		if f.Test && f.Change != Same {
			names = append(names, f.Name)
		}
	}
	return names, false
}

// ChangedHelperLines are the lines, in the old version, of the helpers that
// d changes or deletes.
func (d TestFileDiff) ChangedHelperLines() map[int]bool {
	lines := map[int]bool{}
	for _, f := range d.Funcs {
		if f.Test || f.Change != Changed && f.Change != Deleted {
			continue
		}
		for line := f.From; line <= f.To; line++ {
			lines[line] = true
		}
	}
	return lines
}

// ChangedDecls are the names by which d changes a test that names one.
func (d TestFileDiff) ChangedDecls() []string { return d.Decls }
