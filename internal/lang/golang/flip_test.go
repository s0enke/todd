package golang

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"testing"
)

// ParseFlips keeps only the types the analysis proved do not flip (gain no
// interface). A type it marks flip or unknown, and broken output, are not
// kept: unknown counts as a flip, the fail-safe (#1054).
func TestParseFlips(t *testing.T) {
	got, err := Go{}.ParseFlips([]byte(`{"box":"noflip","pair":"flip","gen":"unknown"}`))
	if err != nil || !maps.Equal(got, map[string]bool{"box": true}) {
		t.Errorf("ParseFlips = %v, %v; want {box:true} (only the proven no-flip)", got, err)
	}
	if _, err := (Go{}).ParseFlips([]byte("{")); err == nil {
		t.Error("broken output: want an error, so the caller treats every type as a flip")
	}
}

// FlipCommand ships the embedded flip analyzer into the shadow with the asked
// dir and methods in .todd-flip/input.json, and runs it with go run (#1054).
func TestFlipCommand(t *testing.T) {
	a := Go{}.FlipCommand("internal/mutation", map[string][]string{"box": {"Greet"}})

	if !bytes.HasPrefix(a.Files[".todd-flip/main.go"], []byte("// Command flip")) {
		t.Error("FlipCommand should ship the embedded flip analyzer as .todd-flip/main.go")
	}
	var in struct {
		Dir     string
		Methods map[string][]string
	}
	if err := json.Unmarshal(a.Files[".todd-flip/input.json"], &in); err != nil {
		t.Fatalf("input.json does not parse: %v", err)
	}
	if in.Dir != "internal/mutation" || !slices.Equal(in.Methods["box"], []string{"Greet"}) {
		t.Errorf("input.json = %+v, want Dir internal/mutation and Methods box=[Greet]", in)
	}
	if want := trimpath("go", "run", "./.todd-flip/main.go"); !slices.Equal(a.Argv, want) {
		t.Errorf("Argv = %v, want %v", a.Argv, want)
	}
}
