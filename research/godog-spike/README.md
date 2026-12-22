# godog spike: code

The write-up is [../godog-scenario-tests.md](../godog-scenario-tests.md). This dir holds what produced it.

- `godog-spike.patch`: the whole spike as one patch against todd at `c64fb511` (31 files, `diff -ruN`). It adds:
  - `features/`: the catalogue as 8 generated feature files, the plumbing/e2e tests as 6 written by hand, and one that fails on purpose;
  - `godog_*_test.go`: the step definitions, behind the build tag `godogspike`, so the original tests run without godog in the binary;
  - `run-spike.sh`: the driver (stages 0 to 5, P for PHP, R for rf and gopls);
  - `spike/gen_features.py` (catalogue YAML to features), `spike/summarize.py` (results to `summary.md`), `spike/tb-helpers.sh` (root test helpers take `testing.TB`);
  - godog v0.16.0 in `go.mod` and `go.sum`, and the `testing.TB` change in the original root tests.
- `summary.md`: the measured results, as `spike/summarize.py` wrote them after the full run (go1.26.10, 4 cores). The raw files it names (`go test -json` events, cover profiles, the tools' diffs) are not kept here; a run writes them to `spike/results/`.

Run it (Docker, and python3 with PyYAML on the host), in a scratch copy, never in a checkout the guard watches:

```sh
TODD=/path/to/todd/checkout
mkdir /tmp/godog-spike && cd /tmp/godog-spike
git -C "$TODD" archive c64fb511 | tar -x
patch -p1 < "$TODD/research/godog-spike/godog-spike.patch"
git -C "$TODD" archive -o "$PWD/spike/pristine.tar" c64fb511   # stage R starts each case from it
sh run-spike.sh                    # stages 0 1 2 3 4 5 R
SPIKE_STAGES="P" sh run-spike.sh   # the PHP entry-point test, service php
docker compose -p todd-godog-spike down
```

Every container runs through the copy's `compose.yaml` under the project name `todd-godog-spike`, not the guard's `todd-shadow`. Stage 0 downloads godog's modules into the shared `todd-go` volume. Stages 1 and 2 are two runs of the root package's tests: they load the host as `make test` does.
