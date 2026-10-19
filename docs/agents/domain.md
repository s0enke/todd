# Domain Docs

How the engineering skills should consume this repo's domain documentation when exploring the codebase. Single-context repo.

## Before exploring, read these

- **`CONTEXT.md`** at the repo root: the glossary (this repo's name for `GLOSSARY.md`).
- **`docs/adr/`**: read ADRs that touch the area you're about to work in.
- **`research/00-decisions.md`**: the decision index (Q1, Q2, ...), one row per decision. Rows from Q53 on link their ADR when there is one.

If any of these files don't exist, **proceed silently**. Don't flag their absence; don't suggest creating them upfront. The `/domain-modeling` skill (reached via `/grill-with-docs` and `/improve-codebase-architecture`) creates them lazily when terms or decisions actually get resolved.

## File structure

```
/
├── CONTEXT.md                 ← glossary
├── docs/adr/
│   └── 0001-<slug>.md
├── research/00-decisions.md   ← decision index
└── cmd/, internal/
```

## Recording decisions

- Every decision gets a row in `research/00-decisions.md` (next Q number).
- A decision also gets an ADR in `docs/adr/` only if it is hard to reverse, surprising without context, and the result of a real trade-off. The row then links the ADR.
- Old Q-rows are not migrated to ADRs.

## Use the glossary's vocabulary

When your output names a domain concept (in an issue title, a refactor proposal, a hypothesis, a test name), use the term as defined in `CONTEXT.md`. Don't drift to synonyms the glossary explicitly avoids.

If the concept you need isn't in the glossary yet, that's a signal: either you're inventing language the project doesn't use (reconsider) or there's a real gap (note it for `/domain-modeling`).

## Flag ADR conflicts

If your output contradicts an existing ADR (or a row in `research/00-decisions.md`), surface it explicitly rather than silently overriding:

> _Contradicts ADR-0007 (event-sourced orders), but worth reopening because…_
