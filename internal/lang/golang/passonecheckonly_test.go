package golang

import (
	"encoding/json"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The config tells the helper whether the run only checks its mutants
// (#2130).
func TestPassOneFilesCheckOnly(t *testing.T) {
	for _, only := range []bool{true, false} {
		in := passOneStdin(t, lang.PassOneRun{Listing: []byte(`{"killed":[]}`), CheckOnly: only}, "calc")
		var cfg struct{ CheckOnly bool }
		if err := json.Unmarshal(in["config"], &cfg); err != nil || cfg.CheckOnly != only {
			t.Errorf("config %s (%v): want CheckOnly %v", in["config"], err, only)
		}
	}
}
