# todd – rules for working on this repo

- **Deterministic sources first.** Grep/regex/string matching on tool output is the
  last resort. Use exit codes, structured output fields (JSON events, report
  schemas), error codes, AST and type information. If only message text is
  available, say so, get the maintainer's OK, and record it as debt in
  `research/00-decisions.md`.
- **Docker / docker compose are first class.** Never assume a toolchain on the
  host; todd runs tools through the exec prefix (`TODD_EXEC`).
- **todd guards this repo.** Production code changes need a red test first (see
  CONTRIBUTING.md). Work test-first through the scenario tests (the todd binary
  is the seam).
- Glossary: CONTEXT.md. Decisions: research/00-decisions.md.
- Commits: the human is the sole author. No `Co-Authored-By`, `Claude-Session`
  or "Generated with Claude Code" lines.

## Agent skills

### Issue tracker

GitHub Issues on s0enke/todd via `gh` (specs, tickets, sub-issues, blocked-by). See `docs/agents/issue-tracker.md`.

### Triage labels

The five default labels (needs-triage, needs-info, ready-for-agent, ready-for-human, wontfix), plus `false-block`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: glossary in `CONTEXT.md`, ADRs in `docs/adr/`, decision index in `research/00-decisions.md`. See `docs/agents/domain.md`.
