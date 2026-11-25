package runner

import (
	"io"
	"os"
	"os/exec"
	"syscall"
	"testing"
)

// The watcher kills only the group its own sh leads (#950): a run that only
// joined another's group, as a mutant without Setpgid does, kills nothing
// of it.
func TestWatcherKillsOnlyItsOwnGroup(t *testing.T) {
	leader := exec.Command("sleep", "60") // a group the test binary is not in
	leader.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := leader.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = leader.Process.Kill(); _ = leader.Wait() })
	held, hold, err := os.Pipe() // fd 3: closing hold fires the watcher
	if err != nil {
		t.Fatal(err)
	}
	end, ended, err := os.Pipe() // fd 4: EOF once the watcher is gone
	if err != nil {
		t.Fatal(err)
	}
	sh := exec.Command("/bin/sh", "-c", groupWatch+"true")
	sh.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pgid: leader.Process.Pid} // joins, leads none
	sh.ExtraFiles = []*os.File{held, ended}
	err = sh.Start()
	_, _ = held.Close(), ended.Close()
	if err != nil {
		t.Fatal(err)
	}
	_ = sh.Wait()

	_ = hold.Close()
	_, _ = io.ReadAll(end)

	if !running(leader.Process.Pid) {
		t.Error("the watcher killed a group its sh only joined")
	}
}
