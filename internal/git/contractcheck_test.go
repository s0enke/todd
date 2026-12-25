package git

import (
	"testing"

	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The Git adapter gives each OffHead row real git's answer (#1670).
func TestOffHeadContract(t *testing.T) {
	for _, r := range vcstest.OffHeadRows {
		t.Run(r.Name, func(t *testing.T) {
			if err := r.CheckOffHead(Adapter{}, repoOf(t, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// The Git adapter gives each Ignored row real git's answer (#1670).
func TestIgnoredContract(t *testing.T) {
	for _, r := range vcstest.IgnoredRows {
		t.Run(r.Name, func(t *testing.T) {
			if err := r.CheckIgnored(Adapter{}, repoOf(t, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// The Git adapter gives each Knows row real git's answer (#1670).
func TestKnowsContract(t *testing.T) {
	for _, r := range vcstest.KnowsRows {
		t.Run(r.Name, func(t *testing.T) {
			dir := repoOf(t, r.State)
			if err := r.Check(Adapter{}, dir, revsOf(t, dir, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// The Git adapter gives each Differs row real git's answer (#1670).
func TestDiffersContract(t *testing.T) {
	for _, r := range vcstest.DiffersRows {
		t.Run(r.Name, func(t *testing.T) {
			dir := repoOf(t, r.State)
			if err := r.Check(Adapter{}, dir, revsOf(t, dir, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// The Git adapter gives each Excludes row real git's answer (#1670).
func TestExcludesContract(t *testing.T) {
	for _, r := range vcstest.ExcludesRows {
		t.Run(r.Name, func(t *testing.T) {
			if err := r.Check(Adapter{}); err != nil {
				t.Error(err)
			}
		})
	}
}

// The Git adapter makes each Worktree row's worktree with real git (#1670).
func TestWorktreeContract(t *testing.T) {
	for _, r := range vcstest.WorktreeRows {
		t.Run(r.Name, func(t *testing.T) {
			dir := repoOf(t, r.State)
			if err := r.Check(Adapter{}, dir, revsOf(t, dir, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}

// The Git adapter fills each ReadTree row's worktree with real git (#1670).
func TestReadTreeContract(t *testing.T) {
	for _, r := range vcstest.ReadTreeRows {
		t.Run(r.Name, func(t *testing.T) {
			dir := repoOf(t, r.State)
			if err := r.Check(Adapter{}, dir, revsOf(t, dir, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}
