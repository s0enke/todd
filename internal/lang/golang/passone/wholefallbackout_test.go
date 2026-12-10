package main

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// A one build that fails reports the first lines of the build's own output
// beside wholeFallback (#1266), so todd can log why the switched package did
// not compile: the compiler's file:line diagnostics, carried verbatim.
func TestRunWholeFallbackOutput(t *testing.T) {
	var lines []string
	for i := 1; i <= 12; i++ {
		lines = append(lines, "sw_calc.go:"+strconv.Itoa(i)+":2: undefined: x")
	}
	rr := runner{
		baseline: func(string) string { return "" },
		oneBuildOutput: func([]mutant, string) (map[int]fallbackKind, string) {
			return map[int]fallbackKind{}, "# example.com/calc\n" + strings.Join(lines, "\n") + "\n"
		},
		switched: func(mutant, string) string { return "killed" },
		mutant:   func(mutant, entry, string) string { return "escaped" },
	}

	rep, problem := run([]mutant{{N: 1, ID: "a"}}, []entry{raw(`{"ID":"a"}`)}, "calc", 1, rr)

	want := append([]string{"# example.com/calc"}, lines[:9]...)
	if problem != "" || !rep.WholeFallback || !reflect.DeepEqual(rep.WholeFallbackOutput, want) {
		t.Errorf("got wholeFallback %v, output %q (%q); want true, %q", rep.WholeFallback, rep.WholeFallbackOutput, problem, want)
	}
	if !reflect.DeepEqual(rep.Escaped, []entry{raw(`{"ID":"a"}`)}) {
		t.Errorf("escaped = %v, want the mutant run on its own build", rep.Escaped)
	}
}
