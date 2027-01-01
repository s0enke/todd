package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// mainReport runs main and returns the report it sent: the one of its last
// stdout line, a stream event of the kind report (#1812).
func mainReport(t *testing.T) []byte {
	t.Helper()
	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = out
	defer func() { os.Stdout = stdout; _ = out.Close() }()

	main()

	b, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSuffix(b, []byte("\n")), []byte("\n"))
	var event map[string]json.RawMessage
	if err := json.Unmarshal(lines[len(lines)-1], &event); err != nil || len(event) != 1 || event["report"] == nil {
		t.Fatalf("stdout %q (%v); want the report as its last line", b, err)
	}
	return event["report"]
}

// main sends the report of its run to stdout (#1812). The run here only checks
// its one mutant, which no type check removes, so it escapes.
func TestMainSendsTheReport(t *testing.T) {
	t.Chdir(fixture.Committed(t, map[string]string{
		".todd-passone/config.json":  `{"Pkg":"calc","Workers":1,"CheckOnly":true}`,
		".todd-passone/plan.json":    `[{"n":1,"mutant":"a"}]`,
		".todd-passone/listing.json": `[{"ID":"a"}]`,
	}))

	b := mainReport(t)

	var rep report
	if err := json.Unmarshal(b, &rep); err != nil || len(rep.Escaped) != 1 || string(rep.Escaped[0]) != `{"ID":"a"}` {
		t.Errorf("report %s, %v; want the mutant escaped", b, err)
	}
}
