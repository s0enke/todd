package main

// run: run each planned mutant under a pool of workers that take the next
// mutant from a queue (#1076): a switched mutant is one run of the
// schemata test binary with TODD_MUTANT=N; a fallback mutant is today's
// per-mutant overlay build plus a run; a mutant that does not compile
// alone is skipped. Every run stops at the first failing test
// (-test.failfast) and at Q84's limit: 2x the tests' time + 10 s. A run
// that times out is rerun alone once all runs ended; a second timeout
// counts as killed (Q77).
//
// covmap: the per-test coverage map of the package, from a -cover test
// binary: each top-level test alone, with a cover profile and its time.

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type Result struct {
	N        int     `json:"n"`
	ID       string  `json:"id"`
	Status   string  `json:"status"`
	Verdict  string  `json:"verdict"` // killed | survived | skipped | uncovered | timeout
	Exit     int     `json:"exit"`
	RunMs    int64   `json:"run_ms"`
	BuildMs  int64   `json:"build_ms,omitempty"`
	CPUMs    int64   `json:"cpu_ms"`
	Tests    int     `json:"tests,omitempty"` // B: covering tests
	LimitS   float64 `json:"limit_s"`
	Reran    bool    `json:"reran,omitempty"`
	Timeouts int     `json:"timeouts,omitempty"`
}

type CovMap struct {
	Lines map[string][]string `json:"lines"` // "file.go:line" -> tests
	Ms    map[string]int64    `json:"ms"`    // test -> elapsed alone
	Tests []string            `json:"tests"`
}

// runBin runs bin in dir with env and args, killing its process group at
// limit; it returns the exit code (-1: timed out), the wall and CPU time.
func runBin(dir string, env []string, limit time.Duration, bin string, args ...string) (int, time.Duration, time.Duration, string) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var out strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &out
	start := time.Now()
	if err := cmd.Start(); err != nil {
		return 3, 0, 0, err.Error()
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var err error
	timedOut := false
	select {
	case err = <-done:
	case <-ctx.Done():
		timedOut = true
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		err = <-done
	}
	wall := time.Since(start)
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) // leftovers of the group
	var cpu time.Duration
	if ps := cmd.ProcessState; ps != nil {
		if ru, ok := ps.SysUsage().(*syscall.Rusage); ok {
			cpu = time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
		}
	}
	if timedOut {
		return -1, wall, cpu, out.String()
	}
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode(), wall, cpu, out.String()
		}
		return 3, wall, cpu, err.Error()
	}
	return 0, wall, cpu, out.String()
}

func selection(tests []string) string {
	if tests == nil {
		return ""
	}
	return "^(" + strings.Join(tests, "|") + ")$"
}

func cmdRun(planFile, bin, dir, root, pkg, variant, covFile, outFile string, workers int, t0 time.Duration, limitScale float64, wholeIfUncovered bool) error {
	var ms []Mutant
	b, err := os.ReadFile(planFile)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, &ms); err != nil {
		return err
	}
	var cov CovMap
	if variant == "B" {
		b, err := os.ReadFile(covFile)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(b, &cov); err != nil {
			return err
		}
	}
	res := make([]Result, len(ms))
	tests := make([][]string, len(ms))
	limits := make([]time.Duration, len(ms))
	for i, m := range ms {
		res[i] = Result{N: m.N, ID: m.ID, Status: m.Status}
		limits[i] = time.Duration(float64(2*t0+10*time.Second) * limitScale)
		if variant == "B" {
			tests[i] = cov.Lines[fmt.Sprintf("%s:%d", m.File, m.Line)]
			if tests[i] == nil && wholeIfUncovered {
				tests[i] = cov.Tests // no block holds the line (a case or const line): every test
			}
			var sum time.Duration
			for _, t := range tests[i] {
				sum += time.Duration(cov.Ms[t]) * time.Millisecond
			}
			limits[i] = time.Duration(float64(2*sum+10*time.Second) * limitScale)
			res[i].Tests = len(tests[i])
		}
		res[i].LimitS = limits[i].Seconds()
	}
	one := func(i int) {
		m, r := ms[i], &res[i]
		switch {
		case m.Status == "skipped":
			r.Verdict = "skipped"
			return
		case variant == "B" && len(tests[i]) == 0:
			r.Verdict = "uncovered" // no test ran its line: survives without a run
			return
		}
		runBinary, env := bin, []string{"TODD_MUTANT=" + strconv.Itoa(m.N)}
		if m.Status == "fallback" {
			tmp, err := os.MkdirTemp("", "fallback-")
			if err != nil {
				r.Verdict = "error: " + err.Error()
				return
			}
			defer os.RemoveAll(tmp)
			start := time.Now()
			c := exec.Command("go", "test", "-c", "-overlay="+m.Overlay, "-o", filepath.Join(tmp, "b"), "./"+pkg)
			c.Dir, c.Env = root, append(os.Environ(), "GOFLAGS=-trimpath")
			out, err := c.CombinedOutput()
			r.BuildMs = time.Since(start).Milliseconds()
			if ps := c.ProcessState; ps != nil {
				if ru, ok := ps.SysUsage().(*syscall.Rusage); ok {
					r.CPUMs += (ru.Utime.Nano() + ru.Stime.Nano()) / 1e6
				}
			}
			if err != nil {
				r.Verdict, r.Exit = "skipped", 2
				fmt.Fprintf(os.Stderr, "fallback %d does not build: %s\n", m.N, out)
				return
			}
			runBinary, env = filepath.Join(tmp, "b"), nil
		}
		exit, wall, cpu, _ := runBin(dir, env, limits[i], runBinary, "-test.run="+selection(tests[i]), "-test.failfast", "-test.paniconexit0")
		r.Exit, r.RunMs, r.CPUMs = exit, wall.Milliseconds(), r.CPUMs+cpu.Milliseconds()
		switch exit {
		case 0:
			r.Verdict = "survived"
		case -1:
			r.Verdict, r.Timeouts = "timeout", r.Timeouts+1
		default:
			r.Verdict = "killed"
		}
	}
	start := time.Now()
	parallel(len(ms), workers, one)
	pool := time.Since(start)
	// timeouts: rerun alone, a second timeout is a kill (Q77)
	for i := range res {
		if res[i].Verdict != "timeout" {
			continue
		}
		one(i) // keeps the count of timeouts so far
		res[i].Reran = true
		if res[i].Verdict == "timeout" {
			res[i].Verdict = "killed"
		}
	}
	wall := time.Since(start)
	var ru syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_CHILDREN, &ru)
	cpu := time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
	count := map[string]int{}
	var survivors []string
	for _, r := range res {
		count[r.Verdict]++
		if r.Verdict == "survived" || r.Verdict == "uncovered" {
			survivors = append(survivors, r.ID)
		}
	}
	sort.Strings(survivors)
	out, _ := json.MarshalIndent(map[string]any{
		"variant": variant, "workers": workers, "pool_s": pool.Seconds(), "wall_s": wall.Seconds(), "cpu_s": cpu.Seconds(),
		"busy_share": cpu.Seconds() / (wall.Seconds() * float64(workers)), "counts": count, "survivors": survivors, "results": res,
	}, "", " ")
	return os.WriteFile(outFile, out, 0o644)
}

var profLine = regexp.MustCompile(`^(.+):(\d+)\.\d+,(\d+)\.\d+ \d+ (\d+)$`)

func cmdCovmap(bin, dir, outFile string, workers int) error {
	list, err := exec.Command(bin, "-test.list", ".*").Output()
	if err != nil {
		return err
	}
	var tests []string
	for _, t := range strings.Fields(string(list)) {
		if strings.HasPrefix(t, "Test") {
			tests = append(tests, t)
		}
	}
	tmp, err := os.MkdirTemp("", "covmap-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	ms := make([]int64, len(tests))
	parallel(len(tests), workers, func(i int) {
		prof := filepath.Join(tmp, tests[i]+".out")
		exit, wall, _, out := runBin(dir, nil, 5*time.Minute, bin, "-test.run=^"+tests[i]+"$", "-test.coverprofile="+prof, "-test.paniconexit0")
		if exit != 0 {
			fmt.Fprintf(os.Stderr, "%s: exit %d\n%s\n", tests[i], exit, out)
		}
		ms[i] = wall.Milliseconds()
	})
	cov := CovMap{Lines: map[string][]string{}, Ms: map[string]int64{}, Tests: tests}
	for i, t := range tests {
		cov.Ms[t] = ms[i]
		f, err := os.Open(filepath.Join(tmp, t+".out"))
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			m := profLine.FindStringSubmatch(sc.Text())
			if m == nil || m[4] == "0" {
				continue
			}
			from, _ := strconv.Atoi(m[2])
			to, _ := strconv.Atoi(m[3])
			for l := from; l <= to; l++ {
				k := fmt.Sprintf("%s:%d", filepath.Base(m[1]), l)
				if !seen[k] {
					seen[k] = true
					cov.Lines[k] = append(cov.Lines[k], t)
				}
			}
		}
		f.Close()
	}
	out, _ := json.MarshalIndent(cov, "", " ")
	return os.WriteFile(outFile, out, 0o644)
}

// cmdRepeat runs bin n times (workers at once) with env: the switches'
// overhead and the false-kill rate of the unmutated binary.
func cmdRepeat(bin, dir, outFile string, n, workers int, env []string) error {
	type rep struct {
		Exit  int   `json:"exit"`
		WallMs int64 `json:"wall_ms"`
		CPUMs int64 `json:"cpu_ms"`
	}
	reps := make([]rep, n)
	start := time.Now()
	parallel(n, workers, func(i int) {
		exit, wall, cpu, out := runBin(dir, env, 5*time.Minute, bin, "-test.failfast", "-test.paniconexit0")
		if exit != 0 {
			fmt.Fprintf(os.Stderr, "run %d: exit %d\n%s\n", i, exit, tail(out, 2000))
		}
		reps[i] = rep{exit, wall.Milliseconds(), cpu.Milliseconds()}
	})
	out, _ := json.MarshalIndent(map[string]any{"wall_s": time.Since(start).Seconds(), "env": env, "runs": reps}, "", " ")
	return os.WriteFile(outFile, out, 0o644)
}

func tail(s string, n int) string {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}
