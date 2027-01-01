package runner

import (
	"maps"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// The lines of the events of the detection map (#2069).
func TestEmitWritesTheLinesOfTheDetectionMap(t *testing.T) {
	for name, c := range map[string]struct {
		event domainevent.Event
		want  map[string]any
	}{
		"a key is not used for a mutant": {
			domainevent.DetectionMapKeyNotUsed{Key: "reach", Package: "calc", Function: "add", Mutant: "m1", Why: "no record"},
			map[string]any{"msg": "reach key not used", "package": "calc", "function": "add", "mutant": "m1", "why": "no record"},
		},
		"a key is not used for a package": {
			domainevent.DetectionMapKeyNotUsed{Key: "functions", Package: "calc", Why: "no map"},
			map[string]any{"msg": "functions key not used", "package": "calc", "function": "", "mutant": "", "why": "no map"},
		},
		"no answer holds": {
			domainevent.DetectionMapMissed{Key: "tree", Argv: []string{"map", "calc"}},
			map[string]any{"msg": "store miss", "store": "map pass one", "key": "tree", "argv": []any{"map", "calc"}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			log := filepath.Join(t.TempDir(), "log.jsonl")

			Exec{Log: log}.Emit(c.event)

			recs := toytest.Records(t, log)
			for _, r := range recs {
				maps.DeleteFunc(r, func(key string, _ any) bool { return key == "time" || key == "level" })
			}
			if want := []map[string]any{c.want}; !reflect.DeepEqual(recs, want) {
				t.Errorf("lines %v, want %v", recs, want)
			}
		})
	}
}
