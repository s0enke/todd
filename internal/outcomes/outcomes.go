// Package outcomes keeps the outcome of each mutant run between checks
// (#329, Q74): written the moment its run ends, reused when exactly the
// same run comes again.
package outcomes

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// Tree is every file under a project root by path (slash-separated,
// relative to the root) and content hash; .git is left out, as the shadow
// copy leaves it out.
type Tree map[string]string

// Scan reads the tree under root.
func Scan(root string) (Tree, error) {
	t := Tree{}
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
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		t[filepath.ToSlash(rel)] = sum(b)
		return err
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
	Tree        Tree              // the project root's files
	Files       map[string]string // set on top of Tree: path -> content (the check's files, the mutant)
	Fingerprint string            // the toolchain fingerprint's stdout
	ExecPrefix  string
	Env         []string
	Command     Command
}

// Command is a run's argv for a timeout; a timeout is never stored, so its
// value is no input.
type Command func(timeout string) []string

// Of is the Command of a run whose argv takes a limit per call (Q84): the
// limit 0, as no limit is an input.
func Of(argv func(limit func([]lang.Unit) time.Duration) []string) Command {
	return func(string) []string { return argv(func([]lang.Unit) time.Duration { return 0 }) }
}

// anyTimeout stands in for the timeout in the key's command.
const anyTimeout = "TIMEOUT"

// Key identifies the run: a hash over each input, length-prefixed so no
// two inputs run into each other.
func (r Run) Key() [32]byte {
	tree := Tree{}
	maps.Copy(tree, r.Tree)
	for f, content := range r.Files {
		tree[f] = sum([]byte(content))
	}
	h := sha256.New()
	field := func(s string) { _, _ = fmt.Fprintf(h, "%d:%s\n", len(s), s) } // a hash write never fails
	field(r.Root)
	for _, f := range slices.Sorted(maps.Keys(tree)) {
		field(f)
		field(tree[f])
	}
	field(r.Fingerprint)
	field(r.ExecPrefix)
	for _, kv := range r.Env {
		field(kv)
	}
	field("command")
	for _, a := range r.Command(anyTimeout) {
		field(a)
	}
	return [32]byte(h.Sum(nil))
}
