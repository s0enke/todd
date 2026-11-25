package todd_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	committed "github.com/s0enke/todd/internal/fixture"
)

// A check whose hook client goes away stops within seconds, and so do the
// tool runs it started (#934). The client runs the hook as Claude Code
// does, `sh -c "todd hook pre || exit 2"` in a group of its own, and every
// tool run hangs. The docs don't say how a timed-out hook is cancelled,
// so each way a client can go away is a row; each also closes the pipes.
func TestHookGoneStopsTheCheck(t *testing.T) {
	for _, row := range []struct {
		name  string
		leave func(sh, todd int)
	}{
		{"todd gets SIGTERM", func(_, todd int) { _ = syscall.Kill(todd, syscall.SIGTERM) }},
		{"the sh is killed", func(sh, _ int) { _ = syscall.Kill(sh, syscall.SIGKILL) }},
		{"the client's group is killed", func(sh, _ int) { _ = syscall.Kill(-sh, syscall.SIGKILL) }},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			c := startGoneClient(t)

			row.leave(c.sh, c.todd)
			_ = c.stdout.Close()

			var left []int
			for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
				if left = livePids(append(readPids(t, c.tools), c.todd)); len(left) == 0 {
					return
				}
			}
			t.Errorf("alive 5 s after the client went away: %v (todd %d, tool runs %v)", left, c.todd, readPids(t, c.tools))
		})
	}
}

// goneClient is a hook client of a toy project whose tool runs hang: sh
// and todd are their pids, tools the file each tool run notes its pid in.
type goneClient struct {
	sh, todd int
	tools    string
	stdout   *os.File
}

// startGoneClient starts the hook on an Edit of a committed toy project
// and returns once todd's first tool run hangs. Cleanup kills what is left.
func startGoneClient(t *testing.T) goneClient {
	t.Helper()
	dir := committed.Committed(t, map[string]string{
		"toy.mod":       "",
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	tmp := t.TempDir()
	tools, toddPid, slow := filepath.Join(tmp, "tools"), filepath.Join(tmp, "todd"), filepath.Join(tmp, "slow.sh")
	if err := os.WriteFile(slow, []byte("echo $$ >> '"+tools+"'\nexec sleep 60\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(map[string]any{
		"session_id": "s", "cwd": dir, "hook_event_name": "PreToolUse", "tool_name": "Edit",
		"tool_input": map[string]any{"file_path": filepath.Join(dir, "calc.toy"), "old_string": "$1 + $2", "new_string": "$1 - $2"},
	})
	// The inner sh notes its pid and becomes todd, so the outer sh stays
	// todd's parent, as in the hook's command.
	cmd := exec.Command("sh", "-c", `sh -c 'echo $$ > "$1"; exec "$2" hook pre' sh '`+toddPid+`' '`+toddBin+`' || exit 2`)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "TODD_EXEC=sh "+slow, "XDG_CACHE_HOME="+filepath.Join(tmp, "cache"), "TODD_METRICS=", "GOFLAGS=")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Stdin = strings.NewReader(string(payload))
	stdout, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdout = w
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	waited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(waited) }()
	c := goneClient{sh: cmd.Process.Pid, tools: tools, stdout: stdout}
	t.Cleanup(func() {
		for _, pid := range append(readPids(t, tools), c.todd) {
			if pid > 0 {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
		_ = syscall.Kill(-c.sh, syscall.SIGKILL)
		<-waited
		_ = stdout.Close()
	})
	for end := time.Now().Add(60 * time.Second); len(readPids(t, tools)) == 0; time.Sleep(100 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("no tool run started within 60 s")
		}
	}
	if pids := readPids(t, toddPid); len(pids) == 1 {
		c.todd = pids[0]
	} else {
		t.Fatalf("todd's pid: %v", pids)
	}
	return c
}

// readPids are the pids in file, one per line; none if it isn't there.
func readPids(t *testing.T, file string) []int {
	t.Helper()
	b, _ := os.ReadFile(file) // not there yet: no pid
	var pids []int
	for _, f := range strings.Fields(string(b)) {
		pid, err := strconv.Atoi(f)
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		pids = append(pids, pid)
	}
	return pids
}

// livePids are those of pids still running. A zombie is gone: in a
// container nothing may reap an orphan.
func livePids(pids []int) []int {
	var live []int
	for _, pid := range pids {
		if syscall.Kill(pid, 0) != nil {
			continue
		}
		if b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat"); err == nil {
			if _, state, _ := strings.Cut(string(b), ") "); strings.HasPrefix(state, "Z") {
				continue
			}
		}
		live = append(live, pid)
	}
	return live
}
