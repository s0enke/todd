package todd_test

import (
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

// Every run in the php service builds its image first (#895): the guard,
// make and CI then test the toolchain compose.yaml describes, not the
// image a host built once. Unchanged, the build is a cache hit.
func TestPHPServiceBuildsBeforeEachRun(t *testing.T) {
	b, err := os.ReadFile("compose.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var compose struct {
		Services map[string]struct {
			PullPolicy string `yaml:"pull_policy"`
		}
	}
	if err := yaml.Unmarshal(b, &compose); err != nil {
		t.Fatal(err)
	}

	if got := compose.Services["php"].PullPolicy; got != "build" {
		t.Errorf("php service's pull_policy %q, want build", got)
	}
}
