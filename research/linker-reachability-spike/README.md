# Linker reachability spike: code

The write-up is [../linker-reachability-spike.md](../linker-reachability-spike.md). This dir holds what produced it.

- `spike.sh`: the driver (`setup`, `todd`, `demo`, `q90`, `table`). It writes only under `$WORK`.
- `harness/`: a test in todd's `internal/covcache`. It asks todd's own rule code about one edit, without running a test:
  - the edit gate, as `check.checkEdit` calls it: `cycle.CodeUnchangedBy` (Q85), `testedit.UnusedAddition` (Q112), and `testedit.FlipUnused` with the shipped flip analyzer (Q113);
  - covcache's `changes` and `Fallback` (Q90, Q95, #764, by_dir, by_func, by_test, whole);
  - `testedit.Reached` without a coverage map, which is its naming half.

  The files carry `//go:build linkerspike` and compile only when copied into `internal/covcache`.
- `linkcheck/`: stdlib only. It builds every package's test binary with `-trimpath -gcflags=all=-l`, reads the content ID from the `.note.go.buildid` section and the symbol names with `debug/elf`, and compares two trees.
- `edits.py`, `edits_demo.py`, `edits_q90.py`: the edit catalogues. `edits_q90.py` runs on the tree with `t-method-old` applied.
- `demo/`: a small module with a testify suite, an assertion-only interface and a `NumMethod` read. Its tests are the ground truth for the reflection rows.
- `results.txt`: one row per edit, as `spike.sh table` prints it. The `p-embed` row's `whole=internal/lang/php` is a harness artifact: the harness passes an empty `Map.Unseen`. todd's edit gate allows that edit as `other`.

Run it (Go and python3 on PATH; the module proxy is needed once, for testify):

```sh
WORK=/tmp/linkspike TODD=/path/to/todd/checkout ./spike.sh setup
WORK=/tmp/linkspike ./spike.sh todd    # all todd edits
WORK=/tmp/linkspike ./spike.sh demo    # demo edits plus go test
WORK=/tmp/linkspike ./spike.sh q90
WORK=/tmp/linkspike ./spike.sh table
```

The final script was rerun in the reused `WORK` of an earlier check: `setup` recreated the base trees, harness and binaries, then `todd t-method-old`, `q90`, `demo` and `table` ran, with go1.27.3 at todd `93f62ee`. The two todd rows matched `results.txt`. The demo rows kept their verdicts and gained the `Reached` column; `results.txt` holds the rerun. The other todd rows come from the full runs, with the same edits and an earlier harness that lacked `Reached` only where the row shows none.

This dir has its own `go.mod`, so todd's `go test ./...` and `go vet ./...` never see it. `research/` is also in `.toddignore`.
