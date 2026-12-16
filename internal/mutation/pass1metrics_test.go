package mutation

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// metricResolving is a resolving toy that also reads its report's killed
// (k) and escaped (e) mutants, and lists the mutant L1 as killed.
type metricResolving struct{ resolving }

func (metricResolving) ParseMutation(b []byte) ([]lang.Mutant, error) {
	return parseStatus("k")(b)
}

func (metricResolving) ParseSurvivors(b []byte) ([]lang.Mutant, error) {
	return parseStatus("e")(b)
}

func (metricResolving) MutantList(string, []string) ([]string, string) {
	return []string{"sh", "-c", "printf 'k L1\\n' > report"}, "report"
}

// pass1Line is a pass-one metrics line.
type pass1Line struct {
	Msg, Package, ID, Outcome string
	Shards, Stored            int
	Whole, Detected           bool
	TimedOut                  bool `json:"timed out"`
}

func pass1Lines(t *testing.T, path string) []pass1Line {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []pass1Line
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var l pass1Line
		if err := d.Decode(&l); err != nil {
			t.Fatal(err)
		}
		out = append(out, l)
	}
	return out
}
