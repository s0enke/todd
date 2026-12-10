package result

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A rerun that cannot run the tools logs the problem with its line, so the
// metrics tell a tool failure from a package that fails (#1218).
func TestRerunInLogsTheProblem(t *testing.T) {
	log := filepath.Join(t.TempDir(), "metrics.jsonl")
	c := config().LogTo(log)
	c.ExecPrefix = filepath.Join(t.TempDir(), "no-such-exec")

	rerunIn(toy.Toy{}, c, t.TempDir())([]lang.Unit{{Package: ".", Test: "test_add"}})

	f, err := os.Open(log)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	for lines := bufio.NewScanner(f); lines.Scan(); {
		var line struct {
			Msg     string
			Problem string
		}
		if json.Unmarshal(lines.Bytes(), &line) == nil && line.Msg == "rerun" && line.Problem != "" {
			return
		}
	}
	t.Error("no rerun line with a problem in the metrics log")
}
