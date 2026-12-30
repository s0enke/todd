// Command initorder prints the order in which the packages of a test binary
// initialize, as the Go linker writes it into the binary (#2230).
package main

import (
	"debug/elf"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// todd embeds it as .todd-initorder/main.go in a shadow copy's module root and
// runs it there with the import path of a test package:
//
//	go run ./.todd-initorder/main.go -- m/ord/p
//
// The -- ends the source files of go run: without it, go run takes a path that
// ends in .go for one more of them. Without an order main prints nothing on
// stdout, says why on stderr and exits with a code that is not 0 (Q148).
func main() {
	paths, err := order(os.Args[len(os.Args)-1])
	if err == nil {
		err = json.NewEncoder(os.Stdout).Encode(paths)
	}
	if err != nil {
		panic(err)
	}
}

// errNoOrder says that the order is not known. It is no empty order.
var errNoOrder = errors.New("no order")

// order lists the packages of the test binary of pkg in the order in which
// they initialize: those of the runtime, then those of the program. A package
// that has nothing to initialize is not in it. order builds the binary and does
// not run it. Each error is errNoOrder.
func order(pkg string) ([]string, error) {
	paths, err := built(pkg)
	if err != nil {
		return nil, fmt.Errorf("%w for %s: %w", errNoOrder, pkg, err)
	}
	return paths, nil
}

// built builds the test binary of pkg and reads its order. The build has no
// coverage, also if GOFLAGS asks for it: coverage adds packages to the binary.
func built(pkg string) ([]string, error) {
	dir, err := os.MkdirTemp("", "todd-initorder")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	bin := filepath.Join(dir, "test")
	if out, err := exec.Command("go", "test", "-c", "-cover=false", "-o", bin, pkg).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("go test -c: %w\n%s", err, out)
	}
	return read(bin)
}

// read reads the two lists of init tasks that the linker writes into the ELF
// binary bin. A list is an array of addresses, each one of the init task of a
// package. The names of the symbols are the linker's (cmd/link, inittask.go).
func read(bin string) ([]string, error) {
	f, err := elf.Open(bin)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	syms, err := f.Symbols()
	if err != nil {
		return nil, err
	}
	tasks := map[uint64]string{} // address -> the path of its package, escaped
	lists := map[string]elf.Symbol{}
	for _, s := range syms {
		if path, ok := strings.CutSuffix(s.Name, "..inittask"); ok {
			tasks[s.Value] = path
		}
		lists[s.Name] = s
	}
	var paths []string
	done := map[uint64]bool{}
	for _, name := range []string{"go:runtime.inittasks", "go:main.inittasks"} {
		addrs, err := addresses(f, lists[name])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		for _, addr := range addrs {
			// The linker escapes a path as a URL does: %2e for a dot.
			path, err := url.PathUnescape(tasks[addr])
			if path == "" {
				return nil, fmt.Errorf("%s: no init task at %#x (%v)", name, addr, err)
			}
			// The list of the program has the packages of the runtime again. A
			// package initializes once, at its first place.
			if !done[addr] {
				paths = append(paths, path)
			}
			done[addr] = true
		}
	}
	return paths, nil
}

var errNoList = errors.New("the binary has no such list")

// addresses are the 64-bit addresses in the array list of f. No list and an
// empty one are errors: each test binary initializes packages of both lists.
func addresses(f *elf.File, list elf.Symbol) ([]uint64, error) {
	addrs := make([]uint64, list.Size/8)
	if len(addrs) == 0 {
		return nil, errNoList
	}
	section := f.Sections[list.Section]
	data := io.NewSectionReader(section, int64(list.Value-section.Addr), int64(list.Size))
	return addrs, binary.Read(data, f.ByteOrder, addrs)
}
