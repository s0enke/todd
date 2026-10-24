#!/bin/sh
# PoC for #180: which tests of a test package use a changed helper? Builds a
# small call-graph tool (x/tools: static calls + CHA) in a work dir and asks
# it about the helpers named.
#
# Usage: TODD_EXEC='docker compose run --rm -T go' ./reach.sh <empty work dir> <helper>...
# Runs on a copy of this repo's tracked files, from the work dir (mounted at /w).
set -eu
work=$1
shift
repo=$(cd "$(dirname "$0")/../.." && pwd)
mkdir -p "$work/tool" "$work/todd"
cp "$repo/compose.yaml" "$work/"
(cd "$repo" && git ls-files -z | xargs -0 -I{} cp --parents {} "$work/todd/")
printf 'module reach\n\ngo 1.24\n' >"$work/tool/go.mod"
cat >"$work/tool/main.go" <<'EOF'
// Command reach lists the tests of a package that use the named functions.
//
//	reach <dir> <pkg pattern> <func>...
package main

import (
	"fmt"
	"go/types"
	"os"
	"sort"
	"strings"

	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/callgraph/cha"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

func main() {
	dir, pattern, targets := os.Args[1], os.Args[2], os.Args[3:]
	cfg := &packages.Config{Mode: packages.LoadAllSyntax, Dir: dir, Tests: true}
	pkgs, err := packages.Load(cfg, pattern)
	if err != nil || packages.PrintErrors(pkgs) > 0 {
		fmt.Fprintln(os.Stderr, "load failed", err)
		os.Exit(1)
	}
	prog, _ := ssautil.AllPackages(pkgs, ssa.InstantiateGenerics)
	prog.Build()
	cg := cha.CallGraph(prog)
	cg.DeleteSyntheticNodes()

	for _, name := range targets {
		var tests []string
		taken := false // used as a value somewhere: the call graph can't tell
		for fn, node := range cg.Nodes {
			if fn == nil || fn.Name() != name || !strings.HasSuffix(fn.Prog.Fset.Position(fn.Pos()).Filename, "_test.go") {
				continue
			}
			taken = taken || addrTaken(prog, fn)
			seen := map[*callgraph.Node]bool{}
			var walk func(n *callgraph.Node)
			walk = func(n *callgraph.Node) {
				if seen[n] {
					return
				}
				seen[n] = true
				if f := n.Func; f.Parent() == nil && strings.HasPrefix(f.Name(), "Test") && f.Signature.Params().Len() == 1 {
					if p, ok := f.Signature.Params().At(0).Type().(*types.Pointer); ok && p.Elem().String() == "testing.T" {
						tests = append(tests, f.Name())
					}
				}
				// A closure is reached through its enclosing function (it
				// runs where it is written: t.Run, defer, go). Only callers
				// in the test package count: dynamic calls from testing
				// (tRunner) would make CHA link every func(*testing.T).
				if p := n.Func.Parent(); p != nil {
					if pn := cg.Nodes[p]; pn != nil {
						walk(pn)
					}
					return
				}
				for _, e := range n.In {
					if e.Caller.Func.Pkg == n.Func.Pkg {
						walk(e.Caller)
					}
				}
			}
			walk(node)
		}
		sort.Strings(tests)
		var uniq []string
		for i, s := range tests {
			if i == 0 || s != tests[i-1] {
				uniq = append(uniq, s)
			}
		}
		fmt.Printf("%s: value taken=%v, %d tests: %s\n", name, taken, len(uniq), strings.Join(uniq, " "))
	}
}

// addrTaken: target is used as a value (passed, stored), not only called.
func addrTaken(prog *ssa.Program, target *ssa.Function) bool {
	for fn := range ssautil.AllFunctions(prog) {
		for _, b := range fn.Blocks {
			for _, ins := range b.Instrs {
				for _, op := range ins.Operands(nil) {
					if op == nil || *op != target {
						continue
					}
					if c, ok := ins.(ssa.CallInstruction); ok && c.Common().Value == target {
						continue
					}
					return true
				}
			}
		}
	}
	return false
}
EOF
cd "$work"
$TODD_EXEC sh -c "cd tool && go get golang.org/x/tools@v0.33.0 >/dev/null 2>&1 && go mod tidy >/dev/null 2>&1 && go build -o /w/reach . && cd .. && ./reach todd . $*"
