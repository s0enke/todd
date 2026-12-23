package todd_test

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
)

// The container the suite runs in has a limit on its process ids (#1853): a
// leak then ends its own run, and other containers still start. The kernel
// answers "max" for no limit.
func TestContainerLimitsItsProcessIDs(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("/sys/fs/cgroup/pids.max")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("no cgroup v2 limit to read: not in a container")
	}
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(b)) == "max" {
		t.Error("the container's process ids have no limit (pids_limit in compose.yaml)")
	}
}
