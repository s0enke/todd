package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The output says where the run's time went (#1511): each package's build
// and its -test.list, and the phases build (the lists included), tests and
// data sets. The go command here is a script, and so is the test binary it
// "builds"; each step sleeps for a time of its own. The phases follow each
// other within the run, and a lone package's build and list within the build
// phase.
func TestRunTimesItsPhases(t *testing.T) {
	bin, root := t.TempDir(), t.TempDir()
	for name, script := range map[string]string{
		"go": `#!/bin/sh
case "$1" in
list) printf '{"ImportPath":"example.com/m","Dir":"%s","TestGoFiles":["a_test.go"]}' "$PWD";;
test) sleep 0.04; cp "${0%/*}/binary" "$7";;
tool) if [ "$2" = covdata ]; then : >"${5#-o=}"; else cat; fi;;
esac
`,
		"binary": `#!/bin/sh
case "$*" in
"-test.list .") sleep 0.02; echo TestA;;
*/^one*) sleep 0.03;; # -test.run=^TestA$/^one$
*) sleep 0.01;;
esac
case "$1" in
-test.v*) echo '{"Action":"run","Test":"TestA"}{"Action":"run","Test":"TestA/one"}';;
esac
`,
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Chdir(root)
	stdin(t, "null")
	out, err := os.Create(filepath.Join(bin, "out.json"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = out
	start := time.Now()

	err = run("1m")

	wall := time.Since(start)
	os.Stdout = stdout
	_ = out.Close()
	b, _ := os.ReadFile(out.Name())
	var got struct {
		Times struct {
			Build, Tests, Sets time.Duration
			Packages           []struct {
				Package     string
				Build, List time.Duration
			}
		}
	}
	if err != nil || json.Unmarshal(b, &got) != nil {
		t.Fatalf("run: %v, output %q", err, b)
	}
	const ms = time.Millisecond
	g := got.Times
	if g.Build < 60*ms || g.Tests < 10*ms || g.Sets < 30*ms || g.Build+g.Tests+g.Sets > wall {
		t.Errorf("build %v, tests %v, sets %v; want at least 60ms, 10ms and 30ms, together at most the run's %v", g.Build, g.Tests, g.Sets, wall)
	}
	if p := g.Packages; len(p) != 1 || p[0].Package != "example.com/m" || p[0].Build < 40*ms || p[0].List < 20*ms || p[0].Build+p[0].List > g.Build {
		t.Errorf("packages %+v, want example.com/m alone, its build at least 40ms, its list 20ms, together at most the phase's %v", p, g.Build)
	}
}
