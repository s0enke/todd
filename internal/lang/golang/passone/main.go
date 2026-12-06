// Command passone runs a todd pass-one plan (#1090): it builds each listed
// mutant from the overlay todd's core wrote and runs the plan's tests
// against it, writing mutago's report shape so everything downstream of pass
// one reads it unchanged. todd embeds it and runs it in a shadow copy from
// the module root. Stdlib only: it compiles in the user's project.
package main

import (
	"context"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
)

// mutant is one entry of the plan todd wrote: the mutant by its 1-based
// number, the tests to run it against (empty: all), and its limit.
type mutant struct {
	N       int      `json:"n"`
	ID      string   `json:"mutant"`
	Tests   []string `json:"tests"`
	LimitMs int64    `json:"limit_ms"`
}

// entry is the part of mutago's listing, and of the report, todd reads.
type entry struct {
	Mutator struct {
		MutatorName       string
		OriginalFilePath  string
		OriginalStartLine int
	}
	Diff string
	ID   string
}

// report is mutago's report shape; an empty list is left out, as mutago
// leaves it out.
type report struct {
	Killed     []entry `json:"Killed,omitempty"`
	Escaped    []entry `json:"Escaped,omitempty"`
	NotCovered []entry `json:"NotCovered,omitempty"`
	Errored    []entry `json:"Errored,omitempty"`
}

// outcome is a mutant run's result, read from its process state: whether it
// exited on its own and with what code, whether a signal ended it, and
// whether todd's limit timed it out.
type outcome struct {
	exited   bool
	code     int
	signaled bool
	timedOut bool
}

// runner is the two steps run needs, as fields so a test fakes them: a
// baseline run of the unmutated package (a problem if its tests fail), and a
// run of one mutant returning its verdict.
type runner struct {
	baseline func(pkg string) string
	mutant   func(m mutant, e entry, pkg string) string
}

// selection is the -test.run regex for tests, empty for all of them.
func selection(tests []string) string {
	if tests == nil {
		return ""
	}
	return "^(" + strings.Join(tests, "|") + ")$"
}

// verdict is mutago's category for a mutant run's outcome: a signal or
// todd's limit ended it errored (todd reruns it alone), a test binary that
// exited 0 escaped, one that exited non-zero killed.
func verdict(o outcome) string {
	switch {
	case o.timedOut || o.signaled:
		return "errored"
	case o.exited && o.code == 0:
		return "escaped"
	default:
		return "killed"
	}
}

// assemble is mutago's report for plan, each mutant by its verdict, with its
// listing entry; a skipped mutant (one that does not compile) is left out.
func assemble(plan []mutant, byID map[string]entry, verdicts []string) report {
	var r report
	for i, m := range plan {
		e := byID[m.ID]
		switch verdicts[i] {
		case "killed":
			r.Killed = append(r.Killed, e)
		case "escaped":
			r.Escaped = append(r.Escaped, e)
		case "errored":
			r.Errored = append(r.Errored, e)
		}
	}
	return r
}

// run gates on a baseline run of the unmutated package, then runs each mutant
// against its tests and assembles the report.
func run(plan []mutant, listing []entry, pkg string, workers int, rr runner) (report, string) {
	if problem := rr.baseline(pkg); problem != "" {
		return report{}, problem
	}
	byID := map[string]entry{}
	for _, e := range listing {
		byID[e.ID] = e
	}
	verdicts := make([]string, len(plan))
	parallel(len(plan), workers, func(i int) {
		verdicts[i] = rr.mutant(plan[i], byID[plan[i].ID], pkg)
	})
	return assemble(plan, byID, verdicts), ""
}

// runBin runs bin in dir under the limit, killing the whole process group
// if the limit passes, and reads the outcome from the process's final state:
// a binary that never starts is the zero outcome.
func runBin(dir string, limit time.Duration, bin string, args ...string) outcome {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return outcome{}
	}
	done := make(chan error)
	go func() { done <- cmd.Wait() }()
	var timedOut bool
	select {
	case <-done:
	case <-ctx.Done():
		timedOut = true
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-done
	}
	ps := cmd.ProcessState
	ws := ps.Sys().(syscall.WaitStatus)
	return outcome{
		exited:   ps.Exited(),
		code:     ps.ExitCode(),
		signaled: ws.Signaled(),
		timedOut: timedOut,
	}
}

// parallel runs f for each of n items, at most workers at once: a slot in
// the semaphore is a running worker, so the (workers+1)th item waits for one
// to finish.
func parallel(n, workers int, f func(i int)) {
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			f(i)
		}(i)
	}
	wg.Wait()
}

func main() {}
