package langtest

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// orderer is toy that knows the order of initialization. The file packages of
// the tree names the test packages, and <package>.order has the order of one.
type orderer struct{ toy.Toy }

var errNoOrder, errNoMap = errors.New("no order"), errors.New("no map")

func (orderer) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"cat", "packages"}}
}

// ParseUnits gives each package two units: the check asks for its order once.
func (orderer) ParseUnits(stdout []byte) (m lang.CoverageMap, err error) {
	for _, pkg := range strings.Fields(string(stdout)) {
		m.Units = append(m.Units, lang.Unit{Package: pkg, Test: "A"}, lang.Unit{Package: pkg, Test: "B"})
	}
	if len(stdout) == 0 {
		err = errNoMap
	}
	return m, err
}

// InitOrderCommand's helper leaves a trace of its run: a second one fails. It
// fails after its output for the package loud.
func (orderer) InitOrderCommand(pkg string) *lang.Analysis {
	return &lang.Analysis{
		Files: map[string][]byte{"ask/ask.sh": []byte(`mkdir "$1.$ASKED" && cat "$1.order" && test "$1" != loud`)},
		Argv:  []string{"sh", "ask/ask.sh", pkg},
	}
}

func (orderer) ParseInitOrder(stdout []byte) ([]string, error) {
	if len(stdout) == 0 {
		return nil, errNoOrder
	}
	return strings.Fields(string(stdout)), nil
}

// Check checks the order fact of its row (#2230).
func TestCheckChecksTheOrder(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	r := Row{
		Name: "s/step1", Want: "green",
		Files: map[string]string{"calc.toy": calc, "calc_test.toy": calcTest, "packages": ""},
		Step:  corpus.Change{File: "notes.toy", Append: "# x\n"},
		Order: "kept",
	}

	err := r.Check(orderer{}, t.TempDir(), nil)

	if want := "s/step1: order: the map: " + errNoMap.Error(); err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("got %v, want %s", err, want)
	}
}

// A row's order fact is changed if a test package that is in the tree before
// the step and in the tree after it has another order after it, and kept if
// each has the same one (#2230). It fails closed: without an order for each
// test package, or without a package to compare, neither value holds. A failure
// names the row and the field. An adapter without the fact skips it.
func TestCheckOrder(t *testing.T) {
	swap := corpus.Change{File: "p.order", Old: "a b", New: "b a"}
	other := corpus.Change{File: "notes", Append: "x"}
	added := corpus.Change{File: "packages", Old: "p q", New: "p q r"}
	bash := other
	bash.More = &swap
	packages := func(list string) corpus.Change { return corpus.Change{File: "packages", Old: "p q", New: list} }
	noOrder := corpus.Change{File: "q.order", Old: "c", New: ""}
	back := corpus.Change{File: "q.order", Append: "c"}
	for _, tc := range []struct {
		name   string
		l      lang.Language
		before []corpus.Change
		step   corpus.Change
		order  corpus.Order
		err    string // in the error; "" none
	}{
		{"another order", orderer{}, nil, swap, "changed", ""},
		{"the same order", orderer{}, nil, other, "kept", ""},
		{"not the changes before the step", orderer{}, []corpus.Change{swap}, other, "kept", ""},
		{"a new test package", orderer{}, nil, added, "kept", ""},
		{"a test package less", orderer{}, nil, packages("p"), "kept", ""},
		{"the first test package less", orderer{}, nil, packages("q"), "kept", ""},
		{"a bash step", orderer{}, nil, bash, "changed", ""},
		{"kept: not so", orderer{}, nil, swap, "kept", "s/step2: order: changed, want kept"},
		{"changed: not so", orderer{}, nil, other, "changed", "s/step2: order: kept, want changed"},
		{"no test package in both trees", orderer{}, nil, packages("r"), "kept", "s/step2: order: none to compare, want kept"},
		{"no order after", orderer{}, nil, noOrder, "kept", "s/step2: order: q: " + errNoOrder.Error()},
		{"no order before", orderer{}, []corpus.Change{noOrder}, back, "changed", "s/step2: order: q: " + errNoOrder.Error()},
		{"the command fails", orderer{}, nil, packages("p none"), "kept", "s/step2: order: none: the command: test command failed (exit 1)"},
		{"the command fails after output", orderer{}, nil, packages("p loud"), "kept", "s/step2: order: loud: the command: exit 1"},
		{"no map", orderer{}, nil, packages(""), "kept", "s/step2: order: the map: "},
		{"no such step", orderer{}, nil, corpus.Change{File: "notes", Old: "no such text", New: "x"}, "kept", "s/step2: order: the tree: "},
		{"an adapter without the fact", toy.Toy{}, nil, other, "changed", ""},
		{"no field", orderer{}, nil, packages(""), "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			files := map[string]string{"packages": "p q", "notes": "n", "p.order": "a b", "q.order": "c", "r.order": "d", "loud.order": "e"}
			r := Row{Name: "s/step2", Files: files, Before: tc.before, Step: tc.step, Order: tc.order}

			err := r.checkOrder(tc.l, t.TempDir(), []string{"ASKED=asked"})

			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("got %v, want an error with %q", err, tc.err)
			}
		})
	}
}
