package result

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
)

// plain is an adapter whose .x files are production code, shaped by their
// text, and whose package list is canned: app's tests link lib.
type plain struct {
	lang.Language
	depsCommand string
}

func (plain) Classify(path string) lang.Kind {
	if strings.HasSuffix(path, ".x") {
		return lang.Production
	}
	return lang.Other
}

func (plain) Shape(src []byte) (lang.Shape, error) { return lang.Shape{Skeleton: string(src)}, nil }

func (k plain) DepsCommand() []string { return []string{k.depsCommand} }

func (plain) ParseDeps([]byte) (map[string][]string, error) {
	return map[string][]string{"app": {"app", "lib"}, "lib": {"lib"}, "web": {"web"}}, nil
}

// PackagesOf has every file: its package is its dir.
func (plain) PackagesOf(_ []byte, files []string) (map[string]string, error) {
	out := map[string]string{}
	for _, f := range files {
		out[f] = filepath.Dir(f)
	}
	return out, nil
}

// split is plain whose package list also says what each package's own
// build links: app's build does not link lib.
type split struct {
	plain
	buildFails bool
}

func (k split) ParseBuildDeps([]byte) (map[string][]string, error) {
	if k.buildFails {
		return nil, errors.New("no build deps")
	}
	return map[string][]string{"app": {"app"}, "lib": {"lib"}, "web": {"web"}}, nil
}

// A changed package the map cannot answer for reruns the units that ran an
// importer's code only when the importer's own build links it, for an
// adapter that lists build deps (#716); one that does not keeps its test
// deps for both. A package list that fails runs all.
func TestAffectedUnitsByBuildDeps(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	write := func(dir, lib string) {
		for path, src := range map[string]string{"lib/lib.x": lib, "app/main.x": "app", "web/main.x": "web"} {
			if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(path)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, path), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, c := range []struct {
		name string
		l    lang.Language
		want []string // nil: all
	}{
		{"build deps apart", split{plain: plain{depsCommand: "true"}}, []string{"app:", "lib:"}},
		{"no build deps", plain{depsCommand: "true"}, []string{"app:", "web:TestRunsApp", "lib:"}},
		{"build deps fail", split{plain: plain{depsCommand: "true"}, buildFails: true}, nil},
		{"package list fails", split{plain: plain{depsCommand: "false"}}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, shadow := t.TempDir(), t.TempDir()
			write(root, "lib 1")
			write(shadow, "lib 2") // lib's skeleton changed: the map cannot answer for it
			head, err := staleness.Scan(git.Adapter{}, root, c.l.(staleness.Shaper))
			if err != nil {
				t.Fatal(err)
			}
			err = runwire.Kept.SaveHead(root, covermap.Taken{Tree: head, Map: lang.CoverageMap{
				Units: []lang.Unit{
					{Package: "app", Test: "TestApp", Ran: []lang.Block{{File: "app/main.x", From: 1, To: 1}}},
					{Package: "web", Test: "TestRunsApp", Ran: []lang.Block{{File: "app/main.x", From: 1, To: 1}}},
				},
				Packages: map[string]string{"app": "app", "lib": "lib", "web": "web"},
			}, Deps: map[string][]string{"app": {"app", "lib"}, "lib": {"lib"}, "web": {"web"}}})
			if err != nil {
				t.Fatal(err)
			}

			units, _ := unitsAffected(runwire.Kept, git.Adapter{}, c.l, config(), root, shadow)

			got := []string{}
			for _, u := range units {
				got = append(got, u.Package+":"+u.Test)
			}
			if (units == nil) != (c.want == nil) || c.want != nil && !slices.Equal(got, c.want) {
				t.Errorf("got %v (all: %v), want %v (all: %v)", got, units == nil, c.want, c.want == nil)
			}
		})
	}
}
