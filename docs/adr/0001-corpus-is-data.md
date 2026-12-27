# The scenario corpus is data, with no special rule in todd

The corpus (#48) lives under `testdata/corpus` as YAML: the catalogue, one file per scenario (`catalogue/<group>/<name>.yaml`, #1527), and per language the base trees (file contents in YAML), fixtures and opt-outs. A `README.md` beside them describes the fields and the groups of scenarios. The runner is a Go test plus `make corpus`. todd has no rule for the corpus: it guards this repo like any project, and the guard only sees YAML and that README there.

## Considered Options

- **A todd rule that ungates `testdata/`** (#49): rejected, todd should only have rules every project needs, nothing that exists only because of our fixture setup.
- **Base trees as real projects in the repo, written test-first**: rejected. A nested project needs its own `compose.yaml` for the exec prefix (without it Compose runs the outer project, #65), and writing a base tree under todd's guard runs into rules that are not built yet (#44).

## Consequences

Fixture code sits in YAML strings: no gofmt, no IDE support. Fine for trees of a few lines.
