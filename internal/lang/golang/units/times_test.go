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
// "builds"; each step sleeps for a time of its own.
func TestRunTimesItsPhases(t *testing.T) {
	bin, root := t.TempDir(), t.TempDir()
	for name, script := range map[string]string{
		"go": `#!/bin/sh
case "$1" in
list) printf '{"ImportPath":"example.com/m","Dir":"%s","TestGoFiles":["a_test.go"]}' "$PWD";;
test) sleep 0.4; cp "${0%/*}/binary" "$7";;
tool) if [ "$2" = covdata ]; then : >"${5#-o=}"; else cat; fi;;
esac
`,
		"binary": `#!/bin/sh
case "$*" in
"-test.list .") sleep 0.2; echo TestA;;
*/^one*) sleep 0.3;; # -test.run=^TestA$/^one$
*) sleep 0.1;;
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
	out, err := os.Create(filepath.Join(bin, "out.json"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = out

	err = run("1m")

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
	if g := got.Times; g.Build < 600*ms || g.Tests < 100*ms || g.Sets < 300*ms {
		t.Errorf("build %v, tests %v, sets %v; want at least 600ms, 100ms and 300ms", g.Build, g.Tests, g.Sets)
	}
	if p := got.Times.Packages; len(p) != 1 || p[0].Package != "example.com/m" || p[0].Build < 400*ms || p[0].List < 200*ms {
		t.Errorf("packages %+v, want example.com/m alone, its build at least 400ms, its list 200ms", p)
	}
}
