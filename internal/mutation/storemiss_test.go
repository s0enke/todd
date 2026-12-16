package mutation

import (
	"encoding/json"
	"os"
	"testing"
)

// mapMisses counts the "store miss" lines of map pass one in the metrics
// file at path.
func mapMisses(t *testing.T, path string) int {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	n := 0
	for d := json.NewDecoder(f); d.More(); {
		var rec struct{ Msg, Store string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg == "store miss" && rec.Store == "map pass one" {
			n++
		}
	}
	return n
}
