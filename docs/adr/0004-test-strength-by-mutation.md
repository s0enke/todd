# Test strength is judged by detected mutants, not by counting assertions

A test change that keeps the tests green is allowed only if every mutant detected before is still detected after (Q56, #12). We do not count assertions: a count denies legitimate moves, splits, table-driven rewrites and removals of redundant or can't-fail checks, and it is fooled by swapping a real check for a vacuous one. The mutation compare decided all 12 prior-art cases right in a PoC (Proof of Done, red-green-mode). Its limit: it is only as strong as the mutants the production code yields (a one-mutant `Add` let `!= 5` -> `< 0` through), the same limit as R3.

## Considered Options

- **Assertion count per change, compensated across tests** (Proof of Done POD003): text patterns, a "warn" level for what it cannot tell apart; rejected.
- **Absolute rule "zero survivors after"**: same verdicts on a clean tree, but blocks every test refactor in legacy code with old survivors; kept for production refactors only (#72).
