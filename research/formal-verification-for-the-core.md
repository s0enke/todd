# Formal verification for todd's core: delta to the 2026-12-16 report

The main report is [reports/Formal verification for todd.md](../reports/Formal%20verification%20for%20todd.md) (PR #1393). A second deep-research run on 2026-12-23 asked the same question for the core and the rules. It confirmed the earlier ranking and added little. This note holds only what is new, and what came of it.

The findings are research: they were read, not run against todd. The spikes that followed are on the tickets below.

## Same conclusion

- Lightweight methods fit; deductive proofs of the Go code do not.
- A from-scratch oracle tested differentially is the technique with the best record (Cedar: 4 bugs by proof, 21 by random testing, of which 10 against the model). [arxiv.org/abs/2407.01688](https://arxiv.org/abs/2407.01688)

## What the second run adds

- **Decision-table checks, numbers.** SCR consistency checks on the already reviewed A-7 requirements found 17 missing cases in 36 condition tables and 57 cases of nondeterminism in 3 mode transition tables, in minutes. At Rockwell-Collins a third of 28 errors surfaced from writing the spec alone. Cost in one case: about 2 person-weeks for a 250-variable spec. One self-reported slide deck by the tool's authors, 1998–2003. [Heitmeyer, SAFECOMP 2003](https://groups.inf.ed.ac.uk/safecomp/Download/safecomp2003/SAFECOMP2003_Heitmeyer.PDF)
- **Limit of table checks for todd.** The rules are ordered by precedence, so an overlap is no error; the check needed is a rule that can never fire. Conditions over several facts or stored state do not fit a plain table. This spoke for the earlier report's rank 4 (enumerate `judge.Transition`'s scalar inputs) over an SMT encoding; the spike then decided against it for now (below).
- **Spec linked to code.** etcd-io/raft, a Go library, validates traces its code logs behind a build tag against one TLA+ spec: a few minutes per 3,000 events. [github.com/etcd-io/raft/tree/main/tla](https://github.com/etcd-io/raft/tree/main/tla). Quint names model-based testing and trace validation as the two practical links and says neither is a proof. Quint Connect (December 2025) is Rust only; Go has `itf-go` v0.0.1 (2023) and new community ports. [quint.sh/docs/model-based-testing](https://quint.sh/docs/model-based-testing)
- **Alloy 6** has mutable state and temporal logic, bounded by default (10 steps). [alloytools.org/alloy6.html](https://alloytools.org/alloy6.html)
- **Goose** moved into mit-pdos/perennial; the standalone repo was archived in April 2026. Gobra still calls itself a prototype.
- **rapid** is at v1.3.0, no dependencies outside the standard library. Q129 (PR #1418, closed since) decided against it: hand-rolled seeds, no new dependency.

No claim survived verification on AI agents writing specs, on test-selection safety or on mutation-testing soundness. The earlier report covers the first.

## What came of it (2026-12-28)

- **A reference model of the rules in TLA+**, checked by TLC, with every story of up to 3 steps replayed against todd's real check in CI: spec #2115. The decisions and spikes behind it are on the tickets of the map #2071; the comparison of Quint, TLA+ and Alloy is on #2072.
- **An exhaustive check of `judge.Transition`** (rank 4): spiked, not now (#2075). It found nothing the unit tests miss.
- **The from-scratch oracle** (rank 1): the property test, spec #1424.
