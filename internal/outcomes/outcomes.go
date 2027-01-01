// Package outcomes keeps the outcome of each mutant run between checks
// (#329, Q74): written the moment its run ends, reused when exactly the
// same run comes again.
package outcomes

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/toddignore"
	"github.com/s0enke/todd/internal/vcs"
)

// Tree is every file under a project root by path (slash-separated,
// relative to the root) and content hash; .git is left out, as the shadow
// copy leaves it out.
type Tree map[string]string

// Scan reads the tree under root, but what its .toddignore lists (Q78).
func Scan(vcs vcs.VCS, root string) (Tree, error) {
	t := Tree{}
	listed := toddignore.Listed(vcs, root)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(root, path)                       // path is under root
		if d.Name() == ".git" || listed[filepath.ToSlash(rel)] { // .git: a linked worktree's file
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		t[filepath.ToSlash(rel)] = sum(b)
		return nil
	})
	return t, err
}

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// Fingerprinter is what the cache needs from a language adapter: a command
// whose stdout fingerprints the toolchain and its settings. Without one,
// runs go uncached.
type Fingerprinter interface {
	Fingerprint() (argv []string)
}

// Run is everything that decides a run's outcome.
type Run struct {
	Root        string
	Project     string            // the project Root is a copy of (vcs.VCS.Project); "" = none: Root's path counts
	Clone       string            // Root's absolute path, for the metrics only (#2084); "" = not known; no part of the key
	Tree        Tree              // the project root's files
	Files       map[string]string // set on top of Tree: path -> content (the check's files, the mutant)
	Fingerprint string            // the toolchain fingerprint's stdout
	ExecPrefix  string
	Env         []string
	Command     Command
}

// Command is a run's argv for a limit per call (Q84); a limit is never
// stored, so its value is no input.
type Command func(limit func([]lang.Unit) time.Duration) []string

// Key identifies the run: a hash over each input, length-prefixed so no
// two inputs run into each other. The command gets the limit 0.
func (r Run) Key() [32]byte {
	return commandKey(r.treeState(), r.Command)
}

// treeState is the key's hash over every input but the command: one for
// all runs of a check with the same files set (#1591).
func (r Run) treeState() hash.Cloner {
	tree := Tree{}
	maps.Copy(tree, r.Tree)
	for f, content := range r.Files {
		tree[f] = sum([]byte(content))
	}
	h := sha256.New().(hash.Cloner) // the standard library's hashes clone
	field(h, cmp.Or(r.Project, r.Root))
	for _, f := range slices.Sorted(maps.Keys(tree)) {
		field(h, f)
		field(h, tree[f])
	}
	r.environment(h)
	return h
}

// environment writes what the run's tools run in to h: the inputs of the
// key that are neither the project nor the command. TODD_ROOT counts with
// the project, if there is one, in place of the path (#2079).
func (r Run) environment(h hash.Hash) {
	field(h, r.Fingerprint)
	field(h, r.ExecPrefix)
	for _, kv := range r.Env {
		if r.Project != "" && strings.HasPrefix(kv, "TODD_ROOT=") {
			kv = "TODD_ROOT=" + r.Project
		}
		field(h, kv)
	}
}

// Environment identifies what the run's tools run in, by the same inputs
// as the key (#1786): the toolchain fingerprint, the exec prefix and the
// env. Empty when it has none of them.
func (r Run) Environment() string {
	if r.Fingerprint == "" && r.ExecPrefix == "" && len(r.Env) == 0 {
		return ""
	}
	h := sha256.New()
	r.environment(h)
	return hex.EncodeToString(h.Sum(nil))
}

// commandKey is the key of the run of command from state, its treeState.
func commandKey(state hash.Cloner, command Command) [32]byte {
	h, _ := state.Clone() // sha256's clone never fails
	field(h, "command")
	for _, a := range command(func([]lang.Unit) time.Duration { return 0 }) {
		field(h, a)
	}
	return [32]byte(h.Sum(nil))
}

// field writes s to h, length-prefixed.
func field(h hash.Hash, s string) { _, _ = fmt.Fprintf(h, "%d:%s\n", len(s), s) } // a hash write never fails
