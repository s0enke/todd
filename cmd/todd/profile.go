package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/pprof"
	"runtime/trace"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// profiled is edit itself, unless TODD_PROFILE names a directory: then each
// check writes a CPU profile of todd's own process and its execution trace,
// which shows the waiting too, to a new directory there (#1463).
func profiled(edit checker) checker {
	dir := os.Getenv("TODD_PROFILE")
	if dir == "" {
		return edit
	}
	return func(vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) (judge.Verdict, []domainevent.Event) {
		defer profile(dir)()
		return edit(vcs, l, c, root, file, content)
	}
}

// profile starts a profile and a trace in a new directory below dir, named
// by the time, and gives their end. Without a directory there is neither:
// a profile never changes a verdict.
func profile(dir string) (stop func()) {
	out, err := os.MkdirTemp(dir, time.Now().Format("20060102T150405-"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "todd writes no profile: "+err.Error())
		return func() {}
	}
	cpu, _ := os.Create(filepath.Join(out, "cpu.pprof")) // the directory is new and todd's
	events, _ := os.Create(filepath.Join(out, "trace.out"))
	_ = pprof.StartCPUProfile(cpu) // fails only beside another one
	_ = trace.Start(events)
	return func() {
		trace.Stop()
		pprof.StopCPUProfile()
	}
}
