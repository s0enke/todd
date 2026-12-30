package main

import (
	"debug/elf"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Each state in which the lists cannot be read is errNoOrder, without a list
// (#2230). The error has the first cause: a later step does not hide it.
func TestNoOrder(t *testing.T) {
	is := func(cause error) func(error) bool { return func(err error) bool { return errors.Is(err, cause) } }
	exited := func(err error) bool { return errors.As(err, new(*exec.ExitError)) }
	for _, tc := range []struct {
		name, pkg, goflags, tmp string
		cause                   func(error) bool
	}{
		{"no such package", "m/ord/none", "", "", exited},
		{"no tests, so no binary", "m/ord/a", "", "", is(fs.ErrNotExist)},
		{"a stripped binary", "m/ord/p", "-ldflags=-s", "", is(elf.ErrNoSymbols)},
		{"no directory for the binary", "m/ord/p", "", "none", is(fs.ErrNotExist)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			module(t, ord)
			t.Setenv("GOFLAGS", tc.goflags)
			if tc.tmp != "" {
				t.Setenv("TMPDIR", tc.tmp)
			}

			got, err := order(tc.pkg)

			if !errors.Is(err, errNoOrder) || !tc.cause(err) || got != nil {
				t.Errorf("got %q, %v; want no list and %v with its cause", got, err, errNoOrder)
			}
		})
	}
}

// read answers for a binary only if it has both lists, neither of them is
// empty, and each address is one of an init task. The binaries are C objects
// with symbols of the linker's names.
func TestReadOfOtherLists(t *testing.T) {
	// The assembler takes a name with a colon only in quotes.
	const task = `long pad = 1, task __asm__("runtime..inittask") = 1;` + "\n"
	const runtimeList = `long r[1] __asm__("\"go:runtime.inittasks\"") = {8};` + "\n"
	const mainList = `long m[1] __asm__("\"go:main.inittasks\"") = {4096};` + "\n"
	for _, tc := range []struct{ name, src string }{
		{"no list", "int x = 1;\n"},
		{"one list", task + runtimeList},
		{"an empty list", task + runtimeList + `long m[0] __asm__("\"go:main.inittasks\"") = {};` + "\n"},
		{"an address of no task", task + runtimeList + mainList},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			src, obj := filepath.Join(dir, "x.c"), filepath.Join(dir, "x.o")
			if err := os.WriteFile(src, []byte(tc.src), 0o644); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command("gcc", "-c", "-o", obj, src).CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}

			if got, err := read(obj); err == nil || got != nil {
				t.Errorf("got %q, %v; want an error alone", got, err)
			}
		})
	}
}

// main prints the order as a JSON list. Without an order it prints nothing and
// panics, so it exits with a code that is not 0 (Q148).
func TestMainPrintsTheOrder(t *testing.T) {
	module(t, ord)
	run := func(pkg string) (out []byte, failed any) {
		stdout, args := os.Stdout, os.Args
		file, err := os.Create(filepath.Join(t.TempDir(), "out"))
		if err != nil {
			t.Fatal(err)
		}
		os.Stdout, os.Args = file, []string{"initorder", "--", pkg}
		func() {
			defer func() {
				failed = recover()
				os.Stdout, os.Args = stdout, args
				_ = file.Close()
			}()
			main()
		}()
		out, err = os.ReadFile(file.Name())
		if err != nil {
			t.Fatal(err)
		}
		return out, failed
	}

	out, failed := run("m/ord/p")
	var got []string
	if err := json.Unmarshal(out, &got); err != nil || failed != nil {
		t.Fatalf("got %q, %v, %v; want a list", out, failed, err)
	}
	if want := []string{"m/ord/a", "m/ord/b"}; !slices.Equal(own(got), want) {
		t.Errorf("got %q, want %q", got, want)
	}

	out, failed = run("m/ord/none")
	if err, _ := failed.(error); len(out) != 0 || !errors.Is(err, errNoOrder) {
		t.Errorf("no order: got %q, %v; want no output and %v", out, failed, errNoOrder)
	}
}

// The order has no package twice, starts with the runtime's packages, and has
// each path as Go writes it: the linker escapes a dot in the last element.
func TestOrderHasThePaths(t *testing.T) {
	files := map[string]string{}
	for name, src := range ord {
		files[strings.Replace(name, "ord/a/", "ord/a.b/", 1)] = strings.ReplaceAll(src, "m/ord/a", "m/ord/a.b")
	}
	module(t, files)

	got, err := order("m/ord/p")

	if err != nil || !slices.Contains(got, "m/ord/a.b") {
		t.Errorf("got %q (%v), want m/ord/a.b in it", got, err)
	}
	if first := slices.Index(got, "runtime"); first < 0 || first > slices.Index(got, "m/ord/a.b") {
		t.Errorf("got %q, want runtime before the packages of the program", got)
	}
	if once := slices.Compact(slices.Sorted(slices.Values(got))); len(once) != len(got) {
		t.Errorf("got %q, want each package once", got)
	}
}
