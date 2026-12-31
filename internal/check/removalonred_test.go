package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A removal goes on through red (#1003): the second file's deletion breaks
// a test that passed, and that test ran a line the removal since the last
// green deleted, so it is allowed as a removal, not denied as
// breaks-passing-test.
func TestRemovalGoesOnThroughRed(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const fee = "fee() {\n\tlocal f=$(($1 / 10))\n\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n\techo $f\n}\n"
	const label = "label() {\n\tlocal s=fee\n\tif [ \"$1\" -gt 100 ]; then\n\t\ts=free\n\tfi\n\techo $s\n}\n"
	root := fixture.Committed(t, map[string]string{
		"fee.toy":   fee,
		"label.toy": label,
		"fee_test.toy": ". ./fee.toy\n. ./label.toy\n" +
			"test_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\n" +
			"test_label() {\n\t[ \"$(label 50)\" = fee ]\n}\n" +
			"test_fee_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n" +
			"test_label_free() {\n\t[ \"$(label 200)\" = free ]\n}\n",
	})
	c := runner.LoadConfig()
	first := "fee() {\n\tlocal f=$(($1 / 10))\n\techo $f\n}\n"
	if v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "fee.toy", first); v.Verdict != "allow" || v.Cause != "removal" {
		t.Fatalf("first deletion: got %+v, want allow removal", v)
	}
	if err := os.WriteFile(filepath.Join(root, "fee.toy"), []byte(first), 0o644); err != nil {
		t.Fatal(err)
	}

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "label.toy", "label() {\n\tlocal s=fee\n\techo $s\n}\n")

	if got.Verdict != "allow" || got.Cause != "removal" {
		t.Errorf("got %+v, want allow removal", got)
	}
}
