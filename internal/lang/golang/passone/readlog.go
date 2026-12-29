package main

import (
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// reads are what the runs of a mutant read, relative to the module root,
// sorted, each once (#2068), in the form of the units helper's answer.
type reads struct {
	Files    []string `json:",omitempty"` // opened, there or not
	Dirs     []string `json:",omitempty"` // listed
	Stats    []string `json:",omitempty"` // asked for by stat
	Programs []string `json:",omitempty"` // opened or started, outside the module, by path
}

// joined is what a and b read together; nil if one of them is no record.
func joined(a, b *reads) *reads {
	if a == nil || b == nil {
		return nil
	}
	both := func(a, b []string) []string {
		return slices.Compact(slices.Sorted(slices.Values(slices.Concat(a, b))))
	}
	return &reads{Files: both(a.Files, b.Files), Dirs: both(a.Dirs, b.Dirs), Stats: both(a.Stats, b.Stats), Programs: both(a.Programs, b.Programs)}
}

// readLog is how the test binaries build so that they log what they read, as
// the units helper says (#2068): that program alone knows the swap of Go's
// log and the rules for its lines. The zero readLog builds as go does, and its
// binaries log nothing.
type readLog struct {
	dir      string                              // the folder for the logs
	ask      func(logs, dir, root string) *reads // the units helper on the logs of a run; nil: it can't tell
	Command  string
	Env      []string          // on top of the helper's
	Overlay  map[string]string // the swap
	LostExit string            // the exit code of a process that lost a line
}

// readLogOf builds the units helper that todd shipped under root and asks it
// for the swap. The zero readLog if a step fails: the mutants then have no
// record.
func readLogOf(root string) readLog {
	at := filepath.Join(root, ".todd-passone")
	helper, l := filepath.Join(at, "bin", "units"), readLog{dir: filepath.Join(at, "log")}
	compile := exec.Command("go", "build", "-o", helper, "./.todd-passone/units/main.go")
	compile.Dir = root
	compile.Env = append(os.Environ(), "GOFLAGS="+uncovered(os.Getenv("GOFLAGS")))
	if compile.Run() != nil || os.MkdirAll(l.dir, os.ModePerm) != nil {
		return readLog{}
	}
	swap := exec.Command(helper, "log", l.dir)
	swap.Dir = root
	out, _ := swap.Output() // no output: no JSON
	if json.Unmarshal(out, &l) != nil || l.Overlay == nil {
		return readLog{}
	}
	l.ask = asking(helper)
	return l
}

// asking starts the units helper once and asks it about one run after the
// other: a package can have more than a thousand, and a start for each costs
// milliseconds. The helper ends when this process does, which closes its
// input. One that fails gives no answer from then on.
func asking(helper string) func(logs, dir, root string) *reads {
	cmd := exec.Command(helper, "reads")
	in, _ := cmd.StdinPipe()
	out, _ := cmd.StdoutPipe()
	_ = cmd.Start() // an error closes both pipes: no answer
	questions, answers := json.NewEncoder(in), json.NewDecoder(out)
	var mu sync.Mutex // the runs are parallel
	return func(logs, dir, root string) *reads {
		mu.Lock()
		defer mu.Unlock()
		_ = questions.Encode(map[string]string{"Logs": logs, "Dir": dir, "Root": root}) // an error: no answer either
		var r *struct {
			All bool // the log can't tell: it may have read every file
			reads
		}
		if answers.Decode(&r) != nil || r == nil || r.All {
			return nil
		}
		return &reads{Files: project(r.Files), Dirs: project(r.Dirs), Stats: project(r.Stats), Programs: r.Programs}
	}
}

// build compiles pkg's test binary with the mutant's overlay into out, in dir,
// a copy of the tree (#1740); empty: here. A non-empty problem says why there
// is no binary: it is the build's output, so the mutant does not compile, or,
// with own, a failure of todd's own, which tells nothing of the mutant.
func (l readLog) build(dir, pkg, overlay, out string) (problem string, own bool) {
	command := "go"
	if l.Overlay != nil {
		var with struct{ Replace map[string]string }
		if overlay != "" {
			if err := load(overlay, &with); err != nil {
				return "todd: " + overlay + ": " + err.Error(), true // a build without the mutant would tell nothing of it
			}
		}
		if with.Replace == nil {
			with.Replace = map[string]string{}
		}
		maps.Copy(with.Replace, l.Overlay)
		b, _ := json.Marshal(with) // strings only: cannot fail
		command, overlay = l.Command, filepath.Join(l.dir, filepath.Base(out)+".json")
		if err := written(overlay, b); err != nil {
			return "todd: " + err.Error(), true
		}
	}
	cmd := exec.Command(command, "test", "-c", "-overlay="+overlay, "-o", out, "./"+pkg)
	cmd.Dir = dir
	cmd.Env = slices.Concat(os.Environ(), l.Env, []string{"GOFLAGS=" + uncovered(os.Getenv("GOFLAGS"))})
	b, err := cmd.CombinedOutput()
	if err == nil {
		return "", false
	}
	if len(b) == 0 || !cmd.ProcessState.Exited() { // it did not start (which has no output), or was cut off
		return "todd: " + command + ": " + err.Error() + "\n" + string(b), true
	}
	return string(b), false
}

// taken is what the logs of a run in dir say that it read of the project at
// root; nil if they can't tell. The run ended as o says, and failed is the test
// that failed last in it: a run that its tests did not end left a cut log. A
// run in the copy of the tree reads files by their names there, and can read
// the shadow too, so the helper answers for both. What lies in todd's own
// folder is no file of the project.
func (l readLog) taken(o outcome, failed, logs, dir, root string) *reads {
	if l.ask == nil || verdict(o) != "escaped" && failed == "" {
		return nil
	}
	r := l.ask(logs, dir, root)
	if tree := treeOf(root); within(tree, dir) {
		inTree := l.ask(logs, dir, tree)
		if inTree != nil {
			inTree.Programs = nil // the project's own are outside the copy
		}
		r = joined(r, inTree)
	}
	return r
}

// project is names without those in todd's own folder; nil if none is left.
func project(names []string) (left []string) {
	for _, name := range names {
		if name != ".todd-passone" && !strings.HasPrefix(name, ".todd-passone/") {
			left = append(left, name)
		}
	}
	return left
}

// within: dir is base or below it.
func within(base, dir string) bool {
	rel, err := filepath.Rel(base, dir)
	return err == nil && filepath.IsLocal(rel)
}
