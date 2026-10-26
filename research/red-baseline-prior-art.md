# Red baseline: how guards and CI treat tests that already fail (#68)

Question: when HEAD already has failing tests (committed WIP, broken CI, flaky),
how do TDD guards and test-selection systems tell "this edit broke it" from
"it was already broken"? Deep-research run 2026-10-25 (claims verified 3 votes
each; vote in brackets).

## Findings

- **TDD Guard (nizos/tdd-guard)** has no red-baseline handling. An LLM judge
  in PreToolUse sees only the last stored test output from before the edit,
  and nothing runs after it, so there is no before/after comparison. No green
  start, no known-failing list. The prompt itself says the output "may be
  stale or from unrelated features" (3-0).
  [test-output.ts](https://raw.githubusercontent.com/nizos/tdd-guard/main/src/validation/prompts/tools/test-output.ts),
  [rules.ts](https://raw.githubusercontent.com/nizos/tdd-guard/main/src/validation/prompts/rules.ts)
- **Zorro / Besouro** end episodes only at an all-green run, so green is the
  implicit baseline and a red start has no rule. Besouro misread a single
  passing test as green while other tests were still broken (2 episodes
  invalidated, Pedroso 2011 §5.2.4) (3-0).
  [Fucci et al.](https://arxiv.org/pdf/1611.05994),
  [Pedroso 2011](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- **Google TAP** carries results forward: "a test is considered passing at a
  version b iff it has a passing result at the most recent preceding affecting
  version". Postsubmit looks for *newly broken* tests (pass -> fail) and
  culprit finders attribute each one to a commit (3-0).
  [ICST 2023](https://hackthology.com/pdfs/icst-2023.pdf),
  [What breaks Google](https://research.google/pubs/what-breaks-google/)
- Google's culprit finding trusts passes ("100% reliable"), and only a fail
  can be wrong (flake). Sample checks rerun the last pass, the culprit and the
  version before it. If the test never passes at the last-pass version, the
  failure is treated as time- or environment-dependent (3-0 / 2-1, single source).
- **Chromium CQ** classifies each failing test variant against tip-of-tree
  snapshots: *new*, *pre-existing (different reason)*, *pre-existing (same
  reason)*, *unclassified*. Build failures are not covered yet (3-0).
  [cq_fault_attribution.md](https://chromium.googlesource.com/chromium/src.git/+/lkgr/docs/cq_fault_attribution.md)
- **GitLab** quarantines broken or flaky tests for a limited time (fast: at
  most 3 days; long: at most 3 months, then an automatic deletion MR) so
  engineers aren't blocked by unrelated failures (3-0).
  [quarantine process](https://handbook.gitlab.com/handbook/engineering/testing/quarantine-process)
- **Gradle test-retry** detects flakiness inside one run (`failOnPassedAfterRetry`),
  with no baseline comparison (3-0, 2020 blog post).
- **Launchable** ranks by predicted failure. Its docs don't say how it treats
  tests that already fail (low confidence).

## For todd

- The per-test pass -> fail comparison against a trusted earlier state is what
  large CI systems do (TAP, Chromium). None of the TDD guards we looked at does it.
- A pass is trusted and a fail may be a flake. That matches #68's choice
  (flakes are an accepted gap, `false-block`).
- Chromium splits pre-existing failures by reason. todd would need structured
  failure fields to do that (no message matching, CLAUDE.md), and #68 does not need it.

## Gaps

No confirmed claims for tdd-enforcer, TDD-Guide, Ekstazi, STARTS, Bazel's test
cache or Meta's predictive selection. No source gives a list of start states;
that list (green, committed red, red in CI, CI-only flaky, legacy broken, build
broken) is our own.
