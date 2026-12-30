# todd – rules for working on this repo

- **Deterministic sources first.** Grep/regex/string matching on tool output is the
  last resort. Use exit codes, structured output fields (JSON events, report
  schemas), error codes, AST and type information. If only message text is
  available, say so, get the maintainer's OK, and record it as debt in
  `docs/decisions.md`.
- **The owning tool answers.** Take a fact from the tool that computes it: the
  parser (go/ast), the type checker, the cover tool's blocks, git's matcher,
  the linker, mutago's report. A hand-written copy of a tool's rules (which
  lines cover counts, how gitignore matches) drifts from the tool unseen:
  StatementLines and #331/#1088 are an example. A copy is the last resort, on
  the same terms as message text above.
- **Docker / docker compose are first class.** Never assume a toolchain on the
  host; todd runs tools through the exec prefix (`TODD_EXEC`).
- **todd guards this repo.** Production code changes need a red test first (see
  CONTRIBUTING.md). The plumbing tests (`plumbing_test.go`) run `todd check`
  in-process (`check.Check`, real tools); only the hook, the CLI and
  `todd result` go through the todd binary (`e2e_test.go`, Q65).
- **Unit tests first, where possible.** Write the red test as a unit test in
  the package of the code it pins, with fakes where needed (e.g. a fake run
  instead of the real runner): it runs fast and keeps the mutants in scope
  few. Outside-in (corpus, plumbing, e2e) is fine for a new path through the
  integration: one wiring test for that path, then its logic as unit tests
  below it. A deterministic gate is to replace this rule later (#608).
- Writing a test: pick its kind from [CONTRIBUTING.md#test-kinds](CONTRIBUTING.md#test-kinds).
- **A new test gets its own fakes.** Don't change a fake or helper that
  passing tests use in the same edit as a new test: the edit then counts as
  changing those tests (Q71, mutants in every package) instead of a pure add
  (Q87, own package only). Give the new test its own small fake (a new type,
  embedding the old one if useful). If a shared fake must change, make that
  its own step.
- **Hit a wall, tidy first.** When a change breaks coupled tests or code, or
  the guard can't take it in one edit (a signature used by two files), stop
  and prefactor: expand–contract. Add the new form beside the old, move the
  callers one step at a time, then delete the old. A step the guard deadlocks
  on goes to rf/gopls, or gets its own ticket.
- **Deterministic refactoring tools first**, even in several steps (e.g. move
  shared test helpers into a package so rf can move the tests); the only
  alternative is guarded edits. Prefer gopls (pinned
  release) for renames, extracts and inlines; rf (`rsc.io/rf`, pinned commit, no
  releases) only for what gopls can't do from the CLI, like moves between
  packages; `gofmt -r` only for a rewrite by pattern that rf can't reach (it has
  no type check: read the dry run first, run `go build ./...` and `go vet ./...`
  after it; Q145). Run them through the refactor image: `todd-refactor gopls …`,
  `todd-refactor rf …` or `todd-refactor gofmt …`
  (the wrapper for `docker compose run --rm refactor …`; no other image has them). Their output
  may land outside the guard; run `go test ./...` once afterwards and name the tool
  and script in the commit. Recipes for moves in several steps, and
  the tools' limits: [docs/agents/refactor-recipes.md](docs/agents/refactor-recipes.md).
- **Git resolves a merge conflict.** Resolve a file that git lists as unmerged
  (`git ls-files --unmerged`) with git, not with a hand edit: the guard can
  deny the hand edit as `amber-passes`. Each git command is allowed for this.
  Run it as one plain command: the hook judges a redirect into a code file. The
  output may land outside the guard, on the same terms as the output of rf and
  gopls: run `go test ./...` once after the rebase or merge ends, and name the
  command in the commit or in the PR. Recipe:
  [docs/agents/refactor-recipes.md](docs/agents/refactor-recipes.md#resolve-a-merge-conflict).
  The change of the guard is #360 (Q160).
- **No suite run of your own before a PR.** For guarded edits, the guard's
  verdicts and CI are the evidence: open the PR without `go test ./...` or
  `make test`. A targeted run to diagnose is fine: one test or one scenario
  (`-run`, `make corpus RUN=…`); say what it showed in your message. A hook
  is to replace this rule (#1512). CI runs the suite anyway, on GitHub-hosted runners (open-source minutes, not the
  guard host), so an early or draft PR is the way to get a full run. A local suite run
  costs time, loads the machine the guard runs on, and blocks guarded edits
  meanwhile. Only output that landed outside the guard (rf/gopls and
  git in a merge conflict, above) gets its one `go test ./...`.
- **No new pass-2 mutants.** Every step, prefactors included, leaves no mutant
  of its new code for pass 2: the allow hint lists the mutants that needed
  pass 2. If one is yours, add a unit test in its own package that kills it in
  pass 1 before the next step.
- **Report old pass-2 mutants.** When the allow hint lists a pass-2 mutant
  outside your new code, search open issues for its id; if none names it,
  file one ticket per package ("pin pass-2 mutants of <pkg>": id, file:line,
  mutator, the check), label ready-for-agent, and go on with your ticket.
  Don't fix it in your ticket.
- Glossary: GLOSSARY.md. Decisions: docs/decisions.md.
- Commits: the human is the sole author. No `Co-Authored-By`, `Claude-Session`
  or "Generated with Claude Code" lines.

## Prose (docs, tickets, commits, PRs, replies)

- Write simple technical English. One idea in each sentence.
- At most one possessive in a sentence. Write "the map from the last green",
  not "the last green's map".
- Never use more than three nouns in a row. Use "of", "for" or "from".
- Give a thing only a verb that it can do. Write "the job uses the same rule as
  the guard", not "the job takes the guard's rule".
- Use full sentences with articles and "that". Clear is better than short.
- Use the terms from GLOSSARY.md. Do not make up new labels.

## Agent skills

### Issue tracker

GitHub Issues on s0enke/todd via `gh` (specs, tickets, sub-issues, blocked-by). See `docs/agents/issue-tracker.md`.

### Triage labels

The five default labels (needs-triage, needs-info, ready-for-agent, ready-for-human, wontfix), plus `false-block`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: glossary in `GLOSSARY.md`, ADRs in `docs/adr/`, decision index in `docs/decisions.md`. See `docs/agents/domain.md`.
