package runner

import "testing"

// todd reads its exec prefix, metrics file and cache dir from the process
// env (#75, #174): the time settings are cmd/todd's TestLoadConfigReadsTimeSettings.
func TestLoadConfigReadsEnv(t *testing.T) {
	t.Setenv("TODD_EXEC", "docker compose run --rm go")
	t.Setenv("TODD_METRICS", "/tmp/m.jsonl")
	t.Setenv("TODD_CACHE", "/tmp/cache")

	c := LoadConfig()

	if c.ExecPrefix != "docker compose run --rm go" || c.Metrics != "/tmp/m.jsonl" || c.Cache != "/tmp/cache" {
		t.Errorf("got exec %q, metrics %q, cache %q; want the env's", c.ExecPrefix, c.Metrics, c.Cache)
	}
}
