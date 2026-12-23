package runner

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// A check lists trees of the same content once (#1834): the second listing
// gives the first one's output and runs nothing. Any other tree or command
// is listed, and so is each tree outside a check.
func TestListRunsOncePerTree(t *testing.T) {
	link := func(target string) func(t *testing.T, dir string) {
		return func(t *testing.T, dir string) {
			if err := os.Symlink(target, filepath.Join(dir, "link")); err != nil {
				t.Fatal(err)
			}
		}
	}
	file := func(name, content string) func(t *testing.T, dir string) {
		return func(t *testing.T, dir string) { fixture.WriteFile(t, filepath.Join(dir, name), content) }
	}
	folder := func(t *testing.T, dir string) {
		if err := os.Mkdir(filepath.Join(dir, "link"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name          string
		first, second func(t *testing.T, dir string)
		argv          string // added to the second listing's command
		outside       bool   // no check
		runs          int
	}{
		{name: "the same tree", first: file("a/b.txt", "x"), second: file("a/b.txt", "x"), runs: 1},
		{name: "another content", first: file("a/b.txt", "x"), second: file("a/b.txt", "y"), runs: 2},
		{name: "another path", first: file("a/b.txt", "x"), second: file("a/c.txt", "x"), runs: 2},
		{name: "the same link", first: link("x"), second: link("x"), runs: 1},
		{name: "another link target", first: link("x"), second: link("y"), runs: 2},
		{name: "a link and an empty file", first: link("x"), second: file("link", ""), runs: 2},
		{name: "a folder and an empty file", first: folder, second: file("link", ""), runs: 2},
		{name: "another git folder", first: file(".git/HEAD", "x"), second: file(".git/HEAD", "y"), runs: 1},
		{name: "a worktree's git file", first: file(".git", "x"), second: file(".git", "y"), runs: 1},
		{name: "a file after the git file", first: file("z.txt", "x"), second: file("z.txt", "y"), runs: 2},
		{name: "another command", first: file("a.txt", "x"), second: file("a.txt", "x"), argv: "more", runs: 2},
		{name: "outside a check", first: file("a.txt", "x"), second: file("a.txt", "x"), outside: true, runs: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			log := filepath.Join(t.TempDir(), "log")
			c := Config{TestTimeout: time.Minute, Listings: &Listings{}}
			if tc.outside {
				c.Listings = nil
			}
			argv := []string{"sh", "-c", `echo run >> "$0"; echo listed`, log}
			one, two := t.TempDir(), t.TempDir()
			if strings.Contains(tc.name, "after the git file") {
				file(".git", "x")(t, one)
				file(".git", "x")(t, two)
			}
			tc.first(t, one)
			tc.second(t, two)

			_, _, _, _ = c.List(one, argv)
			if tc.argv != "" {
				argv = append(argv, tc.argv)
			}
			stdout, exit, timedOut, err := c.List(two, argv)

			if string(stdout) != "listed\n" || exit != 0 || timedOut || err != nil {
				t.Errorf("got %q, exit %d, timed out %v, %v; want the listing", stdout, exit, timedOut, err)
			}
			b, _ := os.ReadFile(log)
			if runs := strings.Count(string(b), "run"); runs != tc.runs {
				t.Errorf("%d runs, want %d", runs, tc.runs)
			}
		})
	}
}

// A listing taken before a run is of the tree from before it (#1834), also
// if the run leaves a file there: one kept for that tree answers it. Its own
// output, made of the used tree, is not kept for the clean one.
func TestListingIsOfTheTreeBeforeARun(t *testing.T) {
	for _, tc := range []struct {
		name        string
		listedFirst bool // the clean tree, before the listing is called
		runs        int
	}{
		{"the clean tree is listed after it", false, 2},
		{"the clean tree is listed before it", true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			log := filepath.Join(t.TempDir(), "log")
			c := Config{TestTimeout: time.Minute, Listings: &Listings{}}
			argv := []string{"sh", "-c", `echo run >> "$0"; echo listed`, log}
			used, clean := t.TempDir(), t.TempDir()

			list := c.Listing(used, argv)
			if _, err := os.Stat(log); err == nil {
				t.Error("it ran before it was called")
			}
			fixture.WriteFile(t, filepath.Join(used, "profile"), "x")
			lists := []func() ([]byte, int, bool, error){list, func() ([]byte, int, bool, error) { return c.List(clean, argv) }}
			if tc.listedFirst {
				lists[0], lists[1] = lists[1], lists[0]
			}
			for _, list := range lists {
				if stdout, exit, timedOut, err := list(); string(stdout) != "listed\n" || exit != 0 || timedOut || err != nil {
					t.Errorf("got %q, exit %d, timed out %v, %v; want the listing", stdout, exit, timedOut, err)
				}
			}

			b, _ := os.ReadFile(log)
			if runs := strings.Count(string(b), "run"); runs != tc.runs {
				t.Errorf("%d runs, want %d", runs, tc.runs)
			}
		})
	}
}

// Listings of one tree at the same time run once too (#1834): the others
// wait for the first.
func TestListRunsOnceAtTheSameTime(t *testing.T) {
	log, dir := filepath.Join(t.TempDir(), "log"), t.TempDir()
	c := Config{TestTimeout: time.Minute, Listings: &Listings{}}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			_, _, _, _ = c.List(dir, []string{"sh", "-c", `echo run >> "$0"; sleep 0.1; echo listed`, log})
		})
	}
	wg.Wait()

	b, _ := os.ReadFile(log)
	if runs := strings.Count(string(b), "run"); runs != 1 {
		t.Errorf("%d runs, want 1", runs)
	}
}

// A tree that can't be read is listed each time (#1834): nothing says that
// the next one is the same. No dir is one: the command runs in the
// process's own.
func TestListRunsForATreeItCannotRead(t *testing.T) {
	log := filepath.Join(t.TempDir(), "log")
	c := Config{TestTimeout: time.Minute, Listings: &Listings{}}
	for range 2 {
		stdout, exit, timedOut, err := c.List("", []string{"sh", "-c", `echo run >> "$0"; echo listed`, log})

		if string(stdout) != "listed\n" || exit != 0 || timedOut || err != nil {
			t.Errorf("got %q, exit %d, timed out %v, %v; want the listing", stdout, exit, timedOut, err)
		}
	}

	b, _ := os.ReadFile(log)
	if runs := strings.Count(string(b), "run"); runs != 2 {
		t.Errorf("%d runs, want 2", runs)
	}
}

// A listing that fails is not kept (#1834): the next one of the tree runs,
// and each gives its own failure.
func TestListKeepsNoFailure(t *testing.T) {
	expired := func(time.Duration) <-chan time.Time { // the timeout is up at once
		fired := make(chan time.Time, 1)
		fired <- time.Time{}
		return fired
	}
	for _, tc := range []struct {
		name, script string
		after        func(time.Duration) <-chan time.Time
		gone         bool // the dir does not exist
		exit         int
		timedOut     bool
		failed       bool
	}{
		{name: "it prints and exits 3", script: "echo listed; exit 3", exit: 3},
		{name: "it exits 3", script: "exit 3", failed: true},
		{name: "it times out", script: "sleep 60", after: expired, timedOut: true},
		{name: "the dir is gone", script: "echo listed", gone: true, failed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Config{TestTimeout: time.Minute, Listings: &Listings{}}
			c.After = tc.after
			dir := t.TempDir()
			if tc.gone {
				dir = filepath.Join(dir, "gone")
			}

			for range 2 {
				_, exit, timedOut, err := c.List(dir, []string{"sh", "-c", tc.script})

				if exit != tc.exit || timedOut != tc.timedOut || (err != nil) != tc.failed {
					t.Errorf("got exit %d, timed out %v, %v; want exit %d, timed out %v, failed %v", exit, timedOut, err, tc.exit, tc.timedOut, tc.failed)
				}
			}
			if len(c.Listings.kept) != 0 {
				t.Errorf("kept %q, want none", c.Listings.kept)
			}
		})
	}
}
