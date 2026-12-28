package vcstest

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/vcs"
)

// The in-memory adapter gives each Changed row git's answers (#1669).
func TestChangedContract(t *testing.T) {
	for _, r := range ChangedRows {
		t.Run(r.Name, func(t *testing.T) {
			m, revs := r.State.Memory(t, "/repo")
			if err := r.Check(m, "/repo", revs); err != nil {
				t.Error(err)
			}
		})
	}
}

// changedAt answers Changed and ChangedInRepo at /repo/sub and c1, with
// the names and ok it holds, Changed's as an error unless ok; elsewhere
// none, and no failure. It is asked no other question.
type changedAt struct {
	vcs.VCS
	names, inRepo     []string
	ok, inRepoOK      bool
	askedOf, askedRev string
}

func (c changedAt) Changed(root, rev string) ([]string, error) {
	if root != c.askedOf || rev != c.askedRev {
		return nil, nil
	}
	return c.names, unless(c.ok)
}

// unless is an error, unless ok.
func unless(ok bool) error {
	if ok {
		return nil
	}
	return errors.New("failed")
}

func (c changedAt) ChangedInRepo(root, rev string) ([]string, bool) {
	if root != c.askedOf || rev != c.askedRev {
		return nil, true
	}
	return c.inRepo, c.inRepoOK
}

// A Changed row's Check takes the names in any order and tells an answer to
// either question that is not the row's: other names, or a failure taken
// for a success and the other way round; and revs without an id of its rev
// (#1669).
func TestChangedCheckTellsAWrongAnswer(t *testing.T) {
	right := changedAt{names: []string{"b.go", "a.go"}, inRepo: []string{"sub/b.go", "a.go"}, ok: true, inRepoOK: true, askedOf: "/repo/sub", askedRev: "c1"}
	row := ChangedRow{Root: "sub", Rev: HeadRev, Want: []string{"a.go", "b.go"}, InRepo: []string{"a.go", "sub/b.go"}}
	revs := Revs{Head: "c1"}
	if err := row.Check(right, "/repo", revs); err != nil {
		t.Errorf("Check of a right answer: %v", err)
	}
	wrong := map[string]func(*changedAt){
		"Changed's names":       func(c *changedAt) { c.names = []string{"a.go"} },
		"Changed's ok":          func(c *changedAt) { c.ok = false },
		"ChangedInRepo's names": func(c *changedAt) { c.inRepo = []string{"a.go"} },
		"ChangedInRepo's ok":    func(c *changedAt) { c.inRepoOK = false },
	}
	for name, change := range wrong {
		v := right
		change(&v)
		if err := row.Check(v, "/repo", revs); err == nil {
			t.Errorf("Check of a wrong answer (%s): no error", name)
		}
	}
	failed := changedAt{askedOf: "/repo", askedRev: ""}
	if err := (ChangedRow{Rev: NoRev, Fails: true}).Check(failed, "/repo", revs); err != nil {
		t.Errorf("Check of a right failure: %v", err)
	}
	for name, v := range map[string]changedAt{
		"Changed":       {ok: true, askedOf: "/repo"},
		"ChangedInRepo": {inRepoOK: true, askedOf: "/repo"},
	} {
		if err := (ChangedRow{Rev: NoRev, Fails: true}).Check(v, "/repo", revs); err == nil {
			t.Errorf("Check of a failure that %s takes for a success: no error", name)
		}
	}
	none := changedAt{ok: true, inRepoOK: true, askedOf: "/repo", askedRev: ""}
	if err := (ChangedRow{Rev: HeadRev}).Check(none, "/repo", Revs{}); err == nil {
		t.Error("Check with no id of the row's rev: no error")
	}
}
