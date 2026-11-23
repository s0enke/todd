package todd_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// The guard builds its image once, at make install, through its own exec
// prefix: a build before every run cost ~600 ms per tool run even on a
// cache hit (#668), and compose run alone never rebuilds an image it has
// (#895). So the guard's run takes no --build, and make install's plan
// builds the run's service with the words before docker compose in front,
// none or remote.sh's.
func TestGuardBuildsAtInstall(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(".claude/settings.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Env struct {
			Exec string `json:"TODD_EXEC"`
		}
	}
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	argv := strings.Fields(v.Env.Exec)
	run := slices.Index(argv, "run")
	if run < 0 {
		t.Fatalf("TODD_EXEC %q: no compose run", v.Env.Exec)
	}
	if slices.Contains(argv[run+1:], "--build") {
		t.Errorf("TODD_EXEC %q: want no --build on its run", v.Env.Exec)
	}
	service := argv[len(argv)-1]
	for _, prefix := range []string{"", "/x/remote.sh h "} {
		cmd := exec.Command("make", "-n", "install")
		cmd.Env = append(os.Environ(), "TODD_EXEC="+prefix+v.Env.Exec)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("make -n install: %v", err)
		}
		if want := prefix + "docker compose build --quiet " + service; !slices.Contains(strings.Split(string(out), "\n"), want) {
			t.Errorf("make -n install with TODD_EXEC %q: no line %q in\n%s", prefix+v.Env.Exec, want, out)
		}
	}
}
