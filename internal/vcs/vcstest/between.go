package vcstest

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/vcs"
)

// ChangedBetweenRow is one ChangedBetween question about a State and git's
// answer.
type ChangedBetweenRow struct {
	Name     string
	State    State
	Root     string   // the project root, a slash path from the repo top; "" = the top
	From, To Rev      // the commits asked about; NoRev: a rev the repo does not know
	Want     []string // ChangedBetween's answer, relative to Root, in path order
	Fails    bool     // it answers false
}

// ChangedBetweenRows are the contract rows of ChangedBetween.
var ChangedBetweenRows = []ChangedBetweenRow{
	{Name: "the same commit, whatever is on disk", State: State{Tracked: []string{"a.go"}, Untracked: []string{"b.go"}, Disk: map[string]string{"a.go": "new\n"}}, From: HeadRev, To: HeadRev},
	{Name: "a file changed, on disk as at from", State: State{Tracked: []string{"a.go", "b.go"}, Earlier: map[string]string{"a.go": "a\n", "b.go": "b.go\n"}, Disk: map[string]string{"a.go": "a\n"}}, From: EarlierRev, To: HeadRev, Want: []string{"a.go"}},
	{Name: "a file new at to, gone on disk", State: State{Tracked: []string{"a.go", "e.go"}, Content: map[string]string{"e.go": ""}, Earlier: map[string]string{"a.go": "a.go\n"}, Gone: []string{"e.go"}}, From: EarlierRev, To: HeadRev, Want: []string{"e.go"}},
	{Name: "a file gone at to", State: State{Tracked: []string{"a.go", "b.go"}, Earlier: map[string]string{"a.go": "a.go\n"}}, From: HeadRev, To: EarlierRev, Want: []string{"b.go"}},
	{Name: "a rename is both names", State: State{Tracked: []string{"b.go"}, Content: map[string]string{"b.go": "x\n"}, Earlier: map[string]string{"a.go": "x\n"}}, From: EarlierRev, To: HeadRev, Want: []string{"a.go", "b.go"}},
	{Name: "a root below the repo top", State: State{Tracked: []string{"a.go", "sub/b.go"}, Earlier: map[string]string{"a.go": "a\n", "sub/b.go": "b\n"}}, Root: "sub", From: EarlierRev, To: HeadRev, Want: []string{"b.go"}},
	{Name: "an unknown from", State: State{Tracked: []string{"a.go"}}, From: NoRev, To: HeadRev, Fails: true},
	{Name: "an unknown to", State: State{Tracked: []string{"a.go"}}, From: HeadRev, To: NoRev, Fails: true},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, From: NoRev, To: NoRev, Fails: true},
}

// Check asks v the row's question about the project at Root below top,
// the dir of the row's state, and tells an answer that is not the row's,
// in any order, and revs without an id of From or To.
func (r ChangedBetweenRow) Check(v vcs.VCS, top string, revs Revs) error {
	from, err := revs.asked(r.From, "")
	if err != nil {
		return err
	}
	to, err := revs.asked(r.To, "")
	if err != nil {
		return err
	}
	got, ok := v.ChangedBetween(filepath.Join(top, filepath.FromSlash(r.Root)), from, to)
	if got = slices.Sorted(slices.Values(got)); !slices.Equal(got, r.Want) || ok == r.Fails {
		return fmt.Errorf("ChangedBetween(%q, %q, %q) = %q, %v; want %q, %v", r.Root, from, to, got, ok, r.Want, !r.Fails)
	}
	return nil
}

// ChangedBetween are the files under root whose content differs between
// the commits from and to, HeadID (also by the name HEAD) or EarlierID, or
// that only one of them has, relative to root; false at any other rev.
func (m Memory) ChangedBetween(root, from, to string) ([]string, bool) {
	was, okFrom := m.at(from)
	now, okTo := m.at(to)
	if !okFrom || !okTo {
		return nil, false
	}
	paths := maps.Clone(was)
	maps.Copy(paths, now)
	var names []string
	for p := range paths {
		a, before := was[p]
		b, after := now[p]
		if before != after || a != b {
			names = append(names, p)
		}
	}
	return m.below(root, names), true
}
