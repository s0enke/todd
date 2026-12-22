package vcstest

import (
	"testing"

	"github.com/s0enke/todd/internal/vcs"
)

// none answers no file for IgnoredBy; it is asked no other question.
type none struct{ vcs.VCS }

func (none) IgnoredBy(root, patterns string) map[string]bool { return nil }

// Check tells an adapter's answer that is not the row's from one that is.
func TestCheckTellsAWrongAnswer(t *testing.T) {
	r := Row{Name: "one", Root: "sub", Patterns: "a.go\n", Want: map[string]bool{"a.go": true}}
	if err := r.Check(none{}, "/repo"); err == nil {
		t.Error("Check of a wrong answer: no error")
	}
	if err := (Row{Name: "none", Patterns: "a.go\n"}).Check(none{}, "/repo"); err != nil {
		t.Errorf("Check of a right answer: %v", err)
	}
}

// headAt answers Head with its commit of a root; it is asked no other
// question.
type headAt struct {
	vcs.VCS
	at map[string]string
}

func (h headAt) Head(root string) string { return h.at[root] }

// A Head row's Check asks the row's root and tells an answer that is not
// the adapter's id of the row's commit (#1668).
func TestHeadCheckTellsAWrongAnswer(t *testing.T) {
	tellsWrong(t, headAt{at: map[string]string{"/repo/sub": "c1"}}, Revs{Head: "c1", Earlier: "c0"},
		HeadRow{Name: "right", Root: "sub", Want: HeadRev},
		HeadRow{Name: "no id", Root: "other", Want: HeadRev},
		HeadRow{Name: "the earlier commit", Root: "sub", Want: EarlierRev},
		HeadRow{Name: "no commit", Root: "sub", Want: NoRev},
		HeadRow{Name: "another root", Want: HeadRev},
	)
}

// revRow is a row whose Check takes the ids of the state's commits.
type revRow interface {
	Check(v vcs.VCS, top string, revs Revs) error
}

// tellsWrong asserts that right's Check of v passes with revs, that each
// wrong row's Check fails with revs, and that noID's Check fails with no
// ids.
func tellsWrong[R revRow](t *testing.T, v vcs.VCS, revs Revs, right, noID R, wrong ...R) {
	t.Helper()
	if err := right.Check(v, "/repo", revs); err != nil {
		t.Errorf("Check of a right answer: %v", err)
	}
	for i, r := range wrong {
		if err := r.Check(v, "/repo", revs); err == nil {
			t.Errorf("Check of wrong answer %d: no error", i)
		}
	}
	if err := noID.Check(v, "/repo", Revs{}); err == nil {
		t.Error("Check with no id of the row's commit: no error")
	}
}

// upstreamAt answers UpstreamBase with its merge base of a root; it is
// asked no other question.
type upstreamAt struct {
	vcs.VCS
	at map[string]string
}

func (u upstreamAt) UpstreamBase(root string) string { return u.at[root] }

// An UpstreamBase row's Check asks the row's root and tells an answer that
// is not the adapter's id of the row's commit, and revs without an id of
// it (#1668).
func TestUpstreamBaseCheckTellsAWrongAnswer(t *testing.T) {
	tellsWrong(t, upstreamAt{at: map[string]string{"/repo/sub": "c0"}}, Revs{Head: "c1", Earlier: "c0"},
		UpstreamBaseRow{Name: "right", Root: "sub", Want: EarlierRev},
		UpstreamBaseRow{Name: "no id", Root: "other", Want: EarlierRev},
		UpstreamBaseRow{Name: "HEAD", Root: "sub", Want: HeadRev},
		UpstreamBaseRow{Name: "no merge base", Root: "sub", Want: NoRev},
		UpstreamBaseRow{Name: "another root", Want: EarlierRev},
	)
}

// filesAt answers Files with its files of a root; a root it lacks is
// outside a repo. It is asked no other question.
type filesAt struct {
	vcs.VCS
	at map[string][]string
}

func (f filesAt) Files(root string) ([]string, bool) {
	files, ok := f.at[root]
	return files, ok
}

// A Files row's Check asks the row's root and tells an answer that is not
// the row's, in any order, and one in or outside a repo that the row is
// not (#1668).
func TestFilesCheckTellsAWrongAnswer(t *testing.T) {
	v := filesAt{at: map[string][]string{"/repo/sub": {"b.go", "a.go"}, "/repo/empty": {}}}
	for _, r := range []FilesRow{
		{Name: "right", Root: "sub", Want: []string{"a.go", "b.go"}},
		{Name: "right outside a repo", Root: "other", Fails: true},
	} {
		if err := r.Check(v, "/repo"); err != nil {
			t.Errorf("Check of a right answer (%s): %v", r.Name, err)
		}
	}
	for _, r := range []FilesRow{
		{Name: "a file fewer", Root: "sub", Want: []string{"a.go"}},
		{Name: "another file", Root: "sub", Want: []string{"a.go", "c.go"}},
		{Name: "another root", Want: []string{"a.go", "b.go"}},
		{Name: "in a repo", Root: "sub", Fails: true},
		{Name: "in a repo, with no file", Root: "empty", Fails: true},
	} {
		if err := r.Check(v, "/repo"); err == nil {
			t.Errorf("Check of a wrong answer (%s): no error", r.Name)
		}
	}
}

// deliveredAt answers Delivered with its files, keyed "root@from..to";
// it is asked no other question.
type deliveredAt struct {
	vcs.VCS
	at map[string][]string
}

func (d deliveredAt) Delivered(root, from, to string) []string {
	return d.at[root+"@"+from+".."+to]
}

// A Delivered row's Check asks the row's root and commits and tells an
// answer that is not the row's, and revs without an id of a commit
// (#1668).
func TestDeliveredCheckTellsAWrongAnswer(t *testing.T) {
	v := deliveredAt{at: map[string][]string{"/repo/sub@c0..c1": {"a.go"}, "/repo/sub@..c1": {"a.go"}, "/repo/sub@c0..": {"a.go"}}}
	revs := Revs{Head: "c1", Earlier: "c0"}
	if err := (DeliveredRow{Name: "right", Root: "sub", From: EarlierRev, To: HeadRev, Want: []string{"a.go"}}).Check(v, "/repo", revs); err != nil {
		t.Errorf("Check of a right answer: %v", err)
	}
	for _, r := range []DeliveredRow{
		{Name: "another file", Root: "sub", From: EarlierRev, To: HeadRev, Want: []string{"b.go"}},
		{Name: "none", Root: "sub", From: EarlierRev, To: HeadRev},
		{Name: "another root", From: EarlierRev, To: HeadRev, Want: []string{"a.go"}},
		{Name: "other commits", Root: "sub", From: HeadRev, To: EarlierRev, Want: []string{"a.go"}},
	} {
		if err := r.Check(v, "/repo", revs); err == nil {
			t.Errorf("Check of a wrong answer (%s): no error", r.Name)
		}
	}
	for _, r := range []DeliveredRow{
		{Name: "no id of from", Root: "sub", From: EarlierRev, To: HeadRev, Want: []string{"a.go"}},
		{Name: "no id of to", Root: "sub", From: EarlierRev, To: HeadRev, Want: []string{"a.go"}},
	} {
		ids := Revs{Head: "c1"}
		if r.Name == "no id of to" {
			ids = Revs{Earlier: "c0"}
		}
		if err := r.Check(v, "/repo", ids); err == nil {
			t.Errorf("Check with %s: no error", r.Name)
		}
	}
}

// blobsAt answers Blobs with its content of each name, keyed
// "root@rev:name"; it is asked no other question.
type blobsAt struct {
	vcs.VCS
	at map[string]string
}

func (b blobsAt) Blobs(root, rev string, names []string) map[string]string {
	got := map[string]string{}
	for _, n := range names {
		if c, ok := b.at[root+"@"+rev+":"+n]; ok {
			got[n] = c
		}
	}
	return got
}

// A Blobs row's Check asks the row's root, rev and names and tells an
// answer that is not the row's, and revs without an id of its rev (#1668).
func TestBlobsCheckTellsAWrongAnswer(t *testing.T) {
	v := blobsAt{at: map[string]string{"/repo/sub@c1:a.go": "x\n", "/repo/sub@:a.go": "x\n"}}
	revs := Revs{Head: "c1", Earlier: "c0"}
	want := map[string]string{"a.go": "x\n"}
	if err := (BlobsRow{Name: "right", Root: "sub", Rev: HeadRev, Names: []string{"a.go"}, Want: want}).Check(v, "/repo", revs); err != nil {
		t.Errorf("Check of a right answer: %v", err)
	}
	for _, r := range []BlobsRow{
		{Name: "another content", Root: "sub", Rev: HeadRev, Names: []string{"a.go"}, Want: map[string]string{"a.go": "y\n"}},
		{Name: "the earlier commit", Root: "sub", Rev: EarlierRev, Names: []string{"a.go"}, Want: want},
		{Name: "another root", Rev: HeadRev, Names: []string{"a.go"}, Want: want},
		{Name: "no names", Root: "sub", Rev: HeadRev, Want: want},
	} {
		if err := r.Check(v, "/repo", revs); err == nil {
			t.Errorf("Check of a wrong answer (%s): no error", r.Name)
		}
	}
	if err := (BlobsRow{Name: "no id", Root: "sub", Rev: HeadRev, Names: []string{"a.go"}, Want: want}).Check(v, "/repo", Revs{}); err == nil {
		t.Error("Check with no id of the row's rev: no error")
	}
}
