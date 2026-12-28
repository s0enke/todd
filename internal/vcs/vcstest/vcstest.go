// Package vcstest is the VCS port's test support (#1666): the contract
// rows, which every adapter of the port answers in its own tests (Check),
// and the in-memory adapter (Memory), which core unit tests use in place
// of git. A row is a repository state, a question and git's answer, as
// real git gave it.
package vcstest

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/vcs"
)

// excluded are the paths git names as ignored in s: each of IgnoredDirs,
// and each Ignored file in none of them.
func (s State) excluded() []string {
	paths := slices.Clone(s.IgnoredDirs)
	for _, f := range s.Ignored {
		if !slices.ContainsFunc(s.IgnoredDirs, func(dir string) bool { return strings.HasPrefix(f, dir) }) {
			paths = append(paths, f)
		}
	}
	return paths
}

// asked is the rev that a row asks for: name, or without one the id that
// v has of rev, and for NoRev a rev that no repo knows. No id of rev is an
// error.
func (v Revs) asked(rev Rev, name string) (string, error) {
	if name != "" {
		return name, nil
	}
	if rev == NoRev {
		return "no-such-rev", nil
	}
	if v.Of(rev) == "" {
		return "", fmt.Errorf("no id of the row's commit %d", rev)
	}
	return v.Of(rev), nil
}

// Memory is s as the in-memory adapter of the repo top top, and the ids it
// gives s's commits.
func (s State) Memory(t testing.TB, top string) (Memory, Revs) {
	var revs Revs
	if !s.NoRepo && !s.NoCommit {
		revs.Head = "head"
		if s.Earlier != nil {
			revs.Earlier = "earlier"
		}
	}
	m := Memory{T: t, Top: top, Excluded: s.excluded(), Paths: slices.Concat(s.Tracked, s.TrackedLinks, s.Untracked, s.Links, s.Repos), NoRepo: s.NoRepo, HeadID: revs.Head, AtHead: map[string]string{}, UpstreamID: revs.Of(s.Upstream)}
	if revs.Head == "" {
		return m, revs
	}
	m.EarlierID, m.AtEarlier, m.OnDisk = revs.Earlier, s.Earlier, map[string]string{}
	m.Submodules = s.Submodules
	for _, f := range s.Tracked {
		m.AtHead[f] = f + "\n"
		if c, ok := s.Content[f]; ok {
			m.AtHead[f] = c
		}
		m.OnDisk[f] = m.AtHead[f]
	}
	for _, f := range slices.Concat(s.Untracked, s.Ignored) {
		m.OnDisk[f] = f + "\n"
		if c, ok := s.Content[f]; ok {
			m.OnDisk[f] = c
		}
	}
	maps.Copy(m.OnDisk, s.Disk)
	for _, f := range s.Gone {
		delete(m.OnDisk, f)
	}
	return m, revs
}

// FilesRow is one Files question about a State and git's answer.
type FilesRow struct {
	Name  string
	State State
	Root  string   // the project root, a slash path from the repo top; "" = the top
	Want  []string // Files' answer, relative to Root, in path order
	Fails bool     // Files answers false: outside a repo
}

// FilesRows are the contract rows of Files.
var FilesRows = []FilesRow{
	{Name: "tracked and untracked", State: State{Tracked: []string{"a.go"}, Untracked: []string{"b.go"}}, Want: []string{"a.go", "b.go"}},
	{Name: "an ignored file", State: State{Tracked: []string{"a.go"}, Ignored: []string{"c.go"}}, Want: []string{"a.go"}},
	{Name: "a root below the repo top", State: State{Tracked: []string{"a.go", "sub/b.go"}, Untracked: []string{"sub/c.go"}}, Root: "sub", Want: []string{"b.go", "c.go"}},
	{Name: "a tracked file gone on disk", State: State{Tracked: []string{"a.go", "b.go"}, Gone: []string{"b.go"}}, Want: []string{"a.go", "b.go"}},
	{Name: "a dir in place of a tracked file", State: State{Tracked: []string{"a.go", "b"}, Gone: []string{"b"}, Untracked: []string{"b/c.go"}}, Want: []string{"a.go", "b", "b/c.go"}},
	{Name: "a link to a dir", State: State{Tracked: []string{"a.go"}, Links: []string{"d"}}, Want: []string{"a.go", "d"}},
	{Name: "a tracked link to a dir", State: State{Tracked: []string{"a.go"}, TrackedLinks: []string{"d"}}, Want: []string{"a.go", "d"}},
	{Name: "a link in place of a tracked dir", State: State{Tracked: []string{"a.go", "d/b.go"}, Links: []string{"d"}}, Want: []string{"a.go", "d", "d/b.go"}},
	{Name: "a repo in the repo", State: State{Tracked: []string{"a.go"}, Repos: []string{"sub/"}}, Want: []string{"a.go", "sub/"}},
	{Name: "staged, no commit", State: State{Tracked: []string{"a.go"}, NoCommit: true}, Want: []string{"a.go"}},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, Fails: true},
}

// Check asks v the row's question about the project at Root below top,
// the dir of the row's state, and tells an answer that is not Want, in
// any order, and one in or outside a repo that the row is not.
func (r FilesRow) Check(v vcs.VCS, top string) error {
	got, ok := v.Files(filepath.Join(top, filepath.FromSlash(r.Root)))
	if ok == r.Fails {
		return fmt.Errorf("Files(%q) in a repo: %v, want %v", r.Root, ok, !r.Fails)
	}
	if got = slices.Sorted(slices.Values(got)); !slices.Equal(got, r.Want) {
		return fmt.Errorf("Files(%q) = %q, want %q", r.Root, got, r.Want)
	}
	return nil
}

// DeliveredRow is one Delivered question about a State and git's answer.
type DeliveredRow struct {
	Name     string
	State    State
	Root     string   // the project root, a slash path from the repo top; "" = the top
	From, To Rev      // the commits asked about
	Want     []string // Delivered's answer, relative to Root, in path order; nil = none
}

// DeliveredRows are the contract rows of Delivered.
var DeliveredRows = []DeliveredRow{
	{Name: "a file changed, on disk as at to", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a\n"}}, From: EarlierRev, To: HeadRev, Want: []string{"a.go"}},
	{Name: "a changed file edited on disk", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a\n"}, Disk: map[string]string{"a.go": "mine\n"}}, From: EarlierRev, To: HeadRev},
	{Name: "an unchanged file", State: State{Tracked: []string{"a.go", "b.go"}, Earlier: map[string]string{"a.go": "a\n", "b.go": "b.go\n"}}, From: EarlierRev, To: HeadRev, Want: []string{"a.go"}},
	{Name: "a file new at to", State: State{Tracked: []string{"a.go", "b.go"}, Earlier: map[string]string{"a.go": "a.go\n"}}, From: EarlierRev, To: HeadRev, Want: []string{"b.go"}},
	{Name: "an empty file new at to", State: State{Tracked: []string{"a.go", "e.go"}, Content: map[string]string{"e.go": ""}, Earlier: map[string]string{"a.go": "a.go\n"}}, From: EarlierRev, To: HeadRev, Want: []string{"e.go"}},
	{Name: "a file gone at to and on disk", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a.go\n", "b.go": "b\n"}}, From: EarlierRev, To: HeadRev, Want: []string{"b.go"}},
	{Name: "a file gone at to, empty on disk", State: State{Tracked: []string{"a.go"}, Untracked: []string{"b.go"}, Content: map[string]string{"b.go": ""}, Earlier: map[string]string{"a.go": "a.go\n", "b.go": "b\n"}}, From: EarlierRev, To: HeadRev},
	{Name: "an empty file at to, gone on disk", State: State{Tracked: []string{"a.go"}, Content: map[string]string{"a.go": ""}, Earlier: map[string]string{"a.go": "a\n"}, Gone: []string{"a.go"}}, From: EarlierRev, To: HeadRev},
	{Name: "a rename is both names", State: State{Tracked: []string{"b.go"}, Content: map[string]string{"b.go": "x\n"}, Earlier: map[string]string{"a.go": "x\n"}}, From: EarlierRev, To: HeadRev, Want: []string{"a.go", "b.go"}},
	{Name: "back to the earlier commit", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a\n"}, Disk: map[string]string{"a.go": "a\n"}}, From: HeadRev, To: EarlierRev, Want: []string{"a.go"}},
	{Name: "an untracked file as at to", State: State{Tracked: []string{"a.go"}, Untracked: []string{"b.go"}, Earlier: map[string]string{"a.go": "a.go\n", "b.go": "b.go\n"}}, From: HeadRev, To: EarlierRev, Want: []string{"b.go"}},
	{Name: "an untracked file with to's content", State: State{Tracked: []string{"a.go"}, Untracked: []string{"b.go"}, Content: map[string]string{"b.go": "b\n"}, Earlier: map[string]string{"a.go": "a.go\n", "b.go": "b\n"}}, From: HeadRev, To: EarlierRev, Want: []string{"b.go"}},
	{Name: "an ignored file as at to", State: State{Tracked: []string{"a.go"}, Ignored: []string{"c.go"}, Earlier: map[string]string{"a.go": "a.go\n", "c.go": "c.go\n"}}, From: HeadRev, To: EarlierRev, Want: []string{"c.go"}},
	{Name: "an ignored file gone at to", State: State{Tracked: []string{"a.go"}, Ignored: []string{"c.go"}, Earlier: map[string]string{"a.go": "a.go\n", "c.go": "c.go\n"}}, From: EarlierRev, To: HeadRev},
	{Name: "a root below the repo top", State: State{Tracked: []string{"a.go", "sub/a.go"}, Earlier: map[string]string{"a.go": "b\n", "sub/a.go": "a\n"}}, Root: "sub", From: EarlierRev, To: HeadRev, Want: []string{"a.go"}},
	{Name: "no from commit", State: State{Tracked: []string{"a.go"}}, From: NoRev, To: HeadRev},
	{Name: "no to commit", State: State{Tracked: []string{"a.go"}, Gone: []string{"a.go"}}, From: HeadRev, To: NoRev},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, From: NoRev, To: NoRev},
}

// Check asks v the row's question about the project at Root below top,
// the dir of the row's state, with revs' ids of From and To, and tells an
// answer that is not Want, and revs without an id of From or To.
func (r DeliveredRow) Check(v vcs.VCS, top string, revs Revs) error {
	from, to := revs.Of(r.From), revs.Of(r.To)
	if (r.From != NoRev && from == "") || (r.To != NoRev && to == "") {
		return fmt.Errorf("no id of the row's commits %d..%d", r.From, r.To)
	}
	if got := v.Delivered(filepath.Join(top, filepath.FromSlash(r.Root)), from, to); !slices.Equal(got, r.Want) {
		return fmt.Errorf("Delivered(%q, %d, %d) = %q, want %q", r.Root, r.From, r.To, got, r.Want)
	}
	return nil
}

// BlobsRow is one Blobs question about a State and git's answer.
type BlobsRow struct {
	Name  string
	State State
	Root  string            // the project root, a slash path from the repo top; "" = the top
	Rev   Rev               // the commit asked about
	Names []string          // the paths asked for, relative to Root
	Want  map[string]string // Blobs' answer; nil = none
}

// BlobsRows are the contract rows of Blobs.
var BlobsRows = []BlobsRow{
	{Name: "a file at HEAD", State: State{Tracked: []string{"a.go", "b.go"}}, Rev: HeadRev, Names: []string{"a.go"}, Want: map[string]string{"a.go": "a.go\n"}},
	{Name: "a file's own content", State: State{Tracked: []string{"a.go"}, Content: map[string]string{"a.go": "x\n"}}, Rev: HeadRev, Names: []string{"a.go"}, Want: map[string]string{"a.go": "x\n"}},
	{Name: "HEAD's content, not the disk's", State: State{Tracked: []string{"a.go"}, Disk: map[string]string{"a.go": "new\n"}}, Rev: HeadRev, Names: []string{"a.go"}, Want: map[string]string{"a.go": "a.go\n"}},
	{Name: "a name HEAD lacks", State: State{Tracked: []string{"a.go"}, Untracked: []string{"new.go"}}, Rev: HeadRev, Names: []string{"new.go", "nope.go"}},
	{Name: "a dir", State: State{Tracked: []string{"d/a.go"}}, Rev: HeadRev, Names: []string{"d"}},
	{Name: "a root below the repo top", State: State{Tracked: []string{"a.go", "sub/a.go"}}, Root: "sub", Rev: HeadRev, Names: []string{"a.go"}, Want: map[string]string{"a.go": "sub/a.go\n"}},
	{Name: "no rev", State: State{Tracked: []string{"a.go"}}, Rev: NoRev, Names: []string{"a.go"}},
	{Name: "no commit", State: State{Tracked: []string{"a.go"}, NoCommit: true}, Rev: NoRev, Names: []string{"a.go"}},
}

// Check asks v the row's question about the project at Root below top,
// the dir of the row's state, and tells an answer that is not Want, and
// revs without an id of Rev.
func (r BlobsRow) Check(v vcs.VCS, top string, revs Revs) error {
	rev := revs.Of(r.Rev)
	if r.Rev != NoRev && rev == "" {
		return fmt.Errorf("no id of the row's commit %d", r.Rev)
	}
	if got := v.Blobs(filepath.Join(top, filepath.FromSlash(r.Root)), rev, r.Names); !maps.Equal(got, r.Want) {
		return fmt.Errorf("Blobs(%q, %q, %q) = %v, want %v", r.Root, rev, r.Names, got, r.Want)
	}
	return nil
}

// FileRow is one File question about a State and git's answer.
type FileRow struct {
	Name    string
	State   State
	Root    string // the project root, a slash path from the repo top; "" = the top
	Rev     Rev    // the commit asked about; NoRev: a rev the repo does not know
	RevName string // the rev asked for by this name, in place of Rev's id; "" = by the id
	File    string // the path asked for, relative to Root
	Want    string // the content File answers
	Missing bool   // File answers fs.ErrNotExist
	Fails   bool   // File answers another error
	Index   bool   // the empty rev is asked for, in place of Rev and RevName: git's index
	NoFile  bool   // File answers vcs.ErrNoFile
	Lost    bool   // File answers vcs.ErrNoCommit
}

// FileRows are the contract rows of File.
var FileRows = []FileRow{
	{Name: "the empty rev is the index", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a\n"}, Disk: map[string]string{"a.go": "new\n"}}, Index: true, File: "a.go", Want: "a.go\n"},
	{Name: "a file the index lacks", State: State{Tracked: []string{"a.go"}, Untracked: []string{"new.go"}}, Index: true, File: "new.go", Fails: true},
	{Name: "the index outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, Index: true, File: "a.go", Fails: true},
	{Name: "a file at HEAD", State: State{Tracked: []string{"a.go"}}, Rev: HeadRev, File: "a.go", Want: "a.go\n"},
	{Name: "HEAD by its name", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a\n"}}, RevName: "HEAD", File: "a.go", Want: "a.go\n"},
	{Name: "HEAD by its name, no commit", State: State{Tracked: []string{"a.go"}, NoCommit: true}, RevName: "HEAD", File: "a.go", Lost: true},
	{Name: "an empty file", State: State{Tracked: []string{"a.go"}, Content: map[string]string{"a.go": ""}}, Rev: HeadRev, File: "a.go"},
	{Name: "HEAD's content, not the disk's", State: State{Tracked: []string{"a.go"}, Disk: map[string]string{"a.go": "new\n"}}, Rev: HeadRev, File: "a.go", Want: "a.go\n"},
	{Name: "a file gone on disk", State: State{Tracked: []string{"a.go"}, Gone: []string{"a.go"}}, Rev: HeadRev, File: "a.go", Want: "a.go\n"},
	{Name: "the earlier commit's content", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a\n"}}, Rev: EarlierRev, File: "a.go", Want: "a\n"},
	{Name: "a root below the repo top", State: State{Tracked: []string{"a.go", "sub/a.go"}}, Root: "sub", Rev: HeadRev, File: "a.go", Want: "sub/a.go\n"},
	{Name: "a file the rev lacks", State: State{Tracked: []string{"a.go"}, Untracked: []string{"new.go"}}, Rev: HeadRev, File: "new.go", Missing: true},
	{Name: "a file new since the rev", State: State{Tracked: []string{"a.go", "b.go"}, Earlier: map[string]string{"a.go": "a\n"}}, Rev: EarlierRev, File: "b.go", Missing: true},
	{Name: "a file above the root only", State: State{Tracked: []string{"a.go", "sub/b.go"}}, Root: "sub", Rev: HeadRev, File: "a.go", Missing: true},
	{Name: "a dir at the rev", State: State{Tracked: []string{"a.go", "sub/b.go"}}, Rev: HeadRev, File: "sub", NoFile: true},
	{Name: "a dir at the rev, by the name that Files gives a repo in the repo", State: State{Tracked: []string{"a.go", "sub/b.go"}}, Rev: HeadRev, File: "sub/", NoFile: true},
	{Name: "a submodule at the rev", State: State{Tracked: []string{"a.go"}, Submodules: []string{"lib"}}, Rev: HeadRev, File: "lib", NoFile: true},
	{Name: "a dir with only a submodule", State: State{Tracked: []string{"a.go"}, Submodules: []string{"vendor/lib"}}, Rev: HeadRev, File: "vendor", NoFile: true},
	{Name: "a submodule new since the rev", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a\n"}, Submodules: []string{"lib"}}, Rev: EarlierRev, File: "lib", Missing: true},
	{Name: "an unknown rev", State: State{Tracked: []string{"a.go"}}, Rev: NoRev, File: "a.go", Lost: true},
	{Name: "the id of a lost commit", State: State{Tracked: []string{"a.go"}}, RevName: lostID, File: "a.go", Lost: true},
	{Name: "no commit", State: State{Tracked: []string{"a.go"}, NoCommit: true}, Rev: NoRev, File: "a.go", Lost: true},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, Rev: NoRev, File: "a.go", Fails: true},
	{Name: "the id of a lost commit outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, RevName: lostID, File: "a.go", Fails: true},
}

// lostID is a full object id that no State has.
const lostID = "1111111111111111111111111111111111111111"

// Check asks v the row's question about the project at Root below top,
// the dir of the row's state, and tells an answer that is not the row's,
// and revs without an id of Rev.
func (r FileRow) Check(v vcs.VCS, top string, revs Revs) error {
	rev, err := revs.asked(r.Rev, r.RevName)
	if err != nil {
		return err
	}
	if r.Index {
		rev = ""
	}
	got, err := v.File(filepath.Join(top, filepath.FromSlash(r.Root)), rev, r.File)
	missing := errors.Is(err, fs.ErrNotExist)
	noFile := errors.Is(err, vcs.ErrNoFile)
	lost := errors.Is(err, vcs.ErrNoCommit)
	if fails := err != nil && !missing && !noFile && !lost; string(got) != r.Want || missing != r.Missing || noFile != r.NoFile || lost != r.Lost || fails != r.Fails {
		return fmt.Errorf("File(%q, %q, %q) = %q, %v; want %q, missing %v, no file %v, lost %v, fails %v", r.Root, rev, r.File, got, err, r.Want, r.Missing, r.NoFile, r.Lost, r.Fails)
	}
	return nil
}

// ChangedRow is one Changed question and the same ChangedInRepo question
// about a State, and git's answers.
type ChangedRow struct {
	Name   string
	State  State
	Root   string   // the project root, a slash path from the repo top; "" = the top
	Rev    Rev      // the commit asked about
	Want   []string // Changed's answer, relative to Root, in path order
	InRepo []string // ChangedInRepo's answer, in path order
	Fails  bool     // Changed answers an error, and ChangedInRepo false

	RevName string // the rev asked for by this name, in place of Rev's id; "" = by the id
}

// ChangedRows are the contract rows of Changed and ChangedInRepo.
var ChangedRows = []ChangedRow{
	{Name: "nothing changed", State: State{Tracked: []string{"a.go"}}, Rev: HeadRev},
	{Name: "a file edited on disk", State: State{Tracked: []string{"a.go", "b.go"}, Disk: map[string]string{"a.go": "new\n"}}, Rev: HeadRev, Want: []string{"a.go"}, InRepo: []string{"a.go"}},
	{Name: "a file gone on disk", State: State{Tracked: []string{"a.go", "b.go"}, Gone: []string{"b.go"}}, Rev: HeadRev, Want: []string{"b.go"}, InRepo: []string{"b.go"}},
	{Name: "an untracked and an ignored file", State: State{Tracked: []string{"a.go"}, Untracked: []string{"b.go"}, Ignored: []string{"c.go"}}, Rev: HeadRev, Want: []string{"b.go"}, InRepo: []string{"b.go"}},
	{Name: "committed since the rev", State: State{Tracked: []string{"a.go", "b.go", "c.go"}, Earlier: map[string]string{"a.go": "a\n", "c.go": "c.go\n"}}, Rev: EarlierRev, Want: []string{"a.go", "b.go"}, InRepo: []string{"a.go", "b.go"}},
	{Name: "an empty file new since the rev", State: State{Tracked: []string{"a.go", "e.go"}, Content: map[string]string{"e.go": ""}, Earlier: map[string]string{"a.go": "a.go\n"}}, Rev: EarlierRev, Want: []string{"e.go"}, InRepo: []string{"e.go"}},
	{Name: "a changed file outside the root", State: State{Tracked: []string{"a.go", "sub/b.go"}, Disk: map[string]string{"a.go": "new\n", "sub/b.go": "new\n"}}, Root: "sub", Rev: HeadRev, Want: []string{"b.go"}, InRepo: []string{"a.go", "sub/b.go"}},
	{Name: "an untracked file outside the root", State: State{Tracked: []string{"a.go", "sub/a.go"}, Untracked: []string{"b.go", "sub/c.go"}}, Root: "sub", Rev: HeadRev, Want: []string{"c.go"}, InRepo: []string{"c.go"}},
	{Name: "a tracked rename", State: State{Tracked: []string{"b.go"}, Content: map[string]string{"b.go": "x\n"}, Earlier: map[string]string{"a.go": "x\n"}}, Rev: EarlierRev, Want: []string{"a.go", "b.go"}, InRepo: []string{"b.go"}},
	{Name: "a file gone and an untracked one with its content", State: State{Tracked: []string{"a.go"}, Untracked: []string{"b.go"}, Content: map[string]string{"b.go": "a.go\n"}, Gone: []string{"a.go"}}, Rev: HeadRev, Want: []string{"a.go", "b.go"}, InRepo: []string{"a.go", "b.go"}},
	{Name: "a file gone and a new one with other content", State: State{Tracked: []string{"b.go"}, Earlier: map[string]string{"a.go": "a\n"}}, Rev: EarlierRev, Want: []string{"a.go", "b.go"}, InRepo: []string{"a.go", "b.go"}},
	{Name: "no rev", State: State{Tracked: []string{"a.go"}, Untracked: []string{"b.go"}, Disk: map[string]string{"a.go": "new\n"}}, Rev: NoRev, Want: []string{"b.go"}, InRepo: []string{"b.go"}, Fails: true},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, Rev: NoRev, Fails: true},
	{Name: "HEAD by its name", State: State{Tracked: []string{"a.go", "b.go"}, Earlier: map[string]string{"a.go": "a.go\n", "b.go": "b\n"}, Disk: map[string]string{"a.go": "new\n"}}, RevName: "HEAD", Want: []string{"a.go"}, InRepo: []string{"a.go"}},
}

// Check asks v the row's questions about the project at Root below top,
// the dir of the row's state, and tells an answer that is not the row's,
// in any order, and revs without an id of Rev.
func (r ChangedRow) Check(v vcs.VCS, top string, revs Revs) error {
	rev := revs.Of(r.Rev)
	if r.Rev != NoRev && rev == "" {
		return fmt.Errorf("no id of the row's commit %d", r.Rev)
	}
	if r.RevName != "" {
		rev = r.RevName
	}
	root := filepath.Join(top, filepath.FromSlash(r.Root))
	got, err := v.Changed(root, rev)
	if got = slices.Sorted(slices.Values(got)); !slices.Equal(got, r.Want) || (err != nil) != r.Fails {
		return fmt.Errorf("Changed(%q, %q) = %q, %v; want %q, an error: %v", r.Root, rev, got, err, r.Want, r.Fails)
	}
	got, ok := v.ChangedInRepo(root, rev)
	if got = slices.Sorted(slices.Values(got)); !slices.Equal(got, r.InRepo) || ok == r.Fails {
		return fmt.Errorf("ChangedInRepo(%q, %q) = %q, %v; want %q, %v", r.Root, rev, got, ok, r.InRepo, !r.Fails)
	}
	return nil
}

// HeadRow is one Head question about a State and git's answer.
type HeadRow struct {
	Name  string
	State State
	Root  string // the project root, a slash path from the repo top; "" = the top
	Want  Rev    // the commit Head answers
}

// HeadRows are the contract rows of Head.
var HeadRows = []HeadRow{
	{Name: "a commit", State: State{Tracked: []string{"a.go"}}, Want: HeadRev},
	{Name: "the commit after an earlier one", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a\n"}}, Want: HeadRev},
	{Name: "a root below the repo top", State: State{Tracked: []string{"sub/a.go"}}, Root: "sub", Want: HeadRev},
	{Name: "no commit", State: State{Tracked: []string{"a.go"}, NoCommit: true}, Want: NoRev},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, Want: NoRev},
}

// Check asks v the row's question about the project at Root below top,
// the dir of the row's state, and tells an answer that is not revs' id of
// Want, and revs without an id of Want.
func (r HeadRow) Check(v vcs.VCS, top string, revs Revs) error {
	want := revs.Of(r.Want)
	if r.Want != NoRev && want == "" {
		return fmt.Errorf("no id of the row's commit %d", r.Want)
	}
	if got := v.Head(filepath.Join(top, filepath.FromSlash(r.Root))); got != want {
		return fmt.Errorf("Head(%q) = %q, want %q", r.Root, got, want)
	}
	return nil
}

// State is a repository: its files by slash path from the repo top. A
// file's content is its path and a newline, unless Content gives another.
type State struct {
	Tracked   []string // committed in HEAD
	Untracked []string // on disk only
	NoRepo    bool     // the files lie in a dir that no repo holds

	Content  map[string]string // the content of a Tracked or Untracked file, in HEAD and on disk
	Earlier  map[string]string // the files of a commit before HEAD, with their content; nil: HEAD is the first
	NoCommit bool              // the repo has no commit: Tracked are staged only
	Upstream Rev               // the commit HEAD's upstream branch points at; NoRev: no upstream
	Disk     map[string]string // the content on disk of a file, where it is not HEAD's
	Gone     []string          // Tracked files deleted on disk
	Ignored  []string          // untracked files on disk that the repo's exclude file lists

	IgnoredDirs []string // dirs that the exclude file lists as a whole, each ending in "/"; their files are in Ignored too

	Links []string // untracked links to a dir outside the repo, each in place of what was at its path; only Files is asked about them
	Repos []string // untracked dirs that are a repo of their own, each ending in "/"; only Files is asked about them

	TrackedLinks []string // links to a dir outside the repo, committed in HEAD; only Files is asked about them

	Submodules []string // submodules committed in HEAD, with no dir on disk; only File is asked about them
}

// Rev names a commit of a State; the adapter of a row gives its id (Revs).
type Rev int

const (
	NoRev      Rev = iota // no commit
	HeadRev               // HEAD
	EarlierRev            // the commit before HEAD (State.Earlier)
)

// Revs are an adapter's ids of a State's commits.
type Revs struct{ Head, Earlier string }

// Of is r's id; "" for NoRev.
func (v Revs) Of(r Rev) string {
	if r == HeadRev {
		return v.Head
	}
	if r == EarlierRev {
		return v.Earlier
	}
	return ""
}

// RevsRow is a State and the commits that git has of it.
type RevsRow struct {
	Name  string
	State State
	Want  []Rev // the commits with an id
}

// RevsRows are the contract rows of an adapter's Revs.
var RevsRows = []RevsRow{
	{Name: "one commit", State: State{Tracked: []string{"a.go"}}, Want: []Rev{HeadRev}},
	{Name: "an earlier commit", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a\n"}}, Want: []Rev{HeadRev, EarlierRev}},
	{Name: "an earlier commit with no file", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{}}, Want: []Rev{HeadRev, EarlierRev}},
	{Name: "no commit", State: State{Tracked: []string{"a.go"}, NoCommit: true}},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}},
}

// Check tells an id in revs of a commit that is not in Want, and a commit
// in Want without one.
func (r RevsRow) Check(revs Revs) error {
	for _, rev := range []Rev{HeadRev, EarlierRev} {
		if id := revs.Of(rev); (id != "") != slices.Contains(r.Want, rev) {
			return fmt.Errorf("the id of commit %d is %q, want ids of %d only", rev, id, r.Want)
		}
	}
	return nil
}

// UpstreamBaseRow is one UpstreamBase question about a State and git's
// answer.
type UpstreamBaseRow struct {
	Name  string
	State State
	Root  string // the project root, a slash path from the repo top; "" = the top
	Want  Rev    // the merge base UpstreamBase answers
}

// UpstreamBaseRows are the contract rows of UpstreamBase.
var UpstreamBaseRows = []UpstreamBaseRow{
	{Name: "an upstream at HEAD", State: State{Tracked: []string{"a.go"}, Upstream: HeadRev}, Want: HeadRev},
	{Name: "an upstream behind HEAD", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a\n"}, Upstream: EarlierRev}, Want: EarlierRev},
	{Name: "a root below the repo top", State: State{Tracked: []string{"sub/a.go"}, Upstream: HeadRev}, Root: "sub", Want: HeadRev},
	{Name: "no upstream", State: State{Tracked: []string{"a.go"}}, Want: NoRev},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, Want: NoRev},
}

// Check asks v the row's question about the project at Root below top,
// the dir of the row's state, and tells an answer that is not revs' id of
// Want, and revs without an id of Want.
func (r UpstreamBaseRow) Check(v vcs.VCS, top string, revs Revs) error {
	want := revs.Of(r.Want)
	if r.Want != NoRev && want == "" {
		return fmt.Errorf("no id of the row's commit %d", r.Want)
	}
	if got := v.UpstreamBase(filepath.Join(top, filepath.FromSlash(r.Root))); got != want {
		return fmt.Errorf("UpstreamBase(%q) = %q, want %q", r.Root, got, want)
	}
	return nil
}

// Row is one question about a State and git's answer.
type Row struct {
	Name     string
	State    State
	Root     string          // the project root, a slash path from the repo top; "" = the top
	Patterns string          // IgnoredBy's patterns
	Want     map[string]bool // IgnoredBy's answer; nil = none
}

// repo is the state most rows ask about: a name in several dirs, a
// project root below the top, and untracked files.
var repo = State{
	Tracked:   []string{"a.go", "d/a.go", "d/b.go", "sub/a.go", "sub/notes.md", "sub/d/c.go"},
	Untracked: []string{"new.go", "sub/new.go"},
}

// Rows are the contract rows of the VCS port.
var Rows = []Row{
	{Name: "a name matches at every depth", State: repo, Patterns: "a.go\n", Want: map[string]bool{"a.go": true, "d/a.go": true, "sub/a.go": true}},
	{Name: "a path matches that file only", State: repo, Patterns: "d/a.go\n", Want: map[string]bool{"d/a.go": true}},
	{Name: "an untracked file counts", State: repo, Patterns: "new.go\n", Want: map[string]bool{"new.go": true, "sub/new.go": true}},
	{Name: "a name below a project root", State: repo, Root: "sub", Patterns: "a.go\n", Want: map[string]bool{"a.go": true}},
	{Name: "a path counts from the repo top", State: repo, Root: "sub", Patterns: "sub/a.go\n", Want: map[string]bool{"a.go": true}},
	{Name: "a path from the project root matches nothing", State: repo, Root: "sub", Patterns: "d/c.go\n"},
	{Name: "a file outside the project root", State: repo, Root: "sub", Patterns: "d/a.go\n"},
	{Name: "a file that does not exist", State: repo, Patterns: "nope.go\n"},
	{Name: "no patterns", State: repo, Patterns: ""},
	{Name: "a blank line matches nothing", State: repo, Patterns: "d/b.go\n\nnew.go\n", Want: map[string]bool{"d/b.go": true, "new.go": true, "sub/new.go": true}},
	{Name: "no newline at the end", State: repo, Patterns: "d/b.go", Want: map[string]bool{"d/b.go": true}},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, Patterns: "a.go\n"},
	{Name: "a root above the repo top", State: repo, Root: "..", Patterns: "a.go\n"},
}

// Check asks v the row's question about the project at Root below top,
// the dir of the row's state, and tells an answer that is not Want.
func (r Row) Check(v vcs.VCS, top string) error {
	if got := v.IgnoredBy(filepath.Join(top, filepath.FromSlash(r.Root)), r.Patterns); !maps.Equal(got, r.Want) {
		return fmt.Errorf("IgnoredBy(%q, %q) = %v, want %v", r.Root, r.Patterns, got, r.Want)
	}
	return nil
}
