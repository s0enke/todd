// Package bracket snapshots a git working tree before a tool call and,
// after it, names the code paths the call changed and can put them back
// (#1467, #1468). It writes to a store of its own: an index and an object
// dir apart from the agent's, so the repo's index and objects stay as they
// are. What is code and whether a change stays is its caller's to say.
package bracket

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// Status is what a call did to a path, as git's diff-tree says it.
type Status string

const (
	Modified Status = "M"
	Added    Status = "A"
	Deleted  Status = "D"
)

// Change is a path, relative to the store's root, and what the call did to it.
type Change struct {
	Path   string
	Status Status
}

// Call is a compared call: its trees before and after, its code changes,
// and whether a git ref or HEAD moved during it (a commit, a stash, a
// checkout), when a put-back of files would undo only half of git's change.
type Call struct {
	Before, After string
	Changes       []Change
	RefsMoved     bool
}

// Write is the one code change of c when it adds or changes exactly one
// code file (#1545): such a call is judged as a Write of that file.
func (c Call) Write() (Change, bool) {
	if len(c.Changes) != 1 || c.Changes[0].Status != Modified && c.Changes[0].Status != Added {
		return Change{}, false
	}
	return c.Changes[0], true
}

// Store brackets calls in the git work tree at Root (the project, the
// repo's top or a dir below it). Dir holds the bracket's own index, object
// dir and snapshots; it is made when missing.
type Store struct {
	Root, Dir string
}

// Snapshot writes the tree before call id: every file git does not ignore,
// and every file it tracks, as on disk.
func (s Store) Snapshot(id string) error {
	tree, refs, err := s.tree(id)
	if err != nil {
		return err
	}
	return os.Symlink(tree+" "+refs, s.callFile(id))
}

// Compare snapshots the tree after call id and names the paths whose
// content differs from its snapshot before, those code says are code. The
// snapshot before is dropped: a call is compared once. Without one it is
// an error.
func (s Store) Compare(id string, code func(path string) bool) (Call, error) {
	link, linkErr := os.Readlink(s.callFile(id))
	_ = os.Remove(s.callFile(id))
	before, refsBefore, _ := strings.Cut(link, " ")
	after, refs, treeErr := s.tree(id)
	out, diffErr := s.git(s.storeIndex(), "diff-tree", "-r", "-z", "--no-renames", "--relative", "--name-status", before, after)
	if err := errors.Join(linkErr, treeErr, diffErr); err != nil {
		return Call{}, err
	}
	c := Call{Before: before, After: after, RefsMoved: refs != refsBefore}
	for rest := string(out); rest != ""; {
		var status, path string
		status, rest, _ = strings.Cut(rest, "\x00")
		path, rest, _ = strings.Cut(rest, "\x00")
		if code(path) {
			c.Changes = append(c.Changes, Change{Path: path, Status: Status(status)})
		}
	}
	return c, nil
}

// PutBack makes c's changed paths what they were before the call: a
// modified or deleted path gets its content back, an added one goes. It
// takes the call compared last, which has changes.
func (s Store) PutBack(c Call) error {
	args := []string{"restore", "--source=" + c.Before, "--worktree", "--"}
	for _, ch := range c.Changes {
		args = append(args, ch.Path)
	}
	// The store's index is the tree after the call: restore, with no
	// overlay, removes what it holds and the tree before does not.
	_, err := s.git(s.storeIndex(), args...)
	return err
}

// Redo makes c's added and modified paths what the call left (#1545),
// from the tree after it, after a PutBack of c: an allowed Write route
// brings the call's content back. A deleted path is no Write: it fails.
func (s Store) Redo(c Call) error {
	args := []string{"restore", "--source=" + c.After, "--worktree", "--"}
	for _, ch := range c.Changes {
		if ch.Status != Added && ch.Status != Modified {
			return fmt.Errorf("%s: %s is no Write, nothing to redo", ch.Path, ch.Status)
		}
		args = append(args, ch.Path)
	}
	_, err := s.git(s.storeIndex(), args...)
	return err
}

// File is path, relative to Root, as tree holds it; os.ErrNotExist when
// tree has no such path.
func (s Store) File(tree, path string) ([]byte, error) {
	listed, err := s.git(s.storeIndex(), "ls-tree", tree, "--", path)
	if err == nil && len(listed) == 0 {
		return nil, os.ErrNotExist
	}
	return s.git(s.storeIndex(), "cat-file", "blob", tree+":./"+path)
}

// WithBase runs f with base, a commit of tree, that git in the repo can
// read, as it can the store's other trees (#1469): the store's objects are
// git's alternates (GIT_ALTERNATE_OBJECT_DIRECTORIES) while f runs, so the
// repo's objects stay as they are. The env is the process's: f runs with
// nothing else running git in it. withBase makes concurrent calls in one
// process (the corpus's parallel scenarios) run one after the other; a hook
// is one process per call.
func (s Store) WithBase(tree string, f func(base string)) error {
	withBase.Lock()
	defer withBase.Unlock()
	out, err := s.git(s.storeIndex(), "-c", "user.name=todd", "-c", "user.email=todd@localhost", "commit-tree", "--no-gpg-sign", "-m", "before a Bash call", tree)
	if err != nil {
		return err
	}
	const alternates = "GIT_ALTERNATE_OBJECT_DIRECTORIES"
	was, set := os.LookupEnv(alternates)
	defer func() {
		if set {
			_ = os.Setenv(alternates, was)
		} else {
			_ = os.Unsetenv(alternates)
		}
	}()
	_ = os.Setenv(alternates, filepath.Join(s.Dir, "objects")) // a valid name and value
	f(strings.TrimSpace(string(out)))
	return nil
}

// withBase serialises WithBase within a process.
var withBase sync.Mutex

// tree writes the tree on disk now into the store, and a hash of the refs
// and HEAD as they are. Each call adds to its own copy of the agent's
// index, so two calls at once take no lock of the other's; the copy then
// becomes the store's index, the tree of the call compared last.
func (s Store) tree(id string) (tree, refs string, err error) {
	_ = os.MkdirAll(filepath.Join(s.Dir, "objects"), os.ModePerm) // a failure shows in the git calls below
	index := filepath.Join(s.Dir, "index-"+hash(id))
	copyErr := s.copyIndex(index)
	_, addErr := s.git(index, "add", "-A")
	out, writeErr := s.git(index, "write-tree")
	renameErr := os.Rename(index, s.storeIndex())
	// for-each-ref fails only where the calls above do; HEAD is none on an
	// unborn branch.
	r, _ := s.plain("for-each-ref", "--format=%(refname) %(objectname)")
	head, _ := s.plain("rev-parse", "-q", "--verify", "HEAD")
	return strings.TrimSpace(string(out)), hash(string(r) + string(head)), errors.Join(copyErr, addErr, writeErr, renameErr)
}

// copyIndex starts index from the agent's: its stat data saves hashing
// every file again, and the files it tracks count though .gitignore lists
// them.
func (s Store) copyIndex(index string) error {
	out, _ := s.plain("rev-parse", "--path-format=absolute", "--git-path", "index") // outside a repo, git add fails too
	b, err := os.ReadFile(strings.TrimSpace(string(out)))
	if err != nil {
		return nil // a repo with no index yet: start empty
	}
	return os.WriteFile(index, b, os.ModePerm) // a temp file in the store; the umask trims the mode
}

// git runs git in Root on index and the store's objects, which fall back
// to the repo's. Pathspecs are literal.
func (s Store) git(index string, args ...string) ([]byte, error) {
	objects, _ := s.plain("rev-parse", "--path-format=absolute", "--git-path", "objects") // outside a repo, the call below fails too
	cmd := exec.Command("git", append([]string{"--literal-pathspecs"}, args...)...)
	cmd.Dir = s.Root
	cmd.Env = append(os.Environ(),
		"GIT_INDEX_FILE="+index,
		"GIT_OBJECT_DIRECTORY="+filepath.Join(s.Dir, "objects"),
		"GIT_ALTERNATE_OBJECT_DIRECTORIES="+strings.TrimSpace(string(objects)))
	return run(cmd)
}

// plain runs git in Root on the repo as it is, for what the repo says.
func (s Store) plain(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = s.Root
	return run(cmd)
}

// run is cmd's stdout, or an error with its stderr.
func run(cmd *exec.Cmd) ([]byte, error) {
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s: %w: %s", strings.Join(cmd.Args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// storeIndex is the store's index: the tree after the call compared last.
func (s Store) storeIndex() string {
	return filepath.Join(s.Dir, "index")
}

// callFile is where call id's snapshot waits for Compare.
func (s Store) callFile(id string) string {
	return filepath.Join(s.Dir, "call-"+hash(id))
}

func hash(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:])
}
