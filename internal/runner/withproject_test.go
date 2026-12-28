package runner

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// asked counts the Project questions that the repo answers.
type asked struct {
	vcs.VCS
	n int
}

func (a *asked) Project(root string) string {
	a.n++
	return a.VCS.Project(root)
}

// WithProject gives the exec prefix the root's real path as TODD_ROOT and
// names the root's project (#2079). A config that has a TODD_ROOT keeps it
// and its project, and asks nothing: a tree's dir is judged as its project.
func TestWithProject(t *testing.T) {
	abs, _ := filepath.Abs("proj")
	repo := vcstest.Memory{T: t, Top: "proj", RootIDs: []string{"one"}}
	for _, tc := range []struct {
		name        string
		env         []string
		project     string
		vcs         vcs.VCS
		wantEnv     []string
		wantProject string
		wantAsked   int
	}{
		{"no root yet", []string{"A=1"}, "", repo, []string{"A=1", "TODD_ROOT=" + abs}, "one:", 1},
		{"a root there", []string{"TODD_ROOT=/elsewhere"}, "two:", repo, []string{"TODD_ROOT=/elsewhere"}, "two:", 0},
		{"no repo", nil, "", vcstest.Memory{T: t, NoRepo: true}, []string{"TODD_ROOT=" + abs}, "", 1},
	} {
		var c Config
		c.Env, c.Project = tc.env, tc.project
		v := &asked{VCS: tc.vcs}

		got := WithProject(v, c, "proj")

		if !slices.Equal(got.Env, tc.wantEnv) || got.Project != tc.wantProject || v.n != tc.wantAsked {
			t.Errorf("%s: env %q, project %q, asked %d times; want %q, %q, %d", tc.name, got.Env, got.Project, v.n, tc.wantEnv, tc.wantProject, tc.wantAsked)
		}
	}
}

// A check of an edit names the project of its root (#2079).
func TestForEditNamesTheProject(t *testing.T) {
	repo := vcstest.Memory{T: t, Top: "proj", RootIDs: []string{"one"}}
	if got := ForEditOf(repo, Config{}, toy.Toy{}, "proj"); got.Project != "one:" || got.Outcomes == nil {
		t.Errorf("project %q, outcomes %v; want one: and a store", got.Project, got.Outcomes)
	}
}
