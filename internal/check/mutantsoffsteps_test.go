package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// With mutants off no step of a removal runs a mutant (#2261), its red step
// and its end included, and the end moves the last green.
func TestRemovalWithMutantsOff(t *testing.T) {
	c := mutantsConfig(t, "off")
	const (
		fee     = "fee() {\n\tlocal f=$(($1 / 10))\n\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n\techo $f\n}\n"
		removed = "fee() {\n\tlocal f=$(($1 / 10))\n\techo $f\n}\n"
		kept    = ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\n"
		free    = "test_fee_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n"
		more    = "test_fee_more() {\n\t[ \"$(fee 300)\" = 0 ]\n}\n"
	)
	root := greenAt(t, map[string]string{"fee.toy": fee, "fee_test.toy": kept + free + more})
	c = runner.WithRoot(c, root)
	for _, step := range []struct{ file, edit, want, reason string }{
		{"fee.toy", removed, "allow removal red", ""},
		{"fee_test.toy", kept + more, "allow red red", ""},
		{"fee_test.toy", kept, "allow refactor green", offNotWeakened},
	} {
		heard := hear(&c)

		v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, step.file, step.edit)

		if got := v.Verdict + " " + v.Cause + " " + v.After; got != step.want {
			t.Fatalf("got %s (%s), want %s", got, v.Reason, step.want)
		}
		if v.Cause != "removal" && v.Reason != step.reason {
			t.Errorf("%s: got the reason %q, want %q", step.want, v.Reason, step.reason)
		}
		if ran, n := mutantsRan(t, heard), listingsRan(t, heard); ran || n != 0 {
			t.Errorf("%s: got mutant runs %v and %d mutant listings, want none", step.want, ran, n)
		}
		fixture.WriteFile(t, filepath.Join(root, step.file), step.edit)
	}
	if r, _ := base.Load(root); r.Contents[r.Files["fee.toy"]] != removed || r.Contents[r.Files["fee_test.toy"]] != kept {
		t.Errorf("got the last green %+v, want the tree after the removal", r)
	}
}

// A green test edit leaves the map behind the last green. With mutants off
// the end of a removal after it still moves the last green (#1384, #2261),
// so a second removal in the same file starts.
func TestRemovalAfterATestEditWithMutantsOff(t *testing.T) {
	c := mutantsConfig(t, "off")
	const (
		start = "fee() {\n\tlocal f=$(($1 / 10))\n"
		high  = "\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n"
		low   = "\tif [ \"$1\" -lt 10 ]; then\n\t\tf=1\n\tfi\n"
		end   = "\techo $f\n}\n"
		kept  = ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\n"
		other = ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 60)\" = 6 ]\n}\n"
		free  = "test_fee_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n"
		least = "test_fee_least() {\n\t[ \"$(fee 5)\" = 1 ]\n}\n"
	)
	root := greenAt(t, map[string]string{"fee.toy": start + high + low + end, "fee_test.toy": kept + free + least})
	c = runner.WithRoot(c, root)
	for _, step := range []struct{ file, edit, want string }{
		{"fee_test.toy", other + free + least, "allow refactor green"},
		{"fee.toy", start + low + end, "allow removal red"},
		{"fee_test.toy", other + least, "allow refactor green"},
		{"fee.toy", start + end, "allow removal red"},
	} {
		heard := hear(&c)

		v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, step.file, step.edit)

		if got := v.Verdict + " " + v.Cause + " " + v.After; got != step.want {
			t.Fatalf("%s: got %s (%s), want %s", step.edit, got, v.Reason, step.want)
		}
		if ran, n := mutantsRan(t, heard), listingsRan(t, heard); ran || n != 0 {
			t.Errorf("%s: got mutant runs %v and %d mutant listings, want none", step.edit, ran, n)
		}
		fixture.WriteFile(t, filepath.Join(root, step.file), step.edit)
	}
}

// A test edit that mutants off allows moves the last green (#2261), so a
// refactor after it judges only its own change, also with mutants on again.
func TestRefactorAfterATestEditWithMutantsOff(t *testing.T) {
	c := mutantsConfig(t, "off")
	heard := hear(&c)
	root := greenAt(t, map[string]string{"calc.toy": offAdd + offSub, "calc_test.toy": offTestAdd + offTestSub})
	weak := offTestAdd + "test_sub() {\n\tsub 5 3 >/dev/null\n}\n"
	if v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", weak); v.Verdict != "allow" || v.Cause != "refactor" {
		t.Fatalf("the test edit: got %+v, want allow refactor", v)
	}
	if mutantsRan(t, heard) {
		t.Error("the test edit ran a mutant, want none with mutants off")
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), weak)
	c.MutantsOff = false
	heard = hear(&c) // the events of the refactor alone

	v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", strings.Replace(offAdd, "$1 + $2", "$2 + $1", 1)+offSub)

	if v.Verdict != "allow" || v.Cause != "refactor" {
		t.Errorf("got %+v, want allow refactor", v)
	}
	if !mutantsRan(t, heard) {
		t.Error("the refactor ran no mutant, want its own change judged")
	}
}
