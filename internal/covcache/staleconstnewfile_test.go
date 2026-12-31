package covcache

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A changed const beside a new file of its package keeps the package mark
// (#1442): the new file's package clause differs too. A later slice that
// narrows this changes this test on purpose.
func TestStaleByChangedConstBesideNewFile(t *testing.T) {
	clause := lang.Decl{Source: "package calc", Lines: [2]int{1, 1}}
	add := lang.Decl{Kind: "func", Source: "func Add(a, b int) int { return a + b }", Func: "Add", Lines: [2]int{3, 5}}
	sub := lang.Decl{Kind: "func", Source: "func Sub(a, b int) int { return a - b }", Func: "Sub", Lines: [2]int{7, 9}}
	c, now := constTrees(
		map[string][]lang.Decl{"calc.go": {clause, add, sub, {Kind: "const", Source: "const limit = 1", Lines: [2]int{11, 11}}}, "other.go": {clause}},
		map[string][]lang.Decl{"calc.go": {clause, add, sub, {Kind: "const", Source: "const limit = 2", Lines: [2]int{11, 11}}}, "other.go": {clause}, "new.go": {clause}},
	)
	now.Files["new.go"] = "n1"
	now.Shapes["new.go"] = lang.Shape{Skeleton: "n1"}
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		return map[lang.Line]lang.Stand{{File: "calc.go", Line: 11}: {Lines: []lang.Line{{File: "calc.go", Line: 8}}}}, nil
	}

	stale, by, all := staleness.StaleWith(c, now, t.TempDir(), standing, nil)

	var got []string
	for _, u := range stale {
		got = append(got, u.Test)
	}
	slices.Sort(got)
	if all || !slices.Equal(got, []string{"TestAdd", "TestSub"}) || by["by_decl"] != 0 {
		t.Errorf("stale %v, by %v, all %v; want TestAdd and TestSub by_dir", got, by, all)
	}
}
