package runner

import "testing"

// todd reads its exec prefix and cache dir from the process env (#174): the
// time settings are cmd/todd's TestLoadConfigReadsTimeSettings, and the metrics
// file is its TestLoadConfigWritesEachEventToTheMetricsFile.
func TestLoadConfigReadsEnv(t *testing.T) {
	t.Setenv("TODD_EXEC", "docker compose run --rm go")
	t.Setenv("TODD_CACHE", "/tmp/cache")

	c := LoadConfig()

	if c.ExecPrefix != "docker compose run --rm go" || c.Cache != "/tmp/cache" {
		t.Errorf("got exec %q, cache %q; want the env's", c.ExecPrefix, c.Cache)
	}
}
