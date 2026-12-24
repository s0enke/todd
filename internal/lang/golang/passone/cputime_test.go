package main

import (
	"os/exec"
	"testing"
	"time"
)

// statCPU is utime + stime + cutime + cstime of a /proc/<pid>/stat line, in
// ticks of 10 ms (#1918). The process name, in brackets, can hold spaces and
// brackets. A line that is cut short or holds no number there is no reading.
func TestStatCPU(t *testing.T) {
	const before = " S 1 7 7 0 -1 4194304 100 200 300 500 " // state to cmajflt
	for _, c := range []struct {
		name, stat string
		want       time.Duration
		ok         bool
	}{
		{"plain", "7 (calc.test)" + before + "1 20 300 4000 20 0 1 0 12345", 43210 * time.Millisecond, true},
		{"a name with spaces and brackets", "7 (a) S (b c) d)" + before + "1 20 300 4000 20 0 1 0 12345", 43210 * time.Millisecond, true},
		{"ends after cstime", "7 (calc.test)" + before + "1 20 300 4000", 43210 * time.Millisecond, true},
		{"ends before cstime", "7 (calc.test)" + before + "1 20 300", 0, false},
		{"no number", "7 (calc.test)" + before + "1 20 x 4000 20 0 1 0 12345", 0, false},
		{"empty", "", 0, false},
	} {
		if got, ok := statCPU(c.stat); got != c.want || ok != c.ok {
			t.Errorf("%s: statCPU = %v, %v; want %v, %v", c.name, got, ok, c.want, c.ok)
		}
	}
}

// cpuTime reads a process's CPU time from the kernel (#1918): that of a spin
// grows, that of a sleep stays near zero, and a process that is gone has no
// reading.
func TestCPUTime(t *testing.T) {
	start := func(name string, args ...string) *exec.Cmd {
		cmd := exec.Command(name, args...)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		return cmd
	}
	end := func(cmd *exec.Cmd) {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
	sleep, spin := start("sleep", "60"), start("sh", "-c", "while :; do :; done")
	defer end(sleep)
	defer end(spin)

	var used time.Duration
	for deadline := time.Now().Add(30 * time.Second); used < 300*time.Millisecond && time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		used, _ = cpuTime(spin.Process.Pid)
	}
	if used < 300*time.Millisecond {
		t.Errorf("a spin used %v, want it to grow past 300ms", used)
	}
	if used, ok := cpuTime(sleep.Process.Pid); !ok || used > 100*time.Millisecond {
		t.Errorf("a sleep: %v, %v; want a reading near zero", used, ok)
	}

	gone := start("true")
	_ = gone.Wait()
	if used, ok := cpuTime(gone.Process.Pid); ok {
		t.Errorf("a process that is gone: %v, want no reading", used)
	}
}
