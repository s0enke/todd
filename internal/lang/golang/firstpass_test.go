package golang

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// FirstPassCommand runs the units as UnitsCommand does, then the
// whole-package units of first one at a time, in the given order, until
// one passes (#418). The script exits with the last failed call's status.
// A fake go logs each call and passes for the packages in PASS; a failing
// call exits with its call number.
func TestFirstPassCommandStopsAtTheFirstPass(t *testing.T) {
	bin := t.TempDir()
	fake := "#!/bin/sh\necho \"$*\" >> \"$LOG\"\nfor a; do case \" $PASS \" in *\" $a \"*) [ -n \"$a\" ] && exit 0;; esac; done\nexit $(wc -l < \"$LOG\")\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	pkgs := func(names ...string) []lang.Unit {
		var us []lang.Unit
		for _, n := range names {
			us = append(us, lang.Unit{Package: n})
		}
		return us
	}
	for name, c := range map[string]struct {
		units, first []lang.Unit
		pass         string
		calls        []string // each call's last argument: its package
		status       int
	}{
		"a pass stops it":         {[]lang.Unit{{Package: "p", Test: "TestA"}}, pkgs("q", "r", "s"), "r s", []string{"p", "q", "r"}, 2},
		"none passes":             {nil, pkgs("q", "r"), "", []string{"q", "r"}, 2},
		"the first passes":        {nil, pkgs("q", "r"), "q r", []string{"q"}, 0},
		"named calls all run":     {[]lang.Unit{{Package: "p", Test: "TestA"}, {Package: "p", Test: "TestB/x"}}, pkgs("q"), "p q", []string{"p", "p", "q"}, 0},
		"a named failure is kept": {[]lang.Unit{{Package: "p", Test: "TestA"}}, pkgs("q"), "q", []string{"p", "q"}, 1},
		"no package after named":  {[]lang.Unit{{Package: "p", Test: "TestA"}}, nil, "", []string{"p"}, 1},
	} {
		log := filepath.Join(t.TempDir(), "calls")
		argv := Go{}.FirstPassCommand(func([]lang.Unit) time.Duration { return time.Minute }, c.units, c.first)
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "LOG="+log, "PASS="+c.pass)

		err := cmd.Run()

		status := 0
		if e := (*exec.ExitError)(nil); errors.As(err, &e) {
			status = e.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(log) // no call: no file
		var calls []string
		for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			if f := strings.Fields(l); len(f) > 0 {
				calls = append(calls, f[len(f)-1])
			}
		}
		if !slices.Equal(calls, c.calls) || status != c.status {
			t.Errorf("%s: calls %q exit %d, want %q exit %d", name, calls, status, c.calls, c.status)
		}
	}
}
