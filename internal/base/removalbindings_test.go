package base

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// bindsTo is toy whose adapter finds now as the bindings of each tree.
type bindsTo struct {
	toy.Toy
	now lang.Bindings
}

func (bindsTo) BindingsCommand() *lang.Analysis { return &lang.Analysis{Argv: []string{"true"}} }

func (b bindsTo) ParseBindings([]byte) (lang.Bindings, error) { return b.now, nil }

// The map after the end of a removal has bindings too (#2231): those of the
// tree now for the production files and for the tests that ran again, and
// those of the last green for the rest of a test file. A deleted test has
// none. Without the bindings of the last green it has none at all.
func TestRemovalEndedRunKeepsTheBindings(t *testing.T) {
	old, is := []lang.Binding{{Name: "x.F", Path: "m/old"}}, []lang.Binding{{Name: "x.F", Path: "m/new"}}
	now := lang.Bindings{
		"fee.toy":      {"fee": is},
		"fee_test.toy": {"test_fee_cap": is, "helper": is},
	}
	for _, tc := range []struct {
		name      string
		was, want lang.Bindings
	}{
		{
			"of both trees",
			lang.Bindings{
				"fee.toy":      {"fee": old, "base": old},
				"gone.toy":     {"gone": old},
				"fee_test.toy": {"test_fee": old, "test_fee_cap": old, "test_fee_free": old, "helper": old},
			},
			lang.Bindings{
				"fee.toy":      {"fee": is},
				"fee_test.toy": {"test_fee_cap": is, "helper": old},
			},
		},
		{"a test file that had none known", lang.Bindings{"fee.toy": {}}, lang.Bindings{"fee.toy": {"fee": is}}},
		{"a last green without bindings", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, last, moved := feeStarted(t)
			last.Tree.Bindings = tc.was
			if err := cachedir.Write(root, mapFile, last); err != nil {
				t.Fatal(err)
			}

			RemovalEndedRun(feeRepo(t, root), bindsTo{now: now}, runner.LoadConfig(), root, "fee_test.toy", feeEnd, judge.Allowed("refactor", judge.State{Result: lang.Green}), moved, map[string]string{"fee.toy": feeRemoved})

			saved, _ := cachedir.Read[covermap.Taken](root, mapFile)
			if reflect.DeepEqual(saved.Tree.Files, last.Tree.Files) {
				t.Fatal("the map is that of the last green, want the one after the end")
			}
			if !reflect.DeepEqual(saved.Tree.Bindings, tc.want) {
				t.Errorf("bindings %v, want %v", saved.Tree.Bindings, tc.want)
			}
		})
	}
}
