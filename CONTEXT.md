# todd

todd enforces strict TDD deterministically: every verdict follows from the project's files and test results, never from an LLM judge. First harness: AI coding agents (Claude Code); IDEs, git hooks and CI later.

## Test results

**Red**:
At least one test ran and failed on an assertion. The only result that unlocks production edits. A test that expects an error, exception or panic and does not get it fails on its own check: red. An error or panic the test did not expect is amber.
_Avoid_: failing (too broad)

**Amber**:
Tests broke without an assertion failure: compile error, panic, timeout, or zero tests ran. The "unreal red".
_Avoid_: red, error

**Unscaffolded**:
Amber only because the production code does not fit the test yet (a declaration the test uses is missing or has another signature). The only amber that allows production edits: scaffolding, until the tests are red.
_Avoid_: missing symbol (that is one way a compiler shows it), compile red

**Scaffold**:
A production edit made while unscaffolded that only makes the test fit (declarations, trivial bodies such as a literal return). Must end red or still unscaffolded, never green.

**Green**:
Tests ran and all passed.
_Avoid_: pass (in prose)

## Code

**Production code**:
A code file under a project root that is not a test file (Go: `*.go` not ending in `_test.go`). Only edits to production code need red.
_Avoid_: source, impl, prod files (in prose)

**Test file**:
A code file holding tests (Go: `*_test.go`).

Files that are neither (docs, config) are not gated.

## Project

**Project root**:
The nearest folder above an edited file that holds a language manifest (`go.mod`; later `todd.yaml` first). todd's verdicts are always about one project root.
_Avoid_: repo, workspace, cwd

**Language adapter**:
Everything todd knows about one language: test vs production files, project manifest, test command, result parsing (later mutation, coverage, linter). Built into todd.
_Avoid_: plugin, driver, runner

**Exec prefix**:
The command todd puts in front of every tool it runs (tests, mutation, coverage, linters), e.g. `docker compose run --rm -T app`. Empty means the host.
_Avoid_: runner, wrapper, container command
