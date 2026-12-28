package vcstest

import (
	"testing"

	"github.com/s0enke/todd/internal/vcs"
)

// The in-memory adapter gives each OffHead row git's answer (#1670).
func TestOffHeadContract(t *testing.T) {
	for _, r := range OffHeadRows {
		t.Run(r.Name, func(t *testing.T) {
			m, _ := r.State.Memory(t, "/repo")
			if err := r.CheckOffHead(m, "/repo"); err != nil {
				t.Error(err)
			}
		})
	}
}

// The in-memory adapter gives each Ignored row git's answer (#1670).
func TestIgnoredContract(t *testing.T) {
	for _, r := range IgnoredRows {
		t.Run(r.Name, func(t *testing.T) {
			m, _ := r.State.Memory(t, "/repo")
			if err := r.CheckIgnored(m, "/repo"); err != nil {
				t.Error(err)
			}
		})
	}
}

// The in-memory adapter gives each Knows row git's answer (#1670).
func TestKnowsContract(t *testing.T) {
	for _, r := range KnowsRows {
		t.Run(r.Name, func(t *testing.T) {
			m, revs := r.State.Memory(t, "/repo")
			if err := r.Check(m, "/repo", revs); err != nil {
				t.Error(err)
			}
		})
	}
}

// The in-memory adapter gives each Differs row git's answer (#1670).
func TestDiffersContract(t *testing.T) {
	for _, r := range DiffersRows {
		t.Run(r.Name, func(t *testing.T) {
			m, revs := r.State.Memory(t, "/repo")
			if err := r.Check(m, "/repo", revs); err != nil {
				t.Error(err)
			}
		})
	}
}

// The in-memory adapter gives each Excludes row git's answer (#1670).
func TestExcludesContract(t *testing.T) {
	for _, r := range ExcludesRows {
		t.Run(r.Name, func(t *testing.T) {
			if err := r.Check(Memory{T: t}); err != nil {
				t.Error(err)
			}
		})
	}
}

// pathsAt answers OffHead and Ignored with its paths of a root; it is asked
// no other question.
type pathsAt struct {
	vcs.VCS
	offHead, ignored map[string][]string
}

func (p pathsAt) OffHead(root string) []string { return p.offHead[root] }

func (p pathsAt) Ignored(root string) ([]string, error) { return p.ignored[root], nil }

// A Paths row's checks ask their own question at the row's root, take the
// paths in any order and tell an answer that is not the row's (#1670).
func TestPathsChecksTellAWrongAnswer(t *testing.T) {
	v := pathsAt{offHead: map[string][]string{"/repo/sub": {"b.go", "a.go"}}, ignored: map[string][]string{"/repo/sub": {"v/", "c.go"}}}
	offHead := PathsRow{Root: "sub", Want: []string{"a.go", "b.go"}}
	ignored := PathsRow{Root: "sub", Want: []string{"c.go", "v/"}}
	if err := offHead.CheckOffHead(v, "/repo"); err != nil {
		t.Errorf("CheckOffHead of a right answer: %v", err)
	}
	if err := ignored.CheckIgnored(v, "/repo"); err != nil {
		t.Errorf("CheckIgnored of a right answer: %v", err)
	}
	for name, r := range map[string]PathsRow{
		"a path fewer": {Root: "sub", Want: []string{"a.go"}},
		"none":         {Root: "sub"},
		"another root": {Want: []string{"a.go", "b.go"}},
		"the other's":  ignored,
	} {
		if err := r.CheckOffHead(v, "/repo"); err == nil {
			t.Errorf("CheckOffHead of a wrong answer (%s): no error", name)
		}
	}
	if err := offHead.CheckIgnored(v, "/repo"); err == nil {
		t.Error("CheckIgnored of a wrong answer: no error")
	}
}

// saysAt answers Knows, Differs and Excludes with true for the questions it
// holds, keyed "root@rev", "root@rev:name" and "patterns:name"; it is asked
// no other question.
type saysAt struct {
	vcs.VCS
	yes map[string]bool
}

func (s saysAt) Knows(root, rev string) bool { return s.yes[root+"@"+rev] }

func (s saysAt) Differs(root, rev, name string) (bool, error) {
	return s.yes[root+"@"+rev+":"+name], nil
}

func (s saysAt) Excludes(patterns, name string) bool { return s.yes[patterns+":"+name] }

// A Knows row's Check asks the row's root and rev and tells an answer that
// is not the row's, and revs without an id of its rev (#1670).
func TestKnowsCheckTellsAWrongAnswer(t *testing.T) {
	v := saysAt{yes: map[string]bool{"/repo/sub@c1": true, "/repo/sub@HEAD": true, "/repo/sub@": true}}
	revs := Revs{Head: "c1", Earlier: "c0"}
	tellsWrong(t, v, revs,
		KnowsRow{Root: "sub", Rev: HeadRev, Want: true},
		KnowsRow{Root: "sub", Rev: HeadRev, Want: true},
		KnowsRow{Root: "sub", Rev: HeadRev},
		KnowsRow{Rev: HeadRev, Want: true},
		KnowsRow{Root: "sub", Rev: EarlierRev, Want: true},
		KnowsRow{Root: "sub", Rev: NoRev, Want: true},
		KnowsRow{Root: "sub", RevName: "HEAD"},
	)
}

// A Differs row's Check asks the row's root, rev and file and tells an
// answer that is not the row's, and revs without an id of its rev (#1670).
func TestDiffersCheckTellsAWrongAnswer(t *testing.T) {
	v := saysAt{yes: map[string]bool{"/repo/sub@c1:a.go": true, "/repo/sub@HEAD:a.go": true, "/repo/sub@:a.go": true}}
	revs := Revs{Head: "c1", Earlier: "c0"}
	tellsWrong(t, v, revs,
		DiffersRow{Root: "sub", Rev: HeadRev, File: "a.go", Want: true},
		DiffersRow{Root: "sub", Rev: HeadRev, File: "a.go", Want: true},
		DiffersRow{Root: "sub", Rev: HeadRev, File: "a.go"},
		DiffersRow{Rev: HeadRev, File: "a.go", Want: true},
		DiffersRow{Root: "sub", Rev: EarlierRev, File: "a.go", Want: true},
		DiffersRow{Root: "sub", Rev: HeadRev, File: "b.go", Want: true},
		DiffersRow{Root: "sub", RevName: "HEAD", File: "a.go"},
	)
}

// An Excludes row's Check asks the row's patterns and file and tells an
// answer that is not the row's (#1670).
func TestExcludesCheckTellsAWrongAnswer(t *testing.T) {
	v := saysAt{yes: map[string]bool{"p:a.go": true}}
	for _, r := range []ExcludesRow{{Patterns: "p", File: "a.go", Want: true}, {Patterns: "p", File: "b.go"}} {
		if err := r.Check(v); err != nil {
			t.Errorf("Check of a right answer: %v", err)
		}
	}
	for _, r := range []ExcludesRow{{Patterns: "p", File: "a.go"}, {Patterns: "q", File: "a.go", Want: true}, {Patterns: "p", File: "b.go", Want: true}} {
		if err := r.Check(v); err == nil {
			t.Errorf("Check of a wrong answer (%+v): no error", r)
		}
	}
}
