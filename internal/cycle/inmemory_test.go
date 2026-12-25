package cycle

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// inMemory is a dir with files on disk and the port that answers for it
// from memory, so no test starts git (#1669): head are the files of HEAD
// (the port's HeadID), disk the content of those that differ on disk or are
// new, and gone those deleted on disk.
func inMemory(t *testing.T, head, disk map[string]string, gone ...string) (string, vcstest.Memory) {
	t.Helper()
	s := vcstest.State{Tracked: slices.Sorted(maps.Keys(head)), Content: head, Disk: disk, Gone: gone}
	for _, f := range slices.Sorted(maps.Keys(disk)) {
		if _, ok := head[f]; !ok {
			s.Untracked = append(s.Untracked, f)
		}
	}
	dir := t.TempDir()
	m, _ := s.Memory(t, dir)
	fixture.WriteFiles(t, dir, m.OnDisk)
	return dir, m
}
