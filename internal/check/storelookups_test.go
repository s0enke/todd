package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// fingerprinted is toy with a toolchain fingerprint: its checks use the
// outcome store.
type fingerprinted struct{ toy.Toy }

func (fingerprinted) Fingerprint() []string { return []string{"echo", "toy"} }

// A check logs one metrics line with the count of its store lookups and
// their total time (#1591), joined to the check by check_id.
func TestCheckLogsStoreLookups(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	conf := runner.LoadConfig()
	conf.Cache = filepath.Join(t.TempDir(), "outcomes")
	conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	Check(runwire.Broker, runwire.Kept, git.Adapter{}, fingerprinted{}, conf, root, "calc.toy", "add() {\n\techo $(($2 + $1))\n}\n")

	type record struct {
		Msg     string
		Lookups *int
		Ms      *int64
		CheckID string `json:"check_id"`
	}
	data, err := os.ReadFile(conf.Metrics)
	if err != nil {
		t.Fatal(err)
	}
	var lines []record
	var check record
	for line := range strings.Lines(string(data)) {
		var r record
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatal(err)
		}
		switch r.Msg {
		case "store lookups":
			lines = append(lines, r)
		case "check":
			check = r
		}
	}
	if len(lines) != 1 || lines[0].Lookups == nil || *lines[0].Lookups == 0 || lines[0].Ms == nil || lines[0].CheckID != check.CheckID {
		t.Errorf("store lookups lines %+v, check %+v; want one with lookups, ms and the check's check_id", lines, check)
	}
}
