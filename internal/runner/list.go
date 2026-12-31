package runner

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// Listings keeps a check's dependency listings (List, #1834), and counts its
// loads of the type checker (Loads, #2234).
type Listings struct {
	mu   sync.Mutex        // held while a listing runs: the next one may be the same
	kept map[string][]byte // by listed tree and command

	loads   atomic.Int64 // of the type checker (#2234)
	loading atomic.Int64 // their total time in ns
}

// Loads is the count of the check's loads of the type checker (Bindings) and
// their total time (#2234): none outside a check.
func (l *Listings) Loads() (n int, took time.Duration) {
	if l == nil {
		return 0, 0
	}
	return int(l.loads.Load()), time.Duration(l.loading.Load())
}

// List runs argv, an adapter's dependency listing, in dir. A check lists
// each tree once (#1834): another tree of the same content, such as a
// second shadow copy, gets the first one's output. That output may name the
// first tree's dir (go list does), so an adapter reads its paths only
// relative to the module's dir in the same output. A listing that fails,
// exits non-zero or times out is not kept, nor one of a tree that can't be
// read.
func (c Config) List(dir string, argv []string) (stdout []byte, exit int, timedOut bool, err error) {
	return c.listing(dir, argv, true, c.Run)()
}

// Listing is List of the tree dir holds now, for a call after a test run
// that may leave files in dir (a coverage profile): it gives the listing
// kept for the tree without them. If there is none it lists dir as it is
// then, and does not keep that output: it is of a used tree, and others in
// the check ask for the clean one's.
func (c Config) Listing(dir string, argv []string) func() (stdout []byte, exit int, timedOut bool, err error) {
	return c.listing(dir, argv, false, c.Run)
}

// loadRun is c.Run for a load of the type checker: the check's Listings
// count it and its time (#2234).
func (c Config) loadRun(dir string, timeout time.Duration, argv []string) ([]byte, int, bool, error) {
	if c.Listings != nil {
		defer func(start time.Time) {
			c.Listings.loads.Add(1)
			c.Listings.loading.Add(int64(time.Since(start)))
		}(time.Now())
	}
	return c.Run(dir, timeout, argv)
}

// listing is List of the tree dir holds now, run with exec when it is
// called; keep says whether its output is kept for that tree.
func (c Config) listing(dir string, argv []string, keep bool, exec func(string, time.Duration, []string) ([]byte, int, bool, error)) func() (stdout []byte, exit int, timedOut bool, err error) {
	run := func() ([]byte, int, bool, error) { return exec(dir, c.TestTimeout, argv) }
	if c.Listings == nil {
		return run
	}
	key, err := listingKey(dir, argv)
	if err != nil {
		return run
	}
	return func() ([]byte, int, bool, error) {
		c.Listings.mu.Lock()
		defer c.Listings.mu.Unlock()
		if kept, ok := c.Listings.kept[key]; ok {
			return kept, 0, false, nil
		}
		stdout, exit, timedOut, err := run()
		if keep && err == nil && exit == 0 && !timedOut {
			if c.Listings.kept == nil {
				c.Listings.kept = map[string][]byte{}
			}
			c.Listings.kept[key] = stdout
		}
		return stdout, exit, timedOut, err
	}
}

// listingKey is the hash of argv and the tree in dir: each path with its
// type and its content or link target. Left out are the permissions, which
// a copy may set itself, and .git, a folder or a linked worktree's file.
func listingKey(dir string, argv []string) (string, error) {
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "%q\n", argv)
	tree := os.DirFS(dir)
	err := fs.WalkDir(tree, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == ".git" {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		var content []byte
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			var target string
			target, err = fs.ReadLink(tree, path)
			content = []byte(target)
		case d.Type().IsRegular():
			content, err = fs.ReadFile(tree, path)
		}
		_, _ = fmt.Fprintf(h, "%v %q %x\n", d.Type(), path, sha256.Sum256(content))
		return err
	})
	return string(h.Sum(nil)), err
}
