package golang

import (
	"encoding/json"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// MutationFiles tells the helper whether the run only checks its mutants
// (#2130).
func TestPassOneFilesCheckOnly(t *testing.T) {
	for _, only := range []bool{true, false} {
		fm := Go{}.PassOneFor(lang.PassOneRun{Listing: []byte(`{"killed":[]}`), CheckOnly: only}).(filesMutator).MutationFiles("calc", nil)
		var cfg struct{ CheckOnly bool }
		if err := json.Unmarshal(fm[".todd-passone/config.json"], &cfg); err != nil || cfg.CheckOnly != only {
			t.Errorf("config.json %s (%v): want CheckOnly %v", fm[".todd-passone/config.json"], err, only)
		}
	}
}
