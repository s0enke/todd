package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// todd check and todd hook pre both write the profile of their check
// (#1463): here of an edit that changes no code, judged before any tool runs.
func TestMainProfilesItsCheck(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	for name, args := range map[string]func(dir string) (*os.File, []string){
		"check": func(dir string) (*os.File, []string) {
			return tempFile(t, calc), []string{"check", dir, "calc.toy"}
		},
		"hook pre": func(dir string) (*os.File, []string) {
			in := toolInput{FilePath: filepath.Join(dir, "calc.toy"), Content: calc}
			return hookPayload(t, "Write", in), []string{"hook", "pre"}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TODD_METRICS", "")
			t.Setenv("TODD_EXEC", "")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			out := t.TempDir()
			t.Setenv("TODD_PROFILE", out)
			dir := fixture.Committed(t, map[string]string{"toy.mod": "", "calc.toy": calc})
			stdin, argv := args(dir)

			mainRun(t, t.TempDir(), stdin, nil, argv...)

			if cpu, traces := profiles(t, out); cpu != 1 || traces != 1 {
				t.Errorf("%d CPU profiles and %d traces; want one of each", cpu, traces)
			}
		})
	}
}
