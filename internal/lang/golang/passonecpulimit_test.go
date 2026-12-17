package golang

import (
	"encoding/json"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// MutationFiles turns the helper's CPU limit on (#1047): each mutant run is
// limited on CPU time from one measured unmutated run.
func TestPassOneFilesCPULimit(t *testing.T) {
	fm := Go{}.PassOneFor(lang.PassOneRun{Listing: []byte(`{"killed":[]}`)}).(filesMutator).MutationFiles("calc", nil)

	var cfg struct{ CPULimit bool }
	if err := json.Unmarshal(fm[".todd-passone/config.json"], &cfg); err != nil {
		t.Fatalf("config.json %q: %v", fm[".todd-passone/config.json"], err)
	}
	if !cfg.CPULimit {
		t.Errorf("config.json %s: want CPULimit on", fm[".todd-passone/config.json"])
	}
}
