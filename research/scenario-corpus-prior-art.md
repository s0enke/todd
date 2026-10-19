# Prior art: one scenario corpus, many language adapters

Question: how do other projects keep one language-neutral set of cases that
several implementations must pass? Input for todd's scenario corpus
(catalogue + per-language fixtures, verdicts only in the catalogue, YAML,
pending = expected to fail; decided 2026-10-19).

## Exercism problem-specifications (closest match)

- Each exercise has one `canonical-data.json`: cases with `uuid`, `description`,
  `property`, `input`, `expected`; optional `scenarios` tags (e.g. `big-integers`)
  for selective inclusion.
- Every case is optional for a track. Tracks that generate tests must keep an
  explicit include/exclude list keyed by UUID (`tests.toml` per exercise).
- Cases are never edited in place: a changed case gets a new UUID and
  `reimplements: <old uuid>`, so tracks see which cases changed.
- Source: https://github.com/exercism/problem-specifications (README)

Take for todd: stable IDs that never change meaning; changes = new ID with
`reimplements`; per-language opt-out file with a reason, keyed by ID; tags to
group cases (family, rule, ticket).

## JSON-Schema-Test-Suite

- Plain JSON cases (`description`, `schema`, `tests[] {description, data, valid}`),
  one folder per spec version, `optional/` and `proposals/` folders.
- Implementations write their own runner; consumed as git submodule/subtree.
- No per-test "unsupported" flag; optional behaviour is a folder.
- Source: https://github.com/json-schema-org/JSON-Schema-Test-Suite

Take for todd: verdict as one boolean-like field (`allow`/`deny`) per step;
version the corpus with todd's rule set, not per language.

## toml-test

- `valid/` and `invalid/` trees; the implementation under test is a
  process with a stdin/stdout contract (exit code + tagged JSON).
- Implementations skip what they don't support with `-skip` globs.
- Source: https://github.com/toml-lang/toml-test

Take for todd: the seam is the todd process (hook JSON in, decision out),
same as today; one invalid fault per case (one cheat per scenario).

## Cucumber Compatibility Kit

- Per area: one feature file + one expected NDJSON message stream.
  Each implementation brings its own step definitions, runs the features,
  compares its messages to the reference.
- Source: https://www.npmjs.org/package/@cucumber/compatibility-kit

Take for todd: same split as our catalogue (neutral steps + verdicts) and
per-language fixtures (the code that makes a step concrete).

## tdd-guard (nizos/tdd-guard)

- `test/integration/validator.scenarios.test.ts` loops over languages
  (`test/utils/factories/scenarios/languages/{python,typescript}.ts`); each
  language module supplies the same named snippets (`singleTestComplete`,
  `implementationModifications`, ...), the shared test asserts `violation`.
- Single-step cases only (old content, new content, test result), judged by an
  LLM; no step sequences, no stable IDs, no opt-out list.
- Source: https://github.com/nizos/tdd-guard (test/ tree)

Take for todd: confirms the shape (shared verdicts, per-language snippets);
todd adds multi-step sequences and a deterministic verdict.

## Already in todd's research

- `research/06-datasets.md`: sources for corpus content (Exercism MIT tracks,
  red-green-mode cheat catalog, Proof of Done fixtures, Gilded Rose/Tennis for
  characterisation + refactor, SWE-bench triples).
- Spec testing decisions: kata sequences, cheat scenarios, PoC cases.

## Gaps

- No prior art found for multi-step TDD process cases shared across languages;
  todd's step sequences with pending verdicts look new.
- Not checked: test262 (JS) and CommonMark spec tests (similar ideas:
  metadata front matter per case, spec-embedded examples).
